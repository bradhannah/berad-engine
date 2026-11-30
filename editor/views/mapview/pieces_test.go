package mapview_test

import (
	"testing"

	"github.com/bradhannah/berad-engine/editor/client"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/views/frame/frametest"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
)

// withBrickwork gives the fixture's walls a sprite arranged as a wall's
// pieces, with a tile for Alone and for each further piece given, by what
// it joins.
func withBrickwork(t *testing.T, f *fixture, drawn ...int) {
	t.Helper()
	withArt(t, f)
	brickwork := frametest.ID(70)
	entries := []project.Entry{
		{ID: zoneID, Name: "Town", Format: "zone"}, {ID: groundID, Name: "Ground", Format: floor.FormatName},
		{ID: upperID, Name: "Upper", Format: floor.FormatName},
		{ID: gloomyID, Name: "gloomy", Format: art.PaletteFormatName},
		{ID: brickwork, Name: "Brickwork", Format: art.SpriteFormatName},
	}
	sprite := art.OneTile(frametest.ID(71), ids.ULID{})
	sprite.Arrange = art.ArrangePieces
	for index, joins := range append([]int{0}, drawn...) {
		tileID := frametest.ID(byte(71 + index))
		tile, err := art.NewTile(artTileSize)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tile.Set(0, 0, grey(1+index%5)); err != nil {
			t.Fatal(err)
		}
		f.docs.Put(tileID, "Tile", &artplugin.TileDocument{Tile: tile})
		entries = append(entries, project.Entry{ID: tileID, Name: "Tile", Format: art.TileFormatName})
		if index > 0 {
			sprite.More, sprite.Pieces = append(sprite.More, tileID), append(sprite.Pieces, joins)
		}
	}
	f.docs.Put(brickwork, "Brickwork", &artplugin.SpriteDocument{Sprite: sprite})
	f.docs.Put(project.IndexID(), "Project", project.NewIndex(entries))
	standIns := art.NewStandInSprites()
	if _, err := standIns.Set("wall.a", brickwork); err != nil {
		t.Fatal(err)
	}
	f.docs.Put(art.StandInsID(), art.StandInsName, &artplugin.StandInsDocument{Sprites: standIns})
	snapshot := art.StandInsID()
	f.state.Changed(client.Update{Snapshot: &snapshot}, f.ctx)
	f.draw()
	f.draw()
}

// TestAWallShowsThePieceForWhatItJoins draws the fixture's room with a wall
// whose four pieces are drawn (increment 73): a run shows a straight, a
// corner is put together from all four, and a wall beside the door joins
// it. With only Alone drawn every quarter comes from it, and a corner drawn
// by hand is used as drawn.
func TestAWallShowsThePieceForWhatItJoins(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	withBrickwork(t, f, 10, 5, 15)
	for state, why := range map[string]string{
		"piece:3,2=across":                  "a wall in a run across shows Straight across",
		"piece:2,3=down":                    "a wall in a run down shows Straight down",
		"piece:2,2=alone,across,down,cross": "the top-left corner is put together from all four",
		"piece:7,6=cross,down,across,alone": "the bottom-right corner, the other way round",
		"piece:3,6=across":                  "a wall beside the door joins it",
	} {
		if !f.has(state) {
			t.Errorf("%s: %s", why, state)
		}
	}

	only := newFixture(t)
	withBrickwork(t, only)
	if !only.has("piece:2,2=alone,alone,alone,alone") || !only.has("piece:3,2=alone,alone,alone,alone") {
		t.Fatal("with only Alone drawn, every quarter of every wall comes from it")
	}

	byHand := newFixture(t)
	withBrickwork(t, byHand, 10, 5, 15, 6)
	if !byHand.has("piece:2,2=hand") || !byHand.has("piece:7,6=cross,down,across,alone") {
		t.Fatal("a corner drawn by hand is used as drawn, and the other corners are still put together")
	}
}
