package browser_test

import (
	"slices"
	"strings"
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
	if got := f.status(); got != "Refused: Ground 2 has 12 cells on 1 floor. In a map, clear them or move them to "+
		"another layer before deleting it" || len(f.requests.Of(tilefloor.LayersEdit)) != 0 {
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

// TestALayersChangeNamesTheListItWasMadeFrom sets the list of layers from
// the list this window holds, and says so in the edit, so the project can
// refuse a change made from a list that has since changed, in another
// window or by a press here just before. That refusal is said in plain
// words that blame no one, and the name typed is kept to try again. A move
// and an add name their list as a new name does.
func TestALayersChangeNamesTheListItWasMadeFrom(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	withLayers(f)
	held := floor.StartingLayers().Listed
	f.click("row:Ground 2", false)
	f.click("ui:name", false)
	f.keys("Cmd+A")
	f.typeText("Water")
	f.keys("Enter")
	sent := f.requests.Of(tilefloor.LayersEdit)
	var args tilefloor.LayersArgs
	if len(sent) != 1 || sent[0].Decode(&args) != nil || !slices.Equal(args.Was, held) || args.Listed[2].Name != "Water" {
		t.Fatalf("the change names the list it was made from: %+v", args)
	}
	sent[0].Done(protocol.Result{
		OK: false, Reason: "floor-layer.set refused: invalid arguments: " + tilefloor.ErrLayersChanged.Error(),
		Revision: 0, Created: ids.ULID{}, Item: "", Said: "", Touched: protocol.Untouched(),
	}, client.ErrRejected)
	want := "Refused: The layers changed meanwhile, so nothing was done. Try again"
	if got := f.status(); got != want || f.state.Unsaved(f.ctx.Docs) != 1 {
		t.Fatalf("a change from a list since changed says so and keeps what was typed: %q", got)
	}
	f.click("ui:layer-down", false)
	f.click("ui:layer-add", false)
	later := f.requests.Of(tilefloor.LayersEdit)[1:]
	if len(later) != 2 {
		t.Fatalf("a move and an add are each sent: %d", len(later))
	}
	for _, each := range later {
		if each.Decode(&args) != nil || !slices.Equal(args.Was, held) {
			t.Fatalf("a move and an add name the list they were made from too: %+v", args)
		}
	}
}

// TestALayersNameIsRefusedInItsOwnWords refuses a name for what is wrong
// with it: one another layer has, whatever the case of its letters, and
// one too long to keep.
func TestALayersNameIsRefusedInItsOwnWords(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	withLayers(f)
	f.click("row:Ground 2", false)
	for typed, want := range map[string]string{
		"GROUND 1":               "Refused: Another layer is already called “GROUND 1”",
		strings.Repeat("é", 150): "Refused: That name is too long for a layer. Shorten it and save again",
	} {
		f.click("ui:name", false)
		f.keys("Cmd+A")
		f.typeText(typed)
		f.keys("Enter")
		if got := f.status(); got != want || len(f.requests.Of(tilefloor.LayersEdit)) != 0 {
			t.Fatalf("%q is refused with %q, want %q", typed, got, want)
		}
	}
}

// TestADeleteThatAnswersLateLeavesTheSelection deletes a layer and selects
// another row before the project answers: the delete goes through without
// moving the selection again. A second press before the answer asks
// nothing more, since the first is still being carried out; one made after
// it, and answered once the layer is gone, does and says nothing.
func TestADeleteThatAnswersLateLeavesTheSelection(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	layers := withLayers(f)
	f.click("row:Ground 2", false)
	asked := len(f.requests.Uses)
	f.click("ui:delete", false)
	f.click("ui:delete", false)
	if len(f.requests.Uses) != asked+1 {
		t.Fatalf("a second press before the answer asks nothing more: %d", len(f.requests.Uses)-asked)
	}
	f.click("row:Things", false)
	f.requests.Uses[asked](nil, nil)
	sent := f.requests.Of(tilefloor.LayersEdit)
	if len(sent) != 1 {
		t.Fatalf("the delete is sent once: %d", len(sent))
	}
	// A press after the first answer, while the delete is on its way:
	// its own answer comes once the layer is gone.
	f.click("row:Ground 2", false)
	f.click("ui:delete", false)
	f.click("row:Things", false)
	layersSet(f, layers)
	if row, selected := f.state.SelectedRow(f.ctx.Docs); !selected || row.Label != "Things" {
		t.Fatalf("a delete answered late leaves the selection where its author put it: %+v", row)
	}
	said := f.status()
	f.requests.Uses[len(f.requests.Uses)-1](nil, nil)
	if got := f.status(); got != said || len(f.requests.Of(tilefloor.LayersEdit)) != 1 {
		t.Fatalf("a press answered once the layer is gone does nothing: %q", got)
	}
}

// TestADeleteAnsweredUnderTheUnsavedQuestion types a layer's name, presses
// Delete layer and selects another row before the project answers. The
// typed name is asked about, with the selection held on the layer. The
// delete then goes through under the question: the name goes with the
// layer, so nothing is left unsaved, and once the question is answered the
// selection goes where its author sent it.
func TestADeleteAnsweredUnderTheUnsavedQuestion(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	layers := withLayers(f)
	f.click("row:Ground 2", false)
	f.click("ui:name", false)
	f.keys("Cmd+A")
	f.typeText("Water")
	asked := len(f.requests.Uses)
	f.click("ui:delete", false)
	f.click("row:Things", false)
	row, selected := f.state.SelectedRow(f.ctx.Docs)
	if !f.state.Guarding() || !selected || row.Label != "Ground 2" {
		t.Fatalf("the typed name is asked about, with the selection held on the layer: %+v", row)
	}
	f.requests.Uses[asked](nil, nil)
	_, names := layersSet(f, layers)
	if want := []string{"Things", "Walls and doors", "Ground 1"}; !slices.Equal(names, want) ||
		f.state.Unsaved(f.ctx.Docs) != 0 {
		t.Fatalf("the layer is deleted and its typed name goes with it: %v", names)
	}
	f.click("ui:discard-changes", false)
	if row, selected := f.state.SelectedRow(f.ctx.Docs); f.state.Guarding() || !selected || row.Label != "Things" {
		t.Fatalf("once the question is answered the selection goes where it was sent: %+v", row)
	}
}

// TestALayersListThatCannotBeReadIsNotTakenForADelete saves a layer's
// typed name, and deletes a layer, in the moment this window cannot read
// the project's list of layers, as just after it fell behind the project.
// Nothing then says the layer is gone: the name is kept to save again, the
// delete is not sent, and each says why.
func TestALayersListThatCannotBeReadIsNotTakenForADelete(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	layers := withLayers(f)
	f.click("row:Ground 2", false)
	f.click("ui:name", false)
	f.keys("Cmd+A")
	f.typeText("Water")
	f.docs().Remove(floor.LayersID())
	f.keys("Enter")
	want := "Refused: The project's layers cannot be read just now, so the name was not saved. Try again"
	if got := f.status(); got != want || f.state.Unsaved(f.ctx.Docs) != 1 {
		t.Fatalf("a name is kept while the list cannot be read: %q", got)
	}
	f.docs().Put(floor.LayersID(), floor.LayersName, layers)
	f.keys("Enter")
	if _, names := layersSet(f, layers); names[2] != "Water" {
		t.Fatalf("and is saved once it can be: %v", names)
	}
	f.click("ui:delete", false)
	f.docs().Remove(floor.LayersID())
	f.requests.Uses[len(f.requests.Uses)-1](nil, nil)
	want = "Refused: The project's layers cannot be read just now, so Water was not deleted. Try again"
	if got := f.status(); got != want || len(f.requests.Of(tilefloor.LayersEdit)) != 1 {
		t.Fatalf("a delete answered while the list cannot be read is not sent, and says so: %q", got)
	}
}

// TestANameTypedForADeletedLayerGoesWithIt types a layer's name and
// deletes the layer without saving: the name goes with the layer, so
// nothing is left to ask about. A layer deleted in another window while
// its name was typed says so when the name is saved, and drops it.
func TestANameTypedForADeletedLayerGoesWithIt(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	layers := withLayers(f)
	f.click("row:Ground 2", false)
	f.click("ui:name", false)
	f.keys("Cmd+A")
	f.typeText("Water")
	f.click("ui:delete", false)
	f.requests.Uses[len(f.requests.Uses)-1](nil, nil)
	layersSet(f, layers)
	f.keys()
	if f.state.Unsaved(f.ctx.Docs) != 0 || f.state.DialogLines() != nil || !f.has("place=Layers") {
		t.Fatalf("the typed name goes with the layer, and nothing is asked: %v", f.state.DialogLines())
	}

	layers.Layers = floor.StartingLayers()
	f.click("row:Ground 2", false)
	f.click("ui:name", false)
	f.keys("Cmd+A")
	f.typeText("Water")
	without, err := layers.Layers.Without(floor.SecondGround)
	if err != nil {
		t.Fatal(err)
	}
	layers.Layers = without
	f.keys("Enter")
	if got := f.status(); got != "Refused: That layer was deleted, so its name was not saved" ||
		f.state.Unsaved(f.ctx.Docs) != 0 || len(f.requests.Of(tilefloor.LayersEdit)) != 1 {
		t.Fatalf("a name for a layer deleted elsewhere says so and is dropped: %q", got)
	}
}

// TestAFloorsSmallMapFollowsTheLayersOrder draws a floor's card, which
// shows in each cell the ground that counts there: when the order of the
// project's ground layers changes, the small map is drawn again though the
// floor itself has not changed, and is kept while neither has.
func TestAFloorsSmallMapFollowsTheLayersOrder(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	layers := &tilefloor.LayersDocument{Layers: floor.StartingLayers()}
	f.docs().Put(floor.LayersID(), floor.LayersName, layers)
	first, drawn := f.state.FloorMap(f.ctx.Docs, floorID)
	again, _ := f.state.FloorMap(f.ctx.Docs, floorID)
	if !drawn || first != again {
		t.Fatal("a floor's small map is kept while nothing changes")
	}
	moved, err := layers.Layers.Moved(floor.LayerGround, -1)
	if err != nil {
		t.Fatal(err)
	}
	layers.Layers = moved
	redrawn, _ := f.state.FloorMap(f.ctx.Docs, floorID)
	if redrawn == first {
		t.Fatal("with the ground layers in another order the small map is drawn again")
	}
	f.docs().Remove(floor.LayersID())
	if kept, _ := f.state.FloorMap(f.ctx.Docs, floorID); kept != redrawn {
		t.Fatal("while the project's layers cannot be read the small map is kept as it was drawn")
	}
	f.docs().Put(floor.LayersID(), floor.LayersName, layers)
	if kept, _ := f.state.FloorMap(f.ctx.Docs, floorID); kept != redrawn {
		t.Fatal("and once they are read again, in the same order, it is still kept")
	}
}
