package art_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// torch is a sprite of one tile with two sequences: it burns, two frames
// of ten ticks, and glints, one frame of five. When it has burned, burning
// comes next nine times for each time glinting does; when it has glinted
// it burns.
func torch() art.Sprite {
	return art.Sprite{
		Tile: id(1),
		Moves: []art.Motion{{
			Ticks: 10, Next: []art.Frame{{Tile: id(2), Ticks: 10}}, Then: []int{9, 1},
			More: []art.Sequence{{Frames: []art.Frame{{Tile: id(3), Ticks: 5}}, Then: []int{1, 0}}},
		}},
	}
}

// walked is what a tile showed, tick by tick: how often each sequence came
// after each, and whether anything showed out of order.
type walked struct {
	after [][]int
	plays int
}

// walk reads a tile's sequences tick by tick, and fails when a frame shows
// for other than its length, out of its order, or after a sequence that
// never lets its own come next.
func walk(t *testing.T, sprite art.Sprite, turns *art.Turns, from, ticks uint64) walked {
	t.Helper()
	sequences := sprite.Sequences(0)
	seen := walked{after: make([][]int, len(sequences)), plays: 0}
	for index := range seen.after {
		seen.after[index] = make([]int, len(sequences))
	}
	sequence, frame := turns.At(sprite, 0, from)
	shown := 0
	for clock := from + 1; clock < from+ticks; clock++ {
		nextSequence, nextFrame := turns.At(sprite, 0, clock)
		shown++
		if nextSequence == sequence && nextFrame == frame {
			continue
		}
		last := len(sequences[sequence].Frames) - 1
		switch {
		case clock-from > uint64(shown) || (clock != from+uint64(shown)):
			t.Fatalf("tick %d: the clock was lost", clock)
		case nextSequence == sequence && nextFrame == frame+1:
		case frame == last && nextFrame == 0:
			if sequences[sequence].Then[nextSequence] == 0 {
				t.Fatalf("tick %d: sequence %d came after %d, which never lets it", clock, nextSequence, sequence)
			}
			seen.after[sequence][nextSequence]++
			seen.plays++
		default:
			t.Fatalf("tick %d: frame %d of sequence %d came after frame %d of %d", clock, nextFrame, nextSequence, frame, sequence)
		}
		sequence, frame = nextSequence, nextFrame
	}

	return seen
}

// TestATilesSequencesComeNextAsOftenAsTheirNumbersSay reads a torch through
// more than its order holds (increment 91): each sequence shows whole, its
// frames in order, one comes after another only where its number lets it,
// and about as often as the numbers say.
func TestATilesSequencesComeNextAsOftenAsTheirNumbersSay(t *testing.T) {
	t.Parallel()
	sprite := torch()
	if err := sprite.Validate(); err != nil || !sprite.Sequenced() || len(sprite.Sequences(0)) != 2 {
		t.Fatalf("a torch: %v", err)
	}
	if frames := sprite.Frames(0); len(frames) != 3 || frames[2].Tile != id(3) {
		t.Fatalf("a tile's frames run through its sequences: %+v", frames)
	}
	if held := sprite.Held(); !slices.Equal(held, []ids.ULID{id(1), id(2), id(3)}) {
		t.Fatalf("held: %v", held)
	}
	turns := art.NewTurns()
	if sequence, frame := turns.At(sprite, 0, 0); sequence != 0 || frame != 0 {
		t.Fatalf("a tile starts at the first frame of its first sequence, not %d of %d", frame, sequence)
	}
	const ticks = 400_000
	seen := walk(t, sprite, turns, 0, ticks)
	burned, glinted := seen.after[0][0], seen.after[0][1]
	if seen.after[1][1] != 0 || seen.after[1][0] != glinted && seen.after[1][0] != glinted-1 {
		t.Fatalf("after a glint it burns: %v", seen.after)
	}
	if share := float64(glinted) / float64(burned+glinted); share < 0.06 || share > 0.14 {
		t.Fatalf("a glint came after %d of %d burns, not about one in ten", glinted, burned+glinted)
	}
	// What shows is the frame's own drawing, and a frame is numbered through
	// the sequences in order.
	for clock := range uint64(4000) {
		sequence, frame := turns.At(sprite, 0, clock)
		number, drawing := turns.FrameAt(sprite, 0, clock), turns.DrawingAt(sprite, 0, clock)
		want := []ids.ULID{id(1), id(2), id(3)}[number]
		if number != sequence*2+frame || drawing != want || turns.Moved(sprite, id(1), clock) != want {
			t.Fatalf("tick %d: frame %d of sequence %d is numbered %d and shows %s", clock, frame, sequence, number, drawing)
		}
		// Asked without anything remembered, the answer is the same.
		if clock%97 == 0 && (sprite.FrameAt(0, clock) != number || sprite.DrawingAt(0, clock) != drawing) {
			t.Fatalf("tick %d: the sprite says frame %d by itself", clock, sprite.FrameAt(0, clock))
		}
	}
	// A tile that moves another way is worked out again.
	other := torch()
	other.Moves[0].Then = []int{0, 1}
	if sequence, _ := turns.At(other, 0, 20); sequence != 1 {
		t.Fatalf("a tile that always glints after burning shows sequence %d at tick 20", sequence)
	}
}

// TestASequenceThatNeverComesNextNeverShows gives a tile an opening that
// shows once, and a sequence no number lets come.
func TestASequenceThatNeverComesNextNeverShows(t *testing.T) {
	t.Parallel()
	one := func(number int) []art.Frame { return []art.Frame{{Tile: id(number), Ticks: 7}} }
	sprite := art.Sprite{
		Tile: id(1),
		Moves: []art.Motion{{
			Ticks: 7, Then: []int{0, 1, 0},
			More: []art.Sequence{{Frames: one(2), Then: []int{0, 1, 0}}, {Frames: one(3), Then: []int{1, 1, 1}}},
		}},
	}
	if err := sprite.Validate(); err != nil {
		t.Fatal(err)
	}
	turns := art.NewTurns()
	for clock := range uint64(50_000) {
		sequence, _ := turns.At(sprite, 0, clock)
		if want := min(int(clock/7), 1); sequence != want {
			t.Fatalf("tick %d: sequence %d shows, not %d", clock, sequence, want)
		}
	}
}

// TestCellsApartAreAtTheirOwnPointOfTheOrder finds cells each on their own
// showing different sequences at one tick, and a character reading from a
// showing of the first sequence, a different one for when it began.
func TestCellsApartAreAtTheirOwnPointOfTheOrder(t *testing.T) {
	t.Parallel()
	sprite := torch()
	sprite.Apart = true
	turns := art.NewTurns()
	shown := map[ids.ULID]bool{}
	for cell := range 600 {
		col, row := cell%30, cell/30
		drawing := turns.ShownAt(sprite, col, row, 100)
		if drawing != turns.ShownAt(sprite, col, row, 100) || cell < 30 && drawing != sprite.ShownAt(col, row, 100) {
			t.Fatal("a cell shows the same whenever it is asked")
		}
		shown[drawing] = true
	}
	if len(shown) != 3 {
		t.Fatalf("six hundred cells each on their own show %d of the torch's three drawings", len(shown))
	}
	starts := map[uint64]bool{}
	for began := range uint64(200) {
		start := turns.Begins(sprite, 0, began)
		if sequence, frame := turns.At(sprite, 0, start); sequence != 0 || frame != 0 {
			t.Fatalf("a character that began at tick %d starts at frame %d of sequence %d", began, frame, sequence)
		}
		starts[start] = true
		walk(t, sprite, turns, start, 300)
	}
	if len(starts) < 50 {
		t.Fatalf("two hundred characters start at %d points of the order", len(starts))
	}
	if moving().Moves[0].Several() || turns.Begins(moving(), 0, 77) != 0 {
		t.Fatal("a tile of one sequence is read from its start")
	}
}

func TestSequencesMustFitTheirTile(t *testing.T) {
	t.Parallel()
	sprite := torch()
	data, err := sprite.Encode()
	if err != nil || !strings.Contains(string(data), `"more"`) || !strings.Contains(string(data), `"then"`) {
		t.Fatalf("a torch is saved as %s: %v", data, err)
	}
	decoded, err := art.DecodeSprite(data)
	if err != nil || !decoded.Equal(sprite) {
		t.Fatalf("round trip: %+v %v", decoded, err)
	}
	changed := torch()
	changed.Moves[0].More[0].Then = []int{1, 1}
	if decoded.Equal(changed) {
		t.Fatal("what comes next is part of a sprite")
	}
	glint := func(then ...int) []art.Sequence {
		return []art.Sequence{{Frames: []art.Frame{{Tile: id(3), Ticks: 5}}, Then: then}}
	}
	many := make([]art.Sequence, 0, art.MaxSequences)
	numbers := make([]int, art.MaxSequences+1)
	numbers[0] = 1
	for number := range art.MaxSequences {
		many = append(many, art.Sequence{Frames: []art.Frame{{Tile: id(10 + number), Ticks: 5}}, Then: numbers})
	}
	for name, broken := range map[string]art.Motion{
		"what comes next for a tile of one sequence": {Ticks: 10, Next: []art.Frame{{Tile: id(2), Ticks: 10}}, Then: []int{1}},
		"no numbers for the first sequence":          {Ticks: 10, More: glint(1, 0)},
		"a number missing":                           {Ticks: 10, Then: []int{1}, More: glint(1, 0)},
		"a number too many":                          {Ticks: 10, Then: []int{1, 1}, More: glint(1, 0, 1)},
		"a number past the most":                     {Ticks: 10, Then: []int{art.MaxWeight + 1, 1}, More: glint(1, 0)},
		"a number below none":                        {Ticks: 10, Then: []int{1, 1}, More: glint(-1, 1)},
		"nothing comes next":                         {Ticks: 10, Then: []int{1, 1}, More: glint(0, 0)},
		"a sequence with no frame":                   {Ticks: 10, Then: []int{1, 1}, More: []art.Sequence{{Then: []int{1, 0}}}},
		"a first frame of no length":                 {Then: []int{1, 1}, More: glint(1, 0)},
		"a later frame of no length": {
			Ticks: 10, Then: []int{1, 1},
			More: []art.Sequence{{Frames: []art.Frame{{Tile: id(3)}}, Then: []int{1, 0}}},
		},
		"a later frame with no drawing": {
			Ticks: 10, Then: []int{1, 1},
			More: []art.Sequence{{Frames: []art.Frame{{Ticks: 5}}, Then: []int{1, 0}}},
		},
		"a drawing held by two sequences": {
			Ticks: 10, Next: []art.Frame{{Tile: id(3), Ticks: 5}}, Then: []int{1, 1}, More: glint(1, 0),
		},
		"more sequences than a tile has": {Ticks: 10, Then: numbers, More: many},
	} {
		if err := (art.Sprite{Tile: id(1), Moves: []art.Motion{broken}}).Validate(); !errors.Is(err, art.ErrData) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	// As many sequences as a tile has are allowed.
	most := art.Motion{Ticks: 10, Then: numbers[:art.MaxSequences], More: nil}
	for _, sequence := range many[:art.MaxSequences-1] {
		most.More = append(most.More, art.Sequence{Frames: sequence.Frames, Then: numbers[:art.MaxSequences]})
	}
	if err := (art.Sprite{Tile: id(1), Moves: []art.Motion{most}}).Validate(); err != nil {
		t.Fatalf("%d sequences: %v", art.MaxSequences, err)
	}
}
