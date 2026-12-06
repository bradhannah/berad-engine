package tilefloor

import (
	"image"

	"github.com/bradhannah/berad-engine/engine/tiles"
)

// A ground's edge (increment 77). A ground drawn as pieces, such as water,
// shows an edge where it meets another ground. The floor says which of a
// cell's eight neighbours are more of its ground, and which ground shows
// under each quarter of the cell where its piece is clear. Which piece a
// quarter shows is the art's to say: see art.GroundPieceParts.

// moreOfGround reports whether a cell beside one holding a ground counts as
// more of it. A cell holding the same ground does. So does one with a wall
// on it, since a wall hides its own ground and shows its neighbours'
// behind it, and so a ground runs up to a wall. So does one off the floor,
// so a ground runs off a map's edge.
func (f *Floor) moreOfGround(ground string, cell image.Point) bool {
	return !f.open(cell) || f.ground[f.offset(cell.X, cell.Y)] == ground
}

// GroundJoins returns which of a cell's eight neighbours count as more of
// its ground: one holding the same ground, one with a wall on it, and one
// off the floor. A cell off the floor joins nothing.
func (f *Floor) GroundJoins(col, row int) tiles.Mask {
	if !f.In(col, row) {
		return 0
	}
	ground := f.ground[f.offset(col, row)]
	steps := []struct {
		side         tiles.Mask
		across, down int
	}{
		{tiles.North, 0, -1}, {tiles.East, 1, 0}, {tiles.South, 0, 1}, {tiles.West, -1, 0},
		{tiles.NorthEast, 1, -1}, {tiles.SouthEast, 1, 1}, {tiles.SouthWest, -1, 1}, {tiles.NorthWest, -1, -1},
	}
	var joins tiles.Mask
	for _, step := range steps {
		if f.moreOfGround(ground, image.Pt(col+step.across, row+step.down)) {
			joins |= step.side
		}
	}

	return joins
}

// GroundUnder returns the ground that shows under each quarter of a cell
// where the piece of its own ground is clear: the ground of the nearest
// neighbour that is not more of its own, the one above or below the
// quarter, failing that the one beside it, failing that the one at its
// corner. A quarter with more of its own ground at all three shows its
// own. Unassigned ground is a ground like any other, so a quarter beside it
// shows nothing under its edge.
func (f *Floor) GroundUnder(col, row int) [Quarters]string {
	var grounds [Quarters]string
	if !f.In(col, row) {
		return grounds
	}
	own := f.ground[f.offset(col, row)]
	for quarter := range Quarter(Quarters) {
		across, down := quarter.toward()
		grounds[quarter] = own
		for _, beside := range []image.Point{
			image.Pt(col, row+down), image.Pt(col+across, row), image.Pt(col+across, row+down),
		} {
			if !f.moreOfGround(own, beside) {
				grounds[quarter] = f.ground[f.offset(beside.X, beside.Y)]

				break
			}
		}
	}

	return grounds
}

// UnderParts returns the ground that shows under a cell's own where its
// piece is clear, for a cell drawn over rect whose art is tile pixels
// across: one ground under all of it, or a quarter each. See GroundUnder.
// The editor's Map and a game both draw from it, so they show the same.
func (f *Floor) UnderParts(col, row int, rect image.Rectangle, tile int) []GroundPart {
	return groundParts(f.GroundUnder(col, row), rect, tile)
}

// Open reports whether a cell is on the floor with no wall on it: a cell
// that shows its own ground, edge and all.
func (f *Floor) Open(col, row int) bool { return f.open(image.Pt(col, row)) }
