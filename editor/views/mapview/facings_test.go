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

// TestAnNPCOneSpriteShowsTurns gives the clerk one sprite. The clerk faces
// the way it steps (increment 85): south where it is placed, and east
// once its workflow moves it right in a preview. Its one sprite shows it
// every way, since a sprite knows nothing of facing, which is a figure's
// to tell apart (increment 86).
func TestAnNPCOneSpriteShowsTurns(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	withWorkingClerk(t, f)
	hero, heroTile := frametest.ID(150), frametest.ID(151)
	tile, err := art.NewTile(artTileSize)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tile.Set(0, 0, grey(1)); err != nil {
		t.Fatal(err)
	}
	f.docs.Put(heroTile, "Tile", &artplugin.TileDocument{Tile: tile})
	f.docs.Put(art.SettingsID(), art.SettingsName, &artplugin.SettingsDocument{
		Settings: art.Settings{TileSize: artTileSize},
	})
	f.docs.Put(gloomyID, "gloomy", &artplugin.PaletteDocument{Palette: gloomyPalette(t)})
	f.docs.Put(hero, "Hero", &artplugin.SpriteDocument{Sprite: art.OneTile(heroTile, ids.ULID{})})
	var entries []project.Entry
	f.docs.View(project.IndexID(), func(document client.Document) {
		entries = document.Model.(*project.Index).Entries()
	})
	f.docs.Put(project.IndexID(), "Project", project.NewIndex(append(entries,
		project.Entry{ID: hero, Name: "Hero", Format: art.SpriteFormatName},
		project.Entry{ID: gloomyID, Name: "gloomy", Format: art.PaletteFormatName},
		project.Entry{ID: heroTile, Name: "Tile", Format: art.TileFormatName})))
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
	if !f.has("npc-faces:Ada Clerk=south:sprite") {
		t.Fatal("where it is placed, an NPC faces south and its sprite shows it")
	}
	f.startPreview("cell:3,3")
	f.idle(3)
	f.draw()
	if faces := f.lastState().Entities[1].Faces; faces != [2]int{1, 0} || !f.has("npc-faces:Ada Clerk=east:sprite") {
		t.Fatalf("moved right, the clerk faces east and the same sprite shows it: %v", faces)
	}
}
