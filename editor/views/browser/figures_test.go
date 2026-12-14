package browser_test

import (
	"image"
	"slices"
	"testing"

	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	gameplugin "github.com/bradhannah/berad-engine/editor/plugins/game"
	npcplugin "github.com/bradhannah/berad-engine/editor/plugins/npc"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame/frametest"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/game"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/npc"
)

// The figure Hero, the sprite that shows it facing east, and that sprite's
// tile.
var (
	heroID     = frametest.ID(63)
	eastID     = frametest.ID(64)
	eastTileID = frametest.ID(65)
)

// withFigure adds the figure Hero to the fixture's art. Its slot for
// standing and facing east holds the sprite Hero east, painted or with
// nothing on it yet, and its slot for standing and facing south holds
// Lantern, which has nothing painted on it; its other slots are empty.
func withFigure(f *fixture, painted bool) {
	f.t.Helper()
	withArt(f)
	tile, err := art.NewTile(24)
	if err != nil {
		f.t.Fatal(err)
	}
	if painted {
		palette, paletteErr := art.DefaultPalette()
		if paletteErr != nil {
			f.t.Fatal(paletteErr)
		}
		ramp := palette.Ramps()[0]
		if _, err := tile.Set(0, 0, art.Named(art.DefaultPaletteID(), ramp.ID, ramp.Shades[0].ID)); err != nil {
			f.t.Fatal(err)
		}
	}
	figure := art.NewFigure()
	for slot, sprite := range map[art.Slot]ids.ULID{
		{Action: art.ActionStand, Facing: art.FacingSouth}: lanternID,
		{Action: art.ActionStand, Facing: art.FacingEast}:  eastID,
	} {
		if figure, err = figure.With(slot, sprite); err != nil {
			f.t.Fatal(err)
		}
	}
	docs := f.docs()
	putArtIndex(docs,
		project.Entry{ID: heroID, Name: "Hero", Format: art.FigureFormatName},
		project.Entry{ID: eastID, Name: "Hero east", Format: art.SpriteFormatName},
		project.Entry{ID: eastTileID, Name: "Tile 2", Format: art.TileFormatName})
	docs.Put(eastTileID, "Tile 2", &artplugin.TileDocument{Tile: tile})
	docs.Put(eastID, "Hero east", &artplugin.SpriteDocument{Sprite: art.Sprite{Tile: eastTileID}})
	docs.Put(heroID, "Hero", &artplugin.FigureDocument{Figure: figure})
	f.frame(ui.NewInput(image.Pt(0, 0)))
}

// TestTheFiguresPlaceMakesAndOpensFigures lists the project's figures in a
// place of their own, after Sprites; a double-click opens one in the Figure
// editor, and the place's [+] makes one with every slot empty and opens it.
func TestTheFiguresPlaceMakesAndOpensFigures(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	withFigure(f, true)
	var place ui.Row
	for _, row := range f.state.Places(f.ctx.Docs) {
		if row.ID == "section:figures" {
			place = row
		}
	}
	if place.Label != "Figures" || place.Detail != "1" || !place.Add {
		t.Fatalf("the Figures place has a count and a [+]: %+v", place)
	}
	labels := f.placeLabels()
	if at := slices.Index(labels, "Figures"); at < 1 || slices.Index(labels, "Sprites") > at ||
		slices.Index(labels, "Palettes") != at+1 || labels[at-1] != "Lights" {
		t.Fatalf("Figures comes after Sprites and its folders, before Palettes: %v", labels)
	}
	if got := f.rowsIn("section:figures"); !slices.Equal(got, []string{"Hero/0"}) {
		t.Fatalf("figures %v", got)
	}
	if hero, _ := f.row(heroID.String()); hero.Icon != ui.IconFigure || ui.IconColor(ui.IconFigure) != ui.ColorArt() {
		t.Fatalf("a figure has its own icon in the art colour: %+v", hero)
	}
	f.click("row:Hero", true)
	if opened := f.requests.Opened; len(opened) != 1 || opened[0].View != "figure" || opened[0].Target != heroID {
		t.Fatalf("double-clicking opens the Figure editor: %+v", opened)
	}
	f.click("row:Hero", false)
	if got := f.state.ButtonLabel("open"); got != "Open in Figure editor" {
		t.Fatalf("the inspector's button says %q", got)
	}
	f.click("ui:new-figure", false)
	creates := f.requests.Of(project.CreateEdit)
	var args project.DocumentArgs
	if len(creates) != 1 || creates[0].Decode(&args) != nil || args.Format != art.FigureFormatName ||
		args.Name != "Figure 1" {
		t.Fatalf("a figure is made: %+v", args)
	}
	if made, err := art.DecodeFigure(args.Data); err != nil || len(made.Sprites()) != 0 {
		t.Fatalf("it starts with every slot empty: %+v %v", made, err)
	}
	made := frametest.ID(66)
	creates[0].Succeed(made)
	if opened := f.requests.Opened; len(opened) != 2 || opened[1].View != "figure" || opened[1].Target != made {
		t.Fatalf("it opens in the Figure editor: %+v", opened)
	}
	if got := f.status(); got != "Made “Figure 1”. Give its slots their sprites in the Figure editor." {
		t.Fatalf("status %q", got)
	}
}

// TestNewOffersAFigureAndItsFolder makes a figure from New ▾, and offers
// the Figures place a figure and a folder of figures on a right-click.
func TestNewOffersAFigureAndItsFolder(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	withFigure(f, true)
	f.click("ui:new", false)
	f.click("menu:new-figure", false)
	if made := f.created(); made.Format != art.FigureFormatName {
		t.Fatalf("New ▾ makes a figure: %+v", made)
	}
	f.click("place:Figures", false)
	f.rightClickBelow()
	if got := f.state.ContextItems(); !slices.Equal(got, []string{"new-figure", "|", "new-folder-figure"}) {
		t.Fatalf("the place offers %v", got)
	}
}

// TestAFigureShowsAnNPC chooses what shows an NPC from the project's
// figures and sprites, the figures first: the inspector names the figure
// as one, and Open opens it in the Figure editor; a sprite still opens in
// the Pixel editor.
func TestAFigureShowsAnNPC(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	withFigure(f, true)
	f.click("row:Ada Clerk", false)
	if !f.has("shown-by=Its token") {
		t.Fatal("an NPC with neither is shown as its token")
	}
	f.click("ui:choose-sprite", false)
	want := []string{"No sprite: its token", "[Figures]", "Hero", "[Sprites]", "Hero east", "Lantern"}
	if got := f.state.DialogRows(); !slices.Equal(got, want) {
		t.Fatalf("Choose… offers %v, want %v", got, want)
	}
	f.click("row:Hero", false)
	f.click("ui:use", false)
	set := f.requests.Of(npcplugin.SetSpriteEdit)
	var args npcplugin.SetSpriteArgs
	if len(set) != 1 || set[0].Command.Document != clerkID || set[0].Decode(&args) != nil || args.Sprite != heroID {
		t.Fatalf("Use sets the figure: %d %+v", len(set), args)
	}
	set[0].Succeed(ids.ULID{})
	if got := f.status(); got != "Ada Clerk is shown by Hero" {
		t.Fatalf("status %q", got)
	}
	for _, each := range []struct {
		shownBy          ids.ULID
		said, open, view string
		opens            ids.ULID
	}{
		{heroID, "Figure: Hero", "Open figure", "figure", heroID},
		{lanternID, "Sprite: Lantern", "Open sprite", "sprite", lanternID},
	} {
		f.docs().Put(clerkID, "Ada Clerk", &npcplugin.Document{NPC: npc.NPC{Sprite: each.shownBy}})
		f.frame(ui.NewInput(image.Pt(0, 0)))
		if !f.has("shown-by="+each.said) || f.state.ButtonLabel("open-sprite") != each.open {
			t.Fatalf("the inspector says %q and %q", each.said, f.state.ButtonLabel("open-sprite"))
		}
		f.click("ui:open-sprite", false)
		if opened := f.requests.Opened; len(opened) == 0 || opened[len(opened)-1].View != each.view ||
			opened[len(opened)-1].Target != each.opens {
			t.Fatalf("%s opens in its editor: %+v", each.said, opened)
		}
	}
	f.docs().Put(clerkID, "Ada Clerk", &npcplugin.Document{NPC: npc.NPC{Sprite: frametest.ID(67)}})
	f.frame(ui.NewInput(image.Pt(0, 0)))
	if !f.has("shown-by=Broken: what showed it was deleted") {
		t.Fatal("an NPC whose figure was deleted says so")
	}
}

// TestAFigureShowsThePlayer chooses a figure to show the player in the
// game's settings, and Open opens it in the Figure editor.
func TestAFigureShowsThePlayer(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	withFigure(f, true)
	f.docs().Put(game.SettingsID(), game.SettingsName, &gameplugin.SettingsDocument{Settings: game.DefaultSettings()})
	f.click("row:Settings", false)
	f.press("Shift")
	f.click("ui:player-choose-sprite", false)
	want := []string{"No sprite: a disc", "[Figures]", "Hero", "[Sprites]", "Hero east", "Lantern"}
	if got := f.state.DialogRows(); !slices.Equal(got, want) {
		t.Fatalf("Choose… offers %v, want %v", got, want)
	}
	f.click("row:Hero", false)
	f.click("ui:use", false)
	sent := f.requests.Of(gameplugin.PlayerEdit)
	var args gameplugin.PlayerArgs
	if len(sent) != 1 || sent[0].Decode(&args) != nil || args.Sprite != heroID {
		t.Fatalf("Use sets the player's figure: %+v", sent)
	}
	sent[0].Succeed(ids.ULID{})
	if got := f.status(); got != "The player is shown by Hero" {
		t.Fatalf("status %q", got)
	}
	settings := game.DefaultSettings()
	settings.Player = heroID
	f.docs().Put(game.SettingsID(), game.SettingsName, &gameplugin.SettingsDocument{Settings: settings})
	f.press("Shift")
	if !f.has("player-sprite=Hero") || f.state.ButtonLabel("player-open-sprite") != "Open figure" {
		t.Fatalf("the settings name the figure: %q", f.state.ButtonLabel("player-open-sprite"))
	}
	f.click("ui:player-open-sprite", false)
	if opened := f.requests.Opened; len(opened) != 1 || opened[0].View != "figure" || opened[0].Target != heroID {
		t.Fatalf("Open opens the figure: %+v", opened)
	}
}

// TestAFigureIsPicturedStandingFacingSouth shows figures as pictures and
// asks for what one is drawn from: the sprites in its slots, their tiles
// and palettes. Its picture is what it shows standing and facing south.
// Here that slot's sprite has nothing painted on it at first, which counts
// as empty, as in a game, and nothing stands in for south, so the figure
// has no picture until that sprite is drawn.
func TestAFigureIsPicturedStandingFacingSouth(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	withFigure(f, true)
	f.click("place:Figures", false)
	if !f.has("pane=pictures") {
		t.Fatal("figures show as pictures")
	}
	f.frame(ui.NewInput(image.Pt(0, 0)))
	for _, asked := range []ids.ULID{heroID, lanternID, eastID, lanternTileID, eastTileID, art.DefaultPaletteID()} {
		if !slices.Contains(f.requests.Subscribed, asked) {
			t.Fatalf("the browser asks for %s to draw the figure", asked)
		}
	}
	f.draw()
	if shown, ok := f.state.ShownSprite(f.ctx.Docs, heroID); ok {
		t.Fatalf("with nothing drawn for standing south, the figure has no picture: %s", shown)
	}
	if shown, ok := f.state.ShownSprite(f.ctx.Docs, eastID); !ok || shown != eastID {
		t.Fatalf("a sprite's picture is its own: %s %v", shown, ok)
	}
	tile, err := art.NewTile(24)
	if err != nil {
		t.Fatal(err)
	}
	palette, err := art.DefaultPalette()
	if err != nil {
		t.Fatal(err)
	}
	ramp := palette.Ramps()[0]
	if _, err := tile.Set(1, 1, art.Named(art.DefaultPaletteID(), ramp.ID, ramp.Shades[0].ID)); err != nil {
		t.Fatal(err)
	}
	f.docs().Put(lanternTileID, "Tile 1", &artplugin.TileDocument{Tile: tile})
	f.draw()
	if shown, ok := f.state.ShownSprite(f.ctx.Docs, heroID); !ok || shown != lanternID {
		t.Fatalf("drawn, the sprite for standing south pictures the figure: %s %v", shown, ok)
	}
}

// TestAnNPCsCardShowsItsFigure asks, for an NPC shown by a figure, for the
// sprites the figure is drawn from, so the NPC's card can show it.
func TestAnNPCsCardShowsItsFigure(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	withFigure(f, true)
	f.docs().Put(clerkID, "Ada Clerk", &npcplugin.Document{NPC: npc.NPC{Sprite: heroID}})
	f.click("place:NPCs", false)
	if !f.has("pane=cards") {
		t.Fatal("NPCs show as cards")
	}
	f.frame(ui.NewInput(image.Pt(0, 0)))
	for _, asked := range []ids.ULID{heroID, eastID, eastTileID} {
		if !slices.Contains(f.requests.Subscribed, asked) {
			t.Fatalf("the browser asks for %s to draw the NPC", asked)
		}
	}
	f.draw()
}
