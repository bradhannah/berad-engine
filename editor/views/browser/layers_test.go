package browser_test

import (
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/client"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/views/frame/frametest"
	"github.com/bradhannah/berad-engine/engine/ids"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
)

// withLayers gives the fixture's project the layers every project starts
// with, and shows the Layers place.
func withLayers(f *fixture) *tilefloor.LayersDocument {
	f.t.Helper()
	layers := &tilefloor.LayersDocument{Layers: floor.StartingLayers()}
	f.docs().Put(floor.LayersID(), floor.LayersName, layers)
	f.click("place:Layers", false)

	return layers
}

// draw draws the window once, as a frame does.
func (f *fixture) draw() { f.state.Draw(ebiten.NewImage(1200, 800), f.ctx.Docs) }

// layersSet returns the last edit that set the list of layers, with the
// layers it lists by name, top first, and applies it to the project as the
// orchestrator would.
func layersSet(f *fixture, layers *tilefloor.LayersDocument) (frametest.Command, []string) {
	f.t.Helper()
	sent := f.requests.Of(tilefloor.LayersEdit)
	if len(sent) == 0 {
		f.t.Fatal("no edit set the list of layers")
	}
	last := sent[len(sent)-1]
	var args tilefloor.LayersArgs
	if err := last.Decode(&args); err != nil || last.Command.Document != floor.LayersID() {
		f.t.Fatalf("the edit %+v: %v", last.Command, err)
	}
	names := make([]string, 0, len(args.Listed))
	for _, layer := range args.Listed {
		names = append(names, layer.Name)
	}
	layers.Layers = floor.Layers{Listed: args.Listed}
	last.Succeed(ids.ULID{})

	return last, names
}

// cellsOn answers a where-used question as floors that hold cells on
// layers would: each use is a floor's name, a layer and how many cells.
func cellsOn(uses ...[3]string) []protocol.Use {
	answer := make([]protocol.Use, 0, len(uses))
	for _, use := range uses {
		answer = append(answer, protocol.Use{
			Document: floorID, Name: use[0], Format: floor.FormatName, Label: tilefloor.CellsLabel + use[2], Item: use[1],
		})
	}

	return answer
}

// TestTheLayersPlace shows the Layers place (increment 81): it is beside
// Settings, it lists the project's layers top first, each with what it
// holds, and once the project has said where they are used, how many cells
// of how many floors are on each.
func TestTheLayersPlace(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	withLayers(f)
	if !f.has("place=Layers") || !f.has("layers=Things, Walls and doors, Ground 2, Ground 1") {
		t.Fatalf("the place lists the layers top first: %v", f.labels())
	}
	if want := []string{"Things", "Walls and doors", "Ground 2", "Ground 1"}; !slices.Equal(f.labels(), want) {
		t.Fatalf("its rows are %v", f.labels())
	}
	if !f.has("layer-used:Ground 1=Holds grounds") {
		t.Fatalf("a row says what its layer holds before the project answers: %+v", f.rowNamed("Ground 1"))
	}
	asked := len(f.requests.Uses) - 1
	if asked < 0 || f.requests.UsesOf[asked].Document != floor.LayersID() || f.requests.UsesOf[asked].Item != "" {
		t.Fatalf("showing the place asks where the layers are used: %+v", f.requests.UsesOf)
	}
	f.requests.Uses[asked](cellsOn(
		[3]string{"Ground", floor.LayerGround, "80"}, [3]string{"Upper", floor.LayerGround, "40"},
		[3]string{"Ground", floor.LayerTop, "1"}, [3]string{"Ground", floor.LayerThings, "2"},
	), nil)
	for name, says := range map[string]string{
		"Ground 1":        "Holds grounds · 120 cells on 2 floors",
		"Ground 2":        "Holds grounds · nothing on it yet",
		"Walls and doors": "Holds walls, doors and stairs · 1 cell on 1 floor",
		"Things":          "Holds pickups, NPCs and anchors · 2 pickups on 1 floor",
	} {
		if !f.has("layer-used:" + name + "=" + says) {
			t.Fatalf("%s says %q, want %q", name, f.rowNamed(name).Detail, says)
		}
	}
	if _, found := f.state.Locate("ui:layer-add", f.ctx.Docs); !found {
		t.Fatal("the place offers + Ground layer with no layer selected")
	}
	f.draw()
}

// TestALayersNameWaitsForSave types a layer's name in its inspector:
// nothing is sent until Save or Enter, then the whole list is set with the
// one name changed, in the layer's own words for History. A name another
// layer has is refused with nothing sent.
func TestALayersNameWaitsForSave(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	layers := withLayers(f)
	f.click("row:Ground 2", false)
	f.click("ui:name", false)
	f.keys("Cmd+A")
	f.typeText("Water")
	if f.state.Unsaved(f.ctx.Docs) != 1 || len(f.requests.Of(tilefloor.LayersEdit)) != 0 {
		t.Fatal("a typed name waits for Save")
	}
	f.click("ui:save", false)
	sent, names := layersSet(f, layers)
	if want := []string{"Things", "Walls and doors", "Water", "Ground 1"}; !slices.Equal(names, want) {
		t.Fatalf("Save sets the list with the one name changed: %v", names)
	}
	if sent.Command.Says != "Renamed the layer Ground 2 to Water" || f.status() != "Renamed to “Water”, on every floor" {
		t.Fatalf("it is said as %q, and the status bar says %q", sent.Command.Says, f.status())
	}
	if f.state.Unsaved(f.ctx.Docs) != 0 || !f.has("layers=Things, Walls and doors, Water, Ground 1") {
		t.Fatal("the name is saved")
	}
	f.click("row:Things", false)
	f.click("ui:name", false)
	f.keys("Cmd+A")
	f.typeText("ground 1")
	f.keys("Enter")
	if got := f.status(); got != "Refused: Another layer is already called “ground 1”" ||
		len(f.requests.Of(tilefloor.LayersEdit)) != 1 {
		t.Fatalf("a name another layer has is refused and nothing is sent: %q", got)
	}
	f.draw()
}

// TestAGroundLayerIsMovedAndAdded moves a ground layer among the grounds
// and adds one, each at once as the whole list set: Move down is not
// offered to the lowest ground nor Move up to the highest, the layer of
// things has neither, and a layer added goes above the layer selected and
// is selected, to be named.
func TestAGroundLayerIsMovedAndAdded(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	layers := withLayers(f)
	f.click("row:Ground 1", false)
	f.click("ui:layer-down", false)
	if len(f.requests.Of(tilefloor.LayersEdit)) != 0 {
		t.Fatal("the lowest ground layer is not moved down")
	}
	f.click("ui:layer-up", false)
	sent, names := layersSet(f, layers)
	if want := []string{"Things", "Walls and doors", "Ground 1", "Ground 2"}; !slices.Equal(names, want) {
		t.Fatalf("Move up puts Ground 1 over Ground 2: %v", names)
	}
	if sent.Command.Says != "Moved the layer Ground 1 up" || f.status() != "Ground 1 is now above Ground 2, on every floor" {
		t.Fatalf("it is said as %q, and the status bar says %q", sent.Command.Says, f.status())
	}
	f.click("ui:layer-up", false)
	if len(f.requests.Of(tilefloor.LayersEdit)) != 1 {
		t.Fatal("the highest ground layer is not moved up")
	}
	f.click("ui:layer-add", false)
	sent, names = layersSet(f, layers)
	if want := []string{"Things", "Walls and doors", "Ground 3", "Ground 1", "Ground 2"}; !slices.Equal(names, want) {
		t.Fatalf("+ Ground layer adds one above the layer selected: %v", names)
	}
	if sent.Command.Says != "Added the layer Ground 3" || f.status() != "Added Ground 3 above Ground 1, on every floor" {
		t.Fatalf("it is said as %q, and the status bar says %q", sent.Command.Says, f.status())
	}
	listed := f.has("layers=Things, Walls and doors, Ground 3, Ground 1, Ground 2")
	if row, selected := f.state.SelectedRow(f.ctx.Docs); !listed || !selected || row.Label != "Ground 3" {
		t.Fatalf("the layer added is selected, to be named: %+v", row)
	}
	f.click("row:Things", false)
	if _, found := f.state.Locate("ui:layer-up", f.ctx.Docs); found {
		t.Fatal("the layer of things is not moved")
	}
	f.click("ui:layer-add", false)
	if _, names = layersSet(f, layers); names[2] != "Ground 4" {
		t.Fatalf("with Things selected the layer added is the highest ground: %v", names)
	}
	f.draw()
}

// TestALayerIsDeletedOnceNothingIsOnIt presses Delete on each kind of
// layer. Things and the first ground layer are refused, each with why. A
// ground layer is asked about first: while a floor holds cells on it the
// press is refused with how many, and once none does the list is set
// without it.
func TestALayerIsDeletedOnceNothingIsOnIt(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	layers := withLayers(f)
	f.click("row:Things", false)
	f.click("ui:delete", false)
	if got := f.status(); got != "Refused: Every project has Things, so it cannot be deleted" {
		t.Fatalf("Things: %q", got)
	}
	f.click("row:Ground 1", false)
	f.click("ui:delete", false)
	if got := f.status(); got != "Refused: Ground 1 is the first ground layer, which every project keeps. "+
		"It can be renamed and moved" {
		t.Fatalf("the first ground layer: %q", got)
	}
	f.click("row:Ground 2", false)
	f.click("ui:delete", false)
	asked := len(f.requests.Uses) - 1
	if question := f.requests.UsesOf[asked]; question.Document != floor.LayersID() || question.Item != floor.SecondGround {
		t.Fatalf("Delete asks what the layer holds: %+v", question)
	}
	f.requests.Uses[asked](cellsOn([3]string{"Ground", floor.SecondGround, "12"}), nil)
	if got := f.status(); got != "Refused: Ground 2 has 12 cells on 1 floor. Clear them in a map before deleting it" ||
		len(f.requests.Of(tilefloor.LayersEdit)) != 0 {
		t.Fatalf("a layer a floor holds cells on is not deleted: %q", got)
	}
	f.click("ui:delete", false)
	f.requests.Uses[len(f.requests.Uses)-1](nil, nil)
	sent, names := layersSet(f, layers)
	if want := []string{"Things", "Walls and doors", "Ground 1"}; !slices.Equal(names, want) {
		t.Fatalf("with nothing on it the layer is taken out: %v", names)
	}
	if sent.Command.Says != "Deleted the layer Ground 2" || f.status() != "Deleted the layer Ground 2. Undo brings it back" {
		t.Fatalf("it is said as %q, and the status bar says %q", sent.Command.Says, f.status())
	}
	f.draw()
}

// TestTheMapAsksForTheLayersPlace shows the Layers place with a layer
// selected when another window asks for it, as the Map's Edit layers…
// does.
func TestTheMapAsksForTheLayersPlace(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.docs().Put(floor.LayersID(), floor.LayersName, &tilefloor.LayersDocument{Layers: floor.StartingLayers()})
	f.state.Changed(client.Update{Attention: true, Item: tilefloor.LayerItemPrefix + floor.SecondGround}, f.ctx)
	shown := f.has("place=Layers")
	if row, selected := f.state.SelectedRow(f.ctx.Docs); !shown || !selected || row.Label != "Ground 2" {
		t.Fatalf("the place shows with the layer selected: %+v", row)
	}
	if got := f.status(); got != "The project's layers. A change here is on every floor" {
		t.Fatalf("the status bar says where this is: %q", got)
	}
}
