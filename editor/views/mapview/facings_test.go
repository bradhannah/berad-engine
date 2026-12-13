package mapview_test

import (
	"testing"

	"github.com/bradhannah/berad-engine/editor/client"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	npcplugin "github.com/bradhannah/berad-engine/editor/plugins/npc"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/views/frame/frametest"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// facingTile is the tile the clerk's sprite holds for a facing.
func facingTile(facing art.Facing) ids.ULID { return frametest.ID(byte(151 + int(facing))) }

// putFacing puts the tile of one of the clerk's facings: painted, or empty.
func putFacing(t *testing.T, f *fixture, facing art.Facing, painted bool) {
	t.Helper()
	tile, err := art.NewTile(artTileSize)
	if err != nil {
		t.Fatal(err)
	}
	if painted {
		if _, err := tile.Set(0, 0, grey(1+int(facing))); err != nil {
			t.Fatal(err)
		}
	}
	f.docs.Put(facingTile(facing), "Tile", &artplugin.TileDocument{Tile: tile})
}

// TestAnNPCShowsTheTileOfItsFacing gives the clerk a sprite arranged as a
// character's facings (increment 85): where it is placed the Map shows the
// first tile, facing south, and in a preview, once its workflow moves it
// right, the tile facing east. A facing not drawn yet shows the first.
func TestAnNPCShowsTheTileOfItsFacing(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	withWorkingClerk(t, f)
	hero := frametest.ID(150)
	sprite := art.OneTile(facingTile(art.FacingSouth), ids.ULID{})
	sprite.Arrange = art.ArrangeFacings
	for _, facing := range art.TheFacings() {
		putFacing(t, f, facing, true)
		if facing != art.FacingSouth {
			sprite.More = append(sprite.More, facingTile(facing))
		}
	}
	f.docs.Put(art.SettingsID(), art.SettingsName, &artplugin.SettingsDocument{
		Settings: art.Settings{TileSize: artTileSize},
	})
	f.docs.Put(gloomyID, "gloomy", &artplugin.PaletteDocument{Palette: gloomyPalette(t)})
	f.docs.Put(hero, "Hero", &artplugin.SpriteDocument{Sprite: sprite})
	var entries []project.Entry
	f.docs.View(project.IndexID(), func(document client.Document) {
		entries = document.Model.(*project.Index).Entries()
	})
	entries = append(entries, project.Entry{ID: hero, Name: "Hero", Format: art.SpriteFormatName},
		project.Entry{ID: gloomyID, Name: "gloomy", Format: art.PaletteFormatName})
	for _, facing := range art.TheFacings() {
		entries = append(entries, project.Entry{ID: facingTile(facing), Name: "Tile", Format: art.TileFormatName})
	}
	f.docs.Put(project.IndexID(), "Project", project.NewIndex(entries))
	f.docs.View(clerkID, func(document client.Document) {
		document.Model.(*npcplugin.Document).NPC.Sprite = hero
	})
	f.docs.Touch(clerkID)
	for _, changed := range []ids.ULID{art.SettingsID(), clerkID} {
		snapshot := changed
		f.state.Changed(client.Update{Snapshot: &snapshot}, f.ctx)
	}
	f.draw()
	f.draw()
	if !f.has("npc-faces:Ada Clerk=south:1") {
		t.Fatal("where it is placed, an NPC shows its first tile, facing south")
	}
	f.startPreview("cell:3,3")
	f.idle(3)
	f.draw()
	if faces := f.lastState().Entities[1].Faces; faces != [2]int{1, 0} || !f.has("npc-faces:Ada Clerk=east:4") {
		t.Fatalf("moved right, the clerk faces east and shows that tile: %v", faces)
	}
	putFacing(t, f, art.FacingEast, false)
	f.docs.Touch(facingTile(art.FacingEast))
	f.draw()
	if !f.has("npc-faces:Ada Clerk=east:1") {
		t.Fatal("a facing not drawn yet shows the first tile, facing south")
	}
}
