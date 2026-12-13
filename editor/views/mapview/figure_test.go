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
	"github.com/bradhannah/berad-engine/engine/play"
)

// slotSprite is the sprite the clerk's figure holds in a slot, and
// slotTile that sprite's one tile.
func slotSprite(slot art.Slot) ids.ULID {
	return frametest.ID(byte(160 + int(slot.Action)*art.FacingCount + int(slot.Facing)))
}

func slotTile(slot art.Slot) ids.ULID {
	return frametest.ID(byte(170 + int(slot.Action)*art.FacingCount + int(slot.Facing)))
}

// putSlotTile puts the tile of the sprite in a slot: painted, or empty.
func putSlotTile(t *testing.T, f *fixture, slot art.Slot, painted bool) {
	t.Helper()
	tile, err := art.NewTile(artTileSize)
	if err != nil {
		t.Fatal(err)
	}
	if painted {
		if _, err := tile.Set(0, 0, grey(1+int(slot.Facing))); err != nil {
			t.Fatal(err)
		}
	}
	f.docs.Put(slotTile(slot), "Tile", &artplugin.TileDocument{Tile: tile})
}

// TestAnNPCShowsTheSlotOfItsFigure gives the clerk a figure (increment
// 86): where it is placed the Map shows it standing and facing south; in
// a preview, while its workflow moves it right, the slot for walking east,
// and once it stands again the slot for standing east, which is empty and
// so shows standing west turned over. A slot whose sprite has nothing
// painted on it counts as empty.
func TestAnNPCShowsTheSlotOfItsFigure(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	withWorkingClerk(t, f)
	hero := frametest.ID(150)
	south := art.Slot{Action: art.ActionStand, Facing: art.FacingSouth}
	west := art.Slot{Action: art.ActionStand, Facing: art.FacingWest}
	walkEast := art.Slot{Action: art.ActionWalk, Facing: art.FacingEast}
	figure := art.NewFigure()
	var entries []project.Entry
	f.docs.View(project.IndexID(), func(document client.Document) {
		entries = document.Model.(*project.Index).Entries()
	})
	for _, slot := range []art.Slot{south, west, walkEast} {
		changed, err := figure.With(slot, slotSprite(slot))
		if err != nil {
			t.Fatal(err)
		}
		figure = changed
		putSlotTile(t, f, slot, true)
		f.docs.Put(slotSprite(slot), "Sprite", &artplugin.SpriteDocument{Sprite: art.OneTile(slotTile(slot), ids.ULID{})})
		entries = append(entries, project.Entry{ID: slotSprite(slot), Name: "Sprite", Format: art.SpriteFormatName},
			project.Entry{ID: slotTile(slot), Name: "Tile", Format: art.TileFormatName})
	}
	f.docs.Put(art.SettingsID(), art.SettingsName, &artplugin.SettingsDocument{
		Settings: art.Settings{TileSize: artTileSize},
	})
	f.docs.Put(gloomyID, "gloomy", &artplugin.PaletteDocument{Palette: gloomyPalette(t)})
	f.docs.Put(hero, "Hero", &artplugin.FigureDocument{Figure: figure})
	entries = append(entries, project.Entry{ID: hero, Name: "Hero", Format: art.FigureFormatName},
		project.Entry{ID: gloomyID, Name: "gloomy", Format: art.PaletteFormatName})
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
	f.draw()
	if !f.has("npc-faces:Ada Clerk=south:stand:south") || !f.has("npc-sprite:Ada Clerk=Hero") {
		t.Fatal("where it is placed, an NPC shows its figure standing and facing south")
	}
	f.startPreview("cell:3,3")
	f.idle(3)
	f.draw()
	if clerk := f.lastState().Entities[1]; !clerk.Walking || !f.has("npc-faces:Ada Clerk=east:walk:east") {
		t.Fatalf("moving right, the clerk shows the slot for walking east: walking %t", clerk.Walking)
	}
	f.idle(play.StepTicks)
	f.draw()
	if clerk := f.lastState().Entities[1]; clerk.Walking || !f.has("npc-faces:Ada Clerk=east:stand:west:flipped") {
		t.Fatalf("standing again, the clerk shows standing west turned over: walking %t", clerk.Walking)
	}
	putSlotTile(t, f, west, false)
	f.docs.Touch(slotTile(west))
	f.draw()
	if !f.has("npc-faces:Ada Clerk=east:stand:south") {
		t.Fatal("a slot whose sprite has nothing painted on it shows what an empty slot does")
	}
}
