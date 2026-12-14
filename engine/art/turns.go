package art

import (
	"slices"
	"sort"

	"github.com/bradhannah/berad-engine/engine/ids"
)

// Which of a tile's sequences shows at a tick is worked out from the tile
// alone (increment 91), so a game and the editor show the same, and a cell
// of a map shows the same whenever it is looked at. The sequences are put
// in an order once, each chosen as its numbers say from the one before it,
// for orderPlays showings; the clock reads along that order, and at its end
// goes back to an earlier showing of whatever was chosen to follow the
// last. A tile of one sequence needs none of this: it shows round and
// round.

// orderPlays is how many showings of its sequences a tile's order holds
// before it goes back.
const orderPlays = 512

// saltOrder and saltBegins keep the choices of an order, and of where in it
// a character begins, apart from those a sprite's tiles are picked by.
const (
	saltOrder  = 0x5EC
	saltBegins = 0xBE6
)

// play is one showing of a sequence in a tile's order, and the tick of the
// order at which it begins.
type play struct {
	sequence, begins int
}

// order is the order a tile's sequences show in, worked out from how the
// tile moves: total is how many ticks it lasts, back the showing it goes
// back to after its last, and firsts the showings of the first sequence
// from there on.
type order struct {
	motion Motion
	plays  []play
	total  int
	back   int
	firsts []int
}

// Turns remembers the order each tile's sequences show in, for whoever
// asks at every tick what a sprite shows: a game's screen, a map's preview.
// A nil one remembers nothing and works each out again.
type Turns struct {
	orders map[ids.ULID]*order
}

// NewTurns returns a Turns that remembers nothing yet.
func NewTurns() *Turns { return &Turns{orders: map[ids.ULID]*order{}} }

// folded is a tile's identity as a number, to choose its order by.
func folded(tile ids.ULID) int {
	var mix uint64
	for _, each := range tile {
		mix = mix<<shiftFold ^ mix>>(wordBits-shiftFold) ^ uint64(each)
	}

	return int(mix)
}

// Bits an identity is folded by.
const (
	shiftFold = 5
	wordBits  = 64
)

// chosen picks one of a tile's sequences by how often each comes next: the
// first when none does.
func chosen(then []int, roll uint64) int {
	often := 0
	for _, weight := range then {
		often += max(weight, 0)
	}
	if often == 0 {
		return 0
	}
	//nolint:gosec // The numbers are small and none is negative.
	at := int(roll % uint64(often))
	for sequence, weight := range then {
		if at < weight {
			return sequence
		}
		at -= max(weight, 0)
	}

	return 0
}

// ordered works out the order a tile's sequences show in.
func ordered(tile ids.ULID, motion Motion) *order {
	made := &order{motion: motion.Clone(), plays: make([]play, 0, orderPlays), total: 0, back: 0, firsts: nil}
	seed, count := folded(tile), 1+len(motion.More)
	sequence := 0
	for step := range orderPlays {
		made.plays = append(made.plays, play{sequence: sequence, begins: made.total})
		made.total += motion.span(sequence)
		sequence = min(chosen(motion.then(sequence), mixed(step, seed, saltOrder)), count-1)
	}
	// What was chosen to follow the last showing is where the order goes
	// back to: the earliest showing of it there is.
	made.back = max(slices.IndexFunc(made.plays, func(each play) bool { return each.sequence == sequence }), 0)
	for index := made.back; index < len(made.plays); index++ {
		if made.plays[index].sequence == 0 {
			made.firsts = append(made.firsts, index)
		}
	}

	return made
}

// at returns the sequence that shows at a tick of the order, and how many
// ticks into it.
func (o *order) at(clock uint64) (int, int) {
	//nolint:gosec // An order lasts at most 512 showings of 64 frames of 600 ticks.
	total, back := uint64(o.total), uint64(o.plays[o.back].begins)
	if clock >= total {
		clock = back + (clock-back)%(total-back)
	}
	//nolint:gosec // The clock is within the order now.
	tick := int(clock)
	found := sort.Search(len(o.plays), func(index int) bool { return o.plays[index].begins > tick }) - 1
	found = max(found, 0)

	return o.plays[found].sequence, tick - o.plays[found].begins
}

// order returns the order of one of a sprite's tiles, remembered when it
// was worked out before for a tile that moves the same way.
func (t *Turns) order(tile ids.ULID, motion Motion) *order {
	if t == nil {
		return ordered(tile, motion)
	}
	if known, ok := t.orders[tile]; ok && known.motion.Equal(motion) {
		return known
	}
	made := ordered(tile, motion)
	t.orders[tile] = made

	return made
}

// At returns which sequence of one of a sprite's tiles shows at a tick of a
// clock, and which of its frames, each counted from zero.
func (t *Turns) At(sprite Sprite, index int, clock uint64) (int, int) {
	motion := sprite.motion(index)
	switch {
	case !motion.Moves() || index < 0 || index > len(sprite.More):
		return 0, 0
	case !motion.Several():
		//nolint:gosec // A sequence is at most 64 frames of at most 600 ticks.
		return 0, motion.showing(0, int(clock%uint64(motion.span(0))))
	}
	sequence, within := t.order(sprite.Tiles()[index], motion).at(clock)

	return sequence, motion.showing(sequence, within)
}

// FrameAt returns which frame of one of a sprite's tiles shows at a tick of
// a clock, counted from zero through its sequences in order.
func (t *Turns) FrameAt(sprite Sprite, index int, clock uint64) int {
	sequence, frame := t.At(sprite, index, clock)

	return sprite.motion(index).before(sequence) + frame
}

// DrawingAt returns the drawing of one of a sprite's tiles that shows at a
// tick of a clock.
func (t *Turns) DrawingAt(sprite Sprite, index int, clock uint64) ids.ULID {
	tiles := sprite.Tiles()
	if index < 0 || index >= len(tiles) {
		return sprite.Tile
	}
	sequence, frame := t.At(sprite, index, clock)
	if sequence == 0 && frame == 0 {
		return tiles[index]
	}

	return sprite.motion(index).frame(sequence, frame).Tile
}

// Moved returns the drawing that shows at a tick of a clock in place of one
// of a sprite's tiles, named by the tile itself: what a cell put together
// from a wall's or a ground's pieces shows of each piece.
func (t *Turns) Moved(sprite Sprite, tile ids.ULID, clock uint64) ids.ULID {
	if !sprite.Moving() {
		return tile
	}
	index := slices.Index(sprite.Tiles(), tile)
	if index < 0 {
		return tile
	}

	return t.DrawingAt(sprite, index, clock)
}

// ShownAt returns the drawing the cell of a map at a column and row shows
// at a tick of the game's clock: the tile the cell chooses, by a pattern or
// at random, at the frame the cell's clock gives.
func (t *Turns) ShownAt(sprite Sprite, col, row int, clock uint64) ids.ULID {
	return t.DrawingAt(sprite, sprite.IndexAt(col, row), sprite.CellClock(clock, col, row))
}

// Since is how long a character has shown a sprite: the tick of the game's
// clock at which it began to, and how many ticks ago that was.
type Since struct {
	Began, Ticks uint64
}

// Reads returns the tick one of a sprite's tiles is read at for a
// character that has shown the sprite since a tick.
func (t *Turns) Reads(sprite Sprite, index int, since Since) uint64 {
	return t.Begins(sprite, index, since.Began) + since.Ticks
}

// Begins returns the tick of its order at which one of a sprite's tiles is
// read from by a character that began to show the sprite at a tick of the
// game's clock: a showing of the tile's first sequence, so the character
// starts at its first frame, picked by when it began, so that it does not
// make the same choices every time. A tile of one sequence is read from
// its start.
func (t *Turns) Begins(sprite Sprite, index int, began uint64) uint64 {
	motion := sprite.motion(index)
	if !motion.Several() || index < 0 || index > len(sprite.More) {
		return 0
	}
	known := t.order(sprite.Tiles()[index], motion)
	if len(known.firsts) == 0 {
		return 0
	}
	//nolint:gosec // A tick is mixed as bits, and there are at most 512 showings.
	pick := mixed(int(began), 0, saltBegins) % uint64(len(known.firsts))

	//nolint:gosec // A tick of an order is never negative.
	return uint64(known.plays[known.firsts[pick]].begins)
}
