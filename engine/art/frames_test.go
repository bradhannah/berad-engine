package art_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// moving is a pattern of two tiles: the first with three frames, of 10, 20
// and 30 ticks, and the second with one.
func moving() art.Sprite {
	return art.Sprite{
		Tile: id(1), More: []ids.ULID{id(2)}, Arrange: art.ArrangePattern, Across: 2,
		Moves: []art.Motion{
			{Ticks: 10, Next: []art.Frame{{Tile: id(3), Ticks: 20}, {Tile: id(4), Ticks: 30}}},
			{},
		},
	}
}

func TestATilesFramesTurnByTheClock(t *testing.T) {
	t.Parallel()
	sprite := moving()
	if !sprite.Moving() || sprite.Sequenced() || len(sprite.Frames(0)) != 3 || len(sprite.Frames(1)) != 1 ||
		len(sprite.Sequences(0)) != 1 {
		t.Fatalf("frames: %+v and %+v", sprite.Frames(0), sprite.Frames(1))
	}
	for clock, frame := range map[uint64]int{0: 0, 9: 0, 10: 1, 29: 1, 30: 2, 59: 2, 60: 0, 70: 1, 6000: 0, 6035: 2} {
		if got := sprite.FrameAt(0, clock); got != frame {
			t.Fatalf("at tick %d the first tile shows frame %d, not %d", clock, got, frame)
		}
	}
	if sprite.DrawingAt(0, 10) != id(3) || sprite.DrawingAt(0, 30) != id(4) || sprite.DrawingAt(0, 60) != id(1) {
		t.Fatal("a frame is its own drawing")
	}
	// A tile with one frame shows it whatever the clock says.
	if sprite.FrameAt(1, 12345) != 0 || sprite.DrawingAt(1, 12345) != id(2) {
		t.Fatal("a tile of one frame never moves")
	}
	// A cell shows the tile it chooses at the frame the clock gives.
	if sprite.ShownAt(0, 0, 10) != id(3) || sprite.ShownAt(1, 0, 10) != id(2) || sprite.ShownAt(2, 5, 30) != id(4) {
		t.Fatal("a cell shows its tile's frame")
	}
	// A piece is named by its tile, and shows that tile's frame.
	if sprite.Moved(id(1), 10) != id(3) || sprite.Moved(id(2), 10) != id(2) || sprite.Moved(id(9), 10) != id(9) {
		t.Fatal("a tile named by itself shows its frame")
	}
	if held := sprite.Held(); !slices.Equal(held, []ids.ULID{id(1), id(3), id(4), id(2)}) {
		t.Fatalf("held: %v", held)
	}
	still := art.Sprite{Tile: id(1)}
	if still.Moving() || still.FrameAt(0, 99) != 0 || still.ShownAt(3, 4, 99) != id(1) ||
		!slices.Equal(still.Held(), []ids.ULID{id(1)}) {
		t.Fatal("a sprite with no second frame is as it was")
	}
}

func TestCellsKeepTimeTogetherOrEachOnItsOwn(t *testing.T) {
	t.Parallel()
	sprite := art.Sprite{
		Tile:  id(1),
		Moves: []art.Motion{{Ticks: 15, Next: []art.Frame{{Tile: id(2), Ticks: 15}, {Tile: id(3), Ticks: 15}}}},
	}
	// Together, every cell shows the same frame at every tick.
	for clock := range uint64(90) {
		first := sprite.ShownAt(0, 0, clock)
		for col := range 8 {
			for row := range 8 {
				if sprite.ShownAt(col, row, clock) != first {
					t.Fatalf("together, cell %d,%d differs at tick %d", col, row, clock)
				}
			}
		}
	}
	// Each on its own, the cells are spread over the turn, and each still
	// turns through every frame in order.
	sprite.Apart = true
	shown := map[ids.ULID]int{}
	for col := range 8 {
		for row := range 8 {
			shown[sprite.ShownAt(col, row, 0)]++
		}
	}
	if len(shown) != 3 {
		t.Fatalf("each on its own, 64 cells show only %v at tick 0", shown)
	}
	order := []ids.ULID{id(1), id(2), id(3)}
	for col := range 4 {
		start := slices.Index(order, sprite.ShownAt(col, 7, 0))
		changes := 0
		for clock := uint64(1); clock <= 45; clock++ {
			before, now := sprite.ShownAt(col, 7, clock-1), sprite.ShownAt(col, 7, clock)
			if before == now {
				continue
			}
			changes++
			if now != order[(start+changes)%3] {
				t.Fatalf("cell %d,7 goes from %v to %v", col, before, now)
			}
		}
		if changes != 3 || sprite.ShownAt(col, 7, 45) != sprite.ShownAt(col, 7, 0) {
			t.Fatalf("cell %d,7 changes %d times in a turn", col, changes)
		}
	}
	// A cell's place in the turn never changes: a different one would move
	// every map already painted.
	if sprite.CellClock(0, 3, 4) != sprite.CellClock(0, 3, 4) || sprite.CellClock(7, 3, 4) != sprite.CellClock(0, 3, 4)+7 {
		t.Fatal("a cell's clock runs on from where its position starts it")
	}
}

func TestMovesMustFitTheTiles(t *testing.T) {
	t.Parallel()
	sprite := moving()
	data, err := sprite.Encode()
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := art.DecodeSprite(data)
	if err != nil || !decoded.Equal(sprite) {
		t.Fatalf("round trip: %+v %v from %s", decoded, err, data)
	}
	sprite.Apart = true
	if decoded.Equal(sprite) {
		t.Fatal("how cells keep time is part of a sprite")
	}
	data, err = sprite.Encode()
	if apart, readErr := art.DecodeSprite(data); err != nil || readErr != nil || !apart.Apart {
		t.Fatalf("cells each on their own: %s %v %v", data, err, readErr)
	}
	still, err := art.Sprite{Tile: id(1)}.Encode()
	if err != nil || strings.Contains(string(still), "moves") || strings.Contains(string(still), "apart") {
		t.Fatalf("a sprite that does not move is saved as %s: %v", still, err)
	}
	long := make([]art.Frame, 0, art.MaxTiles)
	for number := range art.MaxTiles {
		long = append(long, art.Frame{Tile: id(100 + number), Ticks: 5})
	}
	for name, broken := range map[string]art.Sprite{
		"a motion for a tile it does not have": {Tile: id(1), Moves: []art.Motion{{}, {}}},
		"a frame of no ticks": {
			Tile: id(1), Moves: []art.Motion{{Ticks: 10, Next: []art.Frame{{Tile: id(2), Ticks: 0}}}},
		},
		"a first frame of no ticks": {
			Tile: id(1), Moves: []art.Motion{{Ticks: 0, Next: []art.Frame{{Tile: id(2), Ticks: 10}}}},
		},
		"a frame longer than ten seconds": {
			Tile: id(1), Moves: []art.Motion{{Ticks: 10, Next: []art.Frame{{Tile: id(2), Ticks: art.MaxFrameTicks + 1}}}},
		},
		"a frame with no drawing": {
			Tile: id(1), Moves: []art.Motion{{Ticks: 10, Next: []art.Frame{{Tile: ids.ULID{}, Ticks: 10}}}},
		},
		"a length for a tile of one frame": {Tile: id(1), Moves: []art.Motion{{Ticks: 10}}},
		"a drawing held twice": {
			Tile: id(1), Moves: []art.Motion{{Ticks: 10, Next: []art.Frame{{Tile: id(1), Ticks: 10}}}},
		},
		"more drawings than a sprite holds": {Tile: id(1), Moves: []art.Motion{{Ticks: 10, Next: long}}},
	} {
		if err := broken.Validate(); !errors.Is(err, art.ErrData) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if art.SpriteFormat().Current != 5 || art.SpriteFormat().Migrations[3] == nil || art.SpriteFormat().Migrations[4] == nil {
		t.Fatal("sprites are version 5 and read versions 3 and 4")
	}
	upgraded, err := art.SpriteFormat().Migrations[3](still)
	if err != nil || string(upgraded) != string(still) {
		t.Fatalf("a version 3 sprite reads unchanged: %s %v", upgraded, err)
	}
}
