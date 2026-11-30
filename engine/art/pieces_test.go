package art_test

import (
	"errors"
	"image"
	"testing"

	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

const (
	north = tiles.North
	east  = tiles.East
	south = tiles.South
	west  = tiles.West
)

// pieceID is the tile a test's wall has for a piece.
func pieceID(joins tiles.Mask) ids.ULID {
	return ids.MustParse("01J000000000000000000000" + string(rune('A'+int(joins/10))) + string(rune('0'+int(joins%10))))
}

// wallOf returns a sprite arranged as a wall's pieces, with a tile drawn
// for Alone and for each further piece given.
func wallOf(drawn ...tiles.Mask) art.Sprite {
	wall := art.OneTile(pieceID(art.PieceAlone), ids.ULID{})
	wall.Arrange = art.ArrangePieces
	for _, joins := range drawn {
		wall.More = append(wall.More, pieceID(joins))
		wall.Pieces = append(wall.Pieces, int(joins))
	}

	return wall
}

// sources lists, for a piece's parts, which piece's tile each comes from,
// as NW, NE, SW, SE; or one name for a tile used whole.
func sources(t *testing.T, parts []art.PiecePart, size int) []tiles.Mask {
	t.Helper()
	cut := size / 2
	want := []image.Rectangle{
		image.Rect(0, 0, cut, cut), image.Rect(cut, 0, size, cut), image.Rect(0, cut, cut, size),
		image.Rect(cut, cut, size, size),
	}
	if len(parts) == 1 {
		want = []image.Rectangle{image.Rect(0, 0, size, size)}
	}
	if len(parts) != len(want) {
		t.Fatalf("%d parts", len(parts))
	}
	from := make([]tiles.Mask, 0, len(parts))
	for index, part := range parts {
		if part.Rect != want[index] {
			t.Fatalf("part %d covers %v, want %v", index, part.Rect, want[index])
		}
		for joins := range tiles.Mask(art.PieceCount) {
			if pieceID(joins) == part.Tile {
				from = append(from, joins)
			}
		}
	}

	return from
}

// TestEveryPieceComesFromTheFour puts each of the sixteen together from a
// wall with the four drawn: the four are used whole, and each quarter of
// the other twelve comes from the one of the four that joins as that
// quarter does on its two sides.
func TestEveryPieceComesFromTheFour(t *testing.T) {
	t.Parallel()
	wall := wallOf(art.PieceAcross, art.PieceDown, art.PieceCross)
	alone, across, down, cross := art.PieceAlone, art.PieceAcross, art.PieceDown, art.PieceCross
	want := map[tiles.Mask][]tiles.Mask{
		alone: {alone}, across: {across}, down: {down}, cross: {cross},
		// Ends: the half that joins is straight, the other half alone.
		north: {down, down, alone, alone}, south: {alone, alone, down, down},
		east: {alone, across, alone, across}, west: {across, alone, across, alone},
		// Corners: the quarter between the two joins is from Cross.
		north | east: {down, cross, alone, across}, east | south: {alone, across, down, cross},
		south | west: {across, alone, cross, down}, west | north: {cross, down, across, alone},
		// Tees: the two quarters towards the stem are from Cross.
		north | east | west: {cross, cross, across, across}, east | south | west: {across, across, cross, cross},
		north | east | south: {down, cross, down, cross}, north | south | west: {cross, down, cross, down},
	}
	if len(want) != art.PieceCount {
		t.Fatalf("the test names %d pieces", len(want))
	}
	for joins, from := range want {
		got := sources(t, wall.PieceParts(joins, 24, nil), 24)
		if len(got) != len(from) {
			t.Fatalf("piece %04b: %v, want %v", joins, got, from)
		}
		for index := range from {
			if got[index] != from[index] {
				t.Errorf("piece %04b: quarters from %v, want %v", joins, got, from)

				break
			}
		}
	}
	if four, byHand := wall.PiecesDrawn(nil); four != 4 || byHand != 0 {
		t.Fatalf("the four are drawn and none by hand: %d %d", four, byHand)
	}
}

// TestPiecesNotYetDrawnComeFromAlone shows a wall with only Alone drawn in
// every cell, takes a missing straight's or cross's quarters from Alone,
// uses a piece drawn by hand as drawn, cuts an odd tile at half rounded
// down, and shows a sprite not arranged as pieces whole.
func TestPiecesNotYetDrawnComeFromAlone(t *testing.T) {
	t.Parallel()
	alone := art.PieceAlone
	onlyAlone := wallOf()
	for joins := range tiles.Mask(art.PieceCount) {
		for _, from := range sources(t, onlyAlone.PieceParts(joins, 24, nil), 24) {
			if from != alone {
				t.Fatalf("with only Alone drawn, piece %04b takes a quarter from %04b", joins, from)
			}
		}
	}
	noCross := wallOf(art.PieceAcross, art.PieceDown)
	if got := sources(t, noCross.PieceParts(east|south, 24, nil), 24); got[3] != alone || got[1] != art.PieceAcross {
		t.Fatalf("a corner with no Cross drawn takes that quarter from Alone: %v", got)
	}
	byHand := wallOf(art.PieceAcross, art.PieceDown, art.PieceCross, east|south)
	if got := sources(t, byHand.PieceParts(east|south, 24, nil), 24); len(got) != 1 || got[0] != east|south {
		t.Fatalf("a piece drawn by hand is used as drawn: %v", got)
	}
	if four, hand := byHand.PiecesDrawn(nil); four != 4 || hand != 1 {
		t.Fatalf("four drawn and one more by hand: %d %d", four, hand)
	}
	if parts := byHand.PieceParts(north, 25, nil); parts[0].Rect != image.Rect(0, 0, 12, 12) || parts[3].Rect != image.Rect(12, 12, 25, 25) {
		t.Fatalf("a tile of 25 pixels is cut at 12: %v", parts)
	}
	plain := art.OneTile(pieceID(alone), ids.ULID{})
	if parts := plain.PieceParts(east|south, 24, nil); len(parts) != 1 || parts[0].Tile != plain.Tile {
		t.Fatalf("a sprite of one tile shows it whole whatever the wall joins: %v", parts)
	}
	if tile, drawn := plain.PieceTile(art.PieceAcross); drawn || !tile.IsZero() {
		t.Fatal("a sprite of one tile has no Straight across")
	}
}

// TestAPieceIsPutTogetherPixelForPixel builds the tile a piece drawn by
// hand starts from: each quarter's pixels are those of its source, in the
// same place.
func TestAPieceIsPutTogetherPixelForPixel(t *testing.T) {
	t.Parallel()
	wall := wallOf(art.PieceAcross, art.PieceDown, art.PieceCross)
	held := map[ids.ULID]*art.Tile{}
	for number, joins := range art.TheFour() {
		tile, err := art.NewTile(8)
		if err != nil {
			t.Fatal(err)
		}
		for row := range 8 {
			for col := range 8 {
				if _, err := tile.Set(col, row, art.Loose(art.RGB(number+1), 100)); err != nil {
					t.Fatal(err)
				}
			}
		}
		held[pieceID(joins)] = tile
	}
	corner, err := wall.PutTogether(east|south, func(tile ids.ULID) *art.Tile { return held[tile] })
	if err != nil {
		t.Fatal(err)
	}
	for cell, number := range map[image.Point]art.RGB{{0, 0}: 1, {3, 3}: 1, {4, 0}: 2, {7, 3}: 2, {0, 4}: 3, {3, 7}: 3, {4, 4}: 4, {7, 7}: 4} {
		if got, err := corner.At(cell.X, cell.Y); err != nil || got != art.Loose(number, 100) {
			t.Fatalf("pixel %v is %v, want the colour of source %d", cell, got, number)
		}
	}
	if _, err := wall.PutTogether(east, func(ids.ULID) *art.Tile { return nil }); !errors.Is(err, art.ErrData) {
		t.Fatalf("a wall whose tiles are missing cannot be put together: %v", err)
	}
}

// TestPiecesMustFitTheSpritesTiles refuses pieces that do not fit: not one
// for each tile after the first, one out of range, one twice, or pieces on
// a sprite arranged another way.
func TestPiecesMustFitTheSpritesTiles(t *testing.T) {
	t.Parallel()
	if err := wallOf(art.PieceAcross, east|south).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := wallOf().Validate(); err != nil {
		t.Fatalf("a wall with only Alone drawn is whole: %v", err)
	}
	missing := wallOf(art.PieceAcross)
	missing.Pieces = nil
	twice := wallOf(art.PieceAcross, art.PieceAcross)
	nothing := wallOf(art.PieceAcross)
	nothing.Pieces = []int{0}
	beyond := wallOf(art.PieceAcross)
	beyond.Pieces = []int{16}
	pattern := wallOf(art.PieceAcross)
	pattern.Arrange, pattern.Across = art.ArrangePattern, 2
	for name, sprite := range map[string]art.Sprite{
		"no pieces for its tiles": missing, "a piece twice": twice, "a second Alone": nothing, "a seventeenth": beyond,
		"a pattern with pieces": pattern,
	} {
		if err := sprite.Validate(); !errors.Is(err, art.ErrData) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// TestAnEmptyPieceCountsAsNotDrawn holds a wall's four tiles from the
// start, some with nothing painted on them yet: an empty piece is not
// used, whole or by the quarter, and what it would show comes from Alone,
// so a wall is never missing where a piece is still to be drawn. Nothing
// is copied: the empty tile stays its author's to draw.
func TestAnEmptyPieceCountsAsNotDrawn(t *testing.T) {
	t.Parallel()
	alone, across, down, cross := art.PieceAlone, art.PieceAcross, art.PieceDown, art.PieceCross
	wall := wallOf(across, down, cross)
	empty := func(tile ids.ULID) bool { return tile == pieceID(across) || tile == pieceID(cross) }
	if got := sources(t, wall.PieceParts(across, 24, empty), 24); len(got) != 4 || got[0] != alone || got[3] != alone {
		t.Fatalf("a run across whose piece is empty shows Alone: %v", got)
	}
	if got := sources(t, wall.PieceParts(down, 24, empty), 24); len(got) != 1 || got[0] != down {
		t.Fatalf("a piece with something painted is used whole: %v", got)
	}
	corner := sources(t, wall.PieceParts(east|south, 24, empty), 24)
	for index, want := range []tiles.Mask{alone, alone, down, alone} {
		if corner[index] != want {
			t.Fatalf("a corner takes only the quarters of pieces drawn: %v", corner)
		}
	}
	if four, byHand := wall.PiecesDrawn(empty); four != 2 || byHand != 0 {
		t.Fatalf("two of the four are drawn: %d %d", four, byHand)
	}
	nothing := func(ids.ULID) bool { return true }
	if four, _ := wall.PiecesDrawn(nothing); four != 0 {
		t.Fatalf("a wall with nothing painted has none drawn: %d", four)
	}
	if got := sources(t, wall.PieceParts(across, 24, nothing), 24); got[0] != alone {
		t.Fatalf("with nothing painted every cell shows Alone's tile, empty as it is: %v", got)
	}
	blank, err := art.NewTile(8)
	if err != nil || !blank.Empty() {
		t.Fatalf("a new tile is empty: %v", err)
	}
	if _, err := blank.Set(3, 3, art.Loose(0x123456, 100)); err != nil || blank.Empty() {
		t.Fatalf("a tile with a pixel painted is not empty: %v", err)
	}
}
