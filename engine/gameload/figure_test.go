package gameload_test

import (
	"testing"

	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/game"
	"github.com/bradhannah/berad-engine/engine/gameload"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/npc"
	flow "github.com/bradhannah/berad-engine/engine/workflow"
	"github.com/bradhannah/berad-engine/engine/worldstate"
)

const (
	figureID    = 80
	eastSprite  = 81
	eastTile    = 82
	otherFigure = 83
)

// figured is the town with a figure that shows both the player and Ada
// Clerk: the town's sprite standing and facing south, and another sprite
// walking east.
func figured(t *testing.T) (memory, art.Figure) {
	t.Helper()
	project := town(t)
	figure := art.NewFigure()
	for slot, sprite := range map[art.Slot]byte{
		{Action: art.ActionStand, Facing: art.FacingSouth}: spriteID,
		{Action: art.ActionWalk, Facing: art.FacingEast}:   eastSprite,
	} {
		changed, err := figure.With(slot, id(sprite))
		if err != nil {
			t.Fatal(err)
		}
		figure = changed
	}
	tile, err := art.NewTile(art.DefaultTileSize)
	if err != nil {
		t.Fatal(err)
	}
	project[id(figureID)] = held{name: "Clerk", format: art.FigureFormatName, value: figure, waiting: false}
	project[id(eastSprite)] = held{
		name: "Clerk walk east", format: art.SpriteFormatName, value: art.Sprite{Tile: id(eastTile)}, waiting: false,
	}
	project[id(eastTile)] = held{name: "Clerk walk east", format: art.TileFormatName, value: tile, waiting: false}
	clerk, ok := project[id(clerkID)].value.(npc.NPC)
	if !ok {
		t.Fatal("the clerk is an NPC")
	}
	clerk.Sprite = id(figureID)
	project[id(clerkID)] = held{name: "Ada Clerk", format: npc.FormatName, value: clerk, waiting: false}
	settings, ok := project[game.SettingsID()].value.(game.Settings)
	if !ok {
		t.Fatal("the game settings are settings")
	}
	settings.Player = id(figureID)
	project[game.SettingsID()] = held{
		name: "Game settings", format: game.SettingsFormatName, value: settings, waiting: false,
	}

	return project, figure
}

// TestLoadGathersTheFigureThatShowsACharacter holds increment 86 in what a
// game gathers: what shows the player or an NPC may be a figure, and then
// the figure is gathered under the character's key with the sprite of each
// of its slots under the sprite's own, and the character's tile is the
// first of what the figure shows standing and facing south.
func TestLoadGathersTheFigureThatShowsACharacter(t *testing.T) {
	t.Parallel()
	project, figure := figured(t)
	loaded, ready := gameload.Load(project, nil)
	if !ready {
		t.Fatal("everything has arrived, so the game is ready")
	}
	clerk := gameload.NPCKey(id(clerkID))
	for _, key := range []string{art.Player, clerk} {
		if got, shown := loaded.Figures[key]; !shown || got != figure {
			t.Fatalf("%s is shown by %+v, %t; want the figure", key, got, shown)
		}
		if _, one := loaded.Sprites[key]; one {
			t.Fatalf("%s is shown by one sprite as well as by a figure", key)
		}
		if loaded.Tiles[key] != id(tileID) {
			t.Fatalf("%s has the tile %v, want the one it shows standing and facing south", key, loaded.Tiles[key])
		}
	}
	if len(loaded.Figures) != 2 {
		t.Fatalf("the figures gathered: %v", loaded.Figures)
	}
	for sprite, tile := range map[byte]byte{spriteID: tileID, eastSprite: eastTile} {
		key := gameload.SpriteKey(id(sprite))
		if held, gathered := loaded.Sprites[key]; !gathered || held.Tile != id(tile) || loaded.Tiles[key] != id(tile) {
			t.Fatalf("the sprite of a slot, %d: %+v, %t, tile %v", sprite, held, gathered, loaded.Tiles[key])
		}
	}
	if loaded.NPCSprites[id(clerkID)] != id(figureID) {
		t.Fatalf("what the clerk's details name: %v", loaded.NPCSprites)
	}
}

// TestLoadWaitsForAFiguresSprites holds that a figure, the sprite of a
// slot and that sprite's tile are each waited for, and that a figure whose
// sprites are gone still shows its character, as a figure with every slot
// empty does: by nothing.
func TestLoadWaitsForAFiguresSprites(t *testing.T) {
	t.Parallel()
	for _, waited := range []byte{figureID, eastSprite, eastTile} {
		project, _ := figured(t)
		project.wait(true, waited)
		if _, ready := gameload.Load(project, nil); ready {
			t.Fatalf("document %d has not arrived, and the game is called ready", waited)
		}
	}
	project, figure := figured(t)
	delete(project, id(eastSprite))
	delete(project, id(spriteID))
	loaded, ready := gameload.Load(project, nil)
	if got := loaded.Figures[art.Player]; !ready || got != figure {
		t.Fatalf("a figure whose sprites are gone: ready %t, %+v", ready, got)
	}
	if _, has := loaded.Tiles[art.Player]; has || len(loaded.Sprites) != 0 {
		t.Fatalf("no sprite is left to show: tiles %v, sprites %v", loaded.Tiles, loaded.Sprites)
	}
}

// TestLoadGathersAFigureAWorkflowSwitchesTo holds that what a workflow
// sets an NPC's sprite to may be a figure too, gathered under its own key
// as a sprite is.
func TestLoadGathersAFigureAWorkflowSwitchesTo(t *testing.T) {
	t.Parallel()
	project, _ := figured(t)
	other, err := art.NewFigure().With(art.Slot{Action: art.ActionStand, Facing: art.FacingSouth}, id(eastSprite))
	if err != nil {
		t.Fatal(err)
	}
	project[id(otherFigure)] = held{name: "Clerk asleep", format: art.FigureFormatName, value: other, waiting: false}
	project[id(loopID)] = held{
		name: "Town loop", format: project[id(loopID)].format, waiting: false,
		value: workflow(t, 70, switching(t, 71, id(otherFigure))),
	}
	loaded, ready := gameload.Load(project, nil)
	if got, shown := loaded.Figures[gameload.SpriteKey(id(otherFigure))]; !ready || !shown || got != other {
		t.Fatalf("the figure a workflow switches to: ready %t, %+v, %t", ready, got, shown)
	}
}

// switching is a Set value that sets its NPC's sprite.
func switching(t *testing.T, number byte, to ids.ULID) flow.Node {
	t.Helper()

	return node(t, flow.KindSetValue, number, map[string]any{
		flow.ParamValue: flow.ValueRef{Scope: worldstate.ScopeNPC, Value: worldstate.SpriteID(), Owner: ids.ULID{}, Found: ids.ULID{}},
		"to":            to.String(),
	})
}
