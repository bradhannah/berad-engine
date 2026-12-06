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

// TestWhichNeighboursAreMoreOfAGround holds the floor's half of increment
// 77: a neighbour holding the same ground joins, at a side or a corner; so
// does one with a wall on it, and one off the floor.
func TestWhichNeighboursAreMoreOfAGround(t *testing.T) {
	t.Parallel()
	floor := pond(t)
	all := tiles.Sides | tiles.NorthEast | tiles.SouthEast | tiles.SouthWest | tiles.NorthWest
	for _, check := range []struct {
		name     string
		col, row int
		want     tiles.Mask
	}{
		{"the pond's middle", 2, 2, all},
		{"its top-left corner", 1, 1, tiles.East | tiles.South | tiles.SouthEast},
		{"its top bank", 2, 1, tiles.East | tiles.West | tiles.South | tiles.SouthEast | tiles.SouthWest},
		{"its right bank runs up to the wall", 3, 2, tiles.North | tiles.South | tiles.West | tiles.East |
			tiles.NorthWest | tiles.SouthWest},
		{"its top-right corner, a wall at its corner", 3, 1, tiles.West | tiles.South | tiles.SouthWest |
			tiles.SouthEast},
		{"grass at the floor's corner runs off the edge", 0, 0, all &^ tiles.SouthEast},
		{"a cell off the floor", -1, 0, 0},
	} {
		if got := floor.GroundJoins(check.col, check.row); got != check.want {
			t.Errorf("%s: joins %08b, want %08b", check.name, got, check.want)
		}
	}
	if !floor.Open(1, 1) || floor.Open(4, 2) || floor.Open(9, 9) {
		t.Error("an open cell is one on the floor with no wall on it")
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
		{"its right bank, by the wall", 3, 2, [...]string{water, grass, water, grass}},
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
