package mapview_test

import (
	"fmt"
	"image"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/bradhannah/berad-engine/editor/client"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/ui/pen"
	"github.com/bradhannah/berad-engine/editor/views/frame/frametest"
	"github.com/bradhannah/berad-engine/editor/views/mapview"
	"github.com/bradhannah/berad-engine/engine/ids"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// shows puts a floor in the place of the fixture's ground floor.
func (f *fixture) shows(ground *tilefloor.Document) {
	f.t.Helper()
	f.docs.Put(groundID, "Ground", ground)
	changed := groundID
	f.state.Changed(client.Update{Snapshot: &changed}, f.ctx)
	f.draw()
}

// oldPond is the fixture's floor with a pond of water three cells square,
// from 8,7 to 10,9, painted on Ground 1 in the grass's place: as water
// painted before a floor had layers lies.
func oldPond(t *testing.T) *tilefloor.Document {
	t.Helper()
	ground := groundFloor(t)
	for col := 8; col <= 10; col++ {
		for row := 7; row <= 9; row++ {
			if _, err := ground.Floor.SetOn(floor.LayerGround, col, row, "water"); err != nil {
				t.Fatal(err)
			}
		}
	}

	return ground
}

// cards lays the inspector out and returns its lines for the cells
// selected: how many, then each layer's card, top first.
func (f *fixture) cards() []string {
	f.draw()

	return f.state.CardLines()
}

// carryOut carries out the paints asked for from the one numbered, as the
// orchestrator would: each is applied to the fixture's floor and answered.
// It returns them.
func (f *fixture) carryOut(from int) []frametest.Command {
	f.t.Helper()
	asked := f.requests.Of(tilefloor.PaintEdit)[from:]
	for _, command := range asked {
		var args tilefloor.PaintArgs
		if err := command.Decode(&args); err != nil {
			f.t.Fatal(err)
		}
		f.apply(groundID, tilefloor.Paint{}, args)
		command.Succeed(ids.ULID{})
	}

	return asked
}

// TestSelectSelectsCells clicks a cell with nothing on it to select, and
// drags a box from one, with Select: the cell, and the cells of the box,
// are selected, and the status bar says how many. A box holds cells and not
// the walls among them. A click on a thing still selects the thing, and a
// click on a wall its run; and nothing of this changes the project.
func TestSelectSelectsCells(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("S")
	f.click("cell:9,2")
	if got := f.status(); !f.has("cells=1") || !f.has("cells-box=9,2:9,2") || !f.has("selected:cells:9,2") ||
		got != "Selected 1 cell" {
		t.Fatalf("a click on a cell with nothing to select selects that cell: %q", got)
	}
	f.drag("cell:1,1", "cell:8,7")
	if got := f.status(); !f.has("cells=56") || !f.has("cells-box=1,1:8,7") || len(f.state.Selected()) != 0 ||
		got != "Selected 56 cells" {
		t.Fatalf("a box selects its cells, and not the walls among them: %q", got)
	}
	if f.has("selected:cells:9,2") || !f.has("selected:cells:8,7") || !f.has("selected:cells:4,4") ||
		f.has("selected:cells:9,7") || f.has("selected:anchor:4,4") {
		t.Fatal("the cells of the box are the ones selected, and the anchor among them is not")
	}
	f.drag("cell:10,9", "cell:8,7")
	if !f.has("cells=9") || !f.has("cells-box=8,7:10,9") {
		t.Fatal("a box dragged up and to the left selects the same cells")
	}
	f.click("cell:4,4")
	if !f.has("selected:anchor:4,4") || !f.has("cells=0") {
		t.Fatal("a click on a thing still selects the thing, and lets the cells go")
	}
	f.click("cell:9,2")
	if !f.has("cells=1") || f.has("selected:anchor:4,4") || !f.state.SelectedAnchor().IsZero() {
		t.Fatal("a click on a cell selects it and lets the anchor go")
	}
	f.click("cell:2,4")
	if len(f.state.Selected()) == 0 || !f.has("cells=0") {
		t.Fatal("a click on a wall still selects its run, and lets the cells go")
	}
	f.drag("cell:8,7", "cell:10,9")
	if len(f.state.Selected()) != 0 || !f.has("cells=9") {
		t.Fatal("a box lets the walls go")
	}
	f.keys("Escape")
	if !f.has("selected:none") || !f.has("cells=0") {
		t.Fatal("Escape selects nothing")
	}
	if got := len(f.requests.Commands); got != 0 {
		t.Fatalf("selecting changed the project: %d commands", got)
	}
}

// TestCellsAreNeverSelectedWithAThing selects cells and then a thing, each
// way a thing is selected: by a click, from the menu that asks which of
// several, and by adding an anchor from the right-click menu. Each lets the
// cells go, and cells let the thing go.
func TestCellsAreNeverSelectedWithAThing(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	crowded(f)
	f.keys("S")
	f.drag("cell:8,7", "cell:10,9")
	f.click("cell:9,8")
	if !f.has("selected:npc:9,8") || !f.has("cells=0") {
		t.Fatal("a click on an NPC among the cells selects it, and lets the cells go")
	}
	f.drag("cell:8,7", "cell:10,9")
	if f.has("selected:npc:9,8") || !f.has("cells=9") {
		t.Fatal("a box lets the NPC go")
	}
	f.click("cell:10,3")
	if got := f.menu(); got != "select:anchor, select:portal, select:sound" || !f.has("cells=9") {
		t.Fatalf("a cell that holds several asks which, and the cells stay until one is chosen: %s", got)
	}
	f.click("menu:select:portal")
	if !f.has("selected:portal:10,3") || !f.has("cells=0") {
		t.Fatal("the portal chosen is selected, and the cells are let go")
	}
	f.drag("cell:8,7", "cell:10,9")
	f.rightClick("cell:8,9")
	f.click("menu:add-anchor")
	added := f.requests.Of(tilefloor.AddAnchorEdit)
	if len(added) != 1 || !f.has("cells=9") {
		t.Fatalf("the menu adds an anchor, and the cells stay until it is added: %d", len(added))
	}
	added[0].Succeed(frametest.ID(90))
	if f.state.SelectedAnchor() != frametest.ID(90) || !f.has("cells=0") {
		t.Fatal("the anchor added is selected, and the cells are let go")
	}
}

// TestCellsStayWhileTheToolChanges selects cells and takes other tools and
// layers in hand: the cells stay selected, with their cards, as a thing
// stays selected. Under the list of layers, a line says how cells are
// selected while Select is in hand, and only then. Another floor lets them
// go.
func TestCellsStayWhileTheToolChanges(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	if rect, _ := f.state.SelectHint(); !rect.Empty() {
		t.Fatal("the line is not there until Select is in hand")
	}
	f.keys("S")
	f.draw()
	rect, lines := f.state.SelectHint()
	if rect.Empty() || strings.Join(lines, " ") != "Click a cell, or drag a box round several." {
		t.Fatalf("with Select in hand the list says how cells are selected: %q at %v", lines, rect)
	}
	lists, _, _ := f.state.LeftParts()
	if edit := f.at("ui:edit-layers"); rect.Min.Y <= edit.Y || !rect.In(lists) {
		t.Fatalf("the line is under Edit layers…, in the left panel's lists: %v under %v in %v", rect, edit, lists)
	}
	f.drag("cell:8,7", "cell:10,9")
	for _, key := range []string{"E", "R", "]", "[", "S"} {
		f.keys(key)
		if !f.has("cells=9") || f.cards()[0] != "9 cells selected" {
			t.Fatalf("the cells stay selected when %s is pressed: %q", key, f.cards())
		}
	}
	f.press("layer:ground-2", false)
	f.draw()
	if rect, _ := f.state.SelectHint(); !rect.Empty() || !f.has("cells=9") || f.state.Tool() != mapview.ToolPaint {
		t.Fatal("a layer taken in hand keeps the cells, and the line goes with Select")
	}
	f.keys("PageUp")
	if f.state.Floor() != upperID || !f.has("cells=0") || f.cards() != nil {
		t.Fatalf("another floor lets the cells go: %q", f.cards())
	}
}

// TestAnUnsavedNameIsAskedAboutBeforeCellsAreSelected types an anchor's
// name and then clicks a cell, and drags a box, with Select: the question
// about the unsaved name comes first, and after Cancel the anchor is still
// selected and no cell is, since the press that was asked about is over.
func TestAnUnsavedNameIsAskedAboutBeforeCellsAreSelected(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("S")
	f.click("cell:4,4")
	f.click("ui:anchor-name")
	f.typed(" two")
	f.keys("Escape")
	f.keys("S")
	f.click("cell:9,8")
	f.click("ui:cancel")
	f.keys()
	if f.state.SelectedAnchor() != deskID || f.state.Unsaved(f.ctx.Docs) != 1 || !f.has("cells=0") {
		t.Fatal("Cancel keeps the anchor selected with its unsaved name, and selects no cell")
	}
	f.frame(pointer(f.at("cell:8,7"), true, true, false))
	if got := f.state.Drag(); got != "" {
		t.Fatalf("the press that is asked about leaves no box being dragged under the question: %q", got)
	}
	f.click("ui:cancel")
	f.frame(pointer(f.at("cell:10,9"), false, true, false))
	f.frame(pointer(f.at("cell:10,9"), false, false, true))
	if f.state.SelectedAnchor() != deskID || !f.has("cells=0") {
		t.Fatal("a box whose press was asked about selects nothing once the question is answered")
	}
	f.frame(pointer(f.at("cell:9,8"), true, false, true))
	f.click("ui:cancel")
	f.keys()
	if f.state.SelectedAnchor() != deskID || !f.has("cells=0") || f.state.Unsaved(f.ctx.Docs) != 1 {
		t.Fatal("nor does a press let go in the frame it was made in, as an input script may send one")
	}
	crowded(f)
	f.frame(pointer(f.at("cell:9,8"), true, true, false))
	if got := f.state.Drag(); got != "" || f.state.SelectedAnchor() != deskID {
		t.Fatalf("a press on another thing that is asked about leaves no move being dragged under the question: %q", got)
	}
}

// TestCellsThatLeaveTheFloorLeaveTheSelection makes the floor smaller
// under cells that are selected, as an undo or another window may: the
// cells that are gone leave the selection, and when none is left nothing is
// selected. A narrowed selection loses them the same way.
func TestCellsThatLeaveTheFloorLeaveTheSelection(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.shows(oldPond(t))
	f.keys("S")
	f.drag("cell:8,6", "cell:11,9")
	if got := f.cards(); !f.has("cells=16") || got[4] != "Ground 1: Water in 9, Grass in 7 [fill,clear,move,those]" {
		t.Fatalf("the box holds the pond and the grass beside it: %q", got)
	}
	smaller := func(cols, rows int) *tilefloor.Document {
		t.Helper()
		ground := oldPond(t)
		bounds := ground.Floor.Bounds()
		bounds.Max = bounds.Min.Add(image.Pt(cols, rows))
		if _, err := ground.Floor.Resize(bounds, ""); err != nil {
			t.Fatal(err)
		}

		return ground
	}
	f.shows(smaller(10, 10))
	if got := f.cards(); !f.has("cells=8") || !f.has("cells-box=8,6:9,9") ||
		got[0] != "8 cells selected" || got[4] != "Ground 1: Water in 6, Grass in 2 [fill,clear,move,those]" {
		t.Fatalf("the cells that left the floor left the selection: %q", got)
	}
	f.click("ui:those:ground")
	f.click("menu:those:ground:water")
	if !f.has("cells=6") || !f.has("cells-narrowed=ground") {
		t.Fatalf("narrowed to the water: %q", f.status())
	}
	f.shows(smaller(9, 10))
	if got := f.cards(); !f.has("cells=3") || f.has("selected:cells:9,7") || !f.has("selected:cells:8,7") ||
		got[0] != "3 cells selected" {
		t.Fatalf("a narrowed selection loses the cells that left the floor: %q", got)
	}
	f.shows(smaller(8, 10))
	if got := f.cards(); !f.has("cells=0") || !f.has("selected:none") || got != nil {
		t.Fatalf("with no cell left nothing is selected: %q", got)
	}
}

// TestABoxOfTooManyCellsIsRefused selects, on a floor larger than can be
// selected at once, as many cells as can be, and then one row more: that is
// refused whole, and says how many it holds and how many can be selected.
// The boxes are made without the press that begins a drag, which lets go of
// what is selected, so the first box is still selected after the second.
func TestABoxOfTooManyCellsIsRefused(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	wide, err := tilefloor.NewDocument(256, 300, "grass")
	if err != nil {
		t.Fatal(err)
	}
	f.shows(wide)
	f.keys("S")
	f.state.SelectBox(f.ctx, image.Pt(0, 0), image.Pt(255, 255))
	if got := f.cards(); !f.has("cells=65536") || f.status() != "Selected 65536 cells" ||
		!slices.Equal(got[3:], []string{"Ground 2: nothing [fill]", "Ground 1: Grass in 65536 [fill,clear,move]"}) {
		t.Fatalf("as many cells as can be selected at once are selected and counted: %q %q", f.status(), got)
	}
	f.state.SelectBox(f.ctx, image.Pt(0, 0), image.Pt(255, 256))
	if got := f.status(); !f.has("cells=65536") || !f.has("cells-box=0,0:255,255") ||
		got != "Refused: That box holds 65792 cells. At most 65536 are selected at once" {
		t.Fatalf("a larger box is refused whole and says why: %q", got)
	}
}

// everything is the fixture's floor holding something of every kind a
// layer holds, with Ada Clerk in the project: stairs in the room at 6,5; a
// small pickup in the doorway at 4,6 and at 9,2; an anchor, Bench, at 10,3
// with a medium pickup lying on its cell; Ada Clerk at 9,8 and again on the
// Desk anchor's cell, 4,4; water on Ground 2 from 8,8 to 11,8; and road on
// Ground 1 at 0,0 and 1,0. So five cells hold a thing: two of them hold two.
func everything(t *testing.T, f *fixture) *tilefloor.Document {
	t.Helper()
	withClerk(f)
	ground := groundFloor(t)
	set := func(_ string, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	set(ground.Floor.SetTop(6, 5, "stairs.up"))
	set(ground.Floor.SetPickup(4, 6, "pickup.small"))
	set(ground.Floor.SetPickup(9, 2, "pickup.small"))
	set(ground.Floor.SetPickup(10, 3, "pickup.medium"))
	set(ground.Floor.SetOn(floor.LayerGround, 0, 0, "road"))
	set(ground.Floor.SetOn(floor.LayerGround, 1, 0, "road"))
	for col := 8; col <= 11; col++ {
		set(ground.Floor.SetOn(groundTwo, col, 8, "water"))
	}
	for _, err := range []error{
		ground.Floor.InsertPlacement(0, floor.Placement{ID: placedID, NPC: clerkID, Col: 9, Row: 8}),
		ground.Floor.InsertPlacement(1, floor.Placement{ID: frametest.ID(71), NPC: clerkID, Col: 4, Row: 4}),
		ground.Floor.InsertAnchor(1, floor.Anchor{ID: frametest.ID(80), Name: "Bench", Col: 10, Row: 3}),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}

	return ground
}

// TestTheCardsSayWhatEachLayerHolds selects cells of a floor that holds
// something of every kind and reads the inspector: how many cells, and a
// card for each of the project's layers, top first, that counts each kind
// the layer holds in them, the most first, and counts the kinds past three
// together. An NPC and an anchor count among what Things holds, a cell that
// holds both once; a door and stairs among what Walls and doors holds. One
// cell names what it holds in place of counting. Each card shows the
// buttons that have something to do.
func TestTheCardsSayWhatEachLayerHolds(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.shows(everything(t, f))
	f.keys("S")
	for _, each := range []struct {
		from, to string
		want     []string
	}{
		{"0,0", "11,9", []string{
			"120 cells selected",
			"Things: Anchor in 2, NPC in 2, Small pickup in 2 and 1 more kind [fill,clear,those]",
			"Walls and doors: Wall family A in 17, Door in 1, Stairs up in 1 [fill,clear,those]",
			"Ground 2: Water in 4 [fill,clear,move,those]",
			"Ground 1: Grass in 118, Road in 2 [fill,clear,move,those]",
		}},
		{"8,7", "11,9", []string{
			"12 cells selected",
			"Things: NPC in 1 [fill,clear,those]",
			"Walls and doors: nothing [fill]",
			"Ground 2: Water in 4 [fill,clear,move,those]",
			"Ground 1: Grass in 12 [fill,clear,move]",
		}},
		{"8,8", "11,8", []string{
			"4 cells selected",
			"Things: NPC in 1 [fill,clear,those]",
			"Walls and doors: nothing [fill]",
			"Ground 2: Water in 4 [fill,clear,move]",
			"Ground 1: Grass in 4 [fill,clear,move]",
		}},
		{"9,2", "9,2", []string{
			"1 cell selected",
			"Things: Small pickup [fill,clear]",
			"Walls and doors: nothing [fill]",
			"Ground 2: nothing [fill]",
			"Ground 1: Grass [fill,clear,move]",
		}},
		{"3,3", "5,3", []string{
			"3 cells selected",
			"Things: nothing [fill]",
			"Walls and doors: nothing [fill]",
			"Ground 2: nothing [fill]",
			"Ground 1: Grass in 3 [fill,clear,move]",
		}},
	} {
		f.drag("cell:"+each.from, "cell:"+each.to)
		if got := f.cards(); !slices.Equal(got, each.want) {
			t.Errorf("from %s to %s the cards say\n%q\nwant\n%q", each.from, each.to, got, each.want)
		}
	}
	for state, why := range map[string]string{
		"cells-hold=ground:Grass in 3":   "a card is read by its layer's ID",
		"cells-hold=Ground 1:Grass in 3": "and by its layer's name",
		"card=ground:fill,clear,move":    "its buttons are listed",
		"card=things:fill":               "and those of a layer that holds nothing in the cells",
	} {
		if !f.has(state) {
			t.Errorf("%s: %s", why, state)
		}
	}
	if f.has("cells-hold=ground:Grass in 4") || f.has("card=things:fill,clear") || f.has("card-hidden=ground") {
		t.Error("a card's states say only what the card says")
	}
}

// TestACellNamesWhatItHolds hides the things, so that a click where an NPC
// stands on an anchor selects the cell: its card for Things names both, as
// the lines under the pointer do, and says the layer is hidden.
func TestACellNamesWhatItHolds(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.shows(everything(t, f))
	f.click("eye:things")
	f.keys("S")
	f.click("cell:4,4")
	want := []string{
		"1 cell selected", "Things (hidden): Ada Clerk, Desk [fill,clear]", "Walls and doors: nothing [fill]",
		"Ground 2: nothing [fill]", "Ground 1: Grass [fill,clear,move]",
	}
	if got := f.cards(); !slices.Equal(got, want) || !f.has("card-hidden=things") || f.has("card-hidden=top") {
		t.Fatalf("the cell's cards name what it holds:\n%q\nwant\n%q", got, want)
	}
}

// TestTheCardsFollowTheFloorAndTheLayers changes the floor and the
// project's layers under cells that are selected, as another window may:
// the cards count the floor as it now is, and there is a card for each
// layer the project now has, in its order and under its name.
func TestTheCardsFollowTheFloorAndTheLayers(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	layers := &tilefloor.LayersDocument{Layers: floor.StartingLayers()}
	f.docs.Put(floor.LayersID(), floor.LayersName, layers)
	f.shows(oldPond(t))
	f.keys("S")
	f.drag("cell:8,6", "cell:11,9")
	if got := f.cards(); got[4] != "Ground 1: Water in 9, Grass in 7 [fill,clear,move,those]" {
		t.Fatalf("the box holds the pond and the grass beside it: %q", got)
	}
	f.apply(groundID, tilefloor.Paint{}, tilefloor.PaintArgs{Cells: []tilefloor.Cell{
		{Col: 8, Row: 6, Layer: floor.LayerGround, Tile: "road"}, {Col: 9, Row: 6, Layer: groundTwo, Tile: "floor"},
		{Col: 8, Row: 7, Layer: floor.LayerGround, Tile: ""}, {Col: 0, Row: 0, Layer: floor.LayerGround, Tile: "road"},
	}})
	want := []string{
		"16 cells selected", "Things: nothing [fill]", "Walls and doors: nothing [fill]",
		"Ground 2: Floor in 1 [fill,clear,move,those]",
		"Ground 1: Water in 8, Grass in 6, Road in 1 [fill,clear,move,those]",
	}
	if got := f.cards(); !slices.Equal(got, want) {
		t.Fatalf("the cards count the floor as it now is:\n%q\nwant\n%q", got, want)
	}
	set := func(next floor.Layers, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		layers.Layers = next
	}
	set(layers.Layers.Renamed(floor.SecondGround, "Water"))
	added, made, err := layers.Layers.Added(floor.LayerGround)
	set(added, err)
	set(layers.Layers.Moved(floor.LayerGround, -1))
	want = []string{
		"16 cells selected", "Things: nothing [fill]", "Walls and doors: nothing [fill]",
		"Water: Floor in 1 [fill,clear,move,those]",
		"Ground 1: Water in 8, Grass in 6, Road in 1 [fill,clear,move,those]",
		made.Name + ": nothing [fill]",
	}
	if got := f.cards(); !slices.Equal(got, want) || made.Name != "Ground 3" {
		t.Fatalf("there is a card for each layer the project now has, in its order:\n%q\nwant\n%q", got, want)
	}
	f.click("ui:move:ground")
	if got := f.menu(); got != "move:ground:ground-2, move:ground:"+made.ID {
		t.Fatalf("Move to… offers the other ground layers, top first: %s", got)
	}
}

// TestTheCardsFitTheInspector lays the cards out for a floor that holds
// something of every kind, at the fixture's size and in a small window,
// and with a layer whose name is longer than a card: each card lies in the
// inspector's width, apart from the others, with its name and its buttons
// inside it and apart; what a layer holds goes under its name where it does
// not fit beside it; and the notes follow the last card. Where the cards
// need more height than the inspector has they scroll, and a button
// scrolled away is brought into view to be pressed.
func TestTheCardsFitTheInspector(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	layers := &tilefloor.LayersDocument{Layers: floor.StartingLayers()}
	f.docs.Put(floor.LayersID(), floor.LayersName, layers)
	f.shows(everything(t, f))
	f.keys("S")
	f.drag("cell:0,0", "cell:11,9")
	apart := func(why string, size image.Point) {
		t.Helper()
		f.state.Draw(pen.Layer(nil, image.Rectangle{Min: image.Pt(0, 0), Max: size}), f.ctx.Docs)
		body, offset, _, _ := f.state.InspectorParts(f.ctx.Docs)
		cards, inside := f.state.CardParts()
		end, notes := f.state.CardsEnd()
		if len(cards) != len(layers.Layers.Listed) || len(notes) < 2 {
			t.Fatalf("%s: %d cards and %d lines of notes for %d layers", why, len(cards), len(notes), len(layers.Layers.Listed))
		}
		column := image.Rect(body.Min.X, body.Min.Y-offset, body.Max.X, end)
		if wrong := frametest.Apart(column, cards...); wrong != "" {
			t.Fatalf("%s: %s", why, wrong)
		}
		for place, card := range cards {
			if wrong := frametest.Apart(card.Rect, inside[place]...); wrong != "" {
				t.Fatalf("%s: in the card of %s: %s", why, card.Name, wrong)
			}
			if card.Rect.Min.X < body.Min.X || card.Rect.Max.X > size.X {
				t.Fatalf("%s: the card of %s is as wide as the inspector lets it be: %v", why, card.Name, card.Rect)
			}
		}
		if last := cards[len(cards)-1].Rect.Max.Y; end <= last {
			t.Fatalf("%s: the notes follow the last card: they end at %d and it at %d", why, end, last)
		}
	}
	apart("at the fixture's size", image.Pt(1200, 800))
	long := strings.TrimSpace(strings.Repeat("A very long name for a layer ", 6))
	renamed, err := layers.Layers.Renamed(floor.SecondGround, long)
	if err != nil {
		t.Fatal(err)
	}
	layers.Layers = renamed
	apart("with a name longer than a card", image.Pt(1200, 800))
	f.click("eye:" + floor.SecondGround)
	f.click("eye:" + floor.LayerThings)
	if f.cards(); !f.has("card-hidden="+floor.SecondGround) || !f.has("card-hidden=things") {
		t.Fatal("the two cards say their layers are hidden")
	}
	apart("with that layer and another hidden", image.Pt(1200, 800))
	f.click("eye:" + floor.SecondGround)
	f.click("eye:" + floor.LayerThings)
	for range floor.MaxGroundLayers - 2 {
		added, _, err := layers.Layers.Added(floor.LayerGround)
		if err != nil {
			t.Fatal(err)
		}
		layers.Layers = added
	}
	f.ctx.Size = image.Pt(800, 555)
	f.keys()
	apart("in a small window, with every layer a project may have", image.Pt(800, 555))
	body, _, most, _ := f.state.InspectorParts(f.ctx.Docs)
	if most == 0 {
		t.Fatal("sixteen cards need more height than a small window's inspector has")
	}
	if at := f.at("ui:fill:ground"); !at.In(body) {
		t.Fatalf("the last card's button is scrolled into view to be pressed: %v in %v", at, body)
	}
	f.click("ui:fill:ground")
	if got := f.menu(); !strings.HasPrefix(got, "fill:ground:grass") {
		t.Fatalf("and pressed there, it asks what to fill with: %q", got)
	}
}

// cellsOf decodes the cells one paint command holds.
func cellsOf(t *testing.T, command frametest.Command) []tilefloor.Cell {
	t.Helper()
	var args tilefloor.PaintArgs
	if err := command.Decode(&args); err != nil {
		t.Fatal(err)
	}

	return args.Cells
}

// TestFillPaintsALayerInTheCells presses Fill… on a card: a menu under the
// button offers that layer's paints, and nothing changes until one is
// chosen. The paint chosen goes on that layer in every cell selected that
// does not hold it already, as one command with a gesture of its own, so it
// is one step of undo, and says what it painted. The paint in hand and the
// cells selected are left as they were. A second press is a second step.
// The layer of things offers its pickups, and the layer of walls its walls,
// doors and stairs.
func TestFillPaintsALayerInTheCells(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.shows(oldPond(t))
	f.press("layer:ground", false)
	f.keys("3")
	f.keys("S")
	f.drag("cell:8,6", "cell:11,9")
	f.click("ui:fill:ground")
	if got := f.menu(); got != "fill:ground:grass, fill:ground:floor, fill:ground:road, fill:ground:water" ||
		len(f.requests.Commands) != 0 {
		t.Fatalf("Fill… offers the paints of its layer, and changes nothing yet: %s", got)
	}
	f.click("menu:fill:ground:grass")
	asked := f.requests.Of(tilefloor.PaintEdit)
	if len(asked) != 1 || len(f.requests.Commands) != 1 {
		t.Fatalf("a fill is one command: %d", len(f.requests.Commands))
	}
	filled := cellsOf(t, asked[0])
	if len(filled) != 9 || filled[0] != (tilefloor.Cell{Col: 8, Row: 7, Layer: floor.LayerGround, Tile: "grass"}) ||
		filled[8] != (tilefloor.Cell{Col: 10, Row: 9, Layer: floor.LayerGround, Tile: "grass"}) {
		t.Fatalf("the grass goes where the layer does not hold it already, in reading order: %+v", filled)
	}
	first := asked[0].Command
	if first.Says != "Painted 9 cells of Grass on Ground 1 of Ground" || first.Gesture == "" || first.Document != groundID {
		t.Fatalf("it says what it painted, as a step of its own: %q %q", first.Says, first.Gesture)
	}
	if !f.has("paint-of=ground:Road") || !f.has("cells=16") || f.state.Tool() != mapview.ToolSelect {
		t.Fatal("the paint in hand, the tool and the cells selected are left as they were")
	}
	f.carryOut(0)
	if got := f.cards(); got[4] != "Ground 1: Grass in 16 [fill,clear,move]" {
		t.Fatalf("the card counts what the layer now holds: %q", got)
	}
	f.click("ui:fill:ground")
	f.click("menu:fill:ground:grass")
	if got := f.status(); got != "Refused: Ground 1 already holds Grass in all of those cells" ||
		len(f.requests.Commands) != 1 {
		t.Fatalf("a fill that would change nothing says so: %q", got)
	}
	f.click("ui:fill:ground-2")
	f.click("menu:fill:ground-2:water")
	asked = f.requests.Of(tilefloor.PaintEdit)
	if len(asked) != 2 || len(cellsOf(t, asked[1])) != 16 || asked[1].Command.Gesture == first.Gesture ||
		asked[1].Command.Says != "Painted 16 cells of Water on Ground 2 of Ground" {
		t.Fatalf("a second press is a second step, on its own layer: %q", asked[len(asked)-1].Command.Says)
	}
	f.carryOut(1)
	f.click("ui:fill:things")
	if got := f.menu(); got != "fill:things:pickup.small, fill:things:pickup.medium" ||
		!slices.Equal(f.state.MenuLabels(), []string{"Small pickup", "Medium pickup"}) {
		t.Fatalf("the layer of things offers its pickups, which lie by cell: %s", got)
	}
	f.click("menu:fill:things:pickup.medium")
	f.carryOut(2)
	f.click("ui:fill:top")
	if got := f.menu(); got != "fill:top:wall, fill:top:wall.a, fill:top:wall.b, fill:top:wall.c, fill:top:door, "+
		"fill:top:stairs.up, fill:top:stairs.down" {
		t.Fatalf("the layer of walls offers its walls, doors and stairs: %s", got)
	}
	f.click("menu:fill:top:wall.b")
	asked = f.requests.Of(tilefloor.PaintEdit)
	walls := cellsOf(t, asked[3])
	if len(asked) != 4 || len(walls) != 16 || walls[0].Layer != floor.LayerTop || walls[0].Tile != "wall.b" ||
		asked[2].Command.Says != "Painted 16 cells of Medium pickup on Ground" ||
		asked[3].Command.Says != "Painted 16 cells of Wall family B on Ground" {
		t.Fatalf("each fill goes on its own layer: %q, %q", asked[2].Command.Says, asked[3].Command.Says)
	}
	f.carryOut(3)
	want := []string{
		"16 cells selected", "Things: Medium pickup in 16 [fill,clear]", "Walls and doors: Wall family B in 16 [fill,clear,those]",
		"Ground 2: Water in 16 [fill,clear,move]", "Ground 1: Grass in 16 [fill,clear,move]",
	}
	if got := f.cards(); !slices.Equal(got, want) {
		t.Fatalf("after the four fills the cards say\n%q\nwant\n%q", got, want)
	}
}

// TestAGroundFilledUnderAWallSaysSo fills a ground layer across the room:
// the sentence counts the cells that went under a wall or a door, where a
// ground of its own does not show (increment 68).
func TestAGroundFilledUnderAWallSaysSo(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("S")
	f.drag("cell:1,1", "cell:8,7")
	f.click("ui:fill:ground")
	f.click("menu:fill:ground:road")
	asked := f.requests.Of(tilefloor.PaintEdit)
	if len(asked) != 1 || asked[0].Command.Says != "Painted 56 cells of Road on Ground 1 of Ground · 18 hidden under a wall" {
		t.Fatalf("the fill says how much of it does not show: %q", asked[len(asked)-1].Command.Says)
	}
}

// TestClearRubsALayerOutInTheCells presses Clear on a card: at once, with
// no menu, the layer is rubbed out in every cell selected that holds
// something on it, as one command, and nothing of another layer goes. On
// the layer of things that is its pickups: an NPC and an anchor stay, and
// where the cells hold only those it says how they are removed. On the
// layer of walls a door and stairs go with the walls.
func TestClearRubsALayerOutInTheCells(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.shows(everything(t, f))
	f.keys("S")
	f.drag("cell:8,7", "cell:11,9")
	f.click("ui:clear:ground-2")
	asked := f.requests.Of(tilefloor.PaintEdit)
	if len(asked) != 1 || f.state.MenuItems() != nil {
		t.Fatalf("Clear acts at once, as one command: %d, menu %q", len(asked), f.menu())
	}
	want := []tilefloor.Cell{
		{Col: 8, Row: 8, Layer: groundTwo, Tile: ""}, {Col: 9, Row: 8, Layer: groundTwo, Tile: ""},
		{Col: 10, Row: 8, Layer: groundTwo, Tile: ""}, {Col: 11, Row: 8, Layer: groundTwo, Tile: ""},
	}
	if got := cellsOf(t, asked[0]); !slices.Equal(got, want) || asked[0].Command.Says != "Cleared 4 cells of Ground 2 on Ground" {
		t.Fatalf("the water goes from Ground 2, and nothing else: %+v %q", got, asked[0].Command.Says)
	}
	f.carryOut(0)
	if got := f.cards(); got[3] != "Ground 2: nothing [fill]" || got[4] != "Ground 1: Grass in 12 [fill,clear,move]" ||
		!f.has("cells=12") {
		t.Fatalf("the layer is empty in the cells, the ground under it is as it was, and the cells stay: %q", got)
	}
	f.click("ui:clear:things")
	if got := f.status(); len(f.requests.Commands) != 1 || got != "Refused: Things holds no pickups in those cells. "+
		"NPCs and anchors are not kept by cell: select one to remove it" {
		t.Fatalf("where the cells hold only an NPC, Clear says how one is removed: %q", got)
	}
	f.drag("cell:8,1", "cell:11,3")
	f.click("ui:clear:things")
	asked = f.requests.Of(tilefloor.PaintEdit)
	want = []tilefloor.Cell{
		{Col: 9, Row: 2, Layer: floor.LayerThings, Tile: ""}, {Col: 10, Row: 3, Layer: floor.LayerThings, Tile: ""},
	}
	if got := cellsOf(t, asked[len(asked)-1]); len(asked) != 2 || !slices.Equal(got, want) ||
		asked[1].Command.Says != "Cleared 2 cells of Things on Ground" || len(f.requests.Commands) != 2 {
		t.Fatalf("the pickups go, and the anchor among them stays: %+v", got)
	}
	f.carryOut(1)
	f.drag("cell:1,1", "cell:8,7")
	f.click("ui:clear:top")
	asked = f.requests.Of(tilefloor.PaintEdit)
	cleared := cellsOf(t, asked[len(asked)-1])
	if len(asked) != 3 || len(cleared) != 19 || asked[2].Command.Says != "Cleared 19 cells of Walls and doors on Ground" {
		t.Fatalf("the walls go with the door and the stairs among them: %d cells, %q", len(cleared), asked[2].Command.Says)
	}
	for _, cell := range cleared {
		if cell.Layer != floor.LayerTop || cell.Tile != "" {
			t.Fatalf("only the layer of walls is cleared: %+v", cell)
		}
	}
}

// TestMoveToLiftsAGroundLayersCellsOntoAnother mends a pond painted before
// floors had layers, which lies on Ground 1 in the grass's place. Select
// those narrows a box round it to the cells that hold water; Move to… lifts
// them onto Ground 2, each cell painted there and cleared on Ground 1
// together, as one command; and Fill… then puts grass under the water, as
// a second step. The cells stay narrowed to where the water was, though
// Ground 1 is by then empty in them.
func TestMoveToLiftsAGroundLayersCellsOntoAnother(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.shows(oldPond(t))
	f.keys("S")
	f.drag("cell:8,6", "cell:11,9")
	f.click("ui:those:ground")
	if got := f.menu(); got != "those:ground:water, those:ground:grass" ||
		!slices.Equal(f.state.MenuLabels(), []string{"Water in 9", "Grass in 7"}) {
		t.Fatalf("where a layer holds several kinds, Select those… asks which: %s", got)
	}
	f.click("menu:those:ground:water")
	if got := f.status(); !f.has("cells=9") || !f.has("cells-narrowed=ground") ||
		got != "Narrowed to the 9 cells where Ground 1 holds Water" {
		t.Fatalf("the cells are narrowed to the water: %q", got)
	}
	f.click("ui:move:ground")
	if got := f.menu(); got != "move:ground:ground-2" || len(f.requests.Commands) != 0 ||
		!slices.Equal(f.state.MenuLabels(), []string{"Ground 2"}) {
		t.Fatalf("Move to… offers the other ground layers by name, and changes nothing yet: %s", got)
	}
	f.click("menu:move:ground:ground-2")
	asked := f.requests.Of(tilefloor.PaintEdit)
	if len(asked) != 1 || asked[0].Command.Says != "Moved 9 cells from Ground 1 to Ground 2 on Ground" {
		t.Fatalf("a move is one command, and says what it moved: %d", len(asked))
	}
	moved := cellsOf(t, asked[0])
	if len(moved) != 18 {
		t.Fatalf("each cell moved is painted on one layer and cleared on the other: %d", len(moved))
	}
	for place := 0; place < len(moved); place += 2 {
		put, cleared := moved[place], moved[place+1]
		if put.Layer != groundTwo || put.Tile != "water" || cleared.Layer != floor.LayerGround || cleared.Tile != "" ||
			put.Col != cleared.Col || put.Row != cleared.Row {
			t.Fatalf("a cell's water is put on Ground 2 and cleared from Ground 1 together: %+v %+v", put, cleared)
		}
	}
	f.carryOut(0)
	want := []string{
		"9 cells selected", "Things: nothing [fill]", "Walls and doors: nothing [fill]",
		"Ground 2: Water in 9 [fill,clear,move]", "Ground 1: nothing [fill]",
	}
	if got := f.cards(); !slices.Equal(got, want) || !f.has("cells-narrowed=ground") {
		t.Fatalf("the water is on Ground 2 and the same cells are selected:\n%q\nwant\n%q", got, want)
	}
	f.click("ui:fill:ground")
	f.click("menu:fill:ground:grass")
	asked = f.requests.Of(tilefloor.PaintEdit)
	if len(asked) != 2 || len(cellsOf(t, asked[1])) != 9 || asked[1].Command.Gesture == asked[0].Command.Gesture {
		t.Fatalf("grass is then filled in under the water, as a second step: %d", len(asked))
	}
	f.carryOut(1)
	if !f.has("on:ground-2@9,8=water") || !f.has("on:ground@9,8=grass") || !f.has("on:ground@11,9=grass") ||
		f.has("on:ground-2@11,9=water") {
		t.Fatal("the pond is water on Ground 2 with grass under it, and the grass beside it is as it was")
	}
}

// TestMoveToIsRefusedWhereTheOtherLayerHoldsSomething asks to move a ground
// layer's cells onto a layer that already holds something in some of them:
// nothing is moved, since what is there would be lost, and the refusal
// says in how many of the cells to be moved, which are those the layer
// itself holds something in. What the other layer holds in the rest of the
// cells selected is in no one's way and is not counted. The cells stay
// selected.
func TestMoveToIsRefusedWhereTheOtherLayerHoldsSomething(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	ground := oldPond(t)
	for _, col := range []int{9, 10} {
		if _, err := ground.Floor.SetOn(groundTwo, col, 8, "floor"); err != nil {
			t.Fatal(err)
		}
	}
	f.shows(ground)
	f.keys("S")
	f.drag("cell:8,6", "cell:11,9")
	f.click("ui:move:ground")
	f.click("menu:move:ground:ground-2")
	if got := f.status(); len(f.requests.Commands) != 0 || !f.has("cells=16") ||
		got != "Refused: Ground 1 cannot move to Ground 2: Ground 2 already holds something in 2 of the 16 cells to be moved" {
		t.Fatalf("the move is refused, and says where the other layer is taken: %q", got)
	}
	f.click("ui:move:ground-2")
	f.click("menu:move:ground-2:ground")
	if got := f.status(); len(f.requests.Commands) != 0 ||
		got != "Refused: Ground 2 cannot move to Ground 1: Ground 1 already holds something in all 2 cells to be moved" {
		t.Fatalf("nor does the layer above move down onto what is under it: %q", got)
	}
	f.click("cell:9,8")
	f.click("ui:move:ground")
	f.click("menu:move:ground:ground-2")
	if got := f.status(); len(f.requests.Commands) != 0 ||
		got != "Refused: Ground 1 cannot move to Ground 2: Ground 2 already holds something in that cell" {
		t.Fatalf("one cell says so of itself: %q", got)
	}
	f.apply(groundID, tilefloor.Paint{}, tilefloor.PaintArgs{Cells: []tilefloor.Cell{
		{Col: 8, Row: 8, Layer: floor.LayerGround, Tile: ""}, {Col: 9, Row: 8, Layer: floor.LayerGround, Tile: ""},
	}})
	f.drag("cell:8,8", "cell:11,8")
	if f.cards(); !f.has("cells-hold=ground-2:Floor in 2") || !f.has("cells-hold=ground:Grass in 1, Water in 1") {
		t.Fatalf("each layer holds something in two of the four cells, and both in one: %q", f.cards())
	}
	f.click("ui:move:ground")
	f.click("menu:move:ground:ground-2")
	if got := f.status(); len(f.requests.Commands) != 0 ||
		got != "Refused: Ground 1 cannot move to Ground 2: Ground 2 already holds something in 1 of the 2 cells to be moved" {
		t.Fatalf("the count is of the cells to be moved, not of all the other layer holds something in: %q", got)
	}
	f.click("ui:move:ground-2")
	f.click("menu:move:ground-2:ground")
	if got := f.status(); len(f.requests.Commands) != 0 ||
		got != "Refused: Ground 2 cannot move to Ground 1: Ground 1 already holds something in 1 of the 2 cells to be moved" {
		t.Fatalf("and so it is the other way: %q", got)
	}
	f.drag("cell:9,8", "cell:10,8")
	f.click("ui:move:ground")
	f.click("menu:move:ground:ground-2")
	if got := f.status(); len(f.requests.Commands) != 0 ||
		got != "Refused: Ground 1 cannot move to Ground 2: Ground 2 already holds something in the cell to be moved" {
		t.Fatalf("where one cell of several is to be moved it says so: %q", got)
	}
	f.drag("cell:8,6", "cell:11,7")
	f.click("ui:move:ground")
	f.click("menu:move:ground:ground-2")
	if asked := f.requests.Of(tilefloor.PaintEdit); len(asked) != 1 ||
		asked[0].Command.Says != "Moved 8 cells from Ground 1 to Ground 2 on Ground" {
		t.Fatalf("where the other layer is empty in the cells the move is carried out: %q", f.status())
	}
}

// TestSelectThoseNarrowsTheCells narrows the cells selected to those a
// layer holds something in. Where there is one thing to narrow to, the
// press narrows at once; where the layer holds several kinds a menu asks
// which, each with how many cells hold it, and anything at all last. An
// NPC and an anchor are kinds of what Things holds. The inspector says what
// the cells were narrowed by, a narrowed selection narrows again, and none
// of it changes the project.
func TestSelectThoseNarrowsTheCells(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.shows(everything(t, f))
	f.keys("S")
	f.drag("cell:0,0", "cell:11,9")
	f.click("ui:those:ground-2")
	if got := f.status(); f.state.MenuItems() != nil || got != "Narrowed to the 4 cells where Ground 2 holds Water" {
		t.Fatalf("with one thing to narrow to, the press narrows at once: %q, menu %q", got, f.menu())
	}
	if count, by := f.state.Cells(); count != 4 || by != "ground-2:water" || !f.has("cells-box=0,0:11,9") ||
		!f.has("selected:cells:8,8") || !f.has("selected:cells:11,8") || f.has("selected:cells:7,8") ||
		f.has("selected:cells:8,7") {
		t.Fatalf("the four cells of water are the ones selected: %d by %q", count, by)
	}
	want := []string{
		"4 cells selected", "Things: NPC in 1 [fill,clear,those]", "Walls and doors: nothing [fill]",
		"Ground 2: Water in 4 [fill,clear,move]", "Ground 1: Grass in 4 [fill,clear,move]",
	}
	if got := f.cards(); !slices.Equal(got, want) || !f.has("cells-narrowed=Ground 2") || f.has("cells-narrowed=none") {
		t.Fatalf("the cards count the cells left, and a layer that holds one kind in all of them narrows no more:\n%q", got)
	}
	if got := f.state.Narrowed(); got != "Narrowed to the cells where Ground 2 held Water." {
		t.Fatalf("the inspector says what the cells were narrowed by: %q", got)
	}
	f.click("ui:those:things")
	if count, by := f.state.Cells(); count != 1 || by != "things:+npc" || !f.has("selected:cells:9,8") ||
		f.status() != "Narrowed to the 1 cell where Things holds an NPC" {
		t.Fatalf("a narrowed selection narrows again, to the cell an NPC stands on: %d by %q, %q", count, by, f.status())
	}
	if f.cards(); f.state.Narrowed() != "Narrowed to the cells where Ground 2 held Water and Things held an NPC." {
		t.Fatalf("narrowed twice, the inspector names both, the first first: %q", f.state.Narrowed())
	}
	f.drag("cell:0,0", "cell:11,9")
	if f.cards(); !f.has("cells=120") || !f.has("cells-narrowed=none") || f.state.Narrowed() != "" {
		t.Fatalf("a new box is not narrowed: %q", f.state.Narrowed())
	}
	f.click("ui:those:things")
	if got := f.menu(); got != "those:things:+anchor, those:things:+npc, those:things:pickup.small, "+
		"those:things:pickup.medium, those:things:" {
		t.Fatalf("Things asks which kind, the most first, and anything at all last: %s", got)
	}
	labels := []string{"Anchor in 2", "NPC in 2", "Small pickup in 2", "Medium pickup in 1", "| Anything in 5"}
	if got := f.state.MenuLabels(); !slices.Equal(got, labels) {
		t.Fatalf("each choice says how many cells hold it, as its card counts them: %q", got)
	}
	f.click("menu:those:things:+anchor")
	if count, by := f.state.Cells(); count != 2 || by != "things:+anchor" || !f.has("selected:cells:4,4") ||
		!f.has("selected:cells:10,3") || f.status() != "Narrowed to the 2 cells where Things holds an anchor" {
		t.Fatalf("narrowed to the cells that hold an anchor: %d by %q, %q", count, by, f.status())
	}
	f.drag("cell:0,0", "cell:11,9")
	f.click("ui:those:things")
	f.click("menu:those:things:")
	if count, by := f.state.Cells(); count != 5 || by != "things:" ||
		f.status() != "Narrowed to the 5 cells where Things holds something" {
		t.Fatalf("anything at all keeps every cell the layer holds something in: %d by %q, %q", count, by, f.status())
	}
	f.drag("cell:0,0", "cell:11,9")
	f.click("ui:those:ground")
	f.click("menu:those:ground:road")
	if got := f.cards(); !f.has("cells=2") || got[4] != "Ground 1: Road in 2 [fill,clear,move]" {
		t.Fatalf("narrowed to the road: %q", got)
	}
	f.drag("cell:0,0", "cell:11,9")
	f.click("ui:those:ground")
	f.click("menu:those:ground:grass")
	f.click("ui:those:ground-2")
	f.click("ui:those:things")
	if f.cards(); !f.has("cells=1") || !f.has("selected:cells:9,8") || f.state.Narrowed() !=
		"Narrowed to the cells where Ground 1 held Grass, Ground 2 held Water and Things held an NPC." {
		t.Fatalf("narrowed three times, the inspector names all three: %q", f.state.Narrowed())
	}
	if got := len(f.requests.Commands); got != 0 {
		t.Fatalf("narrowing changed the project: %d commands", got)
	}
}

// TestSelectWallsHandsTheWallsToSelect presses Select walls on the card of
// Walls and doors: the walls among the cells are selected in the cells'
// place, as a box dragged with Select selected them before cells were, and
// Select comes in hand so that a family is chosen for them on the left,
// which changes them in one command. A door among them is not a wall: it is
// left out, and the status bar says so. Of cells that were narrowed, only
// the walls among those left are selected.
func TestSelectWallsHandsTheWallsToSelect(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	ground := groundFloor(t)
	for _, cell := range []image.Point{{2, 2}, {3, 2}, {9, 9}} {
		if _, err := ground.Floor.SetOn(floor.LayerGround, cell.X, cell.Y, "road"); err != nil {
			t.Fatal(err)
		}
	}
	f.shows(ground)
	f.keys("S")
	f.drag("cell:1,1", "cell:8,7")
	if got := f.cards(); got[2] != "Walls and doors: Wall family A in 17, Door in 1 [fill,clear,those]" {
		t.Fatalf("the box holds the room's walls and its door: %q", got)
	}
	f.press("layer:ground", false)
	f.click("ui:those:top")
	if got := f.status(); len(f.state.Selected()) != 17 || !f.has("cells=0") || f.state.Tool() != mapview.ToolSelect ||
		got != "Selected 17 walls. 1 cell that holds a door or stairs is left out" {
		t.Fatalf("the walls are selected in the cells' place, with Select in hand: %q", got)
	}
	if slices.Contains(f.state.Selected(), image.Pt(4, 6)) {
		t.Fatal("the door is not one of the walls selected")
	}
	f.keys("4")
	asked := f.requests.Of(tilefloor.PaintEdit)
	if len(asked) != 1 || len(cellsOf(t, asked[0])) != 17 {
		t.Fatalf("a family chosen on the left changes the walls in one command: %d", len(asked))
	}
	for _, cell := range cellsOf(t, asked[0]) {
		if cell.Tile != "wall.c" || cell.Layer != floor.LayerTop || (cell.Col == 4 && cell.Row == 6) {
			t.Fatalf("each wall is given the family, and the door is left: %+v", cell)
		}
	}
	f.drag("cell:0,0", "cell:11,9")
	f.click("ui:those:ground")
	f.click("menu:those:ground:road")
	if got := f.cards(); got[2] != "Walls and doors: Wall family A in 2 [fill,clear,those]" {
		t.Fatalf("two of the cells of road hold a wall: %q", got)
	}
	f.click("ui:those:top")
	if got := f.state.Selected(); !slices.Equal(got, []image.Point{{2, 2}, {3, 2}}) || f.status() != "Selected 2 walls" {
		t.Fatalf("of cells that were narrowed, the walls among those left are selected: %v %q", got, f.status())
	}
}

// TestAClickOnACardsNameTakesItsLayerInHand clicks the name of a layer on
// its card: the layer comes in hand to paint on, as a click on its row in
// the list brings it, the status bar says so, and the cells stay selected
// with their cards.
func TestAClickOnACardsNameTakesItsLayerInHand(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.shows(oldPond(t))
	f.keys("S")
	f.drag("cell:8,6", "cell:11,9")
	f.click("ui:card:ground-2")
	if got := f.status(); !f.has("layer=ground-2") || f.state.Tool() != mapview.ToolPaint ||
		got != "Painting on Ground 2 with Grass" {
		t.Fatalf("a click on a card's name takes its layer in hand: %q", got)
	}
	if got := f.cards(); !f.has("cells=16") || got[0] != "16 cells selected" || len(f.requests.Commands) != 0 {
		t.Fatalf("the cells stay selected, and nothing is painted by the click: %q", got)
	}
	f.click("ui:card:Walls and doors")
	if !f.has("layer=top") || !f.has("cells=16") {
		t.Fatal("a card is found by its layer's name too")
	}
}

// TestTheCardPressedStaysWhereItIs scrolls the inspector of a small window
// down to the last of sixteen cards and presses there: narrowing the cells,
// and taking the card's layer in hand, leave the inspector scrolled where
// it was, since it still shows the same cells.
func TestTheCardPressedStaysWhereItIs(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	layers := &tilefloor.LayersDocument{Layers: floor.StartingLayers()}
	for range floor.MaxGroundLayers - 2 {
		added, _, err := layers.Layers.Added(floor.LayerGround)
		if err != nil {
			t.Fatal(err)
		}
		layers.Layers = added
	}
	f.docs.Put(floor.LayersID(), floor.LayersName, layers)
	f.shows(oldPond(t))
	f.ctx.Size = image.Pt(800, 555)
	small := func() { f.state.Draw(pen.Layer(nil, image.Rect(0, 0, 800, 555)), f.ctx.Docs) }
	f.keys("S")
	f.drag("cell:8,6", "cell:11,9")
	small()
	f.click("ui:those:ground")
	_, before, _, _ := f.state.InspectorParts(f.ctx.Docs)
	f.click("menu:those:ground:water")
	small()
	if _, offset, _, _ := f.state.InspectorParts(f.ctx.Docs); before == 0 || offset == 0 || !f.has("cells=9") {
		t.Fatalf("narrowing leaves the inspector scrolled to the card pressed: from %d to %d", before, offset)
	}
	f.click("ui:card:ground")
	small()
	if _, offset, _, _ := f.state.InspectorParts(f.ctx.Docs); offset == 0 || !f.has("layer=ground") ||
		f.state.Tool() != mapview.ToolPaint {
		t.Fatalf("taking the card's layer in hand leaves it scrolled there too: %d", offset)
	}
	f.keys("S")
	f.drag("cell:0,0", "cell:1,1")
	small()
	if _, offset, _, _ := f.state.InspectorParts(f.ctx.Docs); offset != 0 {
		t.Fatalf("other cells start at the inspector's top: %d", offset)
	}
}

// TestACardOfAHiddenLayerSaysSoAndRefuses hides layers under cells that
// are selected. A hidden layer's card still counts what it holds and says
// the layer is hidden, and its buttons are still there: each refuses, and
// says whether the layer's own eye is shut or the switch hides it, and how
// to show it. Nothing moves onto a hidden layer either. A subdued layer is
// acted on as one in full.
func TestACardOfAHiddenLayerSaysSoAndRefuses(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.shows(everything(t, f))
	f.keys("S")
	f.drag("cell:0,0", "cell:11,9")
	f.click("eye:ground")
	want := "Ground 1 (hidden): Grass in 118, Road in 2 [fill,clear,move,those]"
	if got := f.cards(); got[4] != want || !f.has("card-hidden=ground") || f.has("card-hidden=ground-2") {
		t.Fatalf("the card of a layer whose eye is shut says so, and still counts: %q", got)
	}
	for button, why := range map[string]string{
		"fill": "change it", "clear": "change it", "move": "change it", "those": "select by it",
	} {
		f.click("ui:" + button + ":ground")
		if got := f.status(); f.state.MenuItems() != nil || len(f.requests.Commands) != 0 ||
			got != "Refused: Ground 1 is hidden. Open its eye in the list of layers to "+why {
			t.Fatalf("%s on a layer whose eye is shut is refused, and says how to show it: %q", button, got)
		}
	}
	f.click("ui:move:ground-2")
	f.click("menu:move:ground-2:ground")
	if got := f.status(); len(f.requests.Commands) != 0 ||
		got != "Refused: Ground 1 is hidden. Open its eye in the list of layers to change it" {
		t.Fatalf("nothing moves onto a hidden layer: %q", got)
	}
	f.click("eye:ground")
	f.keys("H")
	f.click("ui:clear:things")
	if asked := f.requests.Of(tilefloor.PaintEdit); len(asked) != 1 || len(cellsOf(t, asked[0])) != 3 {
		t.Fatalf("a subdued layer is acted on as one in full: %q", f.status())
	}
	f.carryOut(0)
	f.keys("H")
	if got := f.cards(); !f.has("card-hidden=things") || !f.has("card-hidden=top") || !f.has("card-hidden=ground-2") ||
		f.has("card-hidden=ground") || got[2] != "Walls and doors (hidden): Wall family A in 17, Door in 1, Stairs up in 1 "+
		"[fill,clear,those]" {
		t.Fatalf("with the other layers hidden, every card but that of the layer in hand says so: %q", got)
	}
	f.click("ui:fill:things")
	if got := f.status(); f.state.MenuItems() != nil || got != "Refused: Things is hidden while Other layers is Hidden. "+
		"Take it in hand, or set Other layers to Full or Subdued, to change it" {
		t.Fatalf("a layer the switch hides says how it is shown: %q", got)
	}
	f.click("ui:fill:ground")
	if got := f.menu(); !strings.HasPrefix(got, "fill:ground:grass") {
		t.Fatalf("the layer in hand is still filled: %q", got)
	}
}

// TestACardsMenuIsAskedAgainWhenItIsChosen changes the project while the
// menu of a card's button is open, as another window may: the choice is
// asked again as it is carried out, and where it can no longer be carried
// out it says why and changes nothing. The paint chosen has left the
// project; the layer to move onto has; the layer itself has; the cells no
// longer hold what was to be moved; and the cells have left the floor.
func TestACardsMenuIsAskedAgainWhenItIsChosen(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	layers := &tilefloor.LayersDocument{Layers: floor.StartingLayers()}
	f.docs.Put(floor.LayersID(), floor.LayersName, layers)
	water := own{"Water", "water", tiles.KindGround, ""}
	made := f.withOwn(water)
	f.shows(oldPond(t))
	f.keys("S")
	f.drag("cell:8,6", "cell:11,9")
	refused := func(why, want string) {
		t.Helper()
		if got := f.status(); got != "Refused: "+want || len(f.requests.Commands) != 0 {
			t.Fatalf("%s: %q, and %d commands", why, got, len(f.requests.Commands))
		}
	}
	f.click("ui:fill:ground")
	if got := f.menu(); got != "fill:ground:grass, fill:ground:floor, fill:ground:water" {
		t.Fatalf("Fill… offers the grounds the project has: %s", got)
	}
	f.docs.Remove(made["Water"])
	f.withOwn()
	f.click("menu:fill:ground:water")
	refused("a paint that has left the project is not filled with", "That is no longer one of the paints of Ground 1")
	made = f.withOwn(water)
	if !f.state.ChooseCard(f.ctx, "fill:ground:", "fill:ground") {
		t.Fatal("a choice that starts as the card's menu does is the card's")
	}
	refused("no paint at all is not filled with, which would be Clear under another name",
		"That is no longer one of the paints of Ground 1")

	f.click("ui:fill:ground")
	held := oldPond(t)
	f.docs.Remove(groundID)
	f.click("menu:fill:ground:grass")
	refused("a choice made while the window does not hold the floor says so", "The floor has not loaded yet. Try again in a moment")
	f.docs.Put(groundID, "Ground", held)
	if got := f.cards(); !f.has("cells=16") || got[4] != "Ground 1: Water in 9, Grass in 7 [fill,clear,move,those]" {
		t.Fatalf("the cells are still selected once the floor is back: %q", got)
	}

	f.click("ui:move:ground")
	f.apply(groundID, tilefloor.Paint{}, tilefloor.PaintArgs{Cells: []tilefloor.Cell{
		{Col: 8, Row: 6, Layer: floor.LayerGround, Tile: ""}, {Col: 9, Row: 6, Layer: floor.LayerGround, Tile: ""},
	}})
	f.click("menu:move:ground:ground-2")
	asked := f.requests.Of(tilefloor.PaintEdit)
	if len(asked) != 1 || asked[0].Command.Says != "Moved 14 cells from Ground 1 to Ground 2 on Ground" {
		t.Fatalf("a move moves what the cells hold when it is chosen: %q", f.status())
	}
	asked[0].Succeed(ids.ULID{})
	f.requests.Commands = nil
	f.keys("Escape")
	f.drag("cell:8,6", "cell:9,6")
	if got := f.cards(); got[4] != "Ground 1: nothing [fill]" {
		t.Fatalf("the two cells are empty on Ground 1: %q", got)
	}
	f.apply(groundID, tilefloor.Paint{}, tilefloor.PaintArgs{Cells: []tilefloor.Cell{
		{Col: 8, Row: 6, Layer: floor.LayerGround, Tile: "grass"},
	}})
	f.click("ui:move:ground")
	f.apply(groundID, tilefloor.Paint{}, tilefloor.PaintArgs{Cells: []tilefloor.Cell{
		{Col: 8, Row: 6, Layer: floor.LayerGround, Tile: ""},
	}})
	f.click("menu:move:ground:ground-2")
	refused("what is no longer there is not moved", "Ground 1 holds nothing in those cells, so there is nothing to move")

	f.drag("cell:8,7", "cell:11,9")
	f.click("ui:move:ground")
	layers.Layers, _ = layers.Layers.Without(floor.SecondGround)
	f.click("menu:move:ground:ground-2")
	refused("nothing moves onto a layer that has left the project", "That layer is no longer in the project")
	layers.Layers = floor.StartingLayers()
	f.keys()

	f.click("ui:fill:ground-2")
	layers.Layers, _ = layers.Layers.Without(floor.SecondGround)
	f.click("menu:fill:ground-2:water")
	refused("a layer that has left the project is not filled", "That layer is no longer in the project")
	layers.Layers = floor.StartingLayers()
	f.keys()

	f.click("ui:fill:ground")
	smaller := oldPond(t)
	if _, err := smaller.Floor.Resize(image.Rect(0, 0, 8, 10), ""); err != nil {
		t.Fatal(err)
	}
	f.docs.Put(groundID, "Ground", smaller)
	f.click("menu:fill:ground:water")
	refused("cells that have left the floor are not filled", "No cells are selected")
	if !f.has("cells=0") || made["Water"].IsZero() {
		t.Fatal("and they are no longer selected")
	}
}

// TestAPressWaitsForTheLastToBeCarriedOut presses a card's button while
// the last press is still being carried out: the floor this window holds is
// not yet the floor as that press changed it, so the press is refused and
// says why. Once the last is answered the buttons act again. A press that
// the project refuses says the reason it was given.
func TestAPressWaitsForTheLastToBeCarriedOut(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.shows(oldPond(t))
	f.keys("S")
	f.drag("cell:8,6", "cell:11,9")
	f.click("ui:clear:ground")
	asked := f.requests.Of(tilefloor.PaintEdit)
	if len(asked) != 1 {
		t.Fatalf("Clear sent %d commands", len(asked))
	}
	for _, button := range []string{"fill", "clear", "move", "those"} {
		f.click("ui:" + button + ":ground")
		if got := f.status(); got != "Refused: Still carrying out the last change" || f.state.MenuItems() != nil ||
			len(f.requests.Commands) != 1 || !f.has("cells=16") {
			t.Fatalf("%s waits for the last press to be carried out: %q", button, got)
		}
	}
	asked[0].Done(protocol.Result{
		OK: false, Reason: "the floor is locked", Revision: 0, Created: ids.ULID{}, Item: "", Said: "",
		Touched: protocol.Untouched(),
	}, client.ErrRejected)
	if got := f.status(); got != "Refused: the floor is locked" {
		t.Fatalf("a press the project refuses says the reason it was given: %q", got)
	}
	f.click("ui:fill:ground")
	if got := f.menu(); !strings.HasPrefix(got, "fill:ground:grass") {
		t.Fatalf("once the last press is answered the buttons act again: %q %q", got, f.status())
	}
}

// TestABigPressIsSentInPartsAsOneStep fills and then moves more cells than
// one paint command may hold: each press is sent as several commands that
// share one gesture, so it is one step of undo, with one sentence for the
// whole of it, and two presses are two steps. No command of a move ends
// between a cell's paint and its clear. Where the project refuses a part
// of a press, the status bar says that only part was carried out, in place
// of the sentence.
func TestABigPressIsSentInPartsAsOneStep(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	wide, err := tilefloor.NewDocument(100, 50, "grass")
	if err != nil {
		t.Fatal(err)
	}
	f.shows(wide)
	f.keys("S")
	f.state.SelectBox(f.ctx, image.Pt(0, 0), image.Pt(99, 49))
	f.draw()
	f.click("ui:fill:ground")
	f.click("menu:fill:ground:road")
	fill := f.requests.Of(tilefloor.PaintEdit)
	if len(fill) != 2 || len(cellsOf(t, fill[0])) != tilefloor.MaxCells || len(cellsOf(t, fill[1])) != 5000-tilefloor.MaxCells {
		t.Fatalf("5000 cells are sent as two commands, the first as full as one may be: %d", len(fill))
	}
	for _, command := range fill {
		if command.Command.Gesture != fill[0].Command.Gesture || command.Command.Gesture == "" ||
			command.Command.Says != "Painted 5000 cells of Road on Ground 1 of Ground" {
			t.Fatalf("the parts share a gesture and the sentence of the whole: %q %q", command.Command.Gesture, command.Command.Says)
		}
	}
	f.carryOut(0)
	f.click("ui:move:ground")
	f.click("menu:move:ground:ground-2")
	move := f.requests.Of(tilefloor.PaintEdit)[2:]
	if len(move) != 3 || move[0].Command.Gesture == fill[0].Command.Gesture {
		t.Fatalf("10000 changes are sent as three commands, as a step of their own: %d", len(move))
	}
	total := 0
	for _, command := range move {
		cells := cellsOf(t, command)
		total += len(cells)
		if len(cells)%2 != 0 || command.Command.Gesture != move[0].Command.Gesture ||
			command.Command.Says != "Moved 5000 cells from Ground 1 to Ground 2 on Ground" {
			t.Fatalf("each part holds whole cells, under the one gesture: %d cells, %q", len(cells), command.Command.Says)
		}
		for place := 0; place < len(cells); place += 2 {
			if cells[place].Layer != groundTwo || cells[place+1].Layer != floor.LayerGround ||
				cells[place].Col != cells[place+1].Col || cells[place].Row != cells[place+1].Row {
				t.Fatalf("a cell's paint and its clear are in one command, side by side: %+v", cells[place:place+2])
			}
		}
	}
	if total != 10000 {
		t.Fatalf("every cell is moved: %d changes", total)
	}
	refusal := protocol.Result{
		OK: false, Reason: "Ground 2 is no longer in the project", Revision: 0, Created: ids.ULID{}, Item: "", Said: "",
		Touched: protocol.Untouched(),
	}
	move[0].Succeed(ids.ULID{})
	move[1].Done(refusal, client.ErrRejected)
	said := []string{f.status()}
	for _, line := range f.ctx.Frame.Log() {
		said = append(said, line.Text)
	}
	if got := strings.Join(said, " / "); strings.Contains(got, "Only part") || strings.Contains(got, "no longer in the project") {
		t.Fatalf("nothing is said of a press, nor of a part refused, until every part of it is answered: %q", got)
	}
	f.click("ui:fill:things")
	if got := f.status(); got != "Refused: Still carrying out the last change" {
		t.Fatalf("until every part is answered the press is still being carried out: %q", got)
	}
	move[2].Succeed(ids.ULID{})
	if got := f.status(); got != "Refused: Only part of that was carried out; the rest was refused: Ground 2 is no "+
		"longer in the project. Undo takes back the part that was carried out" {
		t.Fatalf("a press carried out in part says so: %q", got)
	}
}

// holding is a frame with the main button held at a place, and the keys
// pressed in it.
func (f *fixture) holding(name string, keys ...string) {
	f.t.Helper()
	input := pointer(f.at(name), false, true, false)
	for _, key := range keys {
		input.Presses = append(input.Presses, ui.ParsePress(key))
	}
	f.frame(input)
}

// TestADragBrokenOffSelectsNothing begins a box with Select and breaks it
// off before the button is let go, each way that can be done: Escape, the
// key of a tool or of a layer, another floor, the key that starts a
// preview, a right-click and the sheet of keys. No cell is selected, then or
// once what broke it off is over; and a thing being dragged to another cell
// is not moved, where another floor, the key of another tool or the start
// of a preview broke that off. Nothing of it changes the project.
func TestADragBrokenOffSelectsNothing(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("S")
	begin := func() {
		t.Helper()
		f.frame(pointer(f.at("cell:8,7"), true, true, false))
		f.holding("cell:10,9")
	}
	// The button is let go, then what broke the drag off is ended, and a
	// frame more goes by.
	none := func(why string, after ...string) {
		t.Helper()
		f.frame(pointer(f.at("cell:10,9"), false, false, true))
		f.keys(after...)
		f.keys()
		if got := f.status(); !f.has("cells=0") || !f.has("selected:none") || strings.HasPrefix(got, "Selected") {
			t.Fatalf("%s: %q", why, got)
		}
	}
	begin()
	f.holding("cell:10,9", "Escape")
	none("Escape in the middle of a box ends it")
	begin()
	f.holding("cell:10,9", "S")
	none("the key of the tool in hand ends it")
	begin()
	f.holding("cell:10,9", "E")
	none("the key of another tool ends it, and it does not come back with Select", "S")
	begin()
	f.holding("cell:10,9", "]")
	none("the key that steps the layer in hand ends it", "S")
	begin()
	f.holding("cell:10,9", "PageUp")
	if none("another floor ends it"); f.state.Floor() != upperID {
		t.Fatal("PageUp went to the upper floor")
	}
	f.keys("PageDown")

	begin()
	f.holding("cell:10,9", "P")
	if none("the start of a preview ends it, and Escape from that selects nothing", "Escape"); f.status() != "Preview cancelled" {
		t.Fatalf("the preview's start was cancelled: %q", f.status())
	}
	begin()
	menu := pointer(f.at("cell:10,9"), false, true, false)
	menu.Secondary = true
	f.frame(menu)
	if f.state.MenuItems() == nil {
		t.Fatal("a right-click in the middle of a box opens the menu of its cell")
	}
	none("a right-click ends it, and closing the menu selects nothing", "Escape")
	begin()
	f.holding("cell:10,9", "Shift+Slash")
	if !f.has("keys") {
		t.Fatal("? opens the sheet of keys")
	}
	none("the sheet of keys ends it, and closing the sheet selects nothing", "Escape")
	if f.has("keys") {
		t.Fatal("Escape closed the sheet")
	}
	begin()
	f.pickFor()
	f.holding("cell:10,9")
	if got := f.state.Drag(); got != "" {
		t.Errorf("a pick for another tab ends a box: %q", got)
	}
	if none("a pick for another tab ends it, and Escape from the pick selects nothing", "Escape"); f.state.Picking() {
		t.Fatal("Escape cancelled the pick")
	}

	f.frame(pointer(f.at("cell:4,4"), true, true, false))
	f.holding("cell:9,8", "PageUp")
	if got := f.state.Drag(); got != "" || f.state.Floor() != upperID {
		t.Fatalf("another floor ends the move of a thing: %q", got)
	}
	f.frame(pointer(f.at("cell:9,8"), false, false, true))
	f.keys("PageDown")
	f.frame(pointer(f.at("cell:4,4"), true, true, false))
	f.holding("cell:9,8", "E")
	if got := f.state.Drag(); got != "" {
		t.Fatalf("the key of another tool ends the move of a thing: %q", got)
	}
	f.holding("cell:9,8", "S")
	f.frame(pointer(f.at("cell:9,8"), false, false, true))
	f.frame(pointer(f.at("cell:4,4"), true, true, false))
	f.holding("cell:9,8", "P")
	f.frame(pointer(f.at("cell:9,8"), false, false, true))
	leave := pointer(f.at("cell:9,8"), false, false, false)
	leave.Presses = append(leave.Presses, ui.ParsePress("Escape"))
	f.frame(leave)
	f.frame(pointer(f.at("cell:9,8"), false, false, false))
	if got := len(f.requests.Commands); got != 0 || f.state.SelectedAnchor() != deskID {
		t.Fatalf("a move broken off moves nothing, and nothing of this changed the project: %d commands", got)
	}
	f.drag("cell:4,4", "cell:9,8")
	if moved := f.requests.Of(tilefloor.UpdateAnchorEdit); len(moved) != 1 {
		t.Fatalf("a drag that is not broken off still moves the anchor: %d", len(moved))
	}
}

// TestABoxFollowsThePointerToTheFloorsEdge drags a box past the edge of the
// floor, and on over the left panel: the box follows the pointer and stops
// at the floor's edge, so the cells out to the edge are selected, though the
// pointer was never seen over the last of them. A floor made smaller while
// the box is dragged, as another window may make it, cuts the box to the
// cells it still has.
func TestABoxFollowsThePointerToTheFloorsEdge(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("S")
	beyond := f.at("cell:11,9").Add(image.Pt(2*f.cellSize(), 2*f.cellSize()))
	f.frame(pointer(f.at("cell:8,7"), true, true, false))
	f.frame(pointer(beyond, false, true, false))
	if _, outside := f.state.Outside(); !outside {
		t.Fatalf("the pointer is on the map, beyond the floor: %v", beyond)
	}
	if got := f.state.Drag(); got != "box 8,7:11,9" {
		t.Fatalf("the box being dragged ends at the floor's corner while the pointer is beyond it: %q", got)
	}
	f.frame(pointer(beyond, false, false, true))
	if got := f.status(); !f.has("cells-box=8,7:11,9") || got != "Selected 12 cells" {
		t.Fatalf("a box dragged past the floor's corner reaches the corner: %q", got)
	}
	panel := image.Pt(2, f.at("cell:8,7").Y)
	f.frame(pointer(f.at("cell:8,7"), true, true, false))
	f.frame(pointer(panel, false, true, false))
	if got := f.state.Drag(); got != "box 8,7:0,7" {
		t.Fatalf("the box being dragged ends at the floor's left edge while the pointer is over the panel: %q", got)
	}
	f.frame(pointer(panel, false, false, true))
	if got := f.status(); !f.has("cells-box=0,7:8,7") || got != "Selected 9 cells" {
		t.Fatalf("a box dragged on over the left panel reaches the floor's left edge: %q", got)
	}
	smaller := oldPond(t)
	if _, err := smaller.Floor.Resize(image.Rect(0, 0, 10, 10), ""); err != nil {
		t.Fatal(err)
	}
	f.frame(pointer(f.at("cell:8,7"), true, true, false))
	f.holding("cell:11,9")
	f.docs.Put(groundID, "Ground", smaller)
	f.frame(pointer(f.at("cell:9,9"), false, false, true))
	if got := f.status(); !f.has("cells-box=8,7:9,9") || got != "Selected 6 cells" {
		t.Fatalf("a floor made smaller under a box cuts the box to the cells it has: %q", got)
	}
	f.keys("Escape")
	f.docs.Put(groundID, "Ground", oldPond(t))
	far := f.at("cell:11,9")
	f.frame(pointer(f.at("cell:10,7"), true, true, false))
	f.frame(pointer(far, false, true, false))
	f.docs.Put(groundID, "Ground", smaller)
	f.frame(pointer(far, false, true, false))
	if got := f.state.Drag(); got != "" {
		t.Errorf("a box whose first cell has left the floor is let go: %q", got)
	}
	f.frame(pointer(far, false, false, true))
	if count, _ := f.state.Cells(); count != 0 {
		t.Fatalf("a box whose first cell has left the floor selects none of the cells beside it: %d", count)
	}
	// The first frame the box has of the smaller floor may be the one the
	// button is let go in.
	f.docs.Put(groundID, "Ground", oldPond(t))
	f.frame(pointer(f.at("cell:10,7"), true, true, false))
	f.frame(pointer(far, false, true, false))
	if got := f.state.Drag(); got != "box 10,7:11,9" {
		t.Fatalf("a box is being dragged from a cell the smaller floor does not have: %q", got)
	}
	f.docs.Put(groundID, "Ground", smaller)
	f.frame(pointer(far, false, false, true))
	if count, _ := f.state.Cells(); count != 0 || f.state.Drag() != "" {
		t.Fatalf("nor where the floor is made smaller just before the button is let go: %d cells, %q", count, f.state.Drag())
	}
}

// TestABoxEndsWhereTheButtonIsLetGo lets the button go over a cell the
// pointer was not seen over while it was held, as a fast drag does: the box
// reaches that cell. Where the pointer is taken away in the middle of a
// box, by a part of the window that keeps it for itself, the box is
// selected there and then as it was, and the place the pointer has gone to
// is not part of it.
func TestABoxEndsWhereTheButtonIsLetGo(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("S")
	f.frame(pointer(f.at("cell:8,7"), true, true, false))
	f.holding("cell:9,8")
	f.frame(pointer(f.at("cell:11,9"), false, false, true))
	if got := f.status(); !f.has("cells-box=8,7:11,9") || got != "Selected 12 cells" {
		t.Fatalf("a box reaches the cell the button is let go over: %q", got)
	}
	f.frame(pointer(f.at("cell:8,7"), true, true, false))
	f.holding("cell:9,8")
	f.frame(pointer(f.at("cell:11,9"), false, false, false))
	if got := f.status(); !f.has("cells-box=8,7:9,8") || got != "Selected 4 cells" || f.state.Drag() != "" {
		t.Fatalf("a box whose pointer is taken away is selected as it was: %q", got)
	}
}

// TestANarrowedSelectionIsOutlinedByItsShape narrows cells and reads the
// outline the map draws round them: every side of a cell selected that no
// cell selected lies beyond, with the sides that follow one another joined
// into one line, also where they are the sides of two cells that touch at a
// corner. A box has no outline of this kind. When cells leave the selection
// the outline is of those that are left.
func TestANarrowedSelectionIsOutlinedByItsShape(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	ground := oldPond(t)
	for _, cell := range []image.Point{{0, 1}, {1, 0}} {
		if _, err := ground.Floor.SetOn(floor.LayerGround, cell.X, cell.Y, "road"); err != nil {
			t.Fatal(err)
		}
	}
	f.shows(ground)
	f.keys("S")
	f.drag("cell:0,0", "cell:11,9")
	if f.draw(); f.state.Outline() != nil {
		t.Fatalf("a box is outlined by its edge alone: %q", f.state.Outline())
	}
	f.click("ui:those:ground")
	f.click("menu:those:ground:road")
	f.draw()
	want := []string{"1,0-2,0", "0,1-2,1", "0,2-1,2", "0,1-0,2", "1,0-1,2", "2,0-2,1"}
	if got := f.state.Outline(); !f.has("cells=2") || !slices.Equal(got, want) {
		t.Fatalf("two cells that touch at a corner are outlined each by its sides, joined where they follow on:\n%q\nwant\n%q",
			got, want)
	}
	f.drag("cell:0,0", "cell:11,9")
	f.click("ui:those:ground")
	f.click("menu:those:ground:water")
	f.draw()
	want = []string{"8,7-11,7", "8,10-11,10", "8,7-8,10", "11,7-11,10"}
	if got := f.state.Outline(); !f.has("cells=9") || !slices.Equal(got, want) {
		t.Fatalf("the pond is outlined by its four sides, each one line:\n%q\nwant\n%q", got, want)
	}
	smaller := oldPond(t)
	if _, err := smaller.Floor.Resize(image.Rect(0, 0, 10, 10), ""); err != nil {
		t.Fatal(err)
	}
	f.shows(smaller)
	f.cards()
	want = []string{"8,7-10,7", "8,10-10,10", "8,7-8,10", "10,7-10,10"}
	if got := f.state.Outline(); !f.has("cells=6") || !slices.Equal(got, want) {
		t.Fatalf("when cells leave the selection the outline is of those left:\n%q\nwant\n%q", got, want)
	}
}

// TestSelectThoseIsAskedAgainWhenItIsChosen changes the floor while the
// menu of Select those… is open, as another window may: the kind chosen is
// looked for again as the choice is carried out. Where the cells no longer
// hold it, where they now all hold it, and where the layer holds nothing in
// them any more, the choice says so and the cells stay as they were.
func TestSelectThoseIsAskedAgainWhenItIsChosen(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.shows(oldPond(t))
	f.keys("S")
	f.drag("cell:8,6", "cell:11,9")
	all := func(tile string) *tilefloor.Document {
		t.Helper()
		ground := oldPond(t)
		for col := 8; col <= 11; col++ {
			for row := 6; row <= 9; row++ {
				if _, err := ground.Floor.SetOn(floor.LayerGround, col, row, tile); err != nil {
					t.Fatal(err)
				}
			}
		}

		return ground
	}
	refused := func(why, want string) {
		t.Helper()
		if got := f.status(); got != "Refused: "+want || !f.has("cells=16") || !f.has("cells-narrowed=none") ||
			len(f.requests.Commands) != 0 {
			t.Fatalf("%s: %q", why, got)
		}
	}
	f.click("ui:those:ground")
	f.docs.Put(groundID, "Ground", all("grass"))
	f.click("menu:those:ground:water")
	refused("a kind the cells no longer hold is not narrowed to",
		"Ground 1 holds nothing of that kind in those cells, so there is nothing to select")
	f.shows(oldPond(t))
	f.click("ui:those:ground")
	f.docs.Put(groundID, "Ground", all("water"))
	f.click("menu:those:ground:water")
	refused("a kind every cell now holds narrows nothing",
		"Ground 1 holds Water in all of those cells, so there is nothing to narrow")

	f.shows(everything(t, f))
	f.drag("cell:8,1", "cell:11,3")
	f.click("ui:those:things")
	if got := f.menu(); got != "those:things:+anchor, those:things:pickup.medium, those:things:pickup.small, those:things:" {
		t.Fatalf("Things asks which kind, those in as many cells by name, and anything at all last: %s", got)
	}
	bare, err := tilefloor.NewDocument(12, 10, "grass")
	if err != nil {
		t.Fatal(err)
	}
	f.docs.Put(groundID, "Ground", bare)
	f.click("menu:those:things:")
	if got := f.status(); got != "Refused: Things holds nothing in those cells, so there is nothing to select" ||
		!f.has("cells=12") || !f.has("cells-narrowed=none") {
		t.Fatalf("where the layer holds nothing in the cells any more, anything at all says so: %q", got)
	}
}

// TestACardCutsAWordWiderThanItself gives the project a ground whose name
// is one word wider than a card, and selects cells that hold it: what the
// layer holds goes under its name, and the line the word is on is cut with
// an ellipsis, so that it lies inside the card and clear of its buttons.
func TestACardCutsAWordWiderThanItself(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	long := strings.Repeat("Marshland", 9)
	f.withOwn(own{long, "marsh", tiles.KindGround, ""})
	ground := groundFloor(t)
	for _, col := range []int{9, 10} {
		if _, err := ground.Floor.SetOn(floor.LayerGround, col, 8, "marsh"); err != nil {
			t.Fatal(err)
		}
	}
	f.shows(ground)
	f.keys("S")
	f.drag("cell:8,8", "cell:11,8")
	if got := f.cards(); got[4] != "Ground 1: Grass in 2, "+long+" in 2 [fill,clear,move,those…]" &&
		got[4] != "Ground 1: Grass in 2, "+long+" in 2 [fill,clear,move,those]" {
		t.Fatalf("the card counts the long ground: %q", got)
	}
	lines := f.state.CardText("ground")
	cut := slices.IndexFunc(lines, func(line string) bool { return strings.HasSuffix(line, "…") })
	if len(lines) < 2 || cut < 0 || !strings.HasPrefix(long, strings.TrimSuffix(lines[cut], "…")) {
		t.Fatalf("the word wider than the card is on a line of its own, cut with an ellipsis: %q", lines)
	}
	cards, inside := f.state.CardParts()
	for place, card := range cards {
		if wrong := frametest.Apart(card.Rect, inside[place]...); wrong != "" {
			t.Fatalf("in the card of %s: %s", card.Name, wrong)
		}
	}
}

// TestAPanLeavesABoxBeingDragged holds the space bar in the middle of a box
// dragged with Select, which moves the map about and hands the frame to no
// other tool: the box is still being dragged when the space bar is let go,
// and its cells are selected when the button is.
func TestAPanLeavesABoxBeingDragged(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("S")
	f.frame(pointer(f.at("cell:8,7"), true, true, false))
	f.holding("cell:10,9")
	pan := pointer(f.at("cell:10,9"), false, true, false)
	pan.Space = true
	f.frame(pan)
	f.frame(pan)
	f.holding("cell:10,9")
	f.frame(pointer(f.at("cell:10,9"), false, false, true))
	if got := f.status(); !f.has("cells-box=8,7:10,9") || got != "Selected 9 cells" {
		t.Fatalf("a box is still dragged after the map is moved about in the middle of it: %q", got)
	}
}

// TestAPreviewBreaksADragOffWhileTheMapIsMovedAbout holds the space bar in
// the middle of a box and of a move, and presses the key that starts a
// preview with it held: the drag is broken off as it is with the map still,
// and Escape from the preview selects nothing and moves nothing.
func TestAPreviewBreaksADragOffWhileTheMapIsMovedAbout(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("S")
	spaced := func(at string, keys ...string) {
		t.Helper()
		input := pointer(f.at(at), false, true, false)
		input.Space = true
		for _, key := range keys {
			input.Presses = append(input.Presses, ui.ParsePress(key))
		}
		f.frame(input)
	}
	f.frame(pointer(f.at("cell:8,7"), true, true, false))
	f.holding("cell:10,9")
	spaced("cell:10,9")
	if got := f.state.Drag(); got != "box 8,7:10,9" {
		t.Fatalf("the space bar alone leaves the box being dragged: %q", got)
	}
	spaced("cell:10,9", "P")
	if got := f.state.Drag(); got != "" {
		t.Errorf("the key that starts a preview ends the box though the space bar is held: %q", got)
	}
	spaced("cell:10,9", "Escape")
	f.holding("cell:10,9")
	f.frame(pointer(f.at("cell:10,9"), false, false, true))
	if got := f.status(); got != "Preview cancelled" || !f.has("cells=0") || !f.has("selected:none") {
		t.Fatalf("Escape from the preview selects nothing: %q", got)
	}
	f.frame(pointer(f.at("cell:4,4"), true, true, false))
	f.holding("cell:9,8")
	spaced("cell:9,8", "P")
	if got := f.state.Drag(); got != "" {
		t.Errorf("the key that starts a preview ends a move though the space bar is held: %q", got)
	}
	spaced("cell:9,8", "Escape")
	f.holding("cell:9,8")
	f.frame(pointer(f.at("cell:9,8"), false, false, true))
	if got := len(f.requests.Commands); got != 0 {
		t.Fatalf("a move broken off moves nothing: %d commands", got)
	}
}

// TestTheOutlineOfAnyShape works the outline of narrowed cells out side by
// side and compares it with the one the map draws, for shapes chosen to
// catch a wrong join and for many made at random: every side between a
// cell selected and one that is not is on exactly one line, no line covers
// anything else, each runs straight across or down from its first corner
// to its last, and no two that run the same way meet end to end, since
// those are one line.
func TestTheOutlineOfAnyShape(t *testing.T) {
	t.Parallel()
	type side struct {
		at     image.Point
		across bool
	}
	check := func(why string, cells []image.Point) {
		t.Helper()
		in := map[image.Point]bool{}
		for _, cell := range cells {
			in[cell] = true
		}
		want := map[side]bool{}
		for _, cell := range cells {
			below, right := cell.Add(image.Pt(0, 1)), cell.Add(image.Pt(1, 0))
			if !in[cell.Add(image.Pt(0, -1))] {
				want[side{cell, true}] = true
			}
			if !in[below] {
				want[side{below, true}] = true
			}
			if !in[cell.Add(image.Pt(-1, 0))] {
				want[side{cell, false}] = true
			}
			if !in[right] {
				want[side{right, false}] = true
			}
		}
		got, starts, ends := map[side]bool{}, map[side]bool{}, map[side]bool{}
		for _, said := range mapview.OutlineOf(slices.Clone(cells)) {
			var from, to image.Point
			if _, err := fmt.Sscanf(said, "%d,%d-%d,%d", &from.X, &from.Y, &to.X, &to.Y); err != nil {
				t.Fatalf("%s: %q: %v", why, said, err)
			}
			across, down := from.Y == to.Y && from.X < to.X, from.X == to.X && from.Y < to.Y
			if across == down {
				t.Fatalf("%s: %s does not run straight across or down from its first corner", why, said)
			}
			step := image.Pt(1, 0)
			if down {
				step = image.Pt(0, 1)
			}
			for at := from; at != to; at = at.Add(step) {
				if got[side{at, across}] {
					t.Fatalf("%s: the side at %v is on two lines, the second %s", why, at, said)
				}
				got[side{at, across}] = true
			}
			starts[side{from, across}], ends[side{to, across}] = true, true
		}
		if !maps.Equal(got, want) {
			t.Fatalf("%s: the outline of %v covers %d sides, and %d lie between a cell selected and one that is not",
				why, cells, len(got), len(want))
		}
		for end := range ends {
			if starts[end] {
				t.Fatalf("%s: two lines of %v meet end to end at %v and are not joined", why, cells, end.at)
			}
		}
	}
	check("one cell", []image.Point{{4, 4}})
	check("two cells with a gap between them on a row", []image.Point{{0, 0}, {2, 0}})
	check("two cells with a gap between them in a column", []image.Point{{0, 0}, {0, 2}})
	check("a side that ends where one two rows down starts", []image.Point{{0, 0}, {1, 2}})
	check("a side that ends where one two columns on starts", []image.Point{{0, 0}, {2, 1}})
	check("two cells that touch at a corner", []image.Point{{0, 1}, {1, 0}})
	check("a ring", []image.Point{{0, 0}, {1, 0}, {2, 0}, {0, 1}, {2, 1}, {0, 2}, {1, 2}, {2, 2}})
	check("cells left of and above the zone's origin", []image.Point{{-3, -2}, {-2, -2}, {-1, -1}, {0, 0}, {-3, 0}})
	random := rand.New(rand.NewPCG(82, 2))
	for shape := range 400 {
		var cells []image.Point
		for col := -3; col < 4; col++ {
			for row := -2; row < 4; row++ {
				if random.IntN(10) < 2+shape%7 {
					cells = append(cells, image.Pt(col, row))
				}
			}
		}
		check(fmt.Sprintf("shape %d made at random", shape), cells)
	}
}

// TestWhatACardHoldsKeepsClearOfItsLayersName gives a layer names of every
// length and reads where its card puts what the layer holds: beside the
// name exactly where a gap is left after the name, and after the tag that
// says a layer is hidden, and under the name otherwise. So a hidden layer's
// tag takes room that the name alone would leave. Names made to the width
// that just fits, and to one more, show where the line is drawn.
func TestWhatACardHoldsKeepsClearOfItsLayersName(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	layers := &tilefloor.LayersDocument{Layers: floor.StartingLayers()}
	f.docs.Put(floor.LayersID(), floor.LayersName, layers)
	f.keys("S")
	f.drag("cell:8,7", "cell:10,9")
	// laid is where the card of Ground 2 puts its name, its tag and what
	// it holds, which is nothing, with the room its first line has; and
	// whether what it holds is beside the name.
	laid := func(why string) (image.Rectangle, image.Rectangle, image.Rectangle, int, bool) {
		t.Helper()
		if got := f.cards(); !strings.HasSuffix(got[3], ": nothing [fill]") {
			t.Fatalf("%s: the third card is that of Ground 2, which holds nothing: %q", why, got)
		}
		cards, inside := f.state.CardParts()
		if wrong := frametest.Apart(cards[2].Rect, inside[2]...); wrong != "" {
			t.Fatalf("%s: %s", why, wrong)
		}
		name, tag, text := inside[2][0].Rect, inside[2][1].Rect, inside[2][2].Rect
		room := cards[2].Rect.Dx() - 2*(name.Min.X-cards[2].Rect.Min.X)

		return name, tag, text, room, text.Min.Y < name.Max.Y
	}
	called := func(name string) {
		t.Helper()
		renamed, err := layers.Layers.Renamed(floor.SecondGround, name)
		if err != nil {
			t.Fatal(err)
		}
		layers.Layers = renamed
	}
	// fits says whether what the card holds would fit beside the name and
	// the tag with the gap that is kept between them.
	fits := func(name, tag, text image.Rectangle, room int) bool {
		return name.Dx()+tag.Dx()+ui.Inset+text.Dx() <= room
	}
	tightest, pushed := 10*ui.Inset, 0
	for letters := 1; letters <= 150; letters++ {
		why := fmt.Sprintf("a name of %d letters", letters)
		called(strings.Repeat("i", letters))
		name, tag, text, room, beside := laid(why)
		if gap := text.Min.X - name.Max.X; beside && gap < ui.Inset {
			t.Fatalf("%s: what the card holds starts %d after the name, and the gap is to be %d", why, gap, ui.Inset)
		} else if beside {
			tightest = min(tightest, gap)
		}
		if !tag.Empty() || text.Dx() != f.state.TextWidth("nothing") {
			t.Fatalf("%s: a layer that is shown has no tag, and what it holds is as wide as it is drawn: %v, %v",
				why, tag, text)
		}
		if !beside && fits(name, tag, text, room) {
			t.Fatalf("%s: what the card holds is under the name, though it fits beside it in %d: %v, %v", why, room, name, text)
		}
		f.click("eye:" + floor.SecondGround)
		hiddenName, tag, text, room, besideHidden := laid(why + ", hidden")
		if !f.has("card-hidden="+floor.SecondGround) || tag.Dx() != f.state.TextWidth(" (hidden)") ||
			tag.Min.X != hiddenName.Max.X || text.Dx() != f.state.TextWidth("nothing") {
			t.Fatalf("%s: a hidden layer's card says so straight after its name, as wide as it is drawn: %v after %v",
				why, tag, hiddenName)
		}
		if gap := text.Min.X - tag.Max.X; besideHidden && gap < ui.Inset {
			t.Fatalf("%s: what the card holds starts %d after the tag, and the gap is to be %d", why, gap, ui.Inset)
		} else if besideHidden {
			tightest = min(tightest, gap)
		}
		if besideHidden && !beside {
			t.Fatalf("%s: the tag does not make room beside the name", why)
		}
		if !besideHidden && fits(hiddenName, tag, text, room) {
			t.Fatalf("%s: what a hidden layer's card holds is under the name, though it fits beside the tag in %d: %v, %v, %v",
				why, room, hiddenName, tag, text)
		}
		if beside && !besideHidden {
			pushed++
		}
		f.click("eye:" + floor.SecondGround)
	}
	if pushed == 0 {
		t.Fatal("some name leaves room beside it for what the card holds until its layer is hidden, since the tag takes room")
	}
	if tightest >= 2*ui.Inset {
		t.Fatalf("the names tried come close to the least gap, to show that it is kept: the least seen was %d", tightest)
	}
	// wide is a name of m and i that is drawn a number of points wide.
	wide := func(points int) string {
		t.Helper()
		for ms := 0; f.state.StrongWidth(strings.Repeat("m", ms)) <= points; ms++ {
			for is := 0; ; is++ {
				name := strings.Repeat("m", ms) + strings.Repeat("i", is)
				if got := f.state.StrongWidth(name); got == points && name != "" {
					return name
				} else if got > points {
					break
				}
			}
		}
		t.Fatalf("no name of m and i is drawn %d wide", points)

		return ""
	}
	// A name too long for its card is cut before an ellipsis to as much as
	// the card's line has room for, with the tag of a hidden layer after
	// it, and to no less. Names that begin with more and more wide letters
	// are cut at widths that differ.
	cut := func(full string, room int) string {
		if f.state.StrongWidth(full) <= room {
			return full
		}
		for keep := len(full) - 1; keep > 0; keep-- {
			if short := full[:keep] + "\u2026"; f.state.StrongWidth(short) <= room {
				return short
			}
		}

		return ""
	}
	for wides := range 12 {
		long := strings.Repeat("m", wides) + strings.Repeat("i", 150)
		called(long)
		for _, hidden := range []bool{false, true} {
			why := fmt.Sprintf("a long name that begins with %d wide letters, hidden %v", wides, hidden)
			if hidden {
				f.click("eye:" + floor.SecondGround)
			}
			name, tag, _, room, _ := laid(why)
			want := cut(long, room-tag.Dx())
			if !strings.HasSuffix(want, "\u2026") || tag.Empty() == hidden {
				t.Fatalf("%s: the name is too long for %d, and only a hidden layer has a tag: %q, %v", why, room, want, tag)
			}
			if name.Dx() != f.state.StrongWidth(want) || name.Dx()+tag.Dx() > room {
				t.Fatalf("%s: the name is drawn %d wide before a tag of %d in a room of %d, and is to be cut to %q, %d wide",
					why, name.Dx(), tag.Dx(), room, want, f.state.StrongWidth(want))
			}
			if hidden {
				f.click("eye:" + floor.SecondGround)
			}
		}
	}
	called("i")
	f.click("eye:" + floor.SecondGround)
	_, tag, text, room, _ := laid("a short name, hidden")
	f.click("eye:" + floor.SecondGround)
	// The widest name that leaves the gap, shown and hidden, and one more.
	for _, hidden := range []bool{false, true} {
		widest := room - ui.Inset - text.Dx()
		if hidden {
			widest -= tag.Dx()
			f.click("eye:" + floor.SecondGround)
		}
		for _, more := range []int{0, 1} {
			why := fmt.Sprintf("a name %d wide, hidden %v", widest+more, hidden)
			called(wide(widest + more))
			name, _, _, _, beside := laid(why)
			if name.Dx() != widest+more {
				t.Fatalf("%s: the name is drawn %d wide", why, name.Dx())
			}
			if beside != (more == 0) {
				t.Fatalf("%s: what the card holds is beside the name, %v, where the widest that leaves the gap is %d",
					why, beside, widest)
			}
		}
	}
}

// TestTheNarrowingIsCutWhereAWordIsWiderThanTheInspector narrows cells by a
// ground whose name is one word wider than the inspector: the line that
// says what the cells were narrowed by is cut with an ellipsis, as a
// card's is, and no line is wider than the inspector has room for.
func TestTheNarrowingIsCutWhereAWordIsWiderThanTheInspector(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	long := strings.Repeat("Marshland", 9)
	f.withOwn(own{long, "marsh", tiles.KindGround, ""})
	ground := groundFloor(t)
	for _, col := range []int{9, 10} {
		if _, err := ground.Floor.SetOn(floor.LayerGround, col, 8, "marsh"); err != nil {
			t.Fatal(err)
		}
	}
	f.shows(ground)
	f.keys("S")
	f.drag("cell:8,8", "cell:11,8")
	f.click("ui:those:ground")
	f.click("menu:those:ground:marsh")
	if f.cards(); !f.has("cells=2") || f.state.Narrowed() == "" {
		t.Fatalf("the cells are narrowed to the two of the long ground: %q", f.status())
	}
	lines, widest, room := f.state.NarrowedLines()
	cut := slices.IndexFunc(lines, func(line string) bool { return strings.HasSuffix(line, "…") })
	if cut < 0 || !strings.HasPrefix(long, strings.TrimSuffix(lines[cut], "…")) || widest > room {
		t.Fatalf("the word wider than the inspector is cut with an ellipsis, and no line is wider than %d: %d, %q",
			room, widest, lines)
	}
	if lines[0] != "Narrowed to the cells where Ground 1 held" {
		t.Fatalf("the words before the long one are whole: %q", lines)
	}
}

// TestANarrowingNamesItsLayerAsItIsNowCalled narrows cells by a layer that
// is then renamed, and then leaves the project: what the inspector says the
// cells were narrowed by follows the layer's name, and names a layer that
// has left as it was last called, never by the ID floors keep it under.
func TestANarrowingNamesItsLayerAsItIsNowCalled(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	layers := &tilefloor.LayersDocument{Layers: floor.StartingLayers()}
	f.docs.Put(floor.LayersID(), floor.LayersName, layers)
	f.shows(everything(t, f))
	f.keys("S")
	f.drag("cell:8,7", "cell:11,9")
	f.click("ui:those:" + groundTwo)
	if f.cards(); !f.has("cells=4") || f.state.Narrowed() != "Narrowed to the cells where Ground 2 held Water." {
		t.Fatalf("the cells are narrowed to the water on Ground 2: %q", f.state.Narrowed())
	}
	set := func(next floor.Layers, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		layers.Layers = next
	}
	set(layers.Layers.Renamed(groundTwo, "Shallows"))
	if f.cards(); f.state.Narrowed() != "Narrowed to the cells where Shallows held Water." {
		t.Fatalf("a layer that is renamed is named as it is now called: %q", f.state.Narrowed())
	}
	set(layers.Layers.Without(groundTwo))
	if f.cards(); !f.has("cells=4") || f.state.Narrowed() != "Narrowed to the cells where Shallows held Water." {
		t.Fatalf("a layer that has left the project is named as it was last called: %q", f.state.Narrowed())
	}
	// A ground layer made now is given the ID the one that left had.
	next, made, err := layers.Layers.Added("")
	if set(next, err); made.ID != groundTwo {
		t.Fatalf("the layer made takes the first free ID, which the layer that left had: %q", made.ID)
	}
	if f.cards(); f.state.Narrowed() != "Narrowed to the cells where Shallows held Water." {
		t.Fatalf("a layer made since is not taken for the one that left: %q", f.state.Narrowed())
	}
	set(layers.Layers.Renamed(groundTwo, "Lava"))
	if f.cards(); f.state.Narrowed() != "Narrowed to the cells where Shallows held Water." ||
		!f.has("cells-narrowed=Shallows") || f.has("cells-narrowed=Lava") {
		t.Fatalf("nor does its name become that of the layer made since: %q", f.state.Narrowed())
	}
}

// TestANarrowingKeepsTheNameItsLayerHadWhenItLeft narrows cells by a layer
// that leaves the project before the Map has looked at its layers again:
// what the inspector says the cells were narrowed by names the layer as it
// was called when they were narrowed. The layer then comes back as it was,
// as the undo of its delete brings it, and is renamed. The Map cannot tell
// it from a layer made anew with the ID that was free, so the narrowing
// goes on naming the layer as it was called when it left.
func TestANarrowingKeepsTheNameItsLayerHadWhenItLeft(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	layers := &tilefloor.LayersDocument{Layers: floor.StartingLayers()}
	f.docs.Put(floor.LayersID(), floor.LayersName, layers)
	f.shows(everything(t, f))
	f.keys("S")
	f.drag("cell:8,7", "cell:11,9")
	without, err := layers.Layers.Without(groundTwo)
	if err != nil {
		t.Fatal(err)
	}
	// The layer leaves straight after the press that narrows by it, before
	// anything lays the inspector out again.
	f.frame(pointer(f.at("ui:those:"+groundTwo), true, true, false))
	whole := layers.Layers
	layers.Layers = without
	if got := f.status(); got != "Narrowed to the 4 cells where Ground 2 holds Water" {
		t.Fatalf("the press narrowed the cells to the water on Ground 2: %q", got)
	}
	if f.cards(); !f.has("cells=4") || f.state.Narrowed() != "Narrowed to the cells where Ground 2 held Water." {
		t.Fatalf("a layer that left before the Map looked again is named as it was called: %q", f.state.Narrowed())
	}
	layers.Layers = whole
	if got := f.cards(); !f.has("cells=4") || !strings.HasPrefix(got[3], "Ground 2: ") {
		t.Fatalf("the layer is back, with its card: %q", got)
	}
	renamed, err := layers.Layers.Renamed(groundTwo, "Shallows")
	if err != nil {
		t.Fatal(err)
	}
	layers.Layers = renamed
	if got := f.cards(); !strings.HasPrefix(got[3], "Shallows: ") ||
		f.state.Narrowed() != "Narrowed to the cells where Ground 2 held Water." || !f.has("cells-narrowed=Ground 2") {
		t.Fatalf("a layer that came back is named as it was called when it left, whatever it is called since: %q, %q",
			f.state.Narrowed(), got)
	}
}

// TestANarrowingNamesWhatItsLayerHeldAsItIsNowCalled narrows cells by a
// ground of the project's own, which is then renamed and then deleted:
// what the inspector says the cells were narrowed by follows the ground's
// name, and names one that has left the project as it was last called,
// never by the ID floors keep it under.
func TestANarrowingNamesWhatItsLayerHeldAsItIsNowCalled(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.withOwn(own{"Marsh", "marsh", tiles.KindGround, ""})
	ground := groundFloor(t)
	for _, col := range []int{9, 10} {
		if _, err := ground.Floor.SetOn(floor.LayerGround, col, 8, "marsh"); err != nil {
			t.Fatal(err)
		}
	}
	f.shows(ground)
	f.keys("S")
	f.drag("cell:8,8", "cell:11,8")
	f.click("ui:those:ground")
	f.click("menu:those:ground:marsh")
	if f.cards(); !f.has("cells=2") || f.state.Narrowed() != "Narrowed to the cells where Ground 1 held Marsh." {
		t.Fatalf("the cells are narrowed to the two of the marsh: %q", f.state.Narrowed())
	}
	f.withOwn(own{"Bog", "marsh", tiles.KindGround, ""})
	if f.cards(); f.state.Narrowed() != "Narrowed to the cells where Ground 1 held Bog." {
		t.Fatalf("a ground that is renamed is named as it is now called: %q", f.state.Narrowed())
	}
	f.withOwn()
	if got := f.cards(); !f.has("cells=2") || f.state.Narrowed() != "Narrowed to the cells where Ground 1 held Bog." ||
		!strings.Contains(got[4], "marsh (unknown) in 2") {
		t.Fatalf("a ground that has left the project is named as it was last called, while its card says what the cells "+
			"now hold: %q, %q", f.state.Narrowed(), got)
	}
}
