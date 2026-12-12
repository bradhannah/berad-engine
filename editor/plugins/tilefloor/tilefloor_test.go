package tilefloor_test

import (
	"encoding/json"
	"errors"
	"image"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/bradhannah/berad-engine/editor/model"
	"github.com/bradhannah/berad-engine/editor/plugin"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/engine/ids"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

func registry(t *testing.T) *plugin.Registry {
	t.Helper()
	registry, err := plugin.NewRegistry(tilefloor.Plugin())
	if err != nil {
		t.Fatal(err)
	}
	return registry
}

func encode(t *testing.T, value any) json.RawMessage {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func paintArgs(t *testing.T, cells ...tilefloor.Cell) json.RawMessage {
	t.Helper()
	return encode(t, tilefloor.PaintArgs{Cells: cells})
}

func anchorID(seed byte) ids.ULID {
	var id ids.ULID
	id[15] = seed
	return id
}

// TestPaintMeetsUndoContract is the shared edit contract: apply then undo
// restores exactly the same data, including overlapping cells and every
// layer in one edit: two ground layers above the first, the layer of walls
// and the layer of things (increment 78).
func TestPaintMeetsUndoContract(t *testing.T) {
	t.Parallel()
	lookup := registry(t).Edit
	document, err := tilefloor.NewDocument(16, 16, "grass")
	if err != nil {
		t.Fatal(err)
	}
	random := rand.New(rand.NewPCG(1, 2))
	tiles := []string{"wall", "floor", "", "road", "door"}
	layers := []string{
		tilefloor.LayerGround, tilefloor.LayerTop, tilefloor.LayerThings, floor.SecondGround, "ground-3",
	}
	for range 500 {
		cells := make([]tilefloor.Cell, 1+random.IntN(20))
		for index := range cells {
			cells[index] = tilefloor.Cell{
				Col: random.IntN(16), Row: random.IntN(16),
				Layer: layers[random.IntN(len(layers))], Tile: tiles[random.IntN(len(tiles))],
			}
		}
		args := paintArgs(t, cells...)
		if err := model.VerifyUndo(document, tilefloor.Paint{}, args, lookup); err != nil {
			t.Fatal(err)
		}
		if _, err := (tilefloor.Paint{}).Apply(document, args); err != nil {
			t.Fatal(err)
		}
	}
}

// TestAMoveMeetsUndoContract paints each cell of a pond on the second
// ground layer and clears it on the first in one edit, as Move to… in the
// Map sends it (increment 82): the water is lifted off the first layer,
// the ground that counts in those cells is still water, and undoing the
// edit puts the floor back exactly.
func TestAMoveMeetsUndoContract(t *testing.T) {
	t.Parallel()
	lookup := registry(t).Edit
	document, err := tilefloor.NewDocument(4, 4, "grass")
	if err != nil {
		t.Fatal(err)
	}
	var cells []tilefloor.Cell
	for col := range 3 {
		if _, err := document.Floor.SetOn(tilefloor.LayerGround, col, 1, "water"); err != nil {
			t.Fatal(err)
		}
		cells = append(cells, tilefloor.Cell{Col: col, Row: 1, Layer: floor.SecondGround, Tile: "water"},
			tilefloor.Cell{Col: col, Row: 1, Layer: tilefloor.LayerGround, Tile: ""})
	}
	args := paintArgs(t, cells...)
	if err := model.VerifyUndo(document, tilefloor.Paint{}, args, lookup); err != nil {
		t.Fatal(err)
	}
	if _, err := (tilefloor.Paint{}).Apply(document, args); err != nil {
		t.Fatal(err)
	}
	for col := range 3 {
		above, errAbove := document.Floor.On(floor.SecondGround, col, 1)
		below, errBelow := document.Floor.On(tilefloor.LayerGround, col, 1)
		counts, errCounts := document.Floor.Ground(col, 1)
		if errAbove != nil || errBelow != nil || errCounts != nil || above != "water" || below != "" || counts != "water" {
			t.Fatalf("at %d the second layer holds %q, the first %q, and the ground that counts is %q", col, above, below, counts)
		}
	}
	if beside, err := document.Floor.On(tilefloor.LayerGround, 3, 1); err != nil || beside != "grass" {
		t.Fatalf("the grass beside the pond is as it was: %q %v", beside, err)
	}
}

// TestResizeMeetsUndoContract resizes a painted floor with anchors at random,
// growing and shrinking on every side: each resize, and the inverse it
// returns, restores exactly what was there.
func TestResizeMeetsUndoContract(t *testing.T) {
	t.Parallel()
	lookup := registry(t).Edit
	document, err := tilefloor.NewDocumentAt(floor.Centered(8, 6), "grass")
	if err != nil {
		t.Fatal(err)
	}
	random := rand.New(rand.NewPCG(3, 4))
	for seed := range byte(6) {
		bounds := document.Floor.Bounds()
		col, row := bounds.Min.X+random.IntN(bounds.Dx()), bounds.Min.Y+random.IntN(bounds.Dy())
		if _, err := document.Floor.SetTop(col, row, "wall.a"); err != nil {
			t.Fatal(err)
		}
		if _, err := document.Floor.SetGround(col, row, "road"); err != nil {
			t.Fatal(err)
		}
		for layer, tile := range map[string]string{floor.SecondGround: "water", tilefloor.LayerThings: "pickup.small"} {
			if _, err := document.Floor.SetOn(layer, bounds.Min.X+random.IntN(bounds.Dx()), row, tile); err != nil {
				t.Fatal(err)
			}
		}
		if _, taken := document.Floor.AnchorAt(col, row); !taken {
			spot := floor.Anchor{ID: anchorID(seed + 1), Name: "Spot " + string(rune('A'+seed)), Col: col, Row: row}
			if err := document.Floor.InsertAnchor(int(seed), spot); err != nil {
				t.Fatal(err)
			}
		}
		if _, taken := document.Floor.PlacementAt(col, row); !taken {
			placed := floor.Placement{ID: anchorID(seed + 20), NPC: anchorID(seed + 40), Col: col, Row: row}
			if err := document.Floor.InsertPlacement(int(seed), placed); err != nil {
				t.Fatal(err)
			}
		}
	}
	grounds := []string{"grass", "", "floor"}
	for range 200 {
		bounds := document.Floor.Bounds()
		next := image.Rect(
			bounds.Min.X+random.IntN(5)-2, bounds.Min.Y+random.IntN(5)-2,
			bounds.Max.X+random.IntN(5)-2, bounds.Max.Y+random.IntN(5)-2,
		)
		if next == bounds || next.Dx() < 1 || next.Dy() < 1 {
			continue
		}
		args := encode(t, tilefloor.ResizeArgs{
			Bounds: tilefloor.BoundsOf(next), Ground: grounds[random.IntN(len(grounds))], Cells: nil, Anchors: nil,
			Placements: nil, Sounds: nil,
		})
		if err := model.VerifyUndo(document, tilefloor.Resize{}, args, lookup); err != nil {
			t.Fatal(err)
		}
		applied, err := (tilefloor.Resize{}).Apply(document, args)
		if err != nil {
			t.Fatal(err)
		}
		if err := model.VerifyUndo(document, tilefloor.Resize{}, applied.Inverse, lookup); err != nil {
			t.Fatalf("the inverse of a resize must itself undo exactly: %v", err)
		}
	}
}

// TestResizeRestoresWhatItRemoved shrinks a floor past a wall, an anchor,
// water on the second ground layer and a pickup, then applies the inverse:
// each comes back in the same place.
func TestResizeRestoresWhatItRemoved(t *testing.T) {
	t.Parallel()
	document, err := tilefloor.NewDocument(4, 3, "grass")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := document.Floor.SetTop(3, 1, "wall.b"); err != nil {
		t.Fatal(err)
	}
	for layer, tile := range map[string]string{floor.SecondGround: "water", tilefloor.LayerThings: "pickup.small"} {
		if _, err := document.Floor.SetOn(layer, 3, 2, tile); err != nil {
			t.Fatal(err)
		}
	}
	if err := document.Floor.InsertAnchor(0, floor.Anchor{ID: anchorID(1), Name: "Edge", Col: 3, Row: 2}); err != nil {
		t.Fatal(err)
	}
	if err := document.Floor.InsertSound(0, floor.Sound{ID: anchorID(2), Cue: "brook", Col: 3, Row: 0}); err != nil {
		t.Fatal(err)
	}
	shrink := tilefloor.ResizeArgs{Bounds: tilefloor.Bounds{Col: -1, Row: 0, Width: 4, Height: 3}, Ground: "road"}
	applied, err := (tilefloor.Resize{}).Apply(document, encode(t, shrink))
	if err != nil {
		t.Fatal(err)
	}
	if document.Floor.In(3, 1) || len(document.Floor.Anchors()) != 0 {
		t.Fatal("the right column should be gone with its anchor")
	}
	if ground, _ := document.Floor.Ground(-1, 0); ground != "road" { //nolint:errcheck // On the floor.
		t.Fatalf("new column ground %q", ground)
	}
	if !slices.Contains(applied.Touched, tilefloor.BoundsKey) ||
		!slices.Contains(applied.Touched, tilefloor.CellKey(tilefloor.LayerTop, 3, 1)) ||
		!slices.Contains(applied.Touched, tilefloor.CellKey(floor.SecondGround, 3, 2)) ||
		!slices.Contains(applied.Touched, tilefloor.CellKey(tilefloor.LayerThings, -1, 0)) ||
		!slices.Contains(applied.Touched, tilefloor.AnchorKey(anchorID(1))) {
		t.Fatalf("touched %v", applied.Touched)
	}
	if _, err := (tilefloor.Resize{}).Apply(document, applied.Inverse); err != nil {
		t.Fatal(err)
	}
	if top, _ := document.Floor.Top(3, 1); top != "wall.b" { //nolint:errcheck // On the floor.
		t.Fatalf("restored wall %q", top)
	}
	water, _ := document.Floor.GroundOn(floor.SecondGround, 3, 2) //nolint:errcheck // On the floor.
	under, _ := document.Floor.GroundOn(floor.LayerGround, 3, 2)  //nolint:errcheck // On the floor.
	pickup, _ := document.Floor.Pickup(3, 2)                      //nolint:errcheck // On the floor.
	if water != "water" || under != "grass" || pickup != "pickup.small" {
		t.Fatalf("restored water %q over %q, with pickup %q", water, under, pickup)
	}
	if _, found := document.Floor.AnchorAt(3, 2); !found || document.Floor.In(-1, 0) {
		t.Fatal("undo should restore the anchor and remove the added column")
	}
	if _, found := document.Floor.SoundAt(3, 0); !found {
		t.Fatal("undo should restore the ambient sound")
	}
}

func TestResizeRejectsBadArguments(t *testing.T) {
	t.Parallel()
	document, err := tilefloor.NewDocument(4, 4, "grass")
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []tilefloor.ResizeArgs{
		{Bounds: tilefloor.Bounds{Col: 0, Row: 0, Width: 4, Height: 4}},
		{Bounds: tilefloor.Bounds{Col: 0, Row: 0, Width: 0, Height: 4}},
		{Bounds: tilefloor.Bounds{Col: 0, Row: 0, Width: 5, Height: 4}, Cells: []tilefloor.Cell{
			{Col: 1, Row: 1, Layer: tilefloor.LayerTop, Tile: "wall"},
		}},
		{Bounds: tilefloor.Bounds{Col: 0, Row: 0, Width: 5, Height: 4}, Anchors: []tilefloor.AddAnchorArgs{
			{Anchor: floor.Anchor{ID: anchorID(2), Name: "Inside", Col: 0, Row: 0}, Index: 0},
		}},
		{Bounds: tilefloor.Bounds{Col: -300, Row: 0, Width: 304, Height: 300}},
		{Bounds: tilefloor.Bounds{Col: 0, Row: 0, Width: 5, Height: 4}, Cells: []tilefloor.Cell{
			{Col: 4, Row: 1, Layer: "", Tile: "wall"},
		}},
	} {
		if _, err := (tilefloor.Resize{}).Apply(document, encode(t, bad)); !errors.Is(err, model.ErrArgs) {
			t.Fatalf("%+v: %v", bad, err)
		}
	}
	if document.Floor.Bounds() != image.Rect(0, 0, 4, 4) {
		t.Fatal("a refused resize changed the floor")
	}
}

func TestPaintIsAllOrNothing(t *testing.T) {
	t.Parallel()
	document, err := tilefloor.NewDocument(4, 4, "grass")
	if err != nil {
		t.Fatal(err)
	}
	before, err := document.Encode()
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range []json.RawMessage{
		paintArgs(t,
			tilefloor.Cell{Col: 0, Row: 0, Layer: tilefloor.LayerTop, Tile: "wall"},
			tilefloor.Cell{Col: 9, Row: 0, Layer: tilefloor.LayerTop, Tile: "wall"}),
		paintArgs(t,
			tilefloor.Cell{Col: 0, Row: 0, Layer: tilefloor.LayerTop, Tile: "wall"},
			tilefloor.Cell{Col: 1, Row: 0, Layer: " sky", Tile: "cloud"}),
		paintArgs(t,
			tilefloor.Cell{Col: 0, Row: 0, Layer: tilefloor.LayerTop, Tile: "wall"},
			tilefloor.Cell{Col: 1, Row: 0, Layer: "", Tile: "cloud"}),
		paintArgs(t, tooManyLayers()...),
	} {
		if _, err := (tilefloor.Paint{}).Apply(document, args); !errors.Is(err, model.ErrArgs) {
			t.Fatalf("err = %v", err)
		}
	}
	after, err := document.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("failed paint changed the document")
	}
}

func TestPaintReportsTouchedCells(t *testing.T) {
	t.Parallel()
	document, err := tilefloor.NewDocument(4, 4, "grass")
	if err != nil {
		t.Fatal(err)
	}
	args := paintArgs(t, tilefloor.Cell{Col: 2, Row: 3, Layer: tilefloor.LayerTop, Tile: "wall"})
	applied, err := (tilefloor.Paint{}).Apply(document, args)
	if err != nil {
		t.Fatal(err)
	}
	if len(applied.Touched) != 1 || applied.Touched[0] != tilefloor.CellKey(tilefloor.LayerTop, 2, 3) {
		t.Fatalf("touched = %v", applied.Touched)
	}
	if tilefloor.CellKey(tilefloor.LayerGround, 2, 3) == applied.Touched[0] {
		t.Fatal("the two layers of a cell must not clash")
	}
}

// TestAnchorEditsMeetUndoContract covers adding, moving, renaming and removing
// anchors, whose inverses use a different edit kind.
func TestAnchorEditsMeetUndoContract(t *testing.T) {
	t.Parallel()
	lookup := registry(t).Edit
	document, err := tilefloor.NewDocument(8, 8, "grass")
	if err != nil {
		t.Fatal(err)
	}
	add := func(seed byte, name string, col, row, index int) {
		t.Helper()
		args := encode(t, tilefloor.AddAnchorArgs{
			Anchor: floor.Anchor{ID: anchorID(seed), Name: name, Col: col, Row: row}, Index: index,
		})
		if err := model.VerifyUndo(document, tilefloor.AddAnchor{}, args, lookup); err != nil {
			t.Fatal(err)
		}
		if _, err := (tilefloor.AddAnchor{}).Apply(document, args); err != nil {
			t.Fatal(err)
		}
	}
	add(1, "Door", 1, 1, 0)
	add(2, "Desk", 2, 2, 0)
	add(3, "Bed", 3, 3, 1)
	update := encode(t, tilefloor.UpdateAnchorArgs{Anchor: floor.Anchor{ID: anchorID(3), Name: "Cot", Col: 7, Row: 7}})
	if err := model.VerifyUndo(document, tilefloor.UpdateAnchor{}, update, lookup); err != nil {
		t.Fatal(err)
	}
	for _, seed := range []byte{1, 2, 3} {
		remove := encode(t, tilefloor.RemoveAnchorArgs{ID: anchorID(seed)})
		if err := model.VerifyUndo(document, tilefloor.RemoveAnchor{}, remove, lookup); err != nil {
			t.Fatal(err)
		}
	}
	clash := encode(t, tilefloor.AddAnchorArgs{
		Anchor: floor.Anchor{ID: anchorID(4), Name: "door", Col: 0, Row: 0}, Index: 0,
	})
	if _, err := (tilefloor.AddAnchor{}).Apply(document, clash); !errors.Is(err, model.ErrArgs) {
		t.Fatalf("duplicate name: %v", err)
	}
}

// TestAddAnchorPrepareAssignsID checks that the orchestrator-side step gives a
// new anchor its permanent ID once, and leaves a complete argument set alone.
// TestPlacementEditsMeetUndoContract places, moves and removes an NPC,
// checking each edit restores the floor exactly when undone, and that the
// floor lists the NPCs it places for where-used.
func TestPlacementEditsMeetUndoContract(t *testing.T) {
	t.Parallel()
	lookup := registry(t).Edit
	document, err := tilefloor.NewDocumentAt(floor.Centered(6, 6), "grass")
	if err != nil {
		t.Fatal(err)
	}
	clerk := floor.Placement{ID: anchorID(1), NPC: anchorID(9), Col: 0, Row: 0}
	add := encode(t, tilefloor.AddPlacementArgs{Placement: clerk, Index: 0})
	if err := model.VerifyUndo(document, tilefloor.AddPlacement{}, add, lookup); err != nil {
		t.Fatal(err)
	}
	if _, err := (tilefloor.AddPlacement{}).Apply(document, add); err != nil {
		t.Fatal(err)
	}
	moved := clerk
	moved.Col = 2
	for _, check := range []struct {
		kind model.EditKind
		args json.RawMessage
	}{
		{tilefloor.UpdatePlacement{}, encode(t, tilefloor.UpdatePlacementArgs{Placement: moved})},
		{tilefloor.RemovePlacement{}, encode(t, tilefloor.RemovePlacementArgs{ID: clerk.ID})},
	} {
		if err := model.VerifyUndo(document, check.kind, check.args, lookup); err != nil {
			t.Fatalf("%s: %v", check.kind.Name(), err)
		}
	}
	crowded := floor.Placement{ID: anchorID(2), NPC: anchorID(10), Col: 0, Row: 0}
	if _, err := (tilefloor.AddPlacement{}).Apply(document, encode(t, tilefloor.AddPlacementArgs{
		Placement: crowded, Index: 1,
	})); !errors.Is(err, model.ErrArgs) {
		t.Fatalf("one NPC per cell: %v", err)
	}
	references := placed(document.References())
	if len(references) != 1 || references[0].Document != clerk.NPC || references[0].Label != "placed at 0, 0" {
		t.Fatalf("references %+v", references)
	}
	prepared, err := (tilefloor.AddPlacement{}).Prepare(document, encode(t, tilefloor.AddPlacementArgs{
		Placement: floor.Placement{ID: anchorID(0), NPC: anchorID(10), Col: 1, Row: 1}, Index: 1,
	}), func() (ids.ULID, error) { return anchorID(30), nil })
	if err != nil || !strings.Contains(string(prepared), anchorID(30).String()) {
		t.Fatalf("a new placement gets its ID when prepared: %s %v", prepared, err)
	}
}

func TestAddAnchorPrepareAssignsID(t *testing.T) {
	t.Parallel()
	document, err := tilefloor.NewDocument(4, 4, "grass")
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	source := func() (ids.ULID, error) {
		calls++
		return anchorID(9), nil
	}
	args := encode(t, tilefloor.AddAnchorArgs{Anchor: floor.Anchor{ID: ids.ULID{}, Name: "Spot", Col: 0, Row: 0}, Index: 0})
	prepared, err := (tilefloor.AddAnchor{}).Prepare(document, args, source)
	if err != nil {
		t.Fatal(err)
	}
	var add tilefloor.AddAnchorArgs
	if err := json.Unmarshal(prepared, &add); err != nil || add.Anchor.ID != anchorID(9) {
		t.Fatalf("prepared %s %v", prepared, err)
	}
	again, err := (tilefloor.AddAnchor{}).Prepare(document, prepared, source)
	if err != nil || string(again) != string(prepared) || calls != 1 {
		t.Fatalf("preparing twice changed the arguments: %s %d %v", again, calls, err)
	}
	if document.CanPick(tilefloor.PickAnchor) {
		t.Fatal("an empty floor has nothing to pick")
	}
}

func TestRegistryRejectsDuplicates(t *testing.T) {
	t.Parallel()
	registry := registry(t)
	for _, name := range []string{
		tilefloor.PaintEdit, tilefloor.AddAnchorEdit, tilefloor.RemoveAnchorEdit, tilefloor.UpdateAnchorEdit,
	} {
		if _, ok := registry.Edit(name); !ok {
			t.Fatalf("%s not registered", name)
		}
	}
	if _, ok := registry.Document("tilefloor"); !ok {
		t.Fatal("document type not registered")
	}
	if _, err := plugin.NewRegistry(tilefloor.Plugin(), tilefloor.Plugin()); !errors.Is(err, plugin.ErrDuplicate) {
		t.Fatalf("duplicate plug-in: %v", err)
	}
	renamed := tilefloor.Plugin()
	renamed.Name = "other"
	renamed.Documents = nil
	if _, err := plugin.NewRegistry(tilefloor.Plugin(), renamed); !errors.Is(err, plugin.ErrDuplicate) {
		t.Fatalf("duplicate edit: %v", err)
	}
}

// TestSoundEditsMeetUndoContract places, moves and removes an ambient sound,
// checking each edit restores the floor exactly when undone, and that the
// floor lists its sounds' cues for where-used.
func TestSoundEditsMeetUndoContract(t *testing.T) {
	t.Parallel()
	lookup := registry(t).Edit
	document, err := tilefloor.NewDocumentAt(floor.Centered(6, 6), "grass")
	if err != nil {
		t.Fatal(err)
	}
	fountain := floor.Sound{ID: anchorID(1), Cue: "town/fountain", Col: 0, Row: 0}
	add := encode(t, tilefloor.AddSoundArgs{Sound: fountain, Index: 0})
	if err := model.VerifyUndo(document, tilefloor.AddSound{}, add, lookup); err != nil {
		t.Fatal(err)
	}
	if _, err := (tilefloor.AddSound{}).Apply(document, add); err != nil {
		t.Fatal(err)
	}
	moved := fountain
	moved.Col = 2
	for _, check := range []struct {
		kind model.EditKind
		args json.RawMessage
	}{
		{tilefloor.UpdateSound{}, encode(t, tilefloor.UpdateSoundArgs{Sound: moved})},
		{tilefloor.RemoveSound{}, encode(t, tilefloor.RemoveSoundArgs{ID: fountain.ID})},
	} {
		if err := model.VerifyUndo(document, check.kind, check.args, lookup); err != nil {
			t.Fatalf("%s: %v", check.kind.Name(), err)
		}
	}
	references := placed(document.References())
	if len(references) != 1 || references[0].Document != model.AudioLibraryID() ||
		references[0].Item != "town/fountain" {
		t.Fatalf("references %+v", references)
	}
	prepared, err := (tilefloor.AddSound{}).Prepare(document, encode(t, tilefloor.AddSoundArgs{
		Sound: floor.Sound{ID: anchorID(0), Cue: "brook", Col: 1, Row: 1}, Index: 1,
	}), func() (ids.ULID, error) { return anchorID(30), nil })
	if err != nil || !strings.Contains(string(prepared), anchorID(30).String()) {
		t.Fatalf("a new sound gets its ID when prepared: %s %v", prepared, err)
	}
}

// TestPortalEditsMeetUndoContract adds, changes and removes a portal,
// checking each edit restores the floor exactly when undone, that a resize
// which takes a portal off the floor puts it back when undone, and that the
// floor lists the anchor each portal leads to for where-used.
func TestPortalEditsMeetUndoContract(t *testing.T) {
	t.Parallel()
	lookup := registry(t).Edit
	document, err := tilefloor.NewDocumentAt(floor.Centered(6, 6), "grass")
	if err != nil {
		t.Fatal(err)
	}
	leads := floor.AnchorRef{Floor: anchorID(40), Anchor: anchorID(41)}
	door := floor.Portal{ID: anchorID(1), Col: 2, Row: 0, To: leads, Change: floor.ChangeCut}
	add := encode(t, tilefloor.AddPortalArgs{Portal: door, Index: 0})
	if err := model.VerifyUndo(document, tilefloor.AddPortal{}, add, lookup); err != nil {
		t.Fatal(err)
	}
	if _, err := (tilefloor.AddPortal{}).Apply(document, add); err != nil {
		t.Fatal(err)
	}
	fades := door
	fades.Col, fades.Change = 1, floor.ChangeFade
	shrunk := floor.Centered(6, 6)
	shrunk.Max.X = 2
	for _, check := range []struct {
		kind model.EditKind
		args json.RawMessage
	}{
		{tilefloor.UpdatePortal{}, encode(t, tilefloor.UpdatePortalArgs{Portal: fades})},
		{tilefloor.Resize{}, encode(t, tilefloor.ResizeArgs{
			Bounds: tilefloor.BoundsOf(shrunk), Ground: "grass", Cells: nil, Anchors: nil, Placements: nil, Sounds: nil,
			Portals: nil,
		})},
		{tilefloor.RemovePortal{}, encode(t, tilefloor.RemovePortalArgs{ID: door.ID})},
	} {
		if err := model.VerifyUndo(document, check.kind, check.args, lookup); err != nil {
			t.Fatalf("%s: %v", check.kind.Name(), err)
		}
	}
	references := placed(document.References())
	if len(references) != 1 || references[0].Document != leads.Floor || references[0].Item != leads.Anchor.String() ||
		references[0].Label != tilefloor.PortalLabel+"2, 0" {
		t.Fatalf("references %+v", references)
	}
	nowhere := door
	nowhere.ID, nowhere.Col = anchorID(2), 0
	nowhere.To = floor.AnchorRef{Floor: ids.ULID{}, Anchor: ids.ULID{}}
	if _, err := (tilefloor.AddPortal{}).Apply(document, encode(t, tilefloor.AddPortalArgs{Portal: nowhere, Index: 1})); !errors.Is(err, model.ErrArgs) {
		t.Fatalf("a portal that leads nowhere is refused: %v", err)
	}
	prepared, err := (tilefloor.AddPortal{}).Prepare(document, encode(t, tilefloor.AddPortalArgs{
		Portal: floor.Portal{ID: anchorID(0), Col: 1, Row: 1, To: leads, Change: floor.ChangeCut}, Index: 1,
	}), func() (ids.ULID, error) { return anchorID(30), nil })
	if err != nil || !strings.Contains(string(prepared), anchorID(30).String()) {
		t.Fatalf("a new portal gets its ID when prepared: %s %v", prepared, err)
	}
}

// placed leaves out a floor's references to the definitions its cells name
// (increment 71), which every floor with any ground has, so a test can count
// the rest.
func placed(references []model.Reference) []model.Reference {
	var rest []model.Reference
	for _, reference := range references {
		if !strings.HasPrefix(reference.Label, tilefloor.CellsLabel) {
			rest = append(rest, reference)
		}
	}

	return rest
}

// TestAFloorRefersToTheDefinitionsItsCellsName lists each definition a
// floor's cells name, with how many cells, by the document that holds it:
// a built-in stand-in's own, or the one a cell holds the ID of.
func TestAFloorRefersToTheDefinitionsItsCellsName(t *testing.T) {
	t.Parallel()
	document, err := tilefloor.NewDocument(3, 2, "grass")
	if err != nil {
		t.Fatal(err)
	}
	own := anchorID(40)
	if _, err := document.Floor.SetTop(1, 1, own.String()); err != nil {
		t.Fatal(err)
	}
	if _, err := document.Floor.SetGround(0, 0, "no-such-thing"); err != nil {
		t.Fatal(err)
	}
	if _, err := document.Floor.SetGroundOn(floor.SecondGround, 2, 1, "grass"); err != nil {
		t.Fatal(err)
	}
	grass, _ := tiles.BuiltInID("grass")
	found, layers := map[ids.ULID]string{}, map[string]string{}
	for _, reference := range document.References() {
		if reference.Document == floor.LayersID() {
			layers[reference.Item] = reference.Label

			continue
		}
		found[reference.Document] = reference.Label
	}
	if len(found) != 2 || found[grass] != tilefloor.CellsLabel+"6" || found[own] != tilefloor.CellsLabel+"1" {
		t.Fatalf("the floor names grass on 6 cells and its author's own thing on 1: %v", found)
	}
	// Each layer its cells are on is named too, with how many (increment
	// 78), so a layer's place in the Project window can say where it is used.
	if len(layers) != 3 || layers[floor.LayerGround] != tilefloor.CellsLabel+"6" ||
		layers[floor.SecondGround] != tilefloor.CellsLabel+"1" || layers[floor.LayerTop] != tilefloor.CellsLabel+"1" {
		t.Fatalf("the floor names the layers its cells are on: %v", layers)
	}
}

// tooManyLayers paints a ground on one ground layer more than a floor may
// hold cells for.
func tooManyLayers() []tilefloor.Cell {
	cells := make([]tilefloor.Cell, 0, floor.MaxGroundLayers)
	for number := range floor.MaxGroundLayers {
		cells = append(cells, tilefloor.Cell{Col: 0, Row: 0, Layer: "extra-" + strconv.Itoa(number), Tile: "grass"})
	}

	return cells
}
