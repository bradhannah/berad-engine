package tilefloor

import "image"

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

// Behind returns the cell whose ground shows in each quarter of a cell. An
// open cell shows its own ground in all four. A wall's quarter shows the
// ground of the open cell above or below it; failing that, of the one
// beside it; failing that, of the one at its corner; and failing all three,
// the wall's own. An open cell is one on the floor with neither a wall nor
// a door on it. A door stands in a wall, so it shows the ground either side
// of it as a wall does, and the floor of a room stops at its door
// (increment 78).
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

// GroundBehind returns the ground of one ground layer that shows in each
// quarter of a cell: see Behind. The rule is the same for every layer, so
// water on a higher layer runs behind a wall as the grass under it does. A
// cell with no ground on the layer is like any other, so a quarter beside
// it shows nothing, as that cell does.
func (f *Floor) GroundBehind(layer string, col, row int) [Quarters]string {
	var grounds [Quarters]string
	cells := f.cells(layer)
	if cells == nil {
		return grounds
	}
	for quarter, cell := range f.Behind(col, row) {
		if f.In(cell.X, cell.Y) {
			grounds[quarter] = cells[f.offset(cell.X, cell.Y)]
		}
	}

	return grounds
}

// ShowsOwnGround reports whether any quarter of a cell shows the cell's own
// ground. A wall's or a door's never does unless walls stand all round one
// of its quarters.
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

// GroundPart is part of a cell and the ground that shows there: the whole
// cell, or behind a wall one of its quarters. Source is the same part of the
// ground's art, in the art's own pixels.
type GroundPart struct {
	Rect, Source image.Rectangle
	Ground       string
}

// GroundParts returns the ground of one ground layer a cell shows, for a
// cell drawn over rect whose art is tile pixels across: its own ground over
// all of it, or behind a wall the ground of the cells beside it, a quarter
// each. The cell is cut where the art is, half a tile across, rounded down.
// The editor's Map and a game both draw from it, so they show the same.
func (f *Floor) GroundParts(layer string, col, row int, rect image.Rectangle, tile int) []GroundPart {
	return groundParts(f.GroundBehind(layer, col, row), rect, tile)
}

// groundParts returns the parts of a cell drawn over rect that show a
// ground each quarter: the whole cell when all four show the same.
func groundParts(grounds [Quarters]string, rect image.Rectangle, tile int) []GroundPart {
	const half = 2
	tile = max(tile, 1)
	whole := image.Rect(0, 0, tile, tile)
	if ground, one := OneGround(grounds); one {
		return []GroundPart{{Rect: rect, Source: whole, Ground: ground}}
	}
	cut := tile / half
	parts := make([]GroundPart, 0, Quarters)
	for quarter, ground := range grounds {
		each := Quarter(quarter)
		parts = append(parts, GroundPart{
			Rect: each.Rect(rect, rect.Dx()*cut/tile), Source: each.Rect(whole, cut), Ground: ground,
		})
	}

	return parts
}

// open reports whether a cell is on the floor with neither a wall nor a
// door on it.
func (f *Floor) open(cell image.Point) bool {
	return f.In(cell.X, cell.Y) && !f.Kinds().Joins(f.top[f.offset(cell.X, cell.Y)])
}
