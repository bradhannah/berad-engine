package art_test

import (
	"errors"
	"image"
	"testing"

	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// TestTheFourFacings holds the rule of increment 85: a character faces one
// of four ways, south, west, north and east, each looking along a step of
// one cell, and any other step, none or a diagonal, is read as south, the
// way a character starts.
func TestTheFourFacings(t *testing.T) {
	t.Parallel()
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
		if facing := art.FacingOf(check.step); facing != check.want {
			t.Fatalf("%s: facing %d, want %d", check.name, facing, check.want)
		}
	}
	names := map[art.Facing]string{
		art.FacingSouth: "south", art.FacingWest: "west", art.FacingNorth: "north", art.FacingEast: "east",
	}
	if len(art.TheFacings()) != art.FacingCount {
		t.Fatalf("%d facings, want %d", len(art.TheFacings()), art.FacingCount)
	}
	for _, facing := range art.TheFacings() {
		if art.FacingOf(facing.Step()) != facing {
			t.Fatalf("facing %d does not look along its own step %v", facing, facing.Step())
		}
		if facing.String() != names[facing] {
			t.Fatalf("facing %d is named %q, want %q", facing, facing.String(), names[facing])
		}
	}
}

// TestASpriteKnowsNothingOfFacing holds what increment 86 settled: facing
// belongs to a figure, which ties a sprite to each one, and a sprite is
// not arranged by it. Tiles arranged as "facings", as an unmerged build of
// increment 85 saved them, are refused like any arrangement not known.
func TestASpriteKnowsNothingOfFacing(t *testing.T) {
	t.Parallel()
	tile := func(number int) ids.ULID {
		return ids.MustParse("01J0000000000000000000FAC" + string(rune('0'+number)))
	}
	faced := art.OneTile(tile(0), ids.ULID{})
	faced.Arrange = "facings"
	faced.More = []ids.ULID{tile(1), tile(2), tile(3)}
	if err := faced.Validate(); !errors.Is(err, art.ErrData) {
		t.Fatalf("a sprite arranged as facings: %v, want refused", err)
	}
	data, err := faced.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := art.DecodeSprite(data); !errors.Is(err, art.ErrData) {
		t.Fatalf("a saved sprite arranged as facings: %v, want refused", err)
	}
}
