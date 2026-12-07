package tilefloor_test

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/bradhannah/berad-engine/editor/model"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
)

// on reads what one layer of a floor holds in a cell.
func on(t *testing.T, document *tilefloor.Document, layer string, col, row int) string {
	t.Helper()
	tile, err := document.Floor.On(layer, col, row)
	if err != nil {
		t.Fatal(err)
	}

	return tile
}

// TestPaintAndResizeNameTheLayersTheyNeed asks a paint and a resize which
// ground layers they put something on: each once, by the ID a floor's
// cells name it by, in the project's list of layers. A cell that is
// cleared needs no layer, and neither does one on the layer of walls or
// the layer of things, which every project has.
func TestPaintAndResizeNameTheLayersTheyNeed(t *testing.T) {
	t.Parallel()
	document, err := tilefloor.NewDocument(4, 4, "grass")
	if err != nil {
		t.Fatal(err)
	}
	cells := []tilefloor.Cell{
		{Col: 0, Row: 0, Layer: "ground-3", Tile: "water"},
		{Col: 1, Row: 0, Layer: "ground-3", Tile: "water"},
		{Col: 2, Row: 0, Layer: "ground-4", Tile: ""},
		{Col: 3, Row: 0, Layer: tilefloor.LayerTop, Tile: "wall"},
		{Col: 0, Row: 1, Layer: tilefloor.LayerThings, Tile: "pickup.small"},
		{Col: 1, Row: 1, Layer: tilefloor.LayerGround, Tile: "road"},
	}
	want := []model.Reference{
		{Document: floor.LayersID(), Item: "ground-3", Label: "the layer ground-3"},
		{Document: floor.LayersID(), Item: tilefloor.LayerGround, Label: "the layer ground"},
	}
	painted, err := (tilefloor.Paint{}).Needs(document, paintArgs(t, cells...))
	if err != nil || !slices.Equal(painted, want) {
		t.Fatalf("a paint needs %+v, want %+v (%v)", painted, want, err)
	}
	resized, err := (tilefloor.Resize{}).Needs(document, encode(t, tilefloor.ResizeArgs{
		Bounds: tilefloor.Bounds{Col: 0, Row: 0, Width: 4, Height: 4}, Ground: "grass", Cells: cells,
		Anchors: nil, Placements: nil, Sounds: nil, Portals: nil,
	}))
	if err != nil || !slices.Equal(resized, want) {
		t.Fatalf("a resize needs %+v, want %+v (%v)", resized, want, err)
	}
	if _, err := (tilefloor.Paint{}).Needs(document, json.RawMessage(`{"cells":7}`)); !errors.Is(err, model.ErrArgs) {
		t.Fatalf("arguments that cannot be read are refused: %v", err)
	}
}

// TestTheListOfLayersSaysWhatItHolds asks a project's list of layers for a
// layer by the ID a floor's cells name it by.
func TestTheListOfLayersSaysWhatItHolds(t *testing.T) {
	t.Parallel()
	layers := &tilefloor.LayersDocument{Layers: floor.StartingLayers()}
	var holder model.Holder = layers
	for item, want := range map[string]bool{
		tilefloor.LayerGround: true, floor.SecondGround: true, tilefloor.LayerTop: true, tilefloor.LayerThings: true,
		"ground-3": false, "": false,
	} {
		if got := holder.Holds(item); got != want {
			t.Errorf("holds %q: %v, want %v", item, got, want)
		}
	}
}

// TestAPaintFromBeforeLayersTakesThePickup replays a paint as an editor
// from before layers journalled it (increment 78). A cell then held one
// thing where walls stand, a pickup among them, so a wall painted there,
// or the cell rubbed out, took the pickup with it. Upgraded, the paint
// still does, and its inverse puts both back. A paint this program
// journalled is left as it is, and leaves the pickup.
func TestAPaintFromBeforeLayersTakesThePickup(t *testing.T) {
	t.Parallel()
	document, err := tilefloor.NewDocument(4, 4, "grass")
	if err != nil {
		t.Fatal(err)
	}
	for col := range 3 {
		if _, err := document.Floor.SetPickup(col, 0, "pickup.small"); err != nil {
			t.Fatal(err)
		}
	}
	const before, since = 1, 2
	args := paintArgs(t,
		tilefloor.Cell{Col: 0, Row: 0, Layer: tilefloor.LayerTop, Tile: "wall"},
		tilefloor.Cell{Col: 1, Row: 0, Layer: tilefloor.LayerTop, Tile: ""},
		tilefloor.Cell{Col: 2, Row: 0, Layer: tilefloor.LayerGround, Tile: "road"},
	)
	kept, err := (tilefloor.Paint{}).Upgrade(args, since)
	if err != nil || string(kept) != string(args) {
		t.Fatalf("a paint this program journalled is left as it is: %s %v", kept, err)
	}
	upgraded, err := (tilefloor.Paint{}).Upgrade(args, before)
	if err != nil {
		t.Fatal(err)
	}
	was := document.Clone()
	applied, err := (tilefloor.Paint{}).Apply(document, upgraded)
	if err != nil {
		t.Fatal(err)
	}
	for col, want := range [][2]string{{"wall", ""}, {"", ""}, {"", "pickup.small"}} {
		top, pickup := on(t, document, tilefloor.LayerTop, col, 0), on(t, document, tilefloor.LayerThings, col, 0)
		if top != want[0] || pickup != want[1] {
			t.Errorf("cell %d holds %q with pickup %q, want %q", col, top, pickup, want)
		}
	}
	if road := on(t, document, tilefloor.LayerGround, 2, 0); road != "road" {
		t.Fatalf("a cell painted on a ground layer is painted as it was: %q", road)
	}
	if _, err := (tilefloor.Paint{}).Apply(document, applied.Inverse); err != nil {
		t.Fatal(err)
	}
	restored, held := document.Floor, was.(*tilefloor.Document).Floor //nolint:forcetypeassert // A floor's own clone.
	if !restored.Equal(held) {
		t.Fatal("the inverse puts back the pickups the paint took")
	}
	if _, err := (tilefloor.Paint{}).Upgrade(json.RawMessage(`{"cells":7}`), before); !errors.Is(err, model.ErrArgs) {
		t.Fatalf("arguments that cannot be read are refused: %v", err)
	}
}

// TestLayersSetFromAStaleListAreRefused sets the list of layers from the
// list a window holds: the edit says which list it was made from, and is
// refused when the project's is no longer that one, so one window's change
// does not write over another's. With no list named it sets the list
// whatever it was, as an undo does.
func TestLayersSetFromAStaleListAreRefused(t *testing.T) {
	t.Parallel()
	document := &tilefloor.LayersDocument{Layers: floor.StartingLayers()}
	start := floor.StartingLayers()
	added, made, err := start.Added("")
	if err != nil {
		t.Fatal(err)
	}
	set := func(listed, was []floor.Layer) error {
		_, applyErr := (tilefloor.SetLayers{}).Apply(document, encode(t, tilefloor.LayersArgs{Listed: listed, Was: was}))

		return applyErr
	}
	if err := set(added.Listed, start.Listed); err != nil {
		t.Fatalf("a change made from the project's list goes through: %v", err)
	}
	renamed, err := start.Renamed(floor.SecondGround, "Water")
	if err != nil {
		t.Fatal(err)
	}
	err = set(renamed.Listed, start.Listed)
	if !errors.Is(err, tilefloor.ErrLayersChanged) || !errors.Is(err, model.ErrArgs) {
		t.Fatalf("a change made from a list since changed is refused: %v", err)
	}
	if _, _, kept := document.Layers.Find(made.ID); !kept || !slices.Equal(document.Layers.Listed, added.Listed) {
		t.Fatalf("a refused change leaves the list as it was: %+v", document.Layers.Listed)
	}
	if err := set(start.Listed, nil); err != nil || !slices.Equal(document.Layers.Listed, start.Listed) {
		t.Fatalf("with no list named the list is set whatever it was: %v", err)
	}
}
