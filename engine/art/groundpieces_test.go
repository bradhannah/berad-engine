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

// fromTheMiddle reports whether every part is a quarter of the cell taken
// from the middle of its tile.
func fromTheMiddle(parts []art.PiecePart, size int) bool {
	for _, part := range parts {
		if part.From != image.Pt((size-part.Rect.Dx())/2, (size-part.Rect.Dy())/2) {
			return false
		}
	}

	return len(parts) == 4
}

// TestAGroundsPiecesNotYetDrawn: Middle not drawn, or still empty, shows
// the middle of Cross, or of Alone while Cross is not drawn, so a lake is
// whole from the four; any other piece not drawn comes from Alone; and a
// sprite that is not pieces shows its first tile.
func TestAGroundsPiecesNotYetDrawn(t *testing.T) {
	t.Parallel()
	alone, across, cross, middle := art.PieceAlone, art.PieceAcross, art.PieceCross, art.PieceMiddle
	fourCross, fourAlone := []tiles.Mask{cross, cross, cross, cross}, []tiles.Mask{alone, alone, alone, alone}
	lake := groundOf(art.PieceCross).GroundPieceParts(middle, 24, nil)
	if got := fromTheFive(t, lake); !slices.Equal(got, fourCross) || !fromTheMiddle(lake, 24) {
		t.Errorf("Middle not drawn shows %v of %v, want the middle of Cross in each quarter", lake, got)
	}
	if lake[1].Rect != image.Rect(12, 0, 24, 12) || lake[1].Source() != image.Rect(6, 6, 18, 18) {
		t.Errorf("the north-east quarter is %v from %v", lake[1].Rect, lake[1].Source())
	}
	odd := groundOf(art.PieceCross).GroundPieceParts(middle, 25, nil)
	if !fromTheMiddle(odd, 25) || odd[3].Source() != image.Rect(6, 6, 19, 19) {
		t.Errorf("in a tile of an odd size the middle is %v", odd)
	}
	only := groundOf().GroundPieceParts(middle, 24, nil)
	if got := fromTheFive(t, only); !slices.Equal(got, fourAlone) || !fromTheMiddle(only, 24) {
		t.Errorf("with only Alone drawn the middle shows %v of %v, want the middle of Alone", only, got)
	}
	empty := func(tile ids.ULID) bool { return tile == pieceID(middle) || tile == pieceID(across) }
	still := theFive().GroundPieceParts(middle, 24, empty)
	if got := fromTheFive(t, still); !slices.Equal(got, fourCross) || !fromTheMiddle(still, 24) {
		t.Errorf("Middle still empty shows %v of %v, want the middle of Cross", still, got)
	}
	if got := fromTheFive(t, theFive().GroundPieceParts(east|west, 24, empty)); !slices.Equal(got, []tiles.Mask{alone}) {
		t.Errorf("Straight across still empty comes from %v, want Alone", got)
	}
	if got := theFive().GroundPiecesDrawn(empty); got != 3 {
		t.Errorf("%d of the five drawn, want 3", got)
	}
	plain := art.OneTile(pieceID(alone), ids.ULID{}).GroundPieceParts(middle, 24, nil)
	if len(plain) != 1 || plain[0].Tile != pieceID(alone) || plain[0].Rect != image.Rect(0, 0, 24, 24) {
		t.Errorf("a sprite of one tile shows %v, want its tile whole", plain)
	}
}

// TestAGroundsQuartersToldApart: beside a wall a neighbour may hold more of
// the same ground where it touches one quarter and not where it touches
// the next, so each quarter is given its own neighbours. A pond's cell
// beside a wall that stands by itself is Middle towards the water and
// Straight down towards the wall, as beside any other ground; and a cell
// whose quarters all see more of it all round is Middle whole.
func TestAGroundsQuartersToldApart(t *testing.T) {
	t.Parallel()
	down, middle := art.PieceDown, art.PieceMiddle
	bank := theFive().GroundQuarterParts([4]tiles.Mask{
		north | west | tiles.NorthWest, north, south | west | tiles.SouthWest, south,
	}, 24, nil)
	if got := fromTheFive(t, bank); !slices.Equal(got, []tiles.Mask{middle, down, middle, down}) {
		t.Errorf("a bank beside a wall comes from %v, want Middle and Straight down", got)
	}
	step := theFive().GroundQuarterParts([4]tiles.Mask{
		north | west | tiles.NorthWest, north, south | west | tiles.SouthWest, south | east | tiles.SouthEast,
	}, 24, nil)
	if got := fromTheFive(t, step); !slices.Equal(got, []tiles.Mask{middle, down, middle, middle}) {
		t.Errorf("a bank that ends half way down a cell comes from %v", got)
	}
	whole := theFive().GroundQuarterParts([4]tiles.Mask{
		north | west | tiles.NorthWest, north | east | tiles.NorthEast,
		south | west | tiles.SouthWest, south | east | tiles.SouthEast,
	}, 24, nil)
	if len(whole) != 1 || whole[0].Tile != pieceID(middle) || whole[0].Rect != image.Rect(0, 0, 24, 24) {
		t.Errorf("more of it all round each quarter shows %v, want Middle whole", whole)
	}
}

// TestAWallsPiecesShownByAGround: a project made before grounds had pieces
// may hold a ground shown by a wall's. They are read as a ground's with no
// Middle, so its edge shows without anything being changed.
func TestAWallsPiecesShownByAGround(t *testing.T) {
	t.Parallel()
	wall := wallOf(art.PieceAcross, art.PieceDown, art.PieceCross)
	if got := fromTheFive(t, wall.GroundPieceParts(east|west, 24, nil)); !slices.Equal(
		got, []tiles.Mask{art.PieceAcross},
	) {
		t.Errorf("a stream comes from %v, want Straight across", got)
	}
	corner := wall.GroundPieceParts(east|south|tiles.SouthEast, 24, nil)
	want := []tiles.Mask{art.PieceAlone, art.PieceAcross, art.PieceDown, art.PieceCross}
	if got := fromTheFive(t, corner); !slices.Equal(got, want) || corner[3].Source() != image.Rect(6, 6, 18, 18) {
		t.Errorf("a lake's corner comes from %v, its inside from %v", got, corner[3].Source())
	}
	if lake := wall.GroundPieceParts(art.PieceMiddle, 24, nil); !fromTheMiddle(lake, 24) {
		t.Errorf("the middle of a lake shows %v, want the middle of Cross", lake)
	}
}

// TestAGroundDrawnPlain: behind a wall and under another ground's edge a
// ground's pieces show what a cell with more of the same all round does,
// Middle once it is drawn, and as much of it as lies in the part asked for.
func TestAGroundDrawnPlain(t *testing.T) {
	t.Parallel()
	northEast := image.Rect(12, 0, 24, 12)
	whole := theFive().PlainParts(24, nil)
	if len(whole) != 1 || whole[0].Tile != pieceID(art.PieceMiddle) || whole[0].Rect != image.Rect(0, 0, 24, 24) {
		t.Errorf("drawn plain the five show %v, want Middle whole", whole)
	}
	if cut := art.PartsWithin(whole, northEast); len(cut) != 1 || cut[0].Rect != northEast ||
		cut[0].Source() != northEast {
		t.Errorf("a quarter of Middle is %v", cut)
	}
	empty := func(tile ids.ULID) bool { return tile == pieceID(art.PieceMiddle) }
	four := theFive().PlainParts(24, empty)
	if !fromTheMiddle(four, 24) || four[0].Tile != pieceID(art.PieceCross) {
		t.Errorf("with Middle empty the plain parts are %v, want the middle of Cross", four)
	}
	if cut := art.PartsWithin(four, northEast); len(cut) != 1 || cut[0].Rect != northEast ||
		cut[0].Source() != image.Rect(6, 6, 18, 18) {
		t.Errorf("a quarter of them is %v", cut)
	}
	half := art.PartsWithin(four, image.Rect(0, 6, 24, 12))
	if len(half) != 2 || half[0].Rect != image.Rect(0, 6, 12, 12) || half[0].Source() != image.Rect(6, 12, 18, 18) {
		t.Errorf("a strip across them is %v", half)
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
