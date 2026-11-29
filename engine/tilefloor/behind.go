package tilefloor

import (
	"image"

	"github.com/bradhannah/berad-engine/engine/tiles"
)

// Quarter is one quarter of a cell. A wall stands between two grounds, so
// behind it each quarter of its cell shows the ground of a cell beside it
// (increment 68).
type Quarter int

// The quarters of a cell, in the order Behind and GroundBehind hold them.
const (
	NorthWest Quarter = iota
	NorthEast
	SouthWest
	SouthEast
)

// Quarters is how many quarters a cell has.
const Quarters = 4

// toward is the way a quarter faces from the middle of its cell: a step
// across and a step down.
func (q Quarter) toward() (int, int) {
	switch q {
	case NorthWest:
		return -1, -1
	case NorthEast:
		return 1, -1
	case SouthWest:
		return -1, 1
	case SouthEast:
		return 1, 1
	}

	return 0, 0
}

// Rect returns the part of a cell a quarter covers, for a cell cut that many
// pixels from its left and from its top.
func (q Quarter) Rect(cell image.Rectangle, cut int) image.Rectangle {
	across, down := q.toward()
	part := cell
	if across < 0 {
		part.Max.X = cell.Min.X + cut
	} else {
		part.Min.X = cell.Min.X + cut
	}
	if down < 0 {
		part.Max.Y = cell.Min.Y + cut
	} else {
		part.Min.Y = cell.Min.Y + cut
	}

	return part
}

// Behind returns the cell whose ground shows in each quarter of a cell. A
// cell with no wall on it shows its own ground in all four. A wall's quarter
// shows the ground of the open cell above or below it; failing that, of the
// one beside it; failing that, of the one at its corner; and failing all
// three, the wall's own. An open cell is one on the floor with no wall on
// it, so a door keeps its own ground and lends it to the walls beside it.
func (f *Floor) Behind(col, row int) [Quarters]image.Point {
	own := image.Pt(col, row)
	behind := [Quarters]image.Point{own, own, own, own}
	if !f.In(col, row) || f.open(own) {
		return behind
	}
	for quarter := range Quarter(Quarters) {
		across, down := quarter.toward()
		for _, beside := range []image.Point{
			image.Pt(col, row+down), image.Pt(col+across, row), image.Pt(col+across, row+down),
		} {
			if f.open(beside) {
				behind[quarter] = beside

				break
			}
		}
	}

	return behind
}

// GroundBehind returns the ground that shows in each quarter of a cell: see
// Behind. Unassigned ground is a ground like any other, so a quarter beside
// it shows nothing, as that cell does.
func (f *Floor) GroundBehind(col, row int) [Quarters]string {
	var grounds [Quarters]string
	for quarter, cell := range f.Behind(col, row) {
		if f.In(cell.X, cell.Y) {
			grounds[quarter] = f.ground[f.offset(cell.X, cell.Y)]
		}
	}

	return grounds
}

// ShowsOwnGround reports whether any quarter of a cell shows the cell's own
// ground. A wall's never does unless walls stand all round one of its
// quarters.
func (f *Floor) ShowsOwnGround(col, row int) bool {
	own := image.Pt(col, row)
	for _, cell := range f.Behind(col, row) {
		if cell == own {
			return true
		}
	}

	return false
}

// OneGround reports whether every quarter shows the same ground, and which.
func OneGround(grounds [Quarters]string) (string, bool) {
	for _, ground := range grounds {
		if ground != grounds[NorthWest] {
			return "", false
		}
	}

	return grounds[NorthWest], true
}

// open reports whether a cell is on the floor with no wall on it.
func (f *Floor) open(cell image.Point) bool {
	return f.In(cell.X, cell.Y) && !tiles.IsWall(f.top[f.offset(cell.X, cell.Y)])
}
