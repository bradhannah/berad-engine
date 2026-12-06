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
		if got := floor.GroundJoins(check.col, check.row); got != check.want {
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
	const grass, water = "grass", "water"
	all := [tilefloor.Quarters]tiles.Mask{allNorthWest, allNorthEast, allSouthWest, allSouthEast}
	for _, check := range []struct {
		name     string
		col, row int
		want     [tilefloor.Quarters]tiles.Mask
		under    [tilefloor.Quarters]string
	}{
		{"the pond beside the middle of the run", 3, 2, all, [...]string{water, water, water, water}},
		{"the grass on the run's other side", 5, 2, all, [...]string{grass, grass, grass, grass}},
		{"the pond's corner by the run's end", 3, 1,
			[...]tiles.Mask{tiles.West, 0, allSouthWest, allSouthEast}, [...]string{grass, grass, water, water}},
	} {
		if got := floor.GroundJoins(check.col, check.row); got != check.want {
			t.Errorf("%s: joins %08b, want %08b", check.name, got, check.want)
		}
		if got := floor.GroundUnder(check.col, check.row); got != check.under {
			t.Errorf("%s: under %q, want %q", check.name, got, check.under)
		}
	}
}

// TestTheGroundUnderAnEdge: under each quarter of a cell, where its
// ground's piece is clear, the nearest ground that is not its own shows:
// above or below, then beside, then at the corner; its own where all three
// are more of it; and nothing beside unassigned ground.
func TestTheGroundUnderAnEdge(t *testing.T) {
	t.Parallel()
	floor := pond(t)
	const grass, water = "grass", "water"
	for _, check := range []struct {
		name     string
		col, row int
		want     [tilefloor.Quarters]string
	}{
		{"the pond's middle shows only itself", 2, 2, [...]string{water, water, water, water}},
		{"its top-left corner", 1, 1, [...]string{grass, grass, grass, water}},
		{"its top bank", 2, 1, [...]string{grass, grass, water, water}},
		{"its bottom bank, unassigned below it", 2, 3, [...]string{water, water, "", ""}},
		{"its bottom-left corner", 1, 3, [...]string{grass, water, grass, grass}},
		{"its right bank, by the wall, has the grass behind the wall under it", 3, 2,
			[...]string{water, grass, water, grass}},
		{"grass beside the pond has water under its edge", 0, 2, [...]string{grass, water, grass, water}},
	} {
		if got := floor.GroundUnder(check.col, check.row); got != check.want {
			t.Errorf("%s: under %q, want %q", check.name, got, check.want)
		}
	}
	whole := floor.UnderParts(2, 2, image.Rect(0, 0, 48, 48), 24)
	if len(whole) != 1 || whole[0].Ground != water || whole[0].Rect != image.Rect(0, 0, 48, 48) {
		t.Errorf("the middle's under is %v, want one part of water", whole)
	}
	quartered := floor.UnderParts(1, 1, image.Rect(0, 0, 48, 48), 24)
	if len(quartered) != tilefloor.Quarters {
		t.Fatalf("%d parts under a corner", len(quartered))
	}
	last := quartered[tilefloor.SouthEast]
	if last.Ground != water || last.Rect != image.Rect(24, 24, 48, 48) || last.Source != image.Rect(12, 12, 24, 24) {
		t.Errorf("the corner's inner quarter is %v", last)
	}
}
