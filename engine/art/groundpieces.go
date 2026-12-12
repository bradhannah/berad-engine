package art

import (
	"image"

	"github.com/bradhannah/berad-engine/engine/tiles"
)

// A ground's pieces (increment 77). A ground such as water has an edge
// where it meets another ground. It is drawn as five pieces: the four a
// wall has, named by which of its sides hold more of the same ground, and
// Middle, with the same ground on every side and at every corner. A cell
// shows each of its quarters from one of the five, by the cell above or
// below that quarter, the cell beside it and the cell at its corner: the
// wall's rule, and where both sides and the corner hold the same ground,
// Middle. So a pool of one cell, a stream one cell wide and a lake come
// from the same five drawings.
//
// Where a piece is clear, the ground of the cell beside shows under it, as
// behind a wall (increment 68): the floor says which.

// PieceMiddle is the fifth piece a ground's author draws: more of the same
// ground at all eight neighbours, so it has no edge.
const PieceMiddle = tiles.Sides | tiles.NorthEast | tiles.SouthEast | tiles.SouthWest | tiles.NorthWest

// TheFive returns the five pieces a ground's author draws, in the order
// they are offered.
func TheFive() []tiles.Mask { return append(TheFour(), PieceMiddle) }

// GroundPiecesDrawn counts how many of a ground's five pieces are drawn. A
// piece whose tile is empty is not drawn.
func (s Sprite) GroundPiecesDrawn(empty Blank) int {
	count := 0
	for _, piece := range TheFive() {
		if _, drawn := s.drawnTile(piece, empty); drawn {
			count++
		}
	}

	return count
}

// groundSource returns which of the five a quarter of a ground's cell
// comes from: the quarter on the north or south side and on the west or
// east side, for the neighbours that hold the same ground. It is the
// wall's rule, and where both its sides and its corner do, Middle.
func groundSource(around tiles.Mask, north, west bool) tiles.Mask {
	source := QuarterSource(around&tiles.Sides, north, west)
	corner := map[[2]bool]tiles.Mask{
		{true, true}: tiles.NorthWest, {true, false}: tiles.NorthEast,
		{false, true}: tiles.SouthWest, {false, false}: tiles.SouthEast,
	}[[2]bool{north, west}]
	if source == PieceCross && around.Has(corner) {
		return PieceMiddle
	}

	return source
}

// groundPart returns what a quarter of a ground's cell shows, for the one
// of the five it comes from. A piece drawn is shown by the same corner of
// its tile. One not yet drawn, or still empty, is taken from Alone, the
// same corner. Middle not yet drawn has no corner to take: it shows the
// middle of Cross, or of Alone while Cross is not drawn either, which is
// the ground itself whatever its edge, so a lake is whole from the four.
func (s Sprite) groundPart(source tiles.Mask, rect image.Rectangle, size int, empty Blank) PiecePart {
	if tile, drawn := s.drawnTile(source, empty); drawn {
		return PiecePart{Tile: tile, Rect: rect, From: rect.Min}
	}
	if source != PieceMiddle {
		return PiecePart{Tile: s.Tile, Rect: rect, From: rect.Min}
	}
	tile := s.Tile
	if cross, drawn := s.drawnTile(PieceCross, empty); drawn {
		tile = cross
	}

	return PiecePart{Tile: tile, Rect: rect, From: image.Pt((size-rect.Dx())/half, (size-rect.Dy())/half)}
}

// quarterOf returns a quarter of a tile of a size, cut at half, rounded
// down.
func quarterOf(size int, north, west bool) image.Rectangle {
	rect := image.Rect(0, 0, size, size)
	cut := size / half
	if north {
		rect.Max.Y = cut
	} else {
		rect.Min.Y = cut
	}
	if west {
		rect.Max.X = cut
	} else {
		rect.Min.X = cut
	}

	return rect
}

// GroundPieceParts returns what a cell of a ground shows for the
// neighbours that hold the same ground, in a tile of a size: its four
// quarters, each from the one of the five it comes from, or one tile whole
// when all four are the same corners of it. A tile of an odd size is cut
// at half, rounded down. A wall's pieces shown by a ground, as a project
// made before this increment may hold, are read as a ground's with no
// Middle. A sprite that is not pieces shows its first tile whole.
func (s Sprite) GroundPieceParts(around tiles.Mask, size int, empty Blank) []PiecePart {
	return s.GroundQuarterParts([quarters]tiles.Mask{around, around, around, around}, size, empty)
}

// GroundQuarterParts is GroundPieceParts for neighbours told apart by the
// quarter that looks at them, north-west, north-east, south-west then
// south-east: beside a wall a neighbour may hold more of the same ground
// where it touches one quarter and not where it touches the next.
func (s Sprite) GroundQuarterParts(around [quarters]tiles.Mask, size int, empty Blank) []PiecePart {
	whole := image.Rect(0, 0, size, size)
	if !s.Pieced() {
		return []PiecePart{{Tile: s.Tile, Rect: whole, From: whole.Min}}
	}
	parts := make([]PiecePart, 0, quarters)
	same := true
	for _, north := range []bool{true, false} {
		for _, west := range []bool{true, false} {
			rect := quarterOf(size, north, west)
			part := s.groundPart(groundSource(around[len(parts)], north, west), rect, size, empty)
			parts = append(parts, part)
			same = same && part.From == rect.Min && part.Tile == parts[0].Tile
		}
	}
	if same {
		return []PiecePart{{Tile: parts[0].Tile, Rect: whole, From: whole.Min}}
	}

	return parts
}

// GroundSources names which of the five each quarter of a ground's cell
// comes from, north-west, north-east, south-west then south-east, before
// any is taken from another for not being drawn.
func GroundSources(around tiles.Mask) [quarters]tiles.Mask {
	var sources [quarters]tiles.Mask
	index := 0
	for _, north := range []bool{true, false} {
		for _, west := range []bool{true, false} {
			sources[index] = groundSource(around, north, west)
			index++
		}
	}

	return sources
}

// PlainParts returns what shows a ground's pieces where there are no
// neighbours to go by, as behind a wall or under another ground's edge:
// what a cell with more of the same all round shows, Middle once it is
// drawn.
func (s Sprite) PlainParts(size int, empty Blank) []PiecePart {
	return s.GroundPieceParts(PieceMiddle, size, empty)
}
