package mapview_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/bradhannah/berad-engine/editor/client"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
)

// groundTwo is the ID of the second ground layer a project starts with.
const groundTwo = "ground-2"

// withPickupInTheDoorway gives the fixture's floor a small pickup lying in
// its doorway, at 4,6, as a floor can hold since pickups have a layer of
// their own (increment 78).
func withPickupInTheDoorway(t *testing.T, f *fixture) {
	t.Helper()
	ground := groundFloor(t)
	if _, err := ground.Floor.SetPickup(4, 6, "pickup.small"); err != nil {
		t.Fatal(err)
	}
	f.docs.Put(groundID, "Ground", ground)
	changed := groundID
	f.state.Changed(client.Update{Snapshot: &changed}, f.ctx)
	f.draw()
}

// TestAPickupIsPaintedOnTheLayerOfThings paints a pickup onto the door: it
// goes on the layer of things and the door stays where walls stand, so a
// pickup can lie in a doorway. A door is painted with Walls and doors in
// hand, and goes where walls stand.
func TestAPickupIsPaintedOnTheLayerOfThings(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.press("layer:things", false)
	f.keys("1")
	if !f.has("in-hand=Small pickup") {
		t.Fatal("1 takes the small pickup in hand")
	}
	f.click("cell:4,6")
	cells := paints(t, f.requests)
	want := tilefloor.Cell{Col: 4, Row: 6, Layer: tilefloor.LayerThings, Tile: "pickup.small"}
	if len(cells) != 1 || cells[0] != want {
		t.Fatalf("the pickup is painted on the layer of things, and nothing else changes: %+v", cells)
	}
	f.press("layer:top", false)
	f.press("tile:door", false)
	f.click("cell:9,8")
	cells = paints(t, f.requests)
	want = tilefloor.Cell{Col: 9, Row: 8, Layer: tilefloor.LayerTop, Tile: "door"}
	if len(cells) != 2 || cells[1] != want {
		t.Fatalf("a door is painted where walls stand: %+v", cells)
	}
}

// TestAPickupInADoorway shows a pickup lying in a doorway beside the door:
// the right-click menu removes either, Alt-click takes the pickup in hand
// with the layer of things, since it is on top, and Erase rubs out the
// layer in hand alone, so the door stays.
func TestAPickupInADoorway(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	withPickupInTheDoorway(t, f)
	if !f.has("on:things@4,6=pickup.small") || !f.has("on:top@4,6=door") {
		t.Fatal("the doorway holds its door and a pickup")
	}
	f.rightClick("cell:4,6")
	if got := f.menu(); !strings.Contains(got, "clear-top, clear-pickup") {
		t.Fatalf("the menu removes the door or the pickup: %s", got)
	}
	f.keys("Escape")
	f.press("layer:top", false)
	f.altClick("cell:4,6")
	if !f.has("in-hand=Small pickup") || !f.has("layer=things") {
		t.Fatal("Alt-click takes the pickup lying there in hand, with its layer")
	}
	f.keys("E")
	f.click("cell:4,6")
	cells := paints(t, f.requests)
	if len(cells) != 1 || cells[0].Layer != tilefloor.LayerThings || cells[0].Tile != "" {
		t.Fatalf("Erase rubs out the pickup, on the layer in hand, and leaves the door: %+v", cells)
	}
	commands := f.requests.Of(tilefloor.PaintEdit)
	if said := commands[len(commands)-1].Command.Says; said != "Cleared 1 cell of Things on Ground" {
		t.Fatalf("it says which layer it cleared: %q", said)
	}
	f.press("layer:top", false)
	f.keys("E")
	f.click("cell:4,6")
	cells = paints(t, f.requests)
	if len(cells) != 2 || cells[1].Layer != tilefloor.LayerTop || cells[1].Tile != "" {
		t.Fatalf("with Walls and doors in hand, Erase rubs out the door: %+v", cells)
	}
}

// withWaterOnGroundTwo gives the fixture's floor the water a stroke from
// 8,8 to 11,8 on Ground 2 paints, since the fixture records what is asked
// for and does not carry it out.
func withWaterOnGroundTwo(t *testing.T, f *fixture) {
	t.Helper()
	ground := groundFloor(t)
	for col := 8; col <= 11; col++ {
		if _, err := ground.Floor.SetOn(groundTwo, col, 8, "water"); err != nil {
			t.Fatal(err)
		}
	}
	f.docs.Put(groundID, "Ground", ground)
	changed := groundID
	f.state.Changed(client.Update{Snapshot: &changed}, f.ctx)
	f.draw()
}

// TestAStrokeGoesOnTheLayerInHand drags water across Ground 2: every cell
// of the stroke names that layer, so the ground under it is left as it
// was, and the stroke's commands share a gesture so it undoes as one step.
// Erase dragged over the same cells rubs out that layer alone, as one step
// of its own (increment 79).
func TestAStrokeGoesOnTheLayerInHand(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.press("layer:ground-2", false)
	f.keys("4")
	if !f.has("paint-of=ground-2:Water") {
		t.Fatal("4 takes water in hand for Ground 2")
	}
	f.press("cell:8,8", false)
	f.hold("cell:11,8")
	f.release("cell:11,8")
	cells := paints(t, f.requests)
	if len(cells) != 4 {
		t.Fatalf("painted %d cells, want 4: %+v", len(cells), cells)
	}
	for _, cell := range cells {
		if cell.Layer != groundTwo || cell.Tile != "water" {
			t.Fatalf("a cell of the stroke went somewhere else: %+v", cell)
		}
	}
	strokes := f.requests.Of(tilefloor.PaintEdit)
	painted := len(strokes)
	last := strokes[painted-1].Command
	if strokes[0].Command.Gesture == "" || strokes[0].Command.Gesture != last.Gesture ||
		last.Says != "Painted 4 cells of Water on Ground 2 of Ground" {
		t.Fatalf("the stroke is one step, and says its layer: %+v", last)
	}
	withWaterOnGroundTwo(t, f)
	f.keys("E")
	f.press("cell:8,8", false)
	f.hold("cell:11,8")
	f.release("cell:11,8")
	cells = paints(t, f.requests)[len(cells):]
	if len(cells) != 4 {
		t.Fatalf("rubbed out %d cells, want 4: %+v", len(cells), cells)
	}
	for _, cell := range cells {
		if cell.Layer != groundTwo || cell.Tile != "" {
			t.Fatalf("Erase rubbed out something that is not on the layer in hand: %+v", cell)
		}
	}
	strokes = f.requests.Of(tilefloor.PaintEdit)
	first, last := strokes[painted].Command, strokes[len(strokes)-1].Command
	if first.Gesture == "" || first.Gesture != last.Gesture || first.Gesture == strokes[0].Command.Gesture ||
		last.Says != "Cleared 4 cells of Ground 2 on Ground" {
		t.Fatalf("the rubbing out is a step of its own, and says its layer: %+v", last)
	}
}

// TestTheLinesUnderThePointerNameEachLayer says what a cell holds on each
// layer, top first, in the lines under the pointer: nothing where a layer
// holds nothing, water over grass, a pickup lying in a doorway over its
// door, and an anchor by its name on the layer of things (increment 79).
func TestTheLinesUnderThePointerNameEachLayer(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	withWaterOnGroundTwo(t, f)
	want := []string{"Things: nothing", "Walls and doors: nothing", "Ground 2: Water", "Ground 1: Grass"}
	if got := f.state.HeldLines(f.docs, 8, 8); !slices.Equal(got, want) {
		t.Fatalf("water over grass: %q", got)
	}
	withPickupInTheDoorway(t, f)
	want = []string{"Things: Small pickup", "Walls and doors: Door", "Ground 2: nothing", "Ground 1: Grass"}
	if got := f.state.HeldLines(f.docs, 4, 6); !slices.Equal(got, want) {
		t.Fatalf("a pickup in a doorway: %q", got)
	}
	want = []string{"Things: Desk", "Walls and doors: nothing", "Ground 2: nothing", "Ground 1: Grass"}
	if got := f.state.HeldLines(f.docs, 4, 4); !slices.Equal(got, want) {
		t.Fatalf("an anchor is named on the layer of things: %q", got)
	}
}
