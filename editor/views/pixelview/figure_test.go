package pixelview_test

import (
	"image"
	"slices"
	"testing"

	"github.com/bradhannah/berad-engine/editor/client"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame/frametest"
	"github.com/bradhannah/berad-engine/editor/views/pixelview"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

var (
	heroID     = frametest.ID(80)
	eastID     = frametest.ID(81)
	eastTileID = frametest.ID(82)
	rivalID    = frametest.ID(83)
)

func slotOf(action art.Action, facing art.Facing) art.Slot {
	return art.Slot{Action: action, Facing: facing}
}

// list adds documents to the project's list, as the orchestrator does when
// they are made, and tells the window.
func (f *fixture) list(entries ...project.Entry) {
	f.t.Helper()
	f.docs.View(project.IndexID(), func(document client.Document) {
		index, _ := document.Model.(*project.Index)
		*index = *project.NewIndex(append(index.Entries(), entries...))
	})
	f.docs.Touch(project.IndexID())
	f.state.Changed(client.Update{Event: &protocol.Event{Document: project.IndexID()}}, f.ctx)
	f.frame(ui.NewInput(image.Pt(0, 0)))
}

// withFigure gives the project a figure whose slots hold the sprites
// given, and tells the window.
func (f *fixture) withFigure(id ids.ULID, named string, slots map[art.Slot]ids.ULID) {
	f.t.Helper()
	figure := art.NewFigure()
	for slot, sprite := range slots {
		held, err := figure.With(slot, sprite)
		if err != nil {
			f.t.Fatal(err)
		}
		figure = held
	}
	f.docs.Put(id, named, &artplugin.FigureDocument{Figure: figure})
	f.list(project.Entry{ID: id, Name: named, Format: art.FigureFormatName})
}

// withHero gives the project the sprite Hero east, with a pixel painted,
// and the figure Hero: standing south is Lantern, the sprite the window
// draws, standing east is Hero east, and the rest are empty.
func (f *fixture) withHero() {
	f.t.Helper()
	tile, err := art.NewTile(tileSize)
	if err != nil {
		f.t.Fatal(err)
	}
	if _, err := tile.Set(1, 1, grey(1)); err != nil {
		f.t.Fatal(err)
	}
	f.docs.Put(eastTileID, "Tile 1", &artplugin.TileDocument{Tile: tile})
	f.docs.Put(eastID, "Hero east", &artplugin.SpriteDocument{Sprite: art.Sprite{Tile: eastTileID}})
	f.list(
		project.Entry{ID: eastTileID, Name: "Tile 1", Format: art.TileFormatName},
		project.Entry{ID: eastID, Name: "Hero east", Format: art.SpriteFormatName},
	)
	f.withFigure(heroID, "Hero", map[art.Slot]ids.ULID{
		slotOf(art.ActionStand, art.FacingSouth): spriteID, slotOf(art.ActionStand, art.FacingEast): eastID,
	})
	f.frame(ui.NewInput(image.Pt(0, 0)))
}

// opened is the last window the Pixel editor asked for.
func (f *fixture) opened() protocol.Open {
	f.t.Helper()
	if len(f.requests.Opened) == 0 {
		return protocol.Open{View: "", Target: ids.ULID{}, NewView: false, Item: ""}
	}

	return f.requests.Opened[len(f.requests.Opened)-1]
}

// TestASpriteInNoFigureShowsNothingNew: a sprite no figure holds has no
// board under its canvas and no Show the figure.
func TestASpriteInNoFigureShowsNothingNew(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	if _, found := f.state.Locate("figure-slot:stand:south", f.docs); found || !f.has("figure:") {
		t.Fatal("a sprite in no figure has no board")
	}
	if _, found := f.state.Locate("ui:show-figure", f.docs); found {
		t.Fatal("a sprite in no figure has no Show the figure")
	}
	if got := f.state.UsedBy(f.docs); !slices.Equal(got, []string{"Nothing uses this sprite yet."}) {
		t.Fatalf("Used by says %q", got)
	}
}

// TestASpritesFigureIsUnderTheCanvas: a sprite that sits in a figure shows
// the figure's slots under its canvas (increment 87). Used by names the
// figure and the slot, and Show the figure opens it. A click on a slot
// with another sprite goes to that sprite in a tab of its own; one on the
// slot the sprite itself sits in says so.
func TestASpritesFigureIsUnderTheCanvas(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.withHero()
	for _, state := range []string{"figure:Hero", "sits:stand:south", "slot:stand:east=Hero east", "slot:walk:west="} {
		if !f.has(state) {
			t.Fatalf("the board shows the figure the sprite sits in: %s", state)
		}
	}
	if f.has("sits:stand:east") || f.has("figure:") {
		t.Fatal("the sprite sits in standing south alone")
	}
	if got := f.state.UsedBy(f.docs); !slices.Equal(got, []string{"Hero · Stand · Facing south"}) {
		t.Fatalf("Used by names the figure and the slot: %q", got)
	}
	for _, want := range []ids.ULID{heroID, eastID, eastTileID} {
		if !slices.Contains(f.requests.Subscribed, want) {
			t.Fatalf("the window asks for the figure, its sprites and their tiles: %v", f.requests.Subscribed)
		}
	}
	f.click("figure-slot:stand:east")
	if got := f.opened(); got.View != pixelview.ViewName || got.Target != eastID {
		t.Fatalf("a click on a slot goes to its sprite: %+v", got)
	}
	asked := len(f.requests.Opened)
	f.click("figure-slot:stand:south")
	if want := "Stand · Facing south of Hero is the sprite drawn here"; f.status() != want ||
		len(f.requests.Opened) != asked {
		t.Fatalf("a click on the sprite's own slot says %q and opens nothing", f.status())
	}
	f.click("ui:show-figure")
	if got := f.opened(); got.View != "figure" || got.Target != heroID {
		t.Fatalf("Show the figure opens the figure: %+v", got)
	}
	if len(f.requests.Commands) != 0 {
		t.Fatalf("moving about changes nothing: %d commands", len(f.requests.Commands))
	}
}

// TestAnEmptySlotOffersANewSprite: a click on an empty slot of the board
// offers New sprite here, which makes a sprite named for the slot, puts it
// in the figure and opens it, all as one step of undo.
func TestAnEmptySlotOffersANewSprite(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.withHero()
	f.click("figure-slot:walk:west")
	if _, offered := f.state.Locate("menu:figure-new", f.docs); !offered || len(f.requests.Commands) != 0 {
		t.Fatal("a click on an empty slot offers New sprite here and makes nothing yet")
	}
	f.click("menu:figure-new")
	f.settle()
	if !f.has("slot:walk:west=Hero walk west") {
		t.Fatal("the slot holds the new sprite, named for it")
	}
	if want := "Made “Hero walk west” for Walk · Facing west"; f.status() != want {
		t.Fatalf("making it says %q", f.status())
	}
	var held art.Figure
	f.docs.View(heroID, func(document client.Document) {
		if figureDoc, ok := document.Model.(*artplugin.FigureDocument); ok {
			held = figureDoc.Figure
		}
	})
	made := held.Sprite(slotOf(art.ActionWalk, art.FacingWest))
	if got := f.opened(); made.IsZero() || got.View != pixelview.ViewName || got.Target != made {
		t.Fatalf("the new sprite opens in a tab of its own: %+v, made %s", got, made)
	}
	gestures := map[string]bool{}
	for _, command := range f.requests.Commands {
		gestures[command.Command.Gesture] = true
	}
	if len(f.requests.Commands) != 3 || len(gestures) != 1 {
		t.Fatalf("the tile, the sprite and the slot are one step of undo: %d commands in %d", len(f.requests.Commands),
			len(gestures))
	}
	if !f.has("sits:stand:south") || f.has("sits:walk:west") {
		t.Fatal("the window still draws the sprite it drew")
	}
}

// TestASpriteInTwoFiguresChoosesWhichToShow: a sprite that sits in two
// figures shows the first, lists both in its heading and in Used by, and
// shows the one chosen from the list.
func TestASpriteInTwoFiguresChoosesWhichToShow(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.withHero()
	if _, listed := f.state.Locate("ui:which-figure", f.docs); listed {
		t.Fatal("a sprite in one figure has no list of figures")
	}
	f.withFigure(rivalID, "Rival", map[art.Slot]ids.ULID{slotOf(art.ActionWalk, art.FacingNorth): spriteID})
	f.frame(ui.NewInput(image.Pt(0, 0)))
	if !f.has("figure:Hero") || !f.has("sits:stand:south") {
		t.Fatal("the board shows the first figure until another is chosen")
	}
	want := []string{"Hero · Stand · Facing south", "Rival · Walk · Facing north"}
	if got := f.state.UsedBy(f.docs); !slices.Equal(got, want) {
		t.Fatalf("Used by names both figures: %q", got)
	}
	f.click("ui:which-figure")
	f.click("menu:figure-of:" + rivalID.String())
	f.frame(ui.NewInput(image.Pt(0, 0)))
	if !f.has("figure:Rival") || !f.has("sits:walk:north") || f.has("sits:stand:south") {
		t.Fatal("the board shows the figure chosen")
	}
	f.click("ui:show-figure")
	if got := f.opened(); got.View != "figure" || got.Target != rivalID {
		t.Fatalf("Show the figure opens the figure shown: %+v", got)
	}
}

// TestTheFiguresBoardFitsTheStrip: in a wide window the board is at the
// right of the strip's first line, and in a narrow one under the strip's
// own controls; either way the canvas ends above it.
func TestTheFiguresBoardFitsTheStrip(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.withHero()
	modes, slot := f.at("ui:tiles-ground"), f.at("figure-slot:stand:south")
	if slot.X <= modes.X || slot.Y > modes.Y+ui.ButtonH+ui.LineHeight+ui.Inset {
		t.Fatalf("in a wide window the board is beside the strip's first line: slot %v, buttons %v", slot, modes)
	}
	f.resize(image.Pt(800, 555))
	modes, slot = f.at("ui:tiles-ground"), f.at("figure-slot:stand:south")
	if slot.Y <= modes.Y+ui.ButtonH {
		t.Fatalf("in a narrow window the board is under the strip's controls: slot %v, buttons %v", slot, modes)
	}
	if walk := f.at("figure-slot:walk:east"); walk.Y >= 555 || walk.X >= 800 {
		t.Fatalf("every slot is inside the narrow window: %v", walk)
	}
}

// TestTheTileIsFittedAgainWhenTheBoardComes: the board makes the strip
// higher and the canvas shorter, so a tile fitted before its figure
// arrived is fitted again, and still shows whole.
func TestTheTileIsFittedAgainWhenTheBoardComes(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.resize(image.Pt(800, 555))
	before := f.state.Zoom()
	f.withHero()
	f.frame(ui.NewInput(image.Pt(0, 0)))
	if after := f.state.Zoom(); after == 0 || after >= before {
		t.Fatalf("the tile was fitted at %d and, with the board under it, is at %d", before, after)
	}
}

// TestASlotSaysWhatAClickDoes: the tip of a slot of the board names what it
// holds and what a click on it does. A slot whose sprite was deleted says
// so, and a click on it goes nowhere.
func TestASlotSaysWhatAClickDoes(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.withHero()
	gone := frametest.ID(84)
	f.docs.View(heroID, func(document client.Document) {
		figureDoc, _ := document.Model.(*artplugin.FigureDocument)
		held, err := figureDoc.Figure.With(slotOf(art.ActionWalk, art.FacingSouth), gone)
		if err != nil {
			t.Fatal(err)
		}
		figureDoc.Figure = held
	})
	f.docs.Touch(heroID)
	f.frame(ui.NewInput(image.Pt(0, 0)))
	for slot, want := range map[string]string{
		"stand:south": "Stand · Facing south: the sprite drawn here",
		"stand:east":  "Stand · Facing east: “Hero east”. Click to go to it.",
		"stand:west":  "Stand · Facing west is empty and shows Stand · Facing east, flipped. Click for a new sprite.",
		"walk:south":  "Walk · Facing south: its sprite was deleted. Show the figure to choose another.",
	} {
		if got := f.state.SlotTip(f.docs, f.at("figure-slot:"+slot)); got != want {
			t.Fatalf("the tip of %s says %q, not %q", slot, got, want)
		}
	}
	f.click("figure-slot:walk:south")
	if want := "The sprite in Walk · Facing south was deleted. Show the figure to choose another."; f.status() != want ||
		len(f.requests.Opened) != 0 {
		t.Fatalf("a click on a slot whose sprite was deleted says %q and opens nothing", f.status())
	}
	f.click("figure-slot:walk:west")
	if got := f.state.SlotTip(f.docs, f.at("figure-slot:stand:east")); got != "" {
		t.Fatalf("while the menu is open no tip shows: %q", got)
	}
}
