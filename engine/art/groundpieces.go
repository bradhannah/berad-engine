package art

import (
	"image"

	"github.com/bradhannah/berad-engine/engine/ids"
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

// groundTile returns the tile a quarter from one of the five is drawn
// from. Middle not yet drawn, or still empty, is taken from Cross, and any
// other from Alone, so a ground is never missing where it has yet to be
// drawn.
func (s Sprite) groundTile(source tiles.Mask, empty Blank) ids.ULID {
	if tile, drawn := s.drawnTile(source, empty); drawn {
		return tile
	}
	if source == PieceMiddle {
		if tile, drawn := s.drawnTile(PieceCross, empty); drawn {
			return tile
		}
	}

	return s.Tile
}

// GroundPieceParts returns what a cell of a ground shows for the
// neighbours that hold the same ground, in a tile of a size: its four
// quarters, each the same corner of the one of the five it comes from, or
// one tile whole when all four come from it. A tile of an odd size is cut
// at half, rounded down. A sprite not arranged as a ground's pieces shows
// its first tile whole.
func (s Sprite) GroundPieceParts(around tiles.Mask, size int, empty Blank) []PiecePart {
	whole := image.Rect(0, 0, size, size)
	if s.Arrange != ArrangeGroundPieces {
		return []PiecePart{{Tile: s.Tile, Rect: whole}}
	}
	cut := size / half
	parts := make([]PiecePart, 0, quarters)
	same := true
	for _, north := range []bool{true, false} {
		for _, west := range []bool{true, false} {
			tile := s.groundTile(groundSource(around, north, west), empty)
			rect := whole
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
			parts = append(parts, PiecePart{Tile: tile, Rect: rect})
			same = same && tile == parts[0].Tile
		}
	}
	if same {
		return []PiecePart{{Tile: parts[0].Tile, Rect: whole}}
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

// PlainTile returns the tile that shows a sprite where it has no
// neighbours to go by, as under a wall or on a chip: for a ground's
// pieces, Middle once it is drawn; otherwise the first tile.
func (s Sprite) PlainTile(empty Blank) ids.ULID {
	if s.Arrange == ArrangeGroundPieces {
		if tile, drawn := s.drawnTile(PieceMiddle, empty); drawn {
			return tile
		}
	}

	return s.Tile
}
