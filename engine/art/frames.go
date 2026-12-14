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

// Frame is one drawing of a tile and how long it shows, in ticks.
type Frame struct {
	Tile  ids.ULID `json:"tile"`
	Ticks int      `json:"ticks"`
}

// Motion is how one of a sprite's tiles moves: how long the tile itself,
// its first frame, shows, and the frames after it in order. A tile that
// does not move has no frames after it and no length.
type Motion struct {
	Ticks int     `json:"ticks,omitempty"`
	Next  []Frame `json:"next,omitempty"`
}

// Moves reports whether the tile has a frame after its first.
func (m Motion) Moves() bool { return len(m.Next) > 0 }

// Equal reports whether two motions hold the same frames for the same
// lengths.
func (m Motion) Equal(other Motion) bool {
	return m.Ticks == other.Ticks && slices.Equal(m.Next, other.Next)
}

// Clone returns an independent copy.
func (m Motion) Clone() Motion { return Motion{Ticks: m.Ticks, Next: slices.Clone(m.Next)} }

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
		return Motion{Ticks: 0, Next: nil}
	}

	return s.Moves[index]
}

// Frames returns the frames of one of the sprite's tiles, counted from
// zero, in order: the tile itself, then those after it. A tile that does
// not move has the one, for the length a frame starts with.
func (s Sprite) Frames(index int) []Frame {
	tiles := s.Tiles()
	if index < 0 || index >= len(tiles) {
		return nil
	}
	motion := s.motion(index)
	if !motion.Moves() {
		return []Frame{{Tile: tiles[index], Ticks: DefaultFrameTicks}}
	}

	return append([]Frame{{Tile: tiles[index], Ticks: motion.Ticks}}, motion.Next...)
}

// Held returns every drawing the sprite holds: each tile in order, followed
// by the frames after it.
func (s Sprite) Held() []ids.ULID {
	held := make([]ids.ULID, 0, 1+len(s.More))
	for index, tile := range s.Tiles() {
		held = append(held, tile)
		for _, frame := range s.motion(index).Next {
			held = append(held, frame.Tile)
		}
	}

	return held
}

// Turn is how long the frames of one of the sprite's tiles take to show
// once through, in ticks.
func (s Sprite) Turn(index int) int {
	turn := 0
	for _, frame := range s.Frames(index) {
		turn += frame.Ticks
	}

	return turn
}

// FrameAt returns which frame of one of the sprite's tiles shows at a tick
// of a clock, counted from zero: the first from tick zero for its length,
// then each after it for its own, and round again.
func (s Sprite) FrameAt(index int, clock uint64) int {
	frames := s.Frames(index)
	turn := s.Turn(index)
	if len(frames) < 2 || turn < 1 {
		return 0
	}
	//nolint:gosec // A turn is at most 64 frames of at most 600 ticks.
	within := int(clock % uint64(turn))
	for frame, each := range frames {
		if within < each.Ticks {
			return frame
		}
		within -= each.Ticks
	}

	return 0
}

// DrawingAt returns the drawing of one of the sprite's tiles that shows at
// a tick of a clock.
func (s Sprite) DrawingAt(index int, clock uint64) ids.ULID {
	frames := s.Frames(index)
	if len(frames) == 0 {
		return s.Tile
	}

	return frames[s.FrameAt(index, clock)].Tile
}

// Moved returns the drawing that shows at a tick of a clock in place of one
// of the sprite's tiles, named by the tile itself: what a cell put together
// from a wall's or a ground's pieces shows of each piece.
func (s Sprite) Moved(tile ids.ULID, clock uint64) ids.ULID {
	if !s.Moving() {
		return tile
	}
	index := slices.Index(s.Tiles(), tile)
	if index < 0 {
		return tile
	}

	return s.DrawingAt(index, clock)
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
	return s.DrawingAt(s.IndexAt(col, row), s.CellClock(clock, col, row))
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
// drawing. A tile that does not move has no length.
func (m Motion) validate() error {
	if !m.Moves() {
		if m.Ticks != 0 {
			return fmt.Errorf("%w: a tile of one frame has a length of %d", ErrData, m.Ticks)
		}

		return nil
	}
	for _, frame := range append([]Frame{{Tile: ids.ULID{}, Ticks: m.Ticks}}, m.Next...) {
		if frame.Ticks < 1 || frame.Ticks > MaxFrameTicks {
			return fmt.Errorf("%w: a frame of %d ticks", ErrData, frame.Ticks)
		}
	}
	if slices.ContainsFunc(m.Next, func(frame Frame) bool { return frame.Tile.IsZero() }) {
		return fmt.Errorf("%w: a frame with no drawing", ErrData)
	}

	return nil
}
