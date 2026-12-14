package player_test

import (
	"testing"
	"testing/fstest"

	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/game"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/play"
	"github.com/bradhannah/berad-engine/engine/player"
)

// The documents of a field whose player a figure shows.
const (
	heroFigure = 30
	firstSlot  = 40
)

// slotNumber numbers a slot's sprite, and with slotTile its tile.
func slotNumber(slot art.Slot) byte {
	return firstSlot + byte(int(slot.Action)*art.FacingCount+int(slot.Facing))
}

const slotTile = 20

// figuredField is the field with a figure that shows its player: a sprite
// with something painted on it standing and facing south, standing and
// facing east and walking east, and one with nothing painted on it yet
// walking south. Every other slot is empty.
func figuredField(t *testing.T) fstest.MapFS {
	t.Helper()
	folder := field(t)
	figure := art.NewFigure()
	for slot, painted := range map[art.Slot]bool{
		{Action: art.ActionStand, Facing: art.FacingSouth}: true,
		{Action: art.ActionStand, Facing: art.FacingEast}:  true,
		{Action: art.ActionWalk, Facing: art.FacingEast}:   true,
		{Action: art.ActionWalk, Facing: art.FacingSouth}:  false,
	} {
		number := slotNumber(slot)
		changed, err := figure.With(slot, id(number))
		if err != nil {
			t.Fatal(err)
		}
		figure = changed
		tile, err := art.NewTile(art.DefaultTileSize)
		if err != nil {
			t.Fatal(err)
		}
		if painted {
			if _, err := tile.Set(0, 0, art.Loose(0x336699, art.MaxOpacity)); err != nil {
				t.Fatal(err)
			}
		}
		name := "hero-" + slot.Action.String() + "-" + slot.Facing.String()
		folder["sprites/"+name+".json"] = document(t, art.SpriteFormatName, art.SpriteVersion, id(number), name,
			art.OneTile(id(number+slotTile), ids.ULID{}).Encode)
		folder["tiles/"+name+".json"] = document(t, art.TileFormatName, art.TileVersion, id(number+slotTile), name, tile.Encode)
	}
	folder["figures/hero.json"] = document(t, art.FigureFormatName, art.FigureVersion, id(heroFigure), "Hero", figure.Encode)
	settings := game.DefaultSettings()
	settings.Start, settings.Player = game.Start{Zone: id(1), Floor: id(2), Col: 5, Row: 5}, id(heroFigure)
	folder["game-settings/game-settings.json"] = document(t, game.SettingsFormatName, game.SettingsVersion,
		game.SettingsID(), game.SettingsName, settings.Encode)

	return folder
}

// TestAFigureShowsThePlayer plays a folder whose player a figure shows
// (increment 86). The player shows the slot for what they are doing and
// the way they face: walking while a step is under way and standing
// between steps. An empty slot shows its opposite turned over, for west
// and east; then what standing shows for the same facing; then standing
// facing south. A slot whose sprite has nothing painted on it yet counts
// as empty.
func TestAFigureShowsThePlayer(t *testing.T) {
	t.Parallel()
	var reported []string
	window, err := player.Open(player.Options{
		Project: figuredField(t), Title: "Field", Seed: 1,
		Report: func(problem string) { reported = append(reported, problem) },
		Script: []player.ScriptStep{
			{Repeat: 10, Must: "playing"}, {Repeat: 10, Must: "sprite:player"},
			{Repeat: 10, Must: "faces:south:stand:south"},
			// A slot with a sprite of its own, walking and then standing.
			{Repeat: play.StepTicks, Hold: []string{"Right"}, Must: "faces:east:walk:east"},
			{Repeat: 60, Must: "faces:east:stand:east"},
			// West is empty walking and standing: each shows east, turned over.
			{Repeat: play.StepTicks, Hold: []string{"Left"}, Must: "faces:west:walk:east:flipped"},
			{Repeat: 60, Must: "faces:west:stand:east:flipped"},
			// North is empty walking and standing, and is not south turned
			// over: it shows standing facing south.
			{Repeat: play.StepTicks, Hold: []string{"Up"}, Must: "faces:north:stand:south"},
			{Repeat: 60, Must: "player:5,4"},
			{Repeat: 1, Must: "faces:north:stand:south"},
			// Walking south has a sprite with nothing painted on it yet.
			{Repeat: play.StepTicks, Hold: []string{"Down"}, Must: "faces:south:stand:south"},
			{Repeat: 60, Must: "player:5,5"},
			{Repeat: 1, Quit: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	run(t, window)
	if window.Err() != nil || len(reported) != 0 {
		t.Fatalf("the walk reaches every state, with nothing to report: %v %v", window.Err(), reported)
	}
	if err := window.Close(); err != nil {
		t.Fatal(err)
	}
}

// TestOneSpriteShowsThePlayerEveryWay plays a folder whose player one
// sprite shows. The player still turns to face the way they step, and the
// one sprite shows them every way and whatever they do: a sprite knows
// nothing of facing, which is a figure's to tell apart.
func TestOneSpriteShowsThePlayerEveryWay(t *testing.T) {
	t.Parallel()
	folder := field(t)
	tile, err := art.NewTile(art.DefaultTileSize)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tile.Set(0, 0, art.Loose(0x336699, art.MaxOpacity)); err != nil {
		t.Fatal(err)
	}
	const sprite, drawn = firstSlot, firstSlot + slotTile
	folder["sprites/hero.json"] = document(t, art.SpriteFormatName, art.SpriteVersion, id(sprite), "Hero",
		art.OneTile(id(drawn), ids.ULID{}).Encode)
	folder["tiles/hero.json"] = document(t, art.TileFormatName, art.TileVersion, id(drawn), "Hero", tile.Encode)
	settings := game.DefaultSettings()
	settings.Start, settings.Player = game.Start{Zone: id(1), Floor: id(2), Col: 5, Row: 5}, id(sprite)
	folder["game-settings/game-settings.json"] = document(t, game.SettingsFormatName, game.SettingsVersion,
		game.SettingsID(), game.SettingsName, settings.Encode)
	var reported []string
	window, err := player.Open(player.Options{
		Project: folder, Title: "Field", Seed: 1,
		Report: func(problem string) { reported = append(reported, problem) },
		Script: []player.ScriptStep{
			{Repeat: 10, Must: "playing"}, {Repeat: 10, Must: "sprite:player"},
			{Repeat: 10, Must: "faces:south:sprite"},
			{Repeat: play.StepTicks, Hold: []string{"Right"}, Must: "faces:east:sprite"},
			{Repeat: 60, Must: "player:6,5"},
			{Repeat: play.StepTicks, Hold: []string{"Up"}, Must: "faces:north:sprite"},
			{Repeat: 60, Must: "player:6,4"},
			{Repeat: play.StepTicks, Hold: []string{"Left"}, Must: "faces:west:sprite"},
			{Repeat: 60, Must: "player:5,4"},
			{Repeat: 1, Quit: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	run(t, window)
	if window.Err() != nil || len(reported) != 0 {
		t.Fatalf("the walk reaches every state, with nothing to report: %v %v", window.Err(), reported)
	}
	if err := window.Close(); err != nil {
		t.Fatal(err)
	}
}
