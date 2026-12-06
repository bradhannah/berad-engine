package art_test

import (
	"errors"
	"image"
	"slices"
	"testing"

	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// groundOf returns a sprite arranged as a ground's pieces, with a tile
// drawn for Alone and for each further piece given.
func groundOf(drawn ...tiles.Mask) art.Sprite {
	ground := wallOf(drawn...)
	ground.Arrange = art.ArrangeGroundPieces

	return ground
}

// theFive is a ground with all five of its pieces drawn.
func theFive() art.Sprite {
	return groundOf(art.PieceAcross, art.PieceDown, art.PieceCross, art.PieceMiddle)
}

// fromTheFive lists which of the five each part of a cell comes from.
func fromTheFive(t *testing.T, parts []art.PiecePart) []tiles.Mask {
	t.Helper()
	from := make([]tiles.Mask, 0, len(parts))
	for _, part := range parts {
		for _, piece := range art.TheFive() {
			if pieceID(piece) == part.Tile {
				from = append(from, piece)
			}
		}
	}
	if len(from) != len(parts) {
		t.Fatalf("parts %v are not all of the five", parts)
	}

	return from
}

// TestEveryQuarterOfAGroundComesFromTheFive holds the rule of increment 77:
// each quarter of a ground's cell comes from the one of the five that fits
// the neighbour above or below it, the one beside it and the one at its
// corner, and a cell whose four quarters agree shows that piece whole.
func TestEveryQuarterOfAGroundComesFromTheFive(t *testing.T) {
	t.Parallel()
	alone, across, down := art.PieceAlone, art.PieceAcross, art.PieceDown
	cross, middle := art.PieceCross, art.PieceMiddle
	sides := tiles.Sides
	for _, check := range []struct {
		name   string
		around tiles.Mask
		want   []tiles.Mask
	}{
		{"a pool of one cell", 0, []tiles.Mask{alone}},
		{"the middle of a lake", middle, []tiles.Mask{middle}},
		{"where two streams cross", sides, []tiles.Mask{cross}},
		{"a stream running across", east | west, []tiles.Mask{across}},
		{"a stream running down", north | south, []tiles.Mask{down}},
		{"a neighbour at a corner only joins nothing", tiles.NorthEast, []tiles.Mask{alone}},
		{"a stream across is not widened by a corner", east | west | tiles.NorthEast, []tiles.Mask{across}},
		{"a lake's top-left corner", east | south | tiles.SouthEast, []tiles.Mask{alone, across, down, middle}},
		{
			"a lake's top bank", east | west | south | tiles.SouthEast | tiles.SouthWest,
			[]tiles.Mask{across, across, middle, middle},
		},
		{
			"a lake's left bank", north | south | east | tiles.NorthEast | tiles.SouthEast,
			[]tiles.Mask{down, middle, down, middle},
		},
		{"a corner of land in a lake", middle &^ tiles.NorthEast, []tiles.Mask{middle, cross, middle, middle}},
		{"the end of a stream", west, []tiles.Mask{across, alone, across, alone}},
		{"a bend", east | south, []tiles.Mask{alone, across, down, cross}},
	} {
		parts := theFive().GroundPieceParts(check.around, 24, nil)
		if got := fromTheFive(t, parts); !slices.Equal(got, check.want) {
			t.Errorf("%s: from %v, want %v", check.name, got, check.want)
		}
		if len(parts) == 1 && parts[0].Rect != image.Rect(0, 0, 24, 24) {
			t.Errorf("%s: a whole piece covers %v", check.name, parts[0].Rect)
		}
	}
	quartered := theFive().GroundPieceParts(east|south, 24, nil)
	want := []image.Rectangle{
		image.Rect(0, 0, 12, 12), image.Rect(12, 0, 24, 12), image.Rect(0, 12, 12, 24), image.Rect(12, 12, 24, 24),
	}
	for index, part := range quartered {
		if part.Rect != want[index] {
			t.Errorf("quarter %d covers %v, want %v", index, part.Rect, want[index])
		}
	}
	if got := art.GroundSources(east | south | tiles.SouthEast); got != [4]tiles.Mask{alone, across, down, middle} {
		t.Errorf("a corner's sources are %v", got)
	}
}

// TestAGroundsPiecesNotYetDrawn: Middle not drawn, or still empty, comes
// from Cross; any other from Alone; and a sprite arranged another way
// shows its first tile.
func TestAGroundsPiecesNotYetDrawn(t *testing.T) {
	t.Parallel()
	alone, across, cross, middle := art.PieceAlone, art.PieceAcross, art.PieceCross, art.PieceMiddle
	if got := fromTheFive(t, groundOf(art.PieceCross).GroundPieceParts(middle, 24, nil)); !slices.Equal(
		got, []tiles.Mask{cross},
	) {
		t.Errorf("Middle not drawn comes from %v, want Cross", got)
	}
	if got := fromTheFive(t, groundOf().GroundPieceParts(middle, 24, nil)); !slices.Equal(got, []tiles.Mask{alone}) {
		t.Errorf("with only Alone drawn the middle comes from %v", got)
	}
	empty := func(tile ids.ULID) bool { return tile == pieceID(middle) || tile == pieceID(across) }
	if got := fromTheFive(t, theFive().GroundPieceParts(middle, 24, empty)); !slices.Equal(got, []tiles.Mask{cross}) {
		t.Errorf("Middle still empty comes from %v, want Cross", got)
	}
	if got := fromTheFive(t, theFive().GroundPieceParts(east|west, 24, empty)); !slices.Equal(got, []tiles.Mask{alone}) {
		t.Errorf("Straight across still empty comes from %v, want Alone", got)
	}
	if got := theFive().GroundPiecesDrawn(empty); got != 3 {
		t.Errorf("%d of the five drawn, want 3", got)
	}
	wall := wallOf(art.PieceAcross, art.PieceDown, art.PieceCross)
	if got := fromTheFive(t, wall.GroundPieceParts(east|west, 24, nil)); !slices.Equal(got, []tiles.Mask{alone}) {
		t.Errorf("a wall's pieces shown as a ground come from %v, want its first tile", got)
	}
}

// TestAGroundsPlainTile: under a wall and on a chip a ground's pieces show
// Middle once it is drawn, and until then the first tile, as every other
// sprite does.
func TestAGroundsPlainTile(t *testing.T) {
	t.Parallel()
	if got := theFive().PlainTile(nil); got != pieceID(art.PieceMiddle) {
		t.Errorf("the plain tile is %v, want Middle", got)
	}
	empty := func(tile ids.ULID) bool { return tile == pieceID(art.PieceMiddle) }
	if got := theFive().PlainTile(empty); got != pieceID(art.PieceAlone) {
		t.Errorf("with Middle empty the plain tile is %v, want the first", got)
	}
	if got := wallOf(art.PieceCross).PlainTile(nil); got != pieceID(art.PieceAlone) {
		t.Errorf("a wall's plain tile is %v, want the first", got)
	}
}

// TestAGroundsPiecesMustBeOfTheFive: a ground's pieces are only the five,
// and Middle is no piece of a wall.
func TestAGroundsPiecesMustBeOfTheFive(t *testing.T) {
	t.Parallel()
	if err := theFive().Validate(); err != nil {
		t.Errorf("the five: %v", err)
	}
	if !theFive().Pieced() || !wallOf().Pieced() || art.OneTile(pieceID(0), ids.ULID{}).Pieced() {
		t.Error("which sprites are pieces is wrong")
	}
	for name, sprite := range map[string]art.Sprite{
		"a corner drawn by hand for a ground": groundOf(north | east),
		"Middle twice":                        groundOf(art.PieceMiddle, art.PieceMiddle),
		"Middle for a wall":                   wallOf(art.PieceMiddle),
	} {
		if err := sprite.Validate(); !errors.Is(err, art.ErrData) {
			t.Errorf("%s: %v, want it refused", name, err)
		}
	}
}
