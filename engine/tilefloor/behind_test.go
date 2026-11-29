package tilefloor_test

import (
	"image"
	"testing"

	"github.com/bradhannah/berad-engine/engine/tilefloor"
)

// room returns a floor of grass, nine cells by seven, with a room on it: its
// walls from 2,1 to 7,5, floor inside, a door at 4,5 and a wall dividing it
// at column 5 for two rows.
//
//	. . . . . . . . .
//	. . W W W W W W .
//	. . W _ _ W _ W .
//	. . W _ _ W _ W .
//	. . W _ _ _ _ W .
//	. . W W D W W W .
//	. . . . . . . . .
func room(t *testing.T) *tilefloor.Floor {
	t.Helper()
	floor, err := tilefloor.New(9, 7, "grass")
	if err != nil {
		t.Fatal(err)
	}
	for row := 1; row <= 5; row++ {
		for col := 2; col <= 7; col++ {
			edge := col == 2 || col == 7 || row == 1 || row == 5
			switch {
			case col == 4 && row == 5:
				setTop(t, floor, col, row, "door")
				setGround(t, floor, col, row, "floor")
			case edge:
				setTop(t, floor, col, row, "wall")
			default:
				setGround(t, floor, col, row, "floor")
			}
		}
	}
	setTop(t, floor, 5, 2, "wall.a")
	setTop(t, floor, 5, 3, "wall.a")

	return floor
}

func setTop(t *testing.T, floor *tilefloor.Floor, col, row int, tile string) {
	t.Helper()
	if _, err := floor.SetTop(col, row, tile); err != nil {
		t.Fatal(err)
	}
}

func setGround(t *testing.T, floor *tilefloor.Floor, col, row int, tile string) {
	t.Helper()
	if _, err := floor.SetGround(col, row, tile); err != nil {
		t.Fatal(err)
	}
}

// TestGroundBehindAWall holds the rule of increment 68: behind a wall each
// quarter shows the ground of the open cell above or below it, then beside
// it, then at its corner, so a room has grass on the outside of its walls
// and floor on the inside.
func TestGroundBehindAWall(t *testing.T) {
	t.Parallel()
	floor := room(t)
	const grass, inside = "grass", "floor"
	for _, check := range []struct {
		name     string
		col, row int
		want     [tilefloor.Quarters]string
	}{
		{"the top-left corner looks in at its one inner quarter", 2, 1, [...]string{grass, grass, grass, inside}},
		{"a wall along the top", 3, 1, [...]string{grass, grass, inside, inside}},
		{"a wall down the left", 2, 3, [...]string{grass, inside, grass, inside}},
		{"where the dividing wall meets the top", 5, 1, [...]string{grass, grass, inside, inside}},
		{"the dividing wall, floor either side", 5, 2, [...]string{inside, inside, inside, inside}},
		{"the dividing wall's end, floor below it", 5, 3, [...]string{inside, inside, inside, inside}},
		{"a wall beside the door", 3, 5, [...]string{inside, inside, grass, grass}},
		{"the bottom-right corner", 7, 5, [...]string{inside, grass, grass, grass}},
		{"a door keeps its own ground", 4, 5, [...]string{inside, inside, inside, inside}},
		{"open grass", 0, 0, [...]string{grass, grass, grass, grass}},
		{"open floor", 3, 3, [...]string{inside, inside, inside, inside}},
	} {
		if got := floor.GroundBehind(check.col, check.row); got != check.want {
			t.Errorf("%s, at %d,%d: %v, want %v", check.name, check.col, check.row, got, check.want)
		}
	}
}

// TestGroundBehindAWallAtTheEdgeAndAllRound passes over a neighbour off the
// floor, and falls back to the wall's own ground where walls stand all
// round a quarter.
func TestGroundBehindAWallAtTheEdgeAndAllRound(t *testing.T) {
	t.Parallel()
	floor, err := tilefloor.New(3, 3, "road")
	if err != nil {
		t.Fatal(err)
	}
	for row := range 3 {
		for col := range 3 {
			if col == 2 && row == 2 {
				continue
			}
			setTop(t, floor, col, row, "wall")
		}
	}
	setGround(t, floor, 0, 0, "water")
	setGround(t, floor, 2, 2, "grass")
	if got, want := floor.GroundBehind(0, 0), [...]string{"water", "water", "water", "water"}; got != want {
		t.Fatalf("walls and the floor's edge all round: %v, want its own, %v", got, want)
	}
	if !floor.ShowsOwnGround(0, 0) {
		t.Fatal("a wall with walls all round shows its own ground")
	}
	if got, want := floor.GroundBehind(1, 1), [...]string{"road", "road", "road", "grass"}; got != want {
		t.Fatalf("the middle wall, open only at one corner: %v, want %v", got, want)
	}
	if got, want := floor.GroundBehind(2, 1), [...]string{"road", "road", "grass", "grass"}; got != want {
		t.Fatalf("a wall on the right edge, open below: %v, want %v", got, want)
	}
	if !floor.ShowsOwnGround(2, 1) {
		t.Fatal("a wall shut in above shows its own ground in its upper quarters")
	}
	if room(t).ShowsOwnGround(3, 1) {
		t.Fatal("a wall with open cells above and below shows none of its own ground")
	}
	if got := floor.Behind(5, 5); got != [...]image.Point{{5, 5}, {5, 5}, {5, 5}, {5, 5}} {
		t.Fatalf("a cell off the floor: %v", got)
	}
}

// TestOneGround tells a cell that shows one ground from one that shows two.
func TestOneGround(t *testing.T) {
	t.Parallel()
	floor := room(t)
	if ground, one := tilefloor.OneGround(floor.GroundBehind(5, 2)); !one || ground != "floor" {
		t.Fatalf("the dividing wall shows one ground: %q %v", ground, one)
	}
	if _, one := tilefloor.OneGround(floor.GroundBehind(3, 1)); one {
		t.Fatal("a wall along the top shows two grounds")
	}
}

// TestQuarterRect cuts a cell where it is told to, so an odd size is cut at
// half, rounded down.
func TestQuarterRect(t *testing.T) {
	t.Parallel()
	cell := image.Rect(10, 20, 35, 45)
	for quarter, want := range map[tilefloor.Quarter]image.Rectangle{
		tilefloor.NorthWest: image.Rect(10, 20, 22, 32),
		tilefloor.NorthEast: image.Rect(22, 20, 35, 32),
		tilefloor.SouthWest: image.Rect(10, 32, 22, 45),
		tilefloor.SouthEast: image.Rect(22, 32, 35, 45),
	} {
		if got := quarter.Rect(cell, cell.Dx()/2); got != want {
			t.Errorf("quarter %d: %v, want %v", quarter, got, want)
		}
	}
}
