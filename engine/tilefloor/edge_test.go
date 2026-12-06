package tilefloor_test

import (
	"image"
	"testing"

	"github.com/bradhannah/berad-engine/engine/tilefloor"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// pond returns a floor of grass, six cells by five, with a pond of water
// three cells square from 1,1, a wall standing on the grass at 4,2 and
// unassigned ground at 2,4.
//
//	. . . . . .
//	. ~ ~ ~ . .
//	. ~ ~ ~ W .
//	. ~ ~ ~ . .
//	. .   . . .
func pond(t *testing.T) *tilefloor.Floor {
	t.Helper()
	floor, err := tilefloor.New(6, 5, "grass")
	if err != nil {
		t.Fatal(err)
	}
	for row := 1; row <= 3; row++ {
		for col := 1; col <= 3; col++ {
			setGround(t, floor, col, row, "water")
		}
	}
	setTop(t, floor, 4, 2, "wall")
	setGround(t, floor, 2, 4, "")

	return floor
}

// walled is the pond with a run of wall down its right side in place of
// the one wall, three cells from 4,1.
//
//	. . . . . .
//	. ~ ~ ~ W .
//	. ~ ~ ~ W .
//	. ~ ~ ~ W .
//	. .   . . .
func walled(t *testing.T) *tilefloor.Floor {
	t.Helper()
	floor := pond(t)
	setTop(t, floor, 4, 1, "wall")
	setTop(t, floor, 4, 3, "wall")

	return floor
}

// The neighbours a quarter looks at, all three of them: the side above or
// below, the side beside and the corner between.
const (
	allNorthWest = tiles.North | tiles.West | tiles.NorthWest
	allNorthEast = tiles.North | tiles.East | tiles.NorthEast
	allSouthWest = tiles.South | tiles.West | tiles.SouthWest
	allSouthEast = tiles.South | tiles.East | tiles.SouthEast
)

// TestWhichNeighboursAreMoreOfAGround holds the floor's half of increment
// 77: a neighbour holding the same ground joins, at a side or a corner, and
// so does one off the floor. A wall joins where the ground that shows
// behind it is the same and not where it is another, so a pond keeps its
// bank beside a wall that stands by itself on the grass.
func TestWhichNeighboursAreMoreOfAGround(t *testing.T) {
	t.Parallel()
	floor := pond(t)
	all := [tilefloor.Quarters]tiles.Mask{allNorthWest, allNorthEast, allSouthWest, allSouthEast}
	for _, check := range []struct {
		name     string
		col, row int
		want     [tilefloor.Quarters]tiles.Mask
	}{
		{"the pond's middle", 2, 2, all},
		{"its top-left corner", 1, 1, [...]tiles.Mask{0, tiles.East, tiles.South, allSouthEast}},
		{"its top bank", 2, 1, [...]tiles.Mask{tiles.West, tiles.East, allSouthWest, allSouthEast}},
		{"its right bank keeps its edge beside a wall with grass behind it", 3, 2,
			[...]tiles.Mask{allNorthWest, tiles.North, allSouthWest, tiles.South}},
		{"its top-right corner, a wall at its corner", 3, 1,
			[...]tiles.Mask{tiles.West, 0, allSouthWest, tiles.South}},
		{"grass at the floor's corner runs off the edge", 0, 0,
			[...]tiles.Mask{allNorthWest, allNorthEast, allSouthWest, tiles.South | tiles.East}},
		{"a cell off the floor", -1, 0, [tilefloor.Quarters]tiles.Mask{}},
	} {
		if got := floor.GroundJoins(tilefloor.LayerGround, check.col, check.row); got != check.want {
			t.Errorf("%s: joins %08b, want %08b", check.name, got, check.want)
		}
	}
	if !floor.Open(1, 1) || floor.Open(4, 2) || floor.Open(9, 9) {
		t.Error("an open cell is one on the floor with no wall on it")
	}
}

// TestAGroundRunsUpToAWallThatShowsIt: along a run of wall each side of
// the wall shows the ground beside it, so water runs up to the run with no
// edge, and so does the grass on its other side. At the run's end the wall
// shows the grass above it, and the pond's corner keeps its edge there.
func TestAGroundRunsUpToAWallThatShowsIt(t *testing.T) {
	t.Parallel()
	floor := walled(t)
	all := [tilefloor.Quarters]tiles.Mask{allNorthWest, allNorthEast, allSouthWest, allSouthEast}
	for _, check := range []struct {
		name     string
		col, row int
		want     [tilefloor.Quarters]tiles.Mask
	}{
		{"the pond beside the middle of the run", 3, 2, all},
		{"the grass on the run's other side", 5, 2, all},
		{"the pond's corner by the run's end", 3, 1, [...]tiles.Mask{tiles.West, 0, allSouthWest, allSouthEast}},
	} {
		if got := floor.GroundJoins(tilefloor.LayerGround, check.col, check.row); got != check.want {
			t.Errorf("%s: joins %08b, want %08b", check.name, got, check.want)
		}
	}
}

// over returns a floor of grass, six cells by five, with the pond's water
// on the second ground layer and the grass left under it, and a wall
// standing on the grass at 4,2: the pond as increment 78 has it painted.
func over(t *testing.T) *tilefloor.Floor {
	t.Helper()
	floor, err := tilefloor.New(6, 5, "grass")
	if err != nil {
		t.Fatal(err)
	}
	for row := 1; row <= 3; row++ {
		for col := 1; col <= 3; col++ {
			if _, err := floor.SetGroundOn(tilefloor.SecondGround, col, row, "water"); err != nil {
				t.Fatal(err)
			}
		}
	}
	setTop(t, floor, 4, 2, "wall")

	return floor
}

// TestAGroundHasItsEdgeOnItsOwnLayer holds the floor's half of increment
// 78: more of a ground is more of it on the same layer. Water painted over
// grass has its bank where the water stops, and the grass under it, more
// grass all round, has no edge at all, so it shows through the bank. A
// layer the floor holds nothing on joins nothing.
func TestAGroundHasItsEdgeOnItsOwnLayer(t *testing.T) {
	t.Parallel()
	floor := over(t)
	all := [tilefloor.Quarters]tiles.Mask{allNorthWest, allNorthEast, allSouthWest, allSouthEast}
	for _, check := range []struct {
		name     string
		layer    string
		col, row int
		want     [tilefloor.Quarters]tiles.Mask
	}{
		{"the pond's middle", tilefloor.SecondGround, 2, 2, all},
		{"its top-left corner", tilefloor.SecondGround, 1, 1, [...]tiles.Mask{0, tiles.East, tiles.South, allSouthEast}},
		{"the grass under that corner", tilefloor.LayerGround, 1, 1, all},
		{"its right bank, beside a wall with no water behind it", tilefloor.SecondGround, 3, 2,
			[...]tiles.Mask{allNorthWest, tiles.North, allSouthWest, tiles.South}},
		{"a layer the floor holds nothing on", "ground-9", 2, 2, [tilefloor.Quarters]tiles.Mask{}},
	} {
		if got := floor.GroundJoins(check.layer, check.col, check.row); got != check.want {
			t.Errorf("%s: joins %08b, want %08b", check.name, got, check.want)
		}
	}
	setTop(t, floor, 4, 1, "wall")
	setTop(t, floor, 4, 3, "wall")
	if got := floor.GroundJoins(tilefloor.SecondGround, 3, 2); got != all {
		t.Errorf("beside the middle of a run of wall the water has no edge: %08b", got)
	}
	const grass, water = "grass", "water"
	if got := floor.GroundBehind(tilefloor.SecondGround, 4, 2); got != [...]string{water, "", water, ""} {
		t.Errorf("behind the run the second layer shows water on the pond's side only: %q", got)
	}
	if got := floor.GroundBehind(tilefloor.LayerGround, 4, 2); got != [...]string{grass, grass, grass, grass} {
		t.Errorf("behind the run the first layer shows the grass either side: %q", got)
	}
	parts := floor.GroundParts(tilefloor.SecondGround, 4, 2, image.Rect(0, 0, 48, 48), 24)
	if len(parts) != tilefloor.Quarters || parts[tilefloor.SouthWest].Ground != water ||
		parts[tilefloor.SouthWest].Rect != image.Rect(0, 24, 24, 48) || parts[tilefloor.SouthEast].Ground != "" {
		t.Errorf("the wall's cell is drawn by quarter on the second layer: %v", parts)
	}
}
