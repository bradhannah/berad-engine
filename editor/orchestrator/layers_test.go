package orchestrator_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/bradhannah/berad-engine/editor/client"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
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
		mustCommand(t, view, floor.LayersID(), tilefloor.LayersEdit, "", tilefloor.LayersArgs{Listed: layers.Listed})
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
	result, err := command(t, view, floor.LayersID(), tilefloor.LayersEdit, "", tilefloor.LayersArgs{Listed: twice})
	refused(t, result, err, "another layer is already called")
	result, err = command(t, view, floor.LayersID(), tilefloor.LayersEdit, "", tilefloor.LayersArgs{
		Listed: moved.Listed[:len(moved.Listed)-1],
	})
	refused(t, result, err, "used by Floor 1")
	paintOn(t, view, h, made.ID, "water")
	without, err := moved.Without(made.ID)
	if err != nil {
		t.Fatal(err)
	}
	result, err = command(t, view, floor.LayersID(), tilefloor.LayersEdit, "", tilefloor.LayersArgs{Listed: without.Listed})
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
	mustCommand(t, lists, floor.LayersID(), tilefloor.LayersEdit, "", tilefloor.LayersArgs{Listed: added.Listed})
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
