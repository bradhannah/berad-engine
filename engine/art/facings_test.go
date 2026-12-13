package art_test

import (
	"errors"
	"image"
	"testing"

	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// facingID is the tile a test's character has for a facing.
func facingID(facing art.Facing) ids.ULID {
	return ids.MustParse("01J0000000000000000000FAC" + string(rune('0'+int(facing))))
}

// theFacings is a sprite arranged as a character's four facings.
func theFacings() art.Sprite {
	faced := art.OneTile(facingID(art.FacingSouth), ids.ULID{})
	faced.Arrange = art.ArrangeFacings
	for _, facing := range art.TheFacings()[1:] {
		faced.More = append(faced.More, facingID(facing))
	}

	return faced
}

// TestACharacterShowsTheTileOfItsFacing holds the rule of increment 85: a
// sprite arranged as facings holds four tiles, facing south, west, north
// and east in that order, and a character shows the one for the way it
// faces.
func TestACharacterShowsTheTileOfItsFacing(t *testing.T) {
	t.Parallel()
	faced := theFacings()
	if err := faced.Validate(); err != nil {
		t.Fatalf("four facings are refused: %v", err)
	}
	for _, check := range []struct {
		name string
		step image.Point
		want art.Facing
	}{
		{"down the screen", image.Pt(0, 1), art.FacingSouth},
		{"left", image.Pt(-1, 0), art.FacingWest},
		{"up the screen", image.Pt(0, -1), art.FacingNorth},
		{"right", image.Pt(1, 0), art.FacingEast},
		{"no step", image.Pt(0, 0), art.FacingSouth},
		{"a diagonal step, which is not one of the four", image.Pt(1, -1), art.FacingSouth},
	} {
		facing := art.FacingOf(check.step)
		if facing != check.want {
			t.Fatalf("%s: facing %d, want %d", check.name, facing, check.want)
		}
		if tile := faced.FacingTile(facing, nil); tile != facingID(check.want) {
			t.Fatalf("%s: shows %v, want the tile of facing %d", check.name, tile, check.want)
		}
	}
	for _, facing := range art.TheFacings() {
		if art.FacingOf(facing.Step()) != facing {
			t.Fatalf("facing %d does not look along its own step %v", facing, facing.Step())
		}
	}
	if faced.Tile != facingID(art.FacingSouth) || faced.IndexAt(3, 5) != 0 {
		t.Fatal("the first tile, facing south, is what shows where nothing says which way a character faces")
	}
}

// TestAFacingNotYetDrawn holds that a facing whose tile is still empty is
// shown as the first, facing south, so a character is never missing, and
// that a sprite arranged any other way shows its first tile whichever way
// its character faces.
func TestAFacingNotYetDrawn(t *testing.T) {
	t.Parallel()
	faced := theFacings()
	empty := func(tile ids.ULID) bool { return tile == facingID(art.FacingWest) || tile == facingID(art.FacingNorth) }
	if tile := faced.FacingTile(art.FacingWest, empty); tile != faced.Tile {
		t.Fatalf("an empty facing shows %v, want the first tile", tile)
	}
	if tile := faced.FacingTile(art.FacingEast, empty); tile != facingID(art.FacingEast) {
		t.Fatalf("a facing that is drawn shows %v", tile)
	}
	if drawn := faced.FacingsDrawn(empty); drawn != 2 {
		t.Fatalf("%d facings drawn, want 2", drawn)
	}
	if drawn := faced.FacingsDrawn(nil); drawn != art.FacingCount {
		t.Fatalf("%d facings drawn with none empty, want all four", drawn)
	}
	plain := art.OneTile(facingID(art.FacingSouth), ids.ULID{})
	if tile := plain.FacingTile(art.FacingNorth, nil); tile != plain.Tile {
		t.Fatalf("a sprite of one tile shows %v facing north, want its only tile", tile)
	}
	if plain.FacingsDrawn(nil) != 0 || plain.Faced() {
		t.Fatal("a sprite of one tile has no facings")
	}
	if tile := faced.FacingTile(art.Facing(7), nil); tile != faced.Tile {
		t.Fatalf("a facing that is none of the four shows %v, want the first tile", tile)
	}
}

// TestFacingsAreExactlyFour holds that a sprite arranged as facings is
// refused with any other number of tiles, and with pieces.
func TestFacingsAreExactlyFour(t *testing.T) {
	t.Parallel()
	three := theFacings()
	three.More = three.More[:2]
	five := theFacings()
	five.More = append(five.More, facingID(art.Facing(4)))
	pieced := theFacings()
	pieced.Pieces = []int{1, 2, 3}
	for name, sprite := range map[string]art.Sprite{"three tiles": three, "five tiles": five, "pieces": pieced} {
		if err := sprite.Validate(); !errors.Is(err, art.ErrData) {
			t.Fatalf("facings with %s: %v, want refused", name, err)
		}
	}
	data, err := theFacings().Encode()
	if err != nil {
		t.Fatal(err)
	}
	read, err := art.DecodeSprite(data)
	if err != nil || !read.Equal(theFacings()) {
		t.Fatalf("facings saved and read again: %+v, %v", read, err)
	}
}
