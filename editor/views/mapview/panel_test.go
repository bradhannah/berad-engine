package mapview_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/bradhannah/berad-engine/editor/views/mapview"
)

// TestTheLayersAreTheMapsTools lists the Map's three tools, each with its
// key as a cap, and under them the project's layers, top first, each with
// the paint it last had (increment 79). A zone opens with the first ground
// layer in hand as the brush. A click on a layer takes it in hand with its
// own paint; a tool's key takes the tool, and the layer stays the one Erase
// rubs out and painting comes back to.
func TestTheLayersAreTheMapsTools(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	rows, inHand := f.state.ToolRows()
	want := []string{"# TOOLS", "select=Select [S]", "erase=Erase [E]", "resize=Resize floor [R]"}
	if !slices.Equal(rows, want) || !inHand {
		t.Fatalf("the three tools, the one in hand filled: %v %v", rows, inHand)
	}
	layers, hand, brush := f.state.LayerRows()
	wantLayers := []string{
		"things=Things: Small pickup", "top=Walls and doors: Wall (no family)", "ground-2=Ground 2: Grass",
		"ground=Ground 1: Grass",
	}
	if !slices.Equal(layers, wantLayers) || hand != "ground" || !brush || f.state.Tool() != mapview.ToolPaint {
		t.Fatalf("the layers, top first, the first ground layer the brush: %v %q %v", layers, hand, brush)
	}
	if heading := f.state.TilesHeading(); heading != "PAINTING ON / GROUND 1 WITH" {
		t.Fatalf("the list's heading names the layer, over two lines in a panel as wide as it starts: %q", heading)
	}
	f.state.SetLeftWidth(mapview.PanelWidth + mapview.PanelWidth/2)
	f.keys()
	if heading := f.state.TilesHeading(); heading != "PAINTING ON GROUND 1 WITH" {
		t.Fatalf("in a wider panel the heading is one line: %q", heading)
	}
	f.state.SetLeftWidth(0)
	f.keys()
	f.press("layer:ground-2", false)
	f.keys("4")
	f.press("layer:top", false)
	if layers, hand, _ = f.state.LayerRows(); hand != "top" || layers[2] != "ground-2=Ground 2: Water" {
		t.Fatalf("a click takes a layer in hand, and each keeps its own paint: %v %q", layers, hand)
	}
	if line := f.state.HandLine(f.docs); line != "Ground · Walls and doors · Wall (no family)" {
		t.Fatalf("the status bar names the layer and its paint: %q", line)
	}
	f.keys("E")
	if _, hand, brush = f.state.LayerRows(); f.state.Tool() != mapview.ToolErase || hand != "top" || brush {
		t.Fatalf("a tool's key takes it in hand, and the layer stays: %v %q %v", f.state.Tool(), hand, brush)
	}
	if line := f.state.HandLine(f.docs); line != "Ground · Erase · Walls and doors" {
		t.Fatalf("with Erase the status bar names the layer it rubs out: %q", line)
	}
	f.press("layer:top", false)
	if f.state.Tool() != mapview.ToolPaint {
		t.Fatal("a click on the layer in hand goes back to painting on it")
	}
	if label, key := f.state.PreviewButton(); label != "Preview" || key != "P" {
		t.Fatalf("Preview shows its key as a cap: %q %q", label, key)
	}
}

// TestBracketsStepThroughTheLayers takes the layer below in hand with [ and
// the layer above with ], whatever tool was in hand, and stops at the ends
// of the list.
func TestBracketsStepThroughTheLayers(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("]")
	if !f.has("layer=ground-2") {
		t.Fatal("] takes the layer above in hand")
	}
	f.keys("S")
	f.keys("]")
	if !f.has("layer=top") || f.state.Tool() != mapview.ToolPaint {
		t.Fatalf("] from a tool paints on the layer above: %v", f.state.Tool())
	}
	f.keys("]")
	f.keys("]")
	if !f.has("layer=things") {
		t.Fatal("] stops at the top of the list")
	}
	for range 5 {
		f.keys("[")
	}
	if !f.has("layer=ground") || !strings.Contains(f.status(), "Painting on Ground 1 with Grass") {
		t.Fatalf("[ steps down and stops at the bottom, and the status bar says what is in hand: %q", f.status())
	}
}

// widePanel is a left panel dragged wide enough for two of the ground's
// tiles side by side.
const widePanel = 240

// TestWhatALayerIsPaintedWithIsChips lays a ground layer's paints out as
// chips: one to a line in a panel as wide as it starts, which is as wide as
// it was before, and two to a line once the panel is dragged wide enough
// for every name. Then what Things offers is still one to a line, since
// "Medium pickup" does not fit beside another, and its anchor and its NPCs
// are chips among them; the walls, doors and stairs are two to a line
// under shorter names. Select offers none until walls are selected.
func TestWhatALayerIsPaintedWithIsChips(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.press("layer:ground", false)
	f.keys()
	if columns, names := f.state.TileChips(); columns != 1 || !slices.Contains(names, "Unassigned") {
		t.Fatalf("in a panel as wide as it starts, one to a line, their names whole: %d %v", columns, names)
	}
	f.state.SetLeftWidth(widePanel)
	f.keys()
	if columns, names := f.state.TileChips(); columns != 2 || !slices.Contains(names, "Grass") {
		t.Fatalf("the ground's tiles, two to a line: %d %v", columns, names)
	}
	f.keys("3")
	f.press("cell:9,8", false)
	f.release("cell:9,8")
	if cells := paints(t, f.requests); len(cells) != 1 || cells[0].Tile != "road" {
		t.Fatalf("a number key still chooses a tile: %+v", cells)
	}
	f.press("layer:things", false)
	f.keys()
	if columns, names := f.state.TileChips(); columns != 1 || !slices.Contains(names, "Medium pickup") ||
		!slices.Contains(names, "Anchor") {
		t.Fatalf("the pickups and the anchor of Things, one to a line, their names whole: %d %v", columns, names)
	}
	f.press("layer:top", false)
	f.keys()
	if columns, names := f.state.TileChips(); columns != 2 || !slices.Contains(names, "Family A") ||
		!slices.Contains(names, "No family") || !slices.Contains(names, "Stairs down") {
		t.Fatalf("walls, doors and stairs, two to a line, a wall without the word Wall: %d %v", columns, names)
	}
	f.keys("S")
	f.keys()
	if columns, names := f.state.TileChips(); columns != 0 || len(names) != 0 {
		t.Fatalf("Select offers nothing to paint with until walls are selected: %d %v", columns, names)
	}
	f.click("cell:2,4")
	f.keys()
	if columns, names := f.state.TileChips(); columns != 2 || len(names) == 0 {
		t.Fatalf("with walls selected, the families to change them to: %d %v", columns, names)
	}
	withClerk(f)
	f.press("layer:things", false)
	f.keys()
	if columns, names := f.state.TileChips(); columns != 1 || !slices.Contains(names, "Ada Clerk") {
		t.Fatalf("the NPCs to place are chips of Things: %d %v", columns, names)
	}
}
