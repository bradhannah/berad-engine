package mapview_test

import (
	"strconv"
	"testing"

	"github.com/bradhannah/berad-engine/editor/client"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	npcplugin "github.com/bradhannah/berad-engine/editor/plugins/npc"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/views/frame/frametest"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// secondFrameID is the drawing of a second frame.
var secondFrameID = frametest.ID(190)

// putSecondFrame holds the drawing of a second frame, painted.
func putSecondFrame(t *testing.T, f *fixture) {
	t.Helper()
	tile, err := art.NewTile(artTileSize)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tile.Set(1, 1, grey(3)); err != nil {
		t.Fatal(err)
	}
	f.docs.Put(secondFrameID, "Frame 2", &artplugin.TileDocument{Tile: tile})
}

// frameOf reads which frame a script state says shows, of the first few.
func (f *fixture) frameOf(state string) int {
	for number := 1; number <= 4; number++ {
		if f.has(state + "=" + strconv.Itoa(number)) {
			return number
		}
	}

	return 0
}

// TestACellsFramesTurnInAPreview gives the door's sprite a second frame
// (increment 90). The map being edited shows its first; a preview turns
// the frames by the game's clock, each for its own length, on every cell
// together, or with each cell counting from its own point once the
// sprite's cells keep their own time.
func TestACellsFramesTurnInAPreview(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	withArt(t, f)
	putSecondFrame(t, f)
	moving := art.Sprite{
		Tile: lanternTileID, Moves: []art.Motion{{Ticks: 20, Next: []art.Frame{{Tile: secondFrameID, Ticks: 10}}}},
	}
	f.docs.Put(lanternID, "Lantern", &artplugin.SpriteDocument{Sprite: moving})
	snapshot := lanternID
	f.state.Changed(client.Update{Snapshot: &snapshot}, f.ctx)
	f.draw()
	f.draw()
	if !f.has("sprite:door") || f.frameOf("frame-at:door:0,0") != 1 || f.frameOf("frame-at:door:3,2") != 1 {
		t.Fatalf("a map being edited shows each tile's first frame: %t %d %d", f.has("sprite:door"),
			f.frameOf("frame-at:door:0,0"), f.frameOf("frame-at:door:3,2"))
	}
	f.startPreview("cell:3,3")
	first, second := 0, 0
	for range 60 {
		f.idle(1)
		f.draw()
		shown := f.frameOf("frame-at:door:0,0")
		if shown != f.frameOf("frame-at:door:3,2") {
			t.Fatal("cells that keep time together show the same frame")
		}
		if shown == 1 {
			first++
		} else {
			second++
		}
	}
	if first != 40 || second != 20 {
		t.Fatalf("in two turns the first frame shows for 40 ticks and the second for 20: %d and %d", first, second)
	}
	moving.Apart = true
	f.docs.Put(lanternID, "Lantern", &artplugin.SpriteDocument{Sprite: moving})
	f.state.Changed(client.Update{Snapshot: &snapshot}, f.ctx)
	apart := false
	for range 30 {
		f.idle(1)
		f.draw()
		for col := range 6 {
			apart = apart || f.frameOf("frame-at:door:0,0") != f.frameOf("frame-at:door:"+strconv.Itoa(col)+",1")
		}
	}
	if !apart {
		t.Fatal("cells that each keep their own time do not all show the same frame")
	}
}

// TestACellsSequencesFollowOneAnotherInAPreview gives the door's sprite a
// second sequence (increment 91): the first, of one frame, is always
// followed by the second, which always follows itself. The map being
// edited shows the first frame; a preview shows the first sequence once
// through and the second from then on.
func TestACellsSequencesFollowOneAnotherInAPreview(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	withArt(t, f)
	putSecondFrame(t, f)
	moving := art.Sprite{
		Tile: lanternTileID, Moves: []art.Motion{{
			Ticks: 20, Then: []int{0, 1},
			More: []art.Sequence{{Frames: []art.Frame{{Tile: secondFrameID, Ticks: 10}}, Then: []int{0, 1}}},
		}},
	}
	f.docs.Put(lanternID, "Lantern", &artplugin.SpriteDocument{Sprite: moving})
	snapshot := lanternID
	f.state.Changed(client.Update{Snapshot: &snapshot}, f.ctx)
	f.draw()
	f.draw()
	if !f.has("sprite:door") || f.frameOf("frame-at:door:0,0") != 1 {
		t.Fatalf("a map being edited shows each tile's first frame: %t %d", f.has("sprite:door"),
			f.frameOf("frame-at:door:0,0"))
	}
	f.startPreview("cell:3,3")
	first, second := 0, 0
	for range 90 {
		f.idle(1)
		f.draw()
		shown := f.frameOf("frame-at:door:0,0")
		if shown != f.frameOf("frame-at:door:3,2") {
			t.Fatal("cells that keep time together show the same frame")
		}
		if shown == 1 && second > 0 {
			t.Fatalf("the first sequence shows again after the second, %d ticks in", first+second)
		}
		if shown == 1 {
			first++
		} else {
			second++
		}
	}
	// The preview's clock is a tick on at the first look.
	if first != 19 || second != 71 {
		t.Fatalf("the first sequence shows once, to its twentieth tick, and the second from then on: %d and %d",
			first, second)
	}
}

// TestAnNPCsFramesTurnFromWhenItStartsToWalk gives the sprite the clerk's
// figure shows walking east a second frame: in a preview its frames turn
// from the first as the clerk starts to walk, and the sprite it stands
// with shows its one frame again.
func TestAnNPCsFramesTurnFromWhenItStartsToWalk(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	withWorkingClerk(t, f)
	hero := frametest.ID(150)
	south := art.Slot{Action: art.ActionStand, Facing: art.FacingSouth}
	walkEast := art.Slot{Action: art.ActionWalk, Facing: art.FacingEast}
	figure := art.NewFigure()
	var entries []project.Entry
	f.docs.View(project.IndexID(), func(document client.Document) {
		entries = document.Model.(*project.Index).Entries()
	})
	putSecondFrame(t, f)
	for _, slot := range []art.Slot{south, walkEast} {
		changed, err := figure.With(slot, slotSprite(slot))
		if err != nil {
			t.Fatal(err)
		}
		figure = changed
		putSlotTile(t, f, slot, true)
		sprite := art.OneTile(slotTile(slot), ids.ULID{})
		if slot == walkEast {
			sprite.Moves = []art.Motion{{Ticks: 4, Next: []art.Frame{{Tile: secondFrameID, Ticks: 4}}}}
		}
		f.docs.Put(slotSprite(slot), "Sprite", &artplugin.SpriteDocument{Sprite: sprite})
		entries = append(entries, project.Entry{ID: slotSprite(slot), Name: "Sprite", Format: art.SpriteFormatName},
			project.Entry{ID: slotTile(slot), Name: "Tile", Format: art.TileFormatName})
	}
	f.docs.Put(art.SettingsID(), art.SettingsName, &artplugin.SettingsDocument{
		Settings: art.Settings{TileSize: artTileSize},
	})
	f.docs.Put(gloomyID, "gloomy", &artplugin.PaletteDocument{Palette: gloomyPalette(t)})
	f.docs.Put(hero, "Hero", &artplugin.FigureDocument{Figure: figure})
	entries = append(entries, project.Entry{ID: hero, Name: "Hero", Format: art.FigureFormatName},
		project.Entry{ID: gloomyID, Name: "gloomy", Format: art.PaletteFormatName},
		project.Entry{ID: secondFrameID, Name: "Frame 2", Format: art.TileFormatName})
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
	if !f.has("npc-faces:Ada Clerk=south:stand:south") || !f.has("npc-frame:Ada Clerk=1") {
		t.Fatal("where it is placed, the clerk shows its first frame")
	}
	f.startPreview("cell:3,3")
	var walked []int
	for range 40 {
		f.idle(1)
		f.draw()
		if f.has("npc-faces:Ada Clerk=east:walk:east") {
			walked = append(walked, f.frameOf("npc-frame:Ada Clerk"))
		} else if len(walked) > 0 {
			break
		}
	}
	if len(walked) < 8 {
		t.Fatalf("the clerk walks for at least eight ticks: %v", walked)
	}
	for tick, shown := range walked[:8] {
		if want := 1 + tick/4; shown != want {
			t.Fatalf("walking, each frame shows for four ticks from the first: %v", walked)
		}
	}
	if !f.has("npc-frame:Ada Clerk=1") {
		t.Fatal("standing again, the clerk shows the one frame of the sprite it stands with")
	}
}
