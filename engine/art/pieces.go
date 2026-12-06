package art

import (
	"fmt"
	"image"
	"slices"

	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// A wall's pieces (increment 73). A wall is drawn as four pieces, named by
// what each joins: Alone joins nothing, Straight across joins east and
// west, Straight down joins north and south, and Cross joins all four. A
// cell of a wall that joins its neighbours any other way shows a piece put
// together from quarters of those four, unless its author drew that piece
// by hand. A sprite arranged as pieces holds them: its first tile is Alone
// and each further tile says what it joins.
//
// A piece is drawn once anything is painted on its tile. An empty tile
// counts as not drawn: each of the four is its author's own drawing, never
// made from another, so a wall's sprite holds a tile for each from the
// start, and what a map shows for one still empty is Alone, so that a wall
// is never missing where it has yet to be drawn.

// The four pieces a wall's author draws, by what each joins.
const (
	PieceAlone  tiles.Mask = 0
	PieceAcross            = tiles.East | tiles.West
	PieceDown              = tiles.North | tiles.South
	PieceCross             = tiles.North | tiles.East | tiles.South | tiles.West
)

// PieceCount is how many pieces a wall has: one for every way of joining
// its four neighbours.
const PieceCount = 16

// quarters is how many parts a piece put together has.
const quarters = 4

// half cuts a tile in two.
const half = 2

// TheFour returns the four pieces a wall's author draws, in the order they
// are offered.
func TheFour() []tiles.Mask {
	return []tiles.Mask{PieceAlone, PieceAcross, PieceDown, PieceCross}
}

// IsOfTheFour reports whether a piece is one of the four an author draws.
func IsOfTheFour(joins tiles.Mask) bool { return slices.Contains(TheFour(), joins) }

// PiecePart is a part of what a cell shows: a rectangle of the cell, and
// where in one of its sprite's tiles that much is taken from. A wall's part
// is taken from the same place of its tile, and so is a ground's, but for
// a Middle not yet drawn (increment 77).
type PiecePart struct {
	Tile ids.ULID
	Rect image.Rectangle
	From image.Point
}

// Source is the rectangle of its tile that a part shows.
func (p PiecePart) Source() image.Rectangle {
	return image.Rectangle{Min: p.From, Max: p.From.Add(p.Rect.Size())}
}

// PartsWithin returns as much of a cell's parts as lies in a rectangle of
// the cell, each cut to it.
func PartsWithin(parts []PiecePart, rect image.Rectangle) []PiecePart {
	within := make([]PiecePart, 0, len(parts))
	for _, part := range parts {
		cut := part.Rect.Intersect(rect)
		if cut.Empty() {
			continue
		}
		within = append(within, PiecePart{Tile: part.Tile, Rect: cut, From: part.From.Add(cut.Min.Sub(part.Rect.Min))})
	}

	return within
}

// Pieced reports whether the sprite's tiles are pieces, a wall's or a
// ground's, each named by what it joins.
func (s Sprite) Pieced() bool { return s.Arrange == ArrangePieces || s.Arrange == ArrangeGroundPieces }

// PieceTile returns the tile drawn for the piece that joins as given, and
// whether one is drawn. Alone is the sprite's first tile.
func (s Sprite) PieceTile(joins tiles.Mask) (ids.ULID, bool) {
	if joins == PieceAlone {
		return s.Tile, true
	}
	if !s.Pieced() {
		return ids.ULID{}, false
	}
	for index, piece := range s.Pieces {
		if tiles.Mask(piece) == joins && index < len(s.More) { //nolint:gosec // A piece is 1 to 255, checked when read.
			return s.More[index], true
		}
	}

	return ids.ULID{}, false
}

// Blank says whether a tile is empty, with nothing painted on it. A nil
// Blank says no tile is.
type Blank func(tile ids.ULID) bool

// drawnTile returns the tile of the piece that joins as given, when it has
// one with anything painted on it.
func (s Sprite) drawnTile(joins tiles.Mask, empty Blank) (ids.ULID, bool) {
	tile, held := s.PieceTile(joins)
	if !held || (empty != nil && empty(tile)) {
		return ids.ULID{}, false
	}

	return tile, true
}

// PiecesDrawn counts the pieces drawn: how many of the four, and how many
// of the other twelve by hand. A piece whose tile is empty is not drawn.
func (s Sprite) PiecesDrawn(empty Blank) (int, int) {
	four, byHand := 0, 0
	if _, drawn := s.drawnTile(PieceAlone, empty); drawn {
		four++
	}
	if s.Arrange != ArrangePieces {
		return four, byHand
	}
	for _, piece := range s.Pieces {
		joins := tiles.Mask(piece) //nolint:gosec // A piece is 1 to 15, checked when read.
		if _, drawn := s.drawnTile(joins, empty); !drawn {
			continue
		}
		if IsOfTheFour(joins) {
			four++
		} else {
			byHand++
		}
	}

	return four, byHand
}

// QuarterSource returns which of the four a quarter of a piece comes from:
// the quarter on the north or south side and on the west or east side of a
// wall that joins as given. It joins neither on its two sides, from Alone;
// sideways only, from Straight across; up or down only, from Straight
// down; both, from Cross. Diagonals are not counted.
func QuarterSource(joins tiles.Mask, north, west bool) tiles.Mask {
	upOrDown, sideways := joins.Has(tiles.South), joins.Has(tiles.East)
	if north {
		upOrDown = joins.Has(tiles.North)
	}
	if west {
		sideways = joins.Has(tiles.West)
	}
	switch {
	case upOrDown && sideways:
		return PieceCross
	case sideways:
		return PieceAcross
	case upOrDown:
		return PieceDown
	}

	return PieceAlone
}

// PieceParts returns what a cell of a wall shows for what it joins, in a
// tile of a size: the tile drawn for that piece, whole; or else its four
// quarters, each the same corner of the one of the four it comes from. A
// quarter whose source is not drawn yet, or is still empty, comes from
// Alone. A tile of an odd size is cut at half, rounded down. A sprite not
// arranged as pieces shows its first tile whole.
func (s Sprite) PieceParts(joins tiles.Mask, size int, empty Blank) []PiecePart {
	whole := image.Rect(0, 0, size, size)
	if s.Arrange != ArrangePieces {
		return []PiecePart{{Tile: s.Tile, Rect: whole, From: whole.Min}}
	}
	if tile, drawn := s.drawnTile(joins, empty); drawn {
		return []PiecePart{{Tile: tile, Rect: whole, From: whole.Min}}
	}
	cut := size / half
	parts := make([]PiecePart, 0, quarters)
	for _, north := range []bool{true, false} {
		for _, west := range []bool{true, false} {
			tile, drawn := s.drawnTile(QuarterSource(joins, north, west), empty)
			if !drawn {
				tile = s.Tile
			}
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
			parts = append(parts, PiecePart{Tile: tile, Rect: rect, From: rect.Min})
		}
	}

	return parts
}

// PutTogether returns a new tile holding the piece that joins as given as
// it is put together from the sprite's others, pixel for pixel: what a
// piece drawn by hand starts from. held gives each of the sprite's tiles.
func (s Sprite) PutTogether(joins tiles.Mask, held func(ids.ULID) *Tile) (*Tile, error) {
	first := held(s.Tile)
	if first == nil {
		return nil, fmt.Errorf("%w: the sprite's first tile is missing", ErrData)
	}
	made, err := NewTile(first.Size())
	if err != nil {
		return nil, err
	}
	without := s
	without.More, without.Pieces = nil, nil
	for index, piece := range s.Pieces {
		// The piece being made is put together from the others, even when
		// one is already drawn for it.
		if tiles.Mask(piece) != joins && index < len(s.More) { //nolint:gosec // A piece is 1 to 15, checked when read.
			without.More = append(without.More, s.More[index])
			without.Pieces = append(without.Pieces, piece)
		}
	}
	empty := func(tile ids.ULID) bool {
		source := held(tile)

		return source != nil && source.Empty()
	}
	for _, part := range without.PieceParts(joins, first.Size(), empty) {
		source := held(part.Tile)
		if source == nil || source.Size() != first.Size() {
			return nil, fmt.Errorf("%w: a piece's tile is missing or of another size", ErrData)
		}
		for row := part.Rect.Min.Y; row < part.Rect.Max.Y; row++ {
			for col := part.Rect.Min.X; col < part.Rect.Max.X; col++ {
				made.pixels[row*made.size+col] = source.pixels[row*source.size+col]
			}
		}
	}

	return made, nil
}

// validatePieces reports pieces that do not fit the sprite's tiles: one for
// each tile after the first, each joining at least one neighbour, none
// twice; and pieces on a sprite arranged another way. A ground's pieces are
// only the five its author draws.
func (s Sprite) validatePieces() error {
	if !s.Pieced() {
		return fmt.Errorf("%w: a sprite arranged %q says what its tiles join", ErrData, s.Arrange)
	}
	if len(s.Pieces) != len(s.More) {
		return fmt.Errorf("%w: %d tiles after the first have %d pieces", ErrData, len(s.More), len(s.Pieces))
	}
	seen := map[int]bool{}
	for _, piece := range s.Pieces {
		fits := piece >= 1 && piece < PieceCount
		if s.Arrange == ArrangeGroundPieces {
			fits = slices.Contains(TheFive()[1:], tiles.Mask(max(piece, 0))) //nolint:gosec // Compared, never trusted.
		}
		if !fits || seen[piece] {
			return fmt.Errorf("%w: a piece joining %d, out of range or twice", ErrData, piece)
		}
		seen[piece] = true
	}

	return nil
}
