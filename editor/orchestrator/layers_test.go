package orchestrator_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/bradhannah/berad-engine/editor/client"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/engine/content"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
)

// layersOf reads the project's list of layers as a client holds it, by
// name, top first.
func layersOf(t testing.TB, c *client.Client) (floor.Layers, []string) {
	t.Helper()
	var held floor.Layers
	if !c.View(floor.LayersID(), func(document client.Document) {
		held = document.Model.(*tilefloor.LayersDocument).Layers //nolint:forcetypeassert // The layers' own document.
	}) {
		t.Fatal("the list of layers is not loaded")
	}
	names := make([]string, 0, len(held.Listed))
	for _, layer := range held.Listed {
		names = append(names, layer.Name)
	}

	return held, names
}

// watchLayers subscribes a client to the project's list of layers.
func watchLayers(t testing.TB, c *client.Client) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := c.Subscribe(ctx, floor.LayersID()); err != nil {
		t.Fatal(err)
	}
}

// paintOn paints one cell of the harness's floor on a layer; an empty tile
// clears it.
func paintOn(t testing.TB, c *client.Client, h *harness, layer, tile string) {
	t.Helper()
	mustCommand(t, c, h.floor, tilefloor.PaintEdit, "", tilefloor.PaintArgs{
		Cells: []tilefloor.Cell{{Col: 0, Row: 0, Layer: layer, Tile: tile}},
	})
}

// heldOn reads what one layer of the harness's floor holds in a cell, as
// a client holds it.
func heldOn(t testing.TB, c *client.Client, h *harness, layer string, col, row int) string {
	t.Helper()
	var tile string
	if !c.View(h.floor, func(document client.Document) {
		var err error
		//nolint:forcetypeassert // The floor's own document.
		if tile, err = document.Model.(*tilefloor.Document).Floor.On(layer, col, row); err != nil {
			t.Error(err)
		}
	}) {
		t.Fatal("the floor is not loaded")
	}

	return tile
}

// setLayers sets the project's list of layers from a client, whatever the
// list was.
func setLayers(t testing.TB, c *client.Client, listed []floor.Layer) {
	t.Helper()
	mustCommand(t, c, floor.LayersID(), tilefloor.LayersEdit, "", tilefloor.LayersArgs{Listed: listed, Was: nil})
}

// TestTheListOfLayersIsSetWhole sets a project's layers as one edit
// (increment 81): a ground layer is added, renamed and moved, each undone
// to the list before; a list that is not allowed is refused whole; and a
// layer is not taken out while a floor holds cells on it, then is once
// they are cleared.
func TestTheListOfLayersIsSetWhole(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	createProject(t, dir)
	h := start(t, dir, nil)
	view := h.dial(t, "")
	watchLayers(t, view)
	set := func(layers floor.Layers) {
		t.Helper()
		setLayers(t, view, layers.Listed)
	}
	start, _ := layersOf(t, view)
	added, made, err := start.Added(floor.SecondGround)
	if err != nil {
		t.Fatal(err)
	}
	set(added)
	renamed, err := added.Renamed(made.ID, "Water")
	if err != nil {
		t.Fatal(err)
	}
	set(renamed)
	moved, err := renamed.Moved(made.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	set(moved)
	want := []string{"Things", "Walls and doors", "Ground 2", "Water", "Ground 1"}
	waitFor(t, "the layer added, renamed and moved", func() bool {
		_, names := layersOf(t, view)

		return slices.Equal(names, want)
	})
	if _, err := undo(t, view); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the move undone", func() bool {
		held, _ := layersOf(t, view)

		return slices.Equal(held.Listed, renamed.Listed)
	})
	if _, err := redo(t, view); err != nil {
		t.Fatal(err)
	}
	twice := slices.Clone(moved.Listed)
	twice[len(twice)-1].Name = "Water"
	result, err := command(t, view, floor.LayersID(), tilefloor.LayersEdit, "", tilefloor.LayersArgs{
		Listed: twice, Was: nil,
	})
	refused(t, result, err, "another layer is already called")
	result, err = command(t, view, floor.LayersID(), tilefloor.LayersEdit, "", tilefloor.LayersArgs{
		Listed: moved.Listed[:len(moved.Listed)-1], Was: nil,
	})
	refused(t, result, err, "used by Floor 1")
	paintOn(t, view, h, made.ID, "water")
	without, err := moved.Without(made.ID)
	if err != nil {
		t.Fatal(err)
	}
	result, err = command(t, view, floor.LayersID(), tilefloor.LayersEdit, "", tilefloor.LayersArgs{
		Listed: without.Listed, Was: nil,
	})
	refused(t, result, err, "used by Floor 1")
	paintOn(t, view, h, made.ID, "")
	set(without)
	waitFor(t, "the layer taken out once no floor holds cells on it", func() bool {
		_, names := layersOf(t, view)

		return slices.Equal(names, []string{"Things", "Walls and doors", "Ground 2", "Ground 1"})
	})
}

// TestUndoNeverTakesOutALayerInUse adds a ground layer in one view and
// paints on it in another: undoing the layer is refused while the floor
// holds cells on it, and goes through once they are cleared.
func TestUndoNeverTakesOutALayerInUse(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	createProject(t, dir)
	h := start(t, dir, nil)
	lists, painter := h.dial(t, "layers"), h.dial(t, "painter")
	watchLayers(t, lists)
	start, _ := layersOf(t, lists)
	added, made, err := start.Added("")
	if err != nil {
		t.Fatal(err)
	}
	setLayers(t, lists, added.Listed)
	paintOn(t, painter, h, made.ID, "water")
	result, err := undo(t, lists)
	refused(t, result, err, "used by Floor 1")
	paintOn(t, painter, h, made.ID, "")
	if _, err := undo(t, lists); err != nil {
		t.Fatalf("a refused undo stays on the list until no floor uses the layer: %v", err)
	}
	waitFor(t, "the layer gone", func() bool {
		held, _ := layersOf(t, lists)

		return slices.Equal(held.Listed, start.Listed)
	})
}

// TestNothingIsPutOnALayerThatIsGone paints on a ground layer that another
// window then takes out of the project (increment 81). Nothing puts a
// ground back on it: not a redo of the paint, not an undo of an erase, not
// a paint from a window that has not heard yet. Each is refused with the
// layer named and keeps its step, which goes through once the layer is
// back. Clearing a cell is never refused.
func TestNothingIsPutOnALayerThatIsGone(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	createProject(t, dir)
	h := start(t, dir, nil)
	lists, painter := h.dial(t, "layers"), h.dial(t, "painter")
	watchLayers(t, lists)
	start, _ := layersOf(t, lists)
	added, made, err := start.Added("")
	if err != nil {
		t.Fatal(err)
	}
	gone := "no longer there: the layer " + made.ID + " of Layers"
	setLayers(t, lists, added.Listed)
	paintOn(t, painter, h, made.ID, "water")
	if _, err := undo(t, painter); err != nil {
		t.Fatal(err)
	}
	if _, err := undo(t, lists); err != nil {
		t.Fatalf("a layer no floor holds cells on is taken out: %v", err)
	}
	result, err := redo(t, painter)
	refused(t, result, err, gone)
	if got := heldOn(t, painter, h, made.ID, 0, 0); got != "" {
		t.Fatalf("a refused redo paints nothing: %q", got)
	}
	if _, err := redo(t, lists); err != nil {
		t.Fatal(err)
	}
	if _, err := redo(t, painter); err != nil {
		t.Fatalf("the refused step is still there to redo once the layer is back: %v", err)
	}
	waitFor(t, "the water painted again", func() bool { return heldOn(t, painter, h, made.ID, 0, 0) == "water" })

	paintOn(t, painter, h, made.ID, "")
	setLayers(t, lists, start.Listed)
	result, err = undo(t, painter)
	refused(t, result, err, gone)
	result, err = command(t, painter, h.floor, tilefloor.PaintEdit, "", tilefloor.PaintArgs{
		Cells: []tilefloor.Cell{{Col: 1, Row: 1, Layer: made.ID, Tile: "water"}},
	})
	refused(t, result, err, gone)
	if got := heldOn(t, painter, h, made.ID, 0, 0) + heldOn(t, painter, h, made.ID, 1, 1); got != "" {
		t.Fatalf("nothing is put on a layer that is gone: %q", got)
	}
	mustCommand(t, painter, h.floor, tilefloor.PaintEdit, "", tilefloor.PaintArgs{
		Cells: []tilefloor.Cell{{Col: 1, Row: 1, Layer: made.ID, Tile: ""}},
	})
}

// TestAResizeUndoneNeverRestoresALayerThatIsGone cuts off the only cell a
// floor holds on a ground layer, so the layer may be taken out. Undoing
// the resize would put the cell back: it is refused while the layer is
// gone, and goes through once it is back.
func TestAResizeUndoneNeverRestoresALayerThatIsGone(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	createProject(t, dir)
	h := start(t, dir, nil)
	lists, painter := h.dial(t, "layers"), h.dial(t, "painter")
	watchLayers(t, lists)
	start, _ := layersOf(t, lists)
	added, made, err := start.Added("")
	if err != nil {
		t.Fatal(err)
	}
	setLayers(t, lists, added.Listed)
	const edge, smaller = 15, 15
	mustCommand(t, painter, h.floor, tilefloor.PaintEdit, "", tilefloor.PaintArgs{
		Cells: []tilefloor.Cell{{Col: edge, Row: edge, Layer: made.ID, Tile: "water"}},
	})
	mustCommand(t, painter, h.floor, tilefloor.ResizeEdit, "", tilefloor.ResizeArgs{
		Bounds: tilefloor.Bounds{Col: 0, Row: 0, Width: smaller, Height: smaller}, Ground: "grass",
		Cells: nil, Anchors: nil, Placements: nil, Sounds: nil, Portals: nil,
	})
	setLayers(t, lists, start.Listed)
	result, err := undo(t, painter)
	refused(t, result, err, "no longer there: the layer "+made.ID+" of Layers")
	if _, err := undo(t, lists); err != nil {
		t.Fatal(err)
	}
	if _, err := undo(t, painter); err != nil {
		t.Fatalf("the refused step is still there to undo once the layer is back: %v", err)
	}
	waitFor(t, "the cell the resize cut off", func() bool {
		return heldOn(t, painter, h, made.ID, edge, edge) == "water"
	})
}

// TestAFloorIsNotBroughtBackOntoALayerThatIsGone deletes a floor that
// holds water on a ground layer. With the floor gone nothing is on the
// layer, so another window takes it out. Undoing the floor's deletion
// would bring its cells back on that layer: it is refused with the layer
// named, brings nothing back and keeps its step, which goes through once
// the layer is back.
func TestAFloorIsNotBroughtBackOntoALayerThatIsGone(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	floorID := createProject(t, dir)
	h := start(t, dir, nil)
	lists := h.dialView(t, "browser", project.IndexID(), "layers", floor.LayersID())
	browser := h.dialView(t, "browser", project.IndexID(), "browser", project.IndexID())
	start, _ := layersOf(t, lists)
	added, made, err := start.Added("")
	if err != nil {
		t.Fatal(err)
	}
	setLayers(t, lists, added.Listed)
	paintOn(t, h.dial(t, "painter"), h, made.ID, "water")
	mustCommand(t, browser, project.IndexID(), project.DeleteEdit, "", project.DocumentArgs{ID: floorID})
	setLayers(t, lists, start.Listed)
	result, err := undo(t, browser)
	refused(t, result, err, "no longer there: the layer "+made.ID+" of Layers")
	if _, found := indexEntry(browser, floorID); found {
		t.Fatal("a refused undo brings no floor back")
	}
	if _, err := undo(t, lists); err != nil {
		t.Fatal(err)
	}
	if _, err := undo(t, browser); err != nil {
		t.Fatalf("the refused step is still there to undo once the layer is back: %v", err)
	}
	again := h.dialView(t, "map", floorID, "again", floorID)
	if got := heldOn(t, again, h, made.ID, 0, 0); got != "water" {
		t.Fatalf("the floor is back with what it held on the layer: %q", got)
	}
}

// TestCellsOnALayerTheProjectNeverListedAreClearedForGood opens a floor
// whose file holds water on a layer the project does not list, as a file
// changed by hand may. The cells can be cleared, since clearing needs no
// layer; taking that back would put them on a layer that is not there, so
// it is refused with the layer named, and the cells stay cleared.
func TestCellsOnALayerTheProjectNeverListedAreClearedForGood(t *testing.T) {
	t.Parallel()
	const stray = "ground-9"
	dir := t.TempDir()
	createProject(t, dir)
	document, err := tilefloor.NewDocument(16, 16, "grass")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := document.Floor.SetOn(stray, 0, 0, "water"); err != nil {
		t.Fatal(err)
	}
	envelope := readFloorFile(t, dir)
	envelope.Data = encodeDocument(t, document)
	file, err := content.Encode(envelope)
	if err != nil {
		t.Fatal(err)
	}
	matches, err := filepath.Glob(filepath.Join(dir, "tilefloors", "*.json"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("floor files: %v %v", matches, err)
	}
	if err := os.WriteFile(matches[0], file, 0o600); err != nil {
		t.Fatal(err)
	}
	h := start(t, dir, nil)
	painter := h.dial(t, "painter")
	if got := heldOn(t, painter, h, stray, 0, 0); got != "water" {
		t.Fatalf("a floor keeps its cells on a layer the project does not list: %q", got)
	}
	paintOn(t, painter, h, stray, "")
	result, err := undo(t, painter)
	refused(t, result, err, "no longer there: the layer "+stray+" of Layers")
	if got := heldOn(t, painter, h, stray, 0, 0); got != "" {
		t.Fatalf("a refused undo puts nothing back: %q", got)
	}
}

// TestRedoNeverTakesOutALayerInUse deletes a ground layer and undoes the
// delete; another window then paints on the layer. Redoing the delete is
// refused while the floor holds cells on it, and goes through once they
// are cleared.
func TestRedoNeverTakesOutALayerInUse(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	createProject(t, dir)
	h := start(t, dir, nil)
	lists, painter := h.dial(t, "layers"), h.dial(t, "painter")
	watchLayers(t, lists)
	start, _ := layersOf(t, lists)
	added, made, err := start.Added("")
	if err != nil {
		t.Fatal(err)
	}
	setLayers(t, lists, added.Listed)
	setLayers(t, lists, start.Listed)
	if _, err := undo(t, lists); err != nil {
		t.Fatal(err)
	}
	paintOn(t, painter, h, made.ID, "water")
	result, err := redo(t, lists)
	refused(t, result, err, "used by Floor 1")
	paintOn(t, painter, h, made.ID, "")
	if _, err := redo(t, lists); err != nil {
		t.Fatalf("the refused step is still there to redo once no floor uses the layer: %v", err)
	}
	waitFor(t, "the layer gone", func() bool {
		held, _ := layersOf(t, lists)

		return slices.Equal(held.Listed, start.Listed)
	})
}

// TestLayersChangedFromAStaleListAreRefused changes the list of layers
// from two windows that both hold the list as it was: the second change
// names the list it was made from, which is no longer the project's, so it
// is refused and the first window's change stands.
func TestLayersChangedFromAStaleListAreRefused(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	createProject(t, dir)
	h := start(t, dir, nil)
	one, other := h.dial(t, "one"), h.dial(t, "other")
	watchLayers(t, one)
	start, _ := layersOf(t, one)
	renamed, err := start.Renamed(floor.SecondGround, "Water")
	if err != nil {
		t.Fatal(err)
	}
	moved, err := start.Moved(floor.SecondGround, 1)
	if err != nil {
		t.Fatal(err)
	}
	mustCommand(t, one, floor.LayersID(), tilefloor.LayersEdit, "", tilefloor.LayersArgs{
		Listed: renamed.Listed, Was: start.Listed,
	})
	result, err := command(t, other, floor.LayersID(), tilefloor.LayersEdit, "", tilefloor.LayersArgs{
		Listed: moved.Listed, Was: start.Listed,
	})
	refused(t, result, err, "the layers were changed meanwhile")
	waitFor(t, "the first window's change", func() bool {
		held, _ := layersOf(t, one)

		return slices.Equal(held.Listed, renamed.Listed)
	})
	if _, err := undo(t, one); err != nil {
		t.Fatalf("a change that named its list is undone as any other: %v", err)
	}
	if _, err := redo(t, one); err != nil {
		t.Fatalf("and redone: %v", err)
	}
}

// saveBeforeLayers writes the harness's floor as an editor from before
// layers saved it (increment 78): version 6, with whatever stands where
// walls do, a pickup among them, in one row.
func saveBeforeLayers(t *testing.T, dir string, document *tilefloor.Document) content.Envelope {
	t.Helper()
	const beforeLayers = 6
	matches, err := filepath.Glob(filepath.Join(dir, "tilefloors", "*.json"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("floor files: %v %v", matches, err)
	}
	envelope := readFloorFile(t, dir)
	envelope.Version, envelope.Data = beforeLayers, encodeDocument(t, document)
	old, err := content.Encode(envelope)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(matches[0], old, 0o600); err != nil {
		t.Fatal(err)
	}

	return envelope
}

// journalOf writes a project's journal: one paint an entry, in order, each
// with the version of the editor that journalled it.
func journalOf(t *testing.T, dir string, saved content.Envelope, version int, cells ...tilefloor.Cell) {
	t.Helper()
	var journal []byte
	for index, cell := range cells {
		line, err := json.Marshal(map[string]any{
			"v": version, "seq": index + 1, "document": saved.ID, "revision": saved.Revision + uint64(index) + 1,
			"edit": tilefloor.PaintEdit, "args": json.RawMessage(paintArgs(t, cell)),
		})
		if err != nil {
			t.Fatal(err)
		}
		journal = append(append(journal, line...), '\n')
	}
	if err := os.WriteFile(filepath.Join(dir, ".berad", "journal.log"), journal, 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestAnOlderJournalIsReplayedAsItsEditorMeant opens a project an editor
// from before layers left with edits in its journal (increment 78). Then a
// cell held one thing where walls stand, a pickup among them. Its floor's
// pickups are moved to the layer of things before the journal is replayed,
// so each entry is replayed as that editor meant it: a pickup it rubbed
// out is gone, a wall it painted over a pickup stands alone, and a pickup
// it painted is on the layer of things. An edit made since is replayed
// after those, as it was made, when the project opens once more.
func TestAnOlderJournalIsReplayedAsItsEditorMeant(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	floorID := createProject(t, dir)
	document, err := tilefloor.NewDocument(16, 16, "grass")
	if err != nil {
		t.Fatal(err)
	}
	for col := range 2 {
		if _, err := document.Floor.SetTop(col, 0, "pickup.small"); err != nil {
			t.Fatal(err)
		}
	}
	const beforeLayers = 1
	journalOf(t, dir, saveBeforeLayers(t, dir, document), beforeLayers,
		tilefloor.Cell{Col: 0, Row: 0, Layer: tilefloor.LayerTop, Tile: ""},
		tilefloor.Cell{Col: 1, Row: 0, Layer: tilefloor.LayerTop, Tile: "wall"},
		tilefloor.Cell{Col: 2, Row: 0, Layer: tilefloor.LayerTop, Tile: "pickup.small"},
	)
	meant := func(h *harness, view *client.Client, door string) {
		t.Helper()
		since := [2]string{door, "pickup.small"}
		if door == "" {
			since = [2]string{"", ""}
		}
		for col, want := range [][2]string{{"", ""}, {"wall", ""}, {"", "pickup.small"}, since} {
			top := heldOn(t, view, h, tilefloor.LayerTop, col, 0)
			pickup := heldOn(t, view, h, tilefloor.LayerThings, col, 0)
			if top != want[0] || pickup != want[1] {
				t.Errorf("cell %d holds %q with pickup %q, want %q", col, top, pickup, want)
			}
		}
	}
	// With its first definitions made, the floor is not the project's
	// first document by name, which is the one a harness takes.
	h := start(t, dir, withDefinitions(t))
	h.floor = floorID
	view := h.dial(t, "")
	meant(h, view, "")
	mustCommand(t, view, h.floor, tilefloor.PaintEdit, "", tilefloor.PaintArgs{
		Cells: []tilefloor.Cell{{Col: 3, Row: 0, Layer: tilefloor.LayerThings, Tile: "pickup.small"}},
	})
	mustCommand(t, view, h.floor, tilefloor.PaintEdit, "", tilefloor.PaintArgs{
		Cells: []tilefloor.Cell{{Col: 3, Row: 0, Layer: tilefloor.LayerTop, Tile: "door"}},
	})
	meant(h, view, "door")

	crashed := t.TempDir()
	copyTree(t, dir, crashed)
	again := start(t, crashed, withDefinitions(t))
	again.floor = floorID
	meant(again, again.dial(t, ""), "door")
}

// TestAMoveBetweenLayersIsOneUndoStep carries out what a press of Move to…
// on a card of the Map sends (increment 82): paint commands that share a
// gesture, in each of which a cell is painted on one ground layer and
// cleared on the other together. One undo takes the whole move back and one
// redo puts it back, however many commands it was sent as; and a fill sent
// after it, under a gesture of its own, is a step of its own.
func TestAMoveBetweenLayersIsOneUndoStep(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	createProject(t, dir)
	h := start(t, dir, nil)
	view := h.dial(t, "")
	for col := range 4 {
		mustPaint(t, view, h.floor, col, 0, "water", "pond")
	}
	lifted := func(cols ...int) tilefloor.PaintArgs {
		var cells []tilefloor.Cell
		for _, col := range cols {
			cells = append(cells, tilefloor.Cell{Col: col, Row: 0, Layer: floor.SecondGround, Tile: "water"},
				tilefloor.Cell{Col: col, Row: 0, Layer: tilefloor.LayerGround, Tile: ""})
		}

		return tilefloor.PaintArgs{Cells: cells}
	}
	mustCommand(t, view, h.floor, tilefloor.PaintEdit, "cells-1", lifted(0, 1))
	mustCommand(t, view, h.floor, tilefloor.PaintEdit, "cells-1", lifted(2, 3))
	under := tilefloor.PaintArgs{Cells: nil}
	for col := range 4 {
		under.Cells = append(under.Cells, tilefloor.Cell{Col: col, Row: 0, Layer: tilefloor.LayerGround, Tile: "grass"})
	}
	mustCommand(t, view, h.floor, tilefloor.PaintEdit, "cells-2", under)
	holds := func(why, above, below string) {
		t.Helper()
		for col := range 4 {
			gotAbove, gotBelow := heldOn(t, view, h, floor.SecondGround, col, 0), heldOn(t, view, h, tilefloor.LayerGround, col, 0)
			if gotAbove != above || gotBelow != below {
				t.Fatalf("%s: at %d, Ground 2 holds %q and Ground 1 %q, want %q and %q", why, col, gotAbove, gotBelow, above, below)
			}
		}
	}
	holds("moved and filled under", "water", "grass")
	if _, err := undo(t, view); err != nil {
		t.Fatal(err)
	}
	holds("one undo takes back the fill alone", "water", "")
	if _, err := undo(t, view); err != nil {
		t.Fatal(err)
	}
	holds("a second takes back the whole move, both of its commands", "", "water")
	if _, err := redo(t, view); err != nil {
		t.Fatal(err)
	}
	holds("one redo puts the whole move back", "water", "")
	if _, err := redo(t, view); err != nil {
		t.Fatal(err)
	}
	holds("and a second the fill", "water", "grass")
}
