package browser_test

import (
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/client"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/definition"
	gameplugin "github.com/bradhannah/berad-engine/editor/plugins/game"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/views/frame/frametest"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/game"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// withDefinitions gives the fixture's project its art and a definition of
// each kind: the ground Moss, the wall Hedge, the door Gate, the stairs
// Ladder and the pickup Coin.
func withDefinitions(f *fixture) map[string]ids.ULID {
	f.t.Helper()
	withArt(f)
	made := map[string]ids.ULID{}
	var entries []project.Entry
	for index, each := range []struct {
		name string
		kind tiles.Kind
	}{
		{"Moss", tiles.KindGround}, {"Hedge", tiles.KindWall}, {"Gate", tiles.KindDoor}, {"Ladder", tiles.KindStairs},
		{"Coin", tiles.KindPickup},
	} {
		made[each.name] = frametest.ID(byte(70 + index))
		f.docs().Put(made[each.name], each.name, definition.New(each.kind, 0x8fc06a))
		entries = append(entries, project.Entry{ID: made[each.name], Name: each.name, Format: tiles.FormatName})
	}
	putArtIndex(f.docs(), entries...)
	f.press("Shift")
	f.click("place:Definitions", false)

	return made
}

// set returns the one command that set a definition, decoded.
func (f *fixture) set() (frametest.Command, definition.SetArgs) {
	f.t.Helper()
	sent := f.requests.Of(definition.SetEdit)
	var args definition.SetArgs
	if len(sent) == 0 || sent[len(sent)-1].Decode(&args) != nil {
		f.t.Fatalf("no definition was set: %+v", sent)
	}

	return sent[len(sent)-1], args
}

// shown reports which of the definition panel's controls are laid out.
func (f *fixture) shown() []string {
	var found []string
	for _, widget := range []string{"definition-walk", "definition-sight", "definition-pick", "definition-first"} {
		if _, ok := f.state.Locate("ui:"+widget, f.ctx.Docs); ok {
			found = append(found, widget)
		}
	}

	return found
}

// TestDefinitionsPlace lists the project's definitions in a place of their
// own, each with its kind and what it does, and New ▾ makes one of each
// kind, set as its kind starts.
func TestDefinitionsPlace(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	withDefinitions(f)
	if !slices.Contains(f.placeLabels(), "Definitions") {
		t.Fatalf("Definitions is a place: %v", f.placeLabels())
	}
	want := map[string][]string{
		"Moss": {"Ground", "walked on · flat colour"}, "Hedge": {"Wall", "blocks walking · blocks sight · flat colour"},
		"Gate": {"Door", "walked on · blocks sight · flat colour"}, "Ladder": {"Stairs", "leads up · flat colour"},
		"Coin": {"Pickup", "small · flat colour"},
	}
	for name, cells := range want {
		if row := f.rowNamed(name); len(row.Cells) < 2 || !slices.Equal(row.Cells[:2], cells) {
			t.Fatalf("%s is listed with its kind and what it does: %+v", name, row.Cells)
		}
	}
	for _, kind := range tiles.Kinds() {
		f.click("ui:new", false)
		f.click("menu:new-definition:"+string(kind), false)
	}
	creates := f.requests.Of(project.CreateEdit)
	if len(creates) != len(tiles.Kinds()) {
		t.Fatalf("New ▾ makes a definition of each kind: %d", len(creates))
	}
	names := []string{"Ground 1", "Wall 1", "Door 1", "Stairs 1", "Pickup 1"}
	for index, create := range creates {
		var args project.DocumentArgs
		if err := create.Decode(&args); err != nil || args.Format != tiles.FormatName || args.Name != names[index] {
			t.Fatalf("a new definition is named for its kind: %+v %v", args, err)
		}
		held, err := tiles.Decode(args.Data)
		if err != nil || held.Category.Kind() != tiles.Kinds()[index] {
			t.Fatalf("a new %s is of its kind: %+v %v", names[index], held, err)
		}
	}
	creates[1].Succeed(frametest.ID(90))
	if got := f.status(); got != "Made “Wall 1”, a wall. Paint with it in a Map." {
		t.Fatalf("status %q", got)
	}
}

// TestADefinitionsSettings shows, for each kind, only the settings that fit
// it, and sets what is ticked or pressed at once.
func TestADefinitionsSettings(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	made := withDefinitions(f)
	fits := map[string][]string{
		"Moss": {"definition-walk", "definition-sight"}, "Hedge": {"definition-sight"}, "Gate": {"definition-sight"},
		"Ladder": {"definition-first"}, "Coin": {"definition-pick", "definition-first"},
	}
	kinds := map[string]string{"Moss": "Ground", "Hedge": "Wall", "Gate": "Door", "Ladder": "Stairs", "Coin": "Pickup"}
	for name, controls := range fits {
		f.click("row:"+name, false)
		f.press("Shift")
		if got := f.shown(); !slices.Equal(got, controls) || !f.has("definition-kind="+kinds[name]) {
			t.Fatalf("%s shows the settings of a %s: %v", name, kinds[name], got)
		}
	}
	f.click("row:Hedge", false)
	f.press("Shift")
	if !f.has("definition-does=Always blocks walking.") {
		t.Fatal("a wall says it always blocks walking")
	}
	f.click("row:Moss", false)
	f.press("Shift")
	f.click("ui:definition-walk", false)
	sent, args := f.set()
	if sent.Command.Document != made["Moss"] || args.Passable || args.Category != tiles.CategoryGround {
		t.Fatalf("unticking Can be walked on sets it at once: %+v", args)
	}
	sent.Succeed(ids.ULID{})
	if got := f.status(); got != "Changed “Moss”" {
		t.Fatalf("status %q", got)
	}
	f.click("row:Ladder", false)
	f.press("Shift")
	if !f.has("definition-does=Lead to the same cell one floor up.") {
		t.Fatal("stairs say where they lead")
	}
	f.click("ui:definition-second", false)
	if sent, args = f.set(); sent.Command.Document != made["Ladder"] || args.Category != tiles.CategoryStairsDown {
		t.Fatalf("Down makes the stairs lead down: %+v", args)
	}
	f.click("row:Coin", false)
	f.press("Shift")
	f.click("ui:definition-second", false)
	if _, args = f.set(); args.Category != tiles.CategoryPickupMedium || !args.Gettable {
		t.Fatalf("Medium makes the pickup medium, still picked up: %+v", args)
	}
}

// TestADefinitionsColour types a definition's flat colour, which waits for
// Save, and refuses what is not six digits.
func TestADefinitionsColour(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	made := withDefinitions(f)
	f.click("row:Moss", false)
	f.press("Shift")
	f.state.Draw(ebiten.NewImage(1200, 800), f.ctx.Docs)
	f.click("ui:definition-colour", false)
	f.keys("Cmd+A")
	f.typeText("#12")
	if f.state.Unsaved(f.ctx.Docs) != 1 || len(f.requests.Of(definition.SetEdit)) != 0 {
		t.Fatal("a typed colour waits for Save")
	}
	f.state.Save(f.ctx)
	if got := f.status(); len(f.requests.Of(definition.SetEdit)) != 0 || got != "A flat colour is six digits, such as #8FC06A" {
		t.Fatalf("a colour that is not six digits is refused: %q", got)
	}
	f.keys("Cmd+A")
	f.typeText("#3366CC")
	f.state.Save(f.ctx)
	sent, args := f.set()
	if sent.Command.Document != made["Moss"] || args.Color != 0x3366cc || !args.Passable {
		t.Fatalf("Save saves the colour and nothing else: %+v", args)
	}
}

// TestADefinitionsSprite chooses the sprite that shows a definition from
// the project's sprites, and opens it.
func TestADefinitionsSprite(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	made := withDefinitions(f)
	f.click("row:Moss", false)
	f.press("Shift")
	if !f.has("definition-shown=flat colour") {
		t.Fatal("a definition with no sprite is shown in its flat colour")
	}
	f.click("ui:definition-choose-sprite", false)
	if !f.has("dialog-row=Lantern") || !f.has("dialog-row=No sprite: its flat colour") {
		t.Fatalf("Choose… offers the project's sprites and none: %v", f.state.DialogLines())
	}
	f.click("row:Lantern", false)
	f.click("ui:use", false)
	sent, args := f.set()
	if sent.Command.Document != made["Moss"] || args.Sprite != lanternID {
		t.Fatalf("Use sets the sprite: %+v", args)
	}
	sent.Succeed(ids.ULID{})
	if got := f.status(); got != "“Moss” is shown by Lantern" {
		t.Fatalf("status %q", got)
	}
	moss := definition.New(tiles.KindGround, 0x8fc06a)
	moss.Definition.Sprite = lanternID
	f.docs().Put(made["Moss"], "Moss", moss)
	f.press("Shift")
	if !f.has("definition-shown=Lantern") || f.rowNamed("Moss").Cells[1] != "walked on" {
		t.Fatalf("the panel and the row name the sprite: %+v", f.rowNamed("Moss").Cells)
	}
	f.click("ui:definition-open-sprite", false)
	if opened := f.requests.Opened[len(f.requests.Opened)-1]; opened.View != "sprite" || opened.Target != lanternID {
		t.Fatalf("Open sprite opens it in the Pixel editor: %+v", opened)
	}
}

// TestWhereADefinitionIsUsed says how many cells of how many floors name
// the selected definition, and keeps one a map uses from being deleted.
func TestWhereADefinitionIsUsed(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	made := withDefinitions(f)
	f.click("row:Moss", false)
	f.press("Shift")
	asked := len(f.requests.Uses) - 1
	if f.requests.UsesOf[asked].Document != made["Moss"] {
		t.Fatalf("selecting a definition asks where it is used: %+v", f.requests.UsesOf)
	}
	uses := []protocol.Use{
		{Document: floorID, Name: "Ground", Item: "", Label: "cells: 200"},
		{Document: frametest.ID(95), Name: "Upstairs", Item: "", Label: "cells: 14"},
	}
	f.requests.Uses[asked](uses, nil)
	if !f.has("definition-used=214 cells on 2 floors") {
		t.Fatal("the panel counts the cells and floors that use it")
	}
	f.click("ui:delete", false)
	for _, answer := range f.whereUsed()[1:] {
		answer(uses, nil)
	}
	if got := f.status(); got != "Refused: “Moss” is used: 214 cells on 2 floors. Paint those cells with another first." ||
		len(f.state.DialogLines()) != 0 {
		t.Fatalf("a definition a map uses is not deleted: %q %v", got, f.state.DialogLines())
	}
	f.click("row:Hedge", false)
	f.press("Shift")
	f.requests.Uses[len(f.requests.Uses)-1](nil, nil)
	if !f.has("definition-used=No map uses it yet.") {
		t.Fatal("a definition no map uses says so")
	}
	f.click("row:Gate", false)
	f.press("Shift")
	f.requests.Uses[len(f.requests.Uses)-1](uses[:1], nil)
	uses[0].Label = "cells: 1"
	f.click("row:Coin", false)
	f.press("Shift")
	f.requests.Uses[len(f.requests.Uses)-1](uses[:1], nil)
	if !f.has("definition-used=1 cell on 1 floor") {
		t.Fatal("one cell is said as one")
	}
}

// TestThePlayersSprite chooses the sprite that shows the player in the
// game's settings.
func TestThePlayersSprite(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	withArt(f)
	f.docs().Put(game.SettingsID(), game.SettingsName, &gameplugin.SettingsDocument{Settings: game.DefaultSettings()})
	f.click("row:Settings", false)
	f.press("Shift")
	if !f.has("player-sprite=none") {
		t.Fatal("a game with no sprite for the player says so")
	}
	f.click("ui:player-choose-sprite", false)
	if !f.has("dialog-row=Lantern") || !f.has("dialog-row=No sprite: a disc") {
		t.Fatalf("Choose… offers the project's sprites and none: %v", f.state.DialogLines())
	}
	f.click("row:Lantern", false)
	f.click("ui:use", false)
	sent := f.requests.Of(gameplugin.PlayerEdit)
	var args gameplugin.PlayerArgs
	if len(sent) != 1 || sent[0].Command.Document != game.SettingsID() || sent[0].Decode(&args) != nil ||
		args.Sprite != lanternID {
		t.Fatalf("Use sets the player's sprite: %+v", sent)
	}
	sent[0].Succeed(ids.ULID{})
	if got := f.status(); got != "The player is shown by Lantern" {
		t.Fatalf("status %q", got)
	}
}

// TestTheProjectWindowShowsWhatItIsAsked shows a definition when another
// window asks for it, as the Map's Show in Project does (increment 72): its
// place is shown and it is selected.
func TestTheProjectWindowShowsWhatItIsAsked(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	made := withDefinitions(f)
	f.click("place:Zones", false)
	f.state.Changed(client.Update{Attention: true, Item: made["Hedge"].String()}, f.ctx)
	f.press("Shift")
	if row, selected := f.state.SelectedRow(f.ctx.Docs); !f.has("place=Definitions") || !selected ||
		row.Label != "Hedge" || !f.has("definition-kind=Wall") {
		t.Fatalf("the Project window shows the definition asked for: %+v", row)
	}
}

// TestAWallsPieces says of a wall how many of its pieces are drawn
// (increment 73). Open its pieces gives a wall with no sprite one of its
// own, named as the wall and arranged as pieces, as one step with its tile
// and the wall's change, and opens it; a wall shown by a sprite of one tile
// has that tile become the piece that joins nothing.
func TestAWallsPieces(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	made := withDefinitions(f)
	f.click("row:Hedge", false)
	f.press("Shift")
	if _, chooses := f.state.Locate("ui:definition-choose-sprite", f.ctx.Docs); chooses ||
		!f.has("definition-pieces=None drawn: its flat colour") {
		t.Fatal("a wall has pieces, and no sprite to choose")
	}
	f.click("ui:definition-pieces", false)
	creates := f.requests.Of(project.CreateEdit)
	var tile project.DocumentArgs
	if len(creates) != 1 || creates[0].Decode(&tile) != nil || tile.Format != art.TileFormatName {
		t.Fatalf("the pieces' first tile is made first: %+v", creates)
	}
	tileID, spriteID := frametest.ID(101), frametest.ID(102)
	creates[0].Succeed(tileID)
	creates = f.requests.Of(project.CreateEdit)
	var sprite project.DocumentArgs
	if len(creates) != 2 || creates[1].Decode(&sprite) != nil || sprite.Name != "Hedge" ||
		creates[1].Command.Gesture != creates[0].Command.Gesture {
		t.Fatalf("then a sprite named as the wall, in the same step: %+v", creates)
	}
	pieces, err := art.DecodeSprite(sprite.Data)
	if err != nil || pieces.Arrange != art.ArrangePieces || pieces.Tile != tileID {
		t.Fatalf("the sprite is arranged as a wall's pieces: %+v %v", pieces, err)
	}
	creates[1].Succeed(spriteID)
	sent, args := f.set()
	if sent.Command.Document != made["Hedge"] || args.Sprite != spriteID || sent.Command.Gesture != creates[0].Command.Gesture {
		t.Fatalf("the wall is given its pieces, still in the same step: %+v", args)
	}
	sent.Succeed(ids.ULID{})
	if opened := f.requests.Opened[len(f.requests.Opened)-1]; opened.View != "sprite" || opened.Target != spriteID ||
		f.status() != "Made the pieces of “Hedge”. Draw the four in the Pixel editor." {
		t.Fatalf("its pieces open in the Pixel editor: %+v %q", opened, f.status())
	}

	hedge := definition.New(tiles.KindWall, 0x8fc06a)
	hedge.Definition.Sprite = lanternID
	f.docs().Put(made["Hedge"], "Hedge", hedge)
	f.press("Shift")
	if !f.has("definition-pieces=Lantern: one tile, in every cell") {
		t.Fatal("a wall shown by a sprite of one tile says so")
	}
	f.click("ui:definition-pieces", false)
	arranged := f.requests.Of(artplugin.ArrangeEdit)
	var arrange artplugin.ArrangeArgs
	if len(arranged) != 1 || arranged[0].Decode(&arrange) != nil || arranged[0].Command.Document != lanternID ||
		arrange.Arrange != art.ArrangePieces || len(arrange.Tiles) != 1 || arrange.Tiles[0] != lanternTileID {
		t.Fatalf("its one tile becomes the piece that joins nothing: %+v", arranged)
	}
	f.docs().Put(lanternID, "Lantern", &artplugin.SpriteDocument{Sprite: art.Sprite{
		Tile: lanternTileID, More: []ids.ULID{frametest.ID(103), frametest.ID(104)}, Arrange: art.ArrangePieces,
		Pieces: []int{10, 6},
	}})
	f.press("Shift")
	if !f.has("definition-pieces=2 of the four drawn, 1 more by hand") {
		t.Fatal("a wall's inspector counts the pieces drawn")
	}
}
