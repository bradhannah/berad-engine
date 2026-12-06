package mapview_test

import (
	"strings"
	"testing"

	"github.com/bradhannah/berad-engine/editor/client"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
)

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
// pickup can lie in a doorway. A door painted with the same tool still goes
// where walls stand.
func TestAPickupIsPaintedOnTheLayerOfThings(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("O")
	f.keys("4")
	if !f.has("in-hand=Small pickup") {
		t.Fatal("4 takes the small pickup in hand")
	}
	f.click("cell:4,6")
	cells := paints(t, f.requests)
	want := tilefloor.Cell{Col: 4, Row: 6, Layer: tilefloor.LayerThings, Tile: "pickup.small"}
	if len(cells) != 1 || cells[0] != want {
		t.Fatalf("the pickup is painted on the layer of things, and nothing else changes: %+v", cells)
	}
	f.keys("1")
	f.click("cell:9,8")
	cells = paints(t, f.requests)
	want = tilefloor.Cell{Col: 9, Row: 8, Layer: tilefloor.LayerTop, Tile: "door"}
	if len(cells) != 2 || cells[1] != want {
		t.Fatalf("a door is painted where walls stand: %+v", cells)
	}
}

// TestAPickupInADoorway shows a pickup lying in a doorway beside the door:
// the right-click menu removes either, Alt-click with the tool that places
// them takes the pickup in hand, and Erase clears both as one cell.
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
	f.keys("O")
	f.altClick("cell:4,6")
	if !f.has("in-hand=Small pickup") {
		t.Fatal("Alt-click takes the pickup lying there in hand")
	}
	f.keys("E")
	f.click("cell:4,6")
	cells := paints(t, f.requests)
	if len(cells) != 2 || cells[0].Layer != tilefloor.LayerTop || cells[1].Layer != tilefloor.LayerThings ||
		cells[0].Tile != "" || cells[1].Tile != "" {
		t.Fatalf("Erase clears what stands there and the pickup: %+v", cells)
	}
	commands := f.requests.Of(tilefloor.PaintEdit)
	if said := commands[len(commands)-1].Command.Says; said != "Cleared 1 cell on Ground" {
		t.Fatalf("it is said as one cell: %q", said)
	}
}
