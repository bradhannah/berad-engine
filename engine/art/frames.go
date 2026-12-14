package art

import (
	"fmt"
	"slices"

	"github.com/bradhannah/berad-engine/engine/ids"
)

// A sprite's tiles can move (increment 90). Each tile has frames of its own:
// drawings of it, shown one after another by the clock, each for its own
// length, and then again from the first. The tile itself is its first frame,
// so a sprite none of whose tiles has a second frame is as it was before.
//
// A tile's frames are in sequences (increment 91). A tile starts with one,
// which shows again when it ends. A tile with more has, for each, a number
// on every one of them that says how often it comes next when that one
// ends, as tiles picked at random have: a torch burns, now and then glints,
// and burns on.

// TicksASecond is how many ticks of a game's clock make a second: what a
// frame's length is counted in.
const TicksASecond = 60

// Limits on a frame's length, in ticks: a frame a tile is given shows for
// DefaultFrameTicks, a quarter of a second, until its author says, and none
// shows for longer than MaxFrameTicks, ten seconds.
const (
	DefaultFrameTicks = TicksASecond / 4
	MaxFrameTicks     = 10 * TicksASecond
)

// MaxSequences is how many sequences a tile has at most.
const MaxSequences = 8

// Frame is one drawing of a tile and how long it shows, in ticks.
type Frame struct {
	Tile  ids.ULID `json:"tile"`
	Ticks int      `json:"ticks"`
}

// Sequence is frames shown in order, and how often each of its tile's
// sequences comes next when it ends: a number for each, itself included,
// from none to MaxWeight.
type Sequence struct {
	Frames []Frame `json:"frames"`
	Then   []int   `json:"then,omitempty"`
}

// Equal reports whether two sequences hold the same frames for the same
// lengths, with the same coming next as often.
func (q Sequence) Equal(other Sequence) bool {
	return slices.Equal(q.Frames, other.Frames) && slices.Equal(q.Then, other.Then)
}

// Clone returns an independent copy.
func (q Sequence) Clone() Sequence {
	return Sequence{Frames: slices.Clone(q.Frames), Then: slices.Clone(q.Then)}
}

// Motion is how one of a sprite's tiles moves: how long the tile itself,
// its first frame, shows, and the frames after it in order. A tile that
// does not move has no frames after it and no length.
//
// Those are the tile's first sequence. More holds its sequences after the
// first, and Then how often each of them all comes next when the first
// ends. A tile of one sequence has neither, and its sequence shows again.
type Motion struct {
	Ticks int        `json:"ticks,omitempty"`
	Next  []Frame    `json:"next,omitempty"`
	Then  []int      `json:"then,omitempty"`
	More  []Sequence `json:"more,omitempty"`
}

// Moves reports whether the tile has a frame after its first.
func (m Motion) Moves() bool { return len(m.Next) > 0 || len(m.More) > 0 }

// Several reports whether the tile has more than one sequence.
func (m Motion) Several() bool { return len(m.More) > 0 }

// Equal reports whether two motions hold the same frames for the same
// lengths, in the same sequences, with the same coming next as often.
func (m Motion) Equal(other Motion) bool {
	return m.Ticks == other.Ticks && slices.Equal(m.Next, other.Next) && slices.Equal(m.Then, other.Then) &&
		slices.EqualFunc(m.More, other.More, Sequence.Equal)
}

// Clone returns an independent copy.
func (m Motion) Clone() Motion {
	cloned := Motion{Ticks: m.Ticks, Next: slices.Clone(m.Next), Then: slices.Clone(m.Then), More: nil}
	for _, sequence := range m.More {
		cloned.More = append(cloned.More, sequence.Clone())
	}

	return cloned
}

// After returns every frame after the tile itself, through its sequences
// in order.
func (m Motion) After() []Frame {
	after := slices.Clone(m.Next)
	for _, sequence := range m.More {
		after = append(after, sequence.Frames...)
	}

	return after
}

// count is how many frames one of the tile's sequences has, counted from
// zero: the first has the tile itself and those after it.
func (m Motion) count(sequence int) int {
	if sequence == 0 {
		return 1 + len(m.Next)
	}

	return len(m.More[sequence-1].Frames)
}

// frame is one of the frames of one of the tile's sequences, each counted
// from zero. The tile itself, the first of the first, has no drawing here:
// its sprite holds it.
func (m Motion) frame(sequence, frame int) Frame {
	switch {
	case sequence > 0:
		return m.More[sequence-1].Frames[frame]
	case frame > 0:
		return m.Next[frame-1]
	}

	return Frame{Tile: ids.ULID{}, Ticks: m.Ticks}
}

// span is how long one of the tile's sequences takes to show once
// through, in ticks: a tick at least.
func (m Motion) span(sequence int) int {
	span := 0
	for frame := range m.count(sequence) {
		span += m.frame(sequence, frame).Ticks
	}

	return max(span, 1)
}

// showing is which frame of one of the tile's sequences shows a number of
// ticks into it.
func (m Motion) showing(sequence, within int) int {
	for frame := range m.count(sequence) {
		ticks := m.frame(sequence, frame).Ticks
		if within < ticks {
			return frame
		}
		within -= ticks
	}

	return 0
}

// before is how many frames the tile has in the sequences before one.
func (m Motion) before(sequence int) int {
	frames := 0
	for earlier := range sequence {
		frames += m.count(earlier)
	}

	return frames
}

// then is how often each of the tile's sequences comes next when one ends.
func (m Motion) then(sequence int) []int {
	if sequence == 0 {
		return m.Then
	}

	return m.More[sequence-1].Then
}

// CloneMoves returns an independent copy of a sprite's motions.
func CloneMoves(moves []Motion) []Motion {
	if moves == nil {
		return nil
	}
	cloned := make([]Motion, 0, len(moves))
	for _, motion := range moves {
		cloned = append(cloned, motion.Clone())
	}

	return cloned
}

// Moving reports whether any of the sprite's tiles has a frame after its
// first.
func (s Sprite) Moving() bool { return slices.ContainsFunc(s.Moves, Motion.Moves) }

// motion returns how one of the sprite's tiles moves, counted from zero.
func (s Sprite) motion(index int) Motion {
	if index < 0 || index >= len(s.Moves) {
		return Motion{Ticks: 0, Next: nil, Then: nil, More: nil}
	}

	return s.Moves[index]
}

// MotionOf returns how one of the sprite's tiles moves, counted from zero.
func (s Sprite) MotionOf(index int) Motion { return s.motion(index) }

// Sequences returns the sequences of one of the sprite's tiles, counted
// from zero, in order: the first begins with the tile itself. A tile that
// does not move has one sequence of one frame, for the length a frame
// starts with.
func (s Sprite) Sequences(index int) []Sequence {
	tiles := s.Tiles()
	if index < 0 || index >= len(tiles) {
		return nil
	}
	motion := s.motion(index)
	first := Frame{Tile: tiles[index], Ticks: motion.Ticks}
	if !motion.Moves() {
		first.Ticks = DefaultFrameTicks
	}
	sequences := make([]Sequence, 0, 1+len(motion.More))
	sequences = append(sequences, Sequence{
		Frames: append([]Frame{first}, motion.Next...), Then: slices.Clone(motion.Then),
	})
	for _, sequence := range motion.More {
		sequences = append(sequences, sequence.Clone())
	}

	return sequences
}

// Frames returns the frames of one of the sprite's tiles, counted from
// zero, through its sequences in order: the tile itself, then those after
// it. A tile that does not move has the one, for the length a frame starts
// with.
func (s Sprite) Frames(index int) []Frame {
	var frames []Frame
	for _, sequence := range s.Sequences(index) {
		frames = append(frames, sequence.Frames...)
	}

	return frames
}

// Sequenced reports whether any of the sprite's tiles has more than one
// sequence.
func (s Sprite) Sequenced() bool { return slices.ContainsFunc(s.Moves, Motion.Several) }

// Held returns every drawing the sprite holds: each tile in order, followed
// by the frames after it.
func (s Sprite) Held() []ids.ULID {
	held := make([]ids.ULID, 0, 1+len(s.More))
	for index, tile := range s.Tiles() {
		held = append(held, tile)
		for _, frame := range s.motion(index).After() {
			held = append(held, frame.Tile)
		}
	}

	return held
}

// At returns which sequence of one of the sprite's tiles shows at a tick of
// a clock, and which of its frames, each counted from zero. It counts from
// the start each time: a Turns remembers, for what is asked every tick.
func (s Sprite) At(index int, clock uint64) (int, int) { return (*Turns)(nil).At(s, index, clock) }

// FrameAt returns which frame of one of the sprite's tiles shows at a tick
// of a clock, counted from zero through its sequences in order: the first
// from tick zero for its length, then each after it for its own, and round
// again, or on to the sequence that comes next.
func (s Sprite) FrameAt(index int, clock uint64) int { return (*Turns)(nil).FrameAt(s, index, clock) }

// DrawingAt returns the drawing of one of the sprite's tiles that shows at
// a tick of a clock.
func (s Sprite) DrawingAt(index int, clock uint64) ids.ULID {
	return (*Turns)(nil).DrawingAt(s, index, clock)
}

// Moved returns the drawing that shows at a tick of a clock in place of one
// of the sprite's tiles, named by the tile itself: what a cell put together
// from a wall's or a ground's pieces shows of each piece.
func (s Sprite) Moved(tile ids.ULID, clock uint64) ids.ULID {
	return (*Turns)(nil).Moved(s, tile, clock)
}

// CellClock is the clock the cell of a map at a column and row reads. Cells
// that keep time together all read the game's own, so they show the same
// frame. Cells each on their own read it moved on by an amount their
// position fixes, the same in the editor and in a game, so each is at its
// own point in the turn.
func (s Sprite) CellClock(clock uint64, col, row int) uint64 {
	if !s.Apart {
		return clock
	}

	return clock + mixed(col, row, 0)%apartSpan
}

// apartSpan bounds how far a cell's clock is moved on: far more than any
// turn lasts, so that cells are spread over the whole of one.
const apartSpan = 1 << 20

// ShownAt returns the drawing the cell of a map at a column and row shows
// at a tick of the game's clock: the tile the cell chooses, by a pattern or
// at random, at the frame the cell's clock gives.
func (s Sprite) ShownAt(col, row int, clock uint64) ids.ULID {
	return (*Turns)(nil).ShownAt(s, col, row, clock)
}

// validateMoves reports motions that do not fit the sprite's tiles: not one
// for each, a length out of range, a frame with no drawing, a drawing held
// twice, or more drawings in all than a sprite holds.
func (s Sprite) validateMoves() error {
	if len(s.Moves) == 0 {
		return nil
	}
	if len(s.Moves) != 1+len(s.More) {
		return fmt.Errorf("%w: %d tiles have %d motions", ErrData, 1+len(s.More), len(s.Moves))
	}
	for _, motion := range s.Moves {
		if err := motion.validate(); err != nil {
			return err
		}
	}
	held := s.Held()
	if len(held) > MaxTiles {
		return fmt.Errorf("%w: sprite has %d drawings, more than %d", ErrData, len(held), MaxTiles)
	}
	seen := map[ids.ULID]bool{}
	for _, drawing := range held {
		if seen[drawing] {
			return fmt.Errorf("%w: sprite holds %s twice", ErrData, drawing)
		}
		seen[drawing] = true
	}

	return nil
}

// validate reports a motion with a length out of range or a frame with no
// drawing, or one whose sequences do not fit: too many, one with no frame,
// or one without a number for each that says how often it comes next. A
// tile that does not move has no length.
func (m Motion) validate() error {
	if !m.Moves() {
		if m.Ticks != 0 || len(m.Then) != 0 {
			return fmt.Errorf("%w: a tile of one frame has a length of %d", ErrData, m.Ticks)
		}

		return nil
	}
	after := m.After()
	for _, frame := range append([]Frame{{Tile: ids.ULID{}, Ticks: m.Ticks}}, after...) {
		if frame.Ticks < 1 || frame.Ticks > MaxFrameTicks {
			return fmt.Errorf("%w: a frame of %d ticks", ErrData, frame.Ticks)
		}
	}
	if slices.ContainsFunc(after, func(frame Frame) bool { return frame.Tile.IsZero() }) {
		return fmt.Errorf("%w: a frame with no drawing", ErrData)
	}

	return m.validateSequences()
}

// validateSequences reports sequences that do not fit their tile.
func (m Motion) validateSequences() error {
	count := 1 + len(m.More)
	if count > MaxSequences {
		return fmt.Errorf("%w: a tile of %d sequences, more than %d", ErrData, count, MaxSequences)
	}
	if count == 1 {
		if len(m.Then) != 0 {
			return fmt.Errorf("%w: a tile of one sequence says what comes next", ErrData)
		}

		return nil
	}
	for sequence := range count {
		if m.count(sequence) == 0 {
			return fmt.Errorf("%w: a sequence with no frame", ErrData)
		}
		then, often := m.then(sequence), 0
		if len(then) != count {
			return fmt.Errorf("%w: %d sequences have %d numbers for what comes next", ErrData, count, len(then))
		}
		for _, weight := range then {
			if weight < 0 || weight > MaxWeight {
				return fmt.Errorf("%w: a sequence comes next %d times in all", ErrData, weight)
			}
			often += weight
		}
		if often == 0 {
			return fmt.Errorf("%w: nothing comes next when a sequence ends", ErrData)
		}
	}

	return nil
}
