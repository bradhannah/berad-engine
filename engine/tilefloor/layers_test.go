package tilefloor_test

import (
	"encoding/json"
	"errors"
	"image"
	"slices"
	"strings"
	"testing"

	"github.com/bradhannah/berad-engine/engine/content"
	"github.com/bradhannah/berad-engine/engine/tilefloor"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// TestTheLayersAProjectStartsWith: a project starts with Things, Walls and
// doors and two ground layers, read top first; a floor is given its ground
// layers lowest first; and the list reads back as it was saved.
func TestTheLayersAProjectStartsWith(t *testing.T) {
	t.Parallel()
	layers := tilefloor.StartingLayers()
	if err := layers.Validate(); err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(layers.Listed))
	for _, layer := range layers.Listed {
		names = append(names, layer.Name)
	}
	if want := []string{"Things", "Walls and doors", "Ground 2", "Ground 1"}; !slices.Equal(names, want) {
		t.Fatalf("a project starts with %q, want %q", names, want)
	}
	if got := layers.Grounds(); !slices.Equal(got, []string{tilefloor.LayerGround, tilefloor.SecondGround}) {
		t.Fatalf("the ground layers, lowest first, are %q", got)
	}
	if layer, place, found := layers.Find(tilefloor.SecondGround); !found || place != 2 || layer.Name != "Ground 2" {
		t.Fatalf("found %+v at %d", layer, place)
	}
	if _, place, found := layers.Find("nowhere"); found || place != -1 {
		t.Fatal("a layer the list does not hold is not found")
	}
	data, err := layers.Encode()
	if err != nil {
		t.Fatal(err)
	}
	read, err := tilefloor.DecodeLayers(data)
	if err != nil || !slices.Equal(read.Listed, layers.Listed) {
		t.Fatalf("read back %+v: %v", read, err)
	}
	if tilefloor.LayersFormat().Name != tilefloor.LayersFormatName || tilefloor.LayersID().IsZero() {
		t.Fatal("the layers have a format and an ID of their own")
	}
}

// TestAListOfLayersThatIsNotAllowed: Things and Walls and doors keep their
// places above the grounds, the first ground layer always remains, and no
// two layers share a name or an ID.
func TestAListOfLayersThatIsNotAllowed(t *testing.T) {
	t.Parallel()
	ground := func(id, name string) tilefloor.Layer {
		return tilefloor.Layer{ID: id, Name: name, Holds: tilefloor.HoldsGrounds}
	}
	start := tilefloor.StartingLayers().Listed
	many := slices.Clone(start)
	for len(many) <= tilefloor.MaxLayers {
		many = append(many, ground("more-"+strings.Repeat("x", len(many)), "More "+strings.Repeat("x", len(many))))
	}
	for name, listed := range map[string][]tilefloor.Layer{
		"no ground layer at all":         start[:2],
		"walls above things":             {start[1], start[0], start[2], start[3]},
		"a ground layer above the walls": {start[0], start[2], start[1], start[3]},
		"the first ground layer gone":    {start[0], start[1], start[2]},
		"a name used twice":              {start[0], start[1], ground("ground-2", "ground 1"), start[3]},
		"an ID used twice":               {start[0], start[1], ground("ground", "Other"), start[3]},
		"a name with nothing in it":      {start[0], start[1], ground("ground-2", " "), start[3]},
		"a second layer of walls":        {start[0], start[1], {ID: "more", Name: "More", Holds: tilefloor.HoldsWalls}, start[3]},
		"more than a project may have":   many,
	} {
		err := tilefloor.Layers{Listed: listed}.Validate()
		if !errors.Is(err, tilefloor.ErrLayers) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := tilefloor.DecodeLayers(json.RawMessage(`{"listed":[]}`)); !errors.Is(err, tilefloor.ErrLayers) {
		t.Errorf("a saved list with nothing in it: %v", err)
	}
	if _, err := tilefloor.DecodeLayers(json.RawMessage(`{`)); !errors.Is(err, tilefloor.ErrLayers) {
		t.Errorf("a saved list that cannot be read: %v", err)
	}
}

// TestTheGroundThatCounts: a cell's ground is the one on the highest ground
// layer that holds one there, so water painted over grass is water and the
// grass is still under it.
func TestTheGroundThatCounts(t *testing.T) {
	t.Parallel()
	floor, err := tilefloor.New(3, 2, "grass")
	if err != nil {
		t.Fatal(err)
	}
	ground := func() string {
		got, err := floor.Ground(1, 1)
		if err != nil {
			t.Fatal(err)
		}

		return got
	}
	if previous, err := floor.SetGroundOn(tilefloor.SecondGround, 1, 1, "water"); err != nil || previous != "" {
		t.Fatalf("water over grass: %q %v", previous, err)
	}
	under, err := floor.GroundOn(tilefloor.LayerGround, 1, 1)
	if ground() != "water" || err != nil || under != "grass" {
		t.Fatalf("the ground that counts is %q, with %q under it", ground(), under)
	}
	if beside, _ := floor.Ground(0, 1); beside != "grass" { //nolint:errcheck // On the floor.
		t.Fatalf("a cell with nothing over it counts its first layer: %q", beside)
	}
	setGround(t, floor, 1, 1, "")
	if ground() != "water" {
		t.Fatalf("with nothing under it the water still counts: %q", ground())
	}
	if previous, err := floor.SetGroundOn(tilefloor.SecondGround, 1, 1, ""); err != nil || previous != "water" {
		t.Fatalf("rubbing the water out: %q %v", previous, err)
	}
	if ground() != "" {
		t.Fatalf("a cell with no ground on any layer has none: %q", ground())
	}
	if _, err := floor.SetGroundOn(tilefloor.LayerTop, 1, 1, "wall"); !errors.Is(err, tilefloor.ErrLayer) {
		t.Fatalf("the layer of walls holds no ground: %v", err)
	}
	if _, err := floor.GroundOn(tilefloor.LayerThings, 1, 1); !errors.Is(err, tilefloor.ErrLayer) {
		t.Fatalf("the layer of things holds no ground: %v", err)
	}
	if _, err := floor.SetGroundOn(tilefloor.SecondGround, 9, 9, "water"); !errors.Is(err, tilefloor.ErrBounds) {
		t.Fatalf("a cell off the floor: %v", err)
	}
}

// TestALayerByName reads and writes a cell by the name of its layer, as an
// edit does: what stands on it, its pickup, and its ground on any ground
// layer.
func TestALayerByName(t *testing.T) {
	t.Parallel()
	floor, err := tilefloor.New(2, 2, "grass")
	if err != nil {
		t.Fatal(err)
	}
	for layer, tile := range map[string]string{
		tilefloor.LayerTop: "door", tilefloor.LayerThings: "pickup.small", tilefloor.SecondGround: "water",
	} {
		if previous, err := floor.SetOn(layer, 1, 0, tile); err != nil || previous != "" {
			t.Fatalf("%s: %q %v", layer, previous, err)
		}
		if got, err := floor.On(layer, 1, 0); err != nil || got != tile {
			t.Fatalf("%s holds %q: %v", layer, got, err)
		}
	}
	top, _ := floor.Top(1, 0)       //nolint:errcheck // On the floor.
	pickup, _ := floor.Pickup(1, 0) //nolint:errcheck // On the floor.
	if top != "door" || pickup != "pickup.small" {
		t.Fatalf("a door with a pickup in its doorway: %q %q", top, pickup)
	}
	if got, err := floor.On(tilefloor.LayerGround, 1, 0); err != nil || got != "grass" {
		t.Fatalf("the first ground layer holds %q: %v", got, err)
	}
	want := []string{tilefloor.LayerGround, tilefloor.SecondGround, tilefloor.LayerTop, tilefloor.LayerThings}
	if got := floor.Rows(); !slices.Equal(got, want) {
		t.Fatalf("the floor holds cells for %q, want %q", got, want)
	}
	if counts := floor.Counts(); counts["grass"] != 4 || counts["water"] != 1 || counts["pickup.small"] != 1 {
		t.Fatalf("every layer is counted: %v", counts)
	}
	if !tilefloor.IsGroundLayer("anything") || tilefloor.IsGroundLayer(tilefloor.LayerTop) ||
		tilefloor.IsGroundLayer(tilefloor.LayerThings) || tilefloor.IsGroundLayer("") {
		t.Fatal("any name but the walls' and the things' is a ground layer's")
	}
}

// TestTheOrderOfAFloorsGroundLayers: the project says which ground layer is
// above which, and a floor follows it without its cells changing. A layer
// the project no longer names keeps its cells and lies above the rest.
func TestTheOrderOfAFloorsGroundLayers(t *testing.T) {
	t.Parallel()
	floor, err := tilefloor.New(2, 1, "grass")
	if err != nil {
		t.Fatal(err)
	}
	if got := floor.GroundLayers(); !slices.Equal(got, []string{tilefloor.LayerGround}) {
		t.Fatalf("a new floor is read by its first ground layer: %q", got)
	}
	for layer, tile := range map[string]string{tilefloor.SecondGround: "water", "ground-3": "bridge"} {
		if _, err := floor.SetGroundOn(layer, 0, 0, tile); err != nil {
			t.Fatal(err)
		}
	}
	counts := func() string {
		got, _ := floor.Ground(0, 0) //nolint:errcheck // On the floor.

		return got
	}
	if counts() != "bridge" {
		t.Fatalf("until it is given the project's, a floor reads its layers by name: %q", counts())
	}
	floor.UseLayers([]string{tilefloor.LayerGround, "ground-3", tilefloor.SecondGround})
	want := []string{tilefloor.LayerGround, "ground-3", tilefloor.SecondGround}
	if got := floor.GroundLayers(); counts() != "water" || !slices.Equal(got, want) {
		t.Fatalf("by the project's order the water is on top: %q, layers %q", counts(), got)
	}
	floor.UseLayers([]string{tilefloor.LayerGround, tilefloor.SecondGround})
	want = []string{tilefloor.LayerGround, tilefloor.SecondGround, "ground-3"}
	if got := floor.GroundLayers(); counts() != "bridge" || !slices.Equal(got, want) {
		t.Fatalf("a layer the project does not name lies above the rest: %q, layers %q", counts(), got)
	}
	if copied := floor.Clone(); !slices.Equal(copied.GroundLayers(), want) || !copied.Equal(floor) {
		t.Fatal("a copy of a floor is read by the same layers")
	}
}

// TestLayersAreSavedAndResized: the ground layers above the first and the
// pickups are saved with a floor and read back, a layer with nothing on it
// saves nothing, and a resize carries every layer.
func TestLayersAreSavedAndResized(t *testing.T) {
	t.Parallel()
	floor, err := tilefloor.New(3, 2, "grass")
	if err != nil {
		t.Fatal(err)
	}
	plain, err := floor.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if text := string(plain); strings.Contains(text, `"over"`) || strings.Contains(text, `"pickups"`) {
		t.Fatalf("a floor with one ground layer and no pickups saves neither: %s", text)
	}
	for layer, tile := range map[string]string{tilefloor.SecondGround: "water", tilefloor.LayerThings: "pickup.small"} {
		if _, err := floor.SetOn(layer, 2, 1, tile); err != nil {
			t.Fatal(err)
		}
	}
	data, err := floor.Encode()
	if err != nil {
		t.Fatal(err)
	}
	read, err := tilefloor.Decode(data)
	if err != nil || !read.Equal(floor) {
		t.Fatalf("read back differs: %v", err)
	}
	if water, _ := read.Ground(2, 1); water != "water" { //nolint:errcheck // On the floor.
		t.Fatalf("the water was not read back: %q", water)
	}
	copied := floor.Clone()
	if _, err := copied.SetGroundOn(tilefloor.SecondGround, 2, 1, ""); err != nil {
		t.Fatal(err)
	}
	if copied.Equal(floor) {
		t.Fatal("a copy shares its ground layers with the floor it was copied from")
	}
	bare, err := tilefloor.New(3, 2, "grass")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := copied.SetPickup(2, 1, ""); err != nil {
		t.Fatal(err)
	}
	if !copied.Equal(bare) || !bare.Equal(copied) {
		t.Fatal("a layer with nothing left on it is the same as one never used")
	}
	floor.Use(ownKinds())
	floor.UseLayers([]string{tilefloor.LayerGround, tilefloor.SecondGround})
	if _, err := floor.Resize(image.Rect(1, 0, 5, 3), "road"); err != nil {
		t.Fatal(err)
	}
	water, _ := floor.GroundOn(tilefloor.SecondGround, 2, 1) //nolint:errcheck // On the floor.
	pickup, _ := floor.Pickup(2, 1)                          //nolint:errcheck // On the floor.
	added, _ := floor.GroundOn(tilefloor.SecondGround, 4, 2) //nolint:errcheck // On the floor.
	road, _ := floor.Ground(4, 2)                            //nolint:errcheck // On the floor.
	if water != "water" || pickup != "pickup.small" || added != "" || road != "road" {
		t.Fatalf("after a resize: water %q, pickup %q, a new cell %q over %q", water, pickup, added, road)
	}
	if floor.Kinds() == tiles.BuiltIn() || len(floor.GroundLayers()) != 2 {
		t.Fatal("a resized floor is still read by the project's definitions and layers")
	}
}

// TestAFloorSavedBeforeLayers: a floor saved by version 6 is read as it
// is, its ground the first layer's, and saved layers that do not fit the
// floor are refused.
func TestAFloorSavedBeforeLayers(t *testing.T) {
	t.Parallel()
	registry := content.NewRegistry()
	if err := registry.Register(tilefloor.Format()); err != nil {
		t.Fatal(err)
	}
	const saved = `{"minCol":0,"minRow":0,"width":2,"height":1,"ground":["grass","water"],` +
		`"top":["","pickup.small"],"anchors":[],"placements":[]}`
	old := content.Envelope{
		Format: tilefloor.FormatName, Version: 6, ID: anchor(t, "", 0, 0, 7).ID, Name: "Old", Revision: 3,
		Data: json.RawMessage(saved),
	}
	upgraded, changed, err := registry.Upgrade(old)
	if err != nil || !changed || upgraded.Version != tilefloor.FormatVersion || string(upgraded.Data) != saved {
		t.Fatalf("upgrade: %+v %v %v", upgraded, changed, err)
	}
	floor, err := tilefloor.Decode(upgraded.Data)
	if err != nil {
		t.Fatal(err)
	}
	water, _ := floor.GroundOn(tilefloor.LayerGround, 1, 0) //nolint:errcheck // On the floor.
	if water != "water" || !slices.Equal(floor.Rows(), []string{tilefloor.LayerGround, tilefloor.LayerTop, tilefloor.LayerThings}) {
		t.Fatalf("its ground is the first layer's: %q on %q", water, floor.Rows())
	}
	for _, bad := range []string{
		`{"width":1,"height":1,"ground":["a"],"top":[""],"over":[{"layer":"ground-2","cells":["a","b"]}]}`,
		`{"width":1,"height":1,"ground":["a"],"top":[""],"over":[{"layer":"top","cells":["a"]}]}`,
		`{"width":1,"height":1,"ground":["a"],"top":[""],"over":[{"layer":"ground","cells":["a"]}]}`,
		`{"width":1,"height":1,"ground":["a"],"top":[""],"over":[{"layer":"x","cells":["a"]},{"layer":"x","cells":["a"]}]}`,
		`{"width":1,"height":1,"ground":["a"],"top":[""],"pickups":["a","b"]}`,
	} {
		if _, err := tilefloor.Decode(json.RawMessage(bad)); !errors.Is(err, tilefloor.ErrData) {
			t.Errorf("%s: %v", bad, err)
		}
	}
}

// TestPickupsMoveToTheirOwnLayer: a pickup saved where walls stand moves
// to the layer of things, once, and what is not a pickup stays where it is.
func TestPickupsMoveToTheirOwnLayer(t *testing.T) {
	t.Parallel()
	floor, err := tilefloor.New(4, 1, "grass")
	if err != nil {
		t.Fatal(err)
	}
	for col, tile := range []string{"pickup.small", "wall", "pickup.medium", "pickup.small"} {
		setTop(t, floor, col, 0, tile)
	}
	if _, err := floor.SetPickup(3, 0, "pickup.medium"); err != nil {
		t.Fatal(err)
	}
	if moved := floor.SettlePickups(ownKinds()); moved != 0 {
		t.Fatalf("by definitions that name no pickup, %d were moved", moved)
	}
	if moved := floor.SettlePickups(nil); moved != 2 {
		t.Fatalf("moved %d pickups, want 2", moved)
	}
	for col, want := range [][2]string{
		{"", "pickup.small"}, {"wall", ""}, {"", "pickup.medium"}, {"pickup.small", "pickup.medium"},
	} {
		top, _ := floor.Top(col, 0)       //nolint:errcheck // On the floor.
		pickup, _ := floor.Pickup(col, 0) //nolint:errcheck // On the floor.
		if top != want[0] || pickup != want[1] {
			t.Errorf("cell %d holds %q with pickup %q, want %q", col, top, pickup, want)
		}
	}
	if moved := floor.SettlePickups(nil); moved != 0 {
		t.Fatalf("a second pass moved %d", moved)
	}
}

// layerNames lists a list's layers by name, top first.
func layerNames(layers tilefloor.Layers) []string {
	names := make([]string, 0, len(layers.Listed))
	for _, layer := range layers.Listed {
		names = append(names, layer.Name)
	}

	return names
}

// TestAGroundLayerIsAddedAboveAnother: a new ground layer goes above the
// ground layer named, or as the highest ground where the one named is
// Things or Walls and doors. It takes the first free ID and the first free
// name, the list asked is left as it was, and a project is not given more
// layers than it may have. A list that was not allowed before, as one
// without the first ground layer, takes no layer and comes back as it was.
func TestAGroundLayerIsAddedAboveAnother(t *testing.T) {
	t.Parallel()
	start := tilefloor.StartingLayers()
	above, made, err := start.Added(tilefloor.LayerGround)
	if err != nil || made.ID != "ground-3" || made.Name != "Ground 3" || made.Holds != tilefloor.HoldsGrounds {
		t.Fatalf("made %+v: %v", made, err)
	}
	if want := []string{"Things", "Walls and doors", "Ground 2", "Ground 3", "Ground 1"}; !slices.Equal(layerNames(above), want) {
		t.Fatalf("added above Ground 1: %q", layerNames(above))
	}
	if len(start.Listed) != 4 {
		t.Fatal("the list asked is left as it was")
	}
	top, made, err := above.Added(tilefloor.LayerThings)
	if err != nil || made.ID != "ground-4" || top.Listed[2].ID != "ground-4" {
		t.Fatalf("with Things named the new layer is the highest ground: %+v %v", top.Listed, err)
	}
	renamed, err := start.Renamed(tilefloor.SecondGround, "Ground 3")
	if err != nil {
		t.Fatal(err)
	}
	if _, made, err = renamed.Added(""); err != nil || made.ID != "ground-3" || made.Name != "Ground 4" {
		t.Fatalf("a name already used is passed over: %+v %v", made, err)
	}
	full := start
	for len(full.Listed) < tilefloor.MaxLayers {
		if full, _, err = full.Added(""); err != nil {
			t.Fatal(err)
		}
	}
	kept, none, err := full.Added("")
	if !errors.Is(err, tilefloor.ErrLayers) || none.ID != "" || !slices.Equal(kept.Listed, full.Listed) {
		t.Fatalf("one layer too many is refused, and the list comes back as it was: %+v %v", none, err)
	}
	const withoutTheFirstGround = 3
	broken := tilefloor.Layers{Listed: slices.Clone(start.Listed[:withoutTheFirstGround])}
	kept, none, err = broken.Added("")
	if !errors.Is(err, tilefloor.ErrLayers) || none.ID != "" || !slices.Equal(kept.Listed, broken.Listed) {
		t.Fatalf("a list that was not allowed takes no layer, and comes back as it was: %+v %v", kept.Listed, err)
	}
}

// TestALayerIsRenamed: any layer takes a new name, but not another
// layer's, in any case of letters, nor an empty one.
func TestALayerIsRenamed(t *testing.T) {
	t.Parallel()
	start := tilefloor.StartingLayers()
	renamed, err := start.Renamed(tilefloor.LayerThings, "People and props")
	if err != nil || renamed.Listed[0].Name != "People and props" || start.Listed[0].Name != "Things" {
		t.Fatalf("renamed %+v: %v", renamed.Listed[0], err)
	}
	for _, name := range []string{"ground 1", "", " Water"} {
		if _, err := start.Renamed(tilefloor.SecondGround, name); !errors.Is(err, tilefloor.ErrLayers) {
			t.Fatalf("the name %q is refused: %v", name, err)
		}
	}
	if _, err := start.Renamed("nowhere", "Water"); !errors.Is(err, tilefloor.ErrLayers) {
		t.Fatalf("a layer the list does not hold: %v", err)
	}
}

// TestAGroundLayerIsMovedAmongTheGrounds: a ground layer moves up and down
// among the grounds and no further, which changes the order a floor's
// grounds are drawn in; Things and Walls and doors keep their places.
func TestAGroundLayerIsMovedAmongTheGrounds(t *testing.T) {
	t.Parallel()
	start := tilefloor.StartingLayers()
	moved, err := start.Moved(tilefloor.LayerGround, -1)
	if err != nil || !slices.Equal(layerNames(moved), []string{"Things", "Walls and doors", "Ground 1", "Ground 2"}) {
		t.Fatalf("Ground 1 moved up: %q %v", layerNames(moved), err)
	}
	if got := moved.Grounds(); !slices.Equal(got, []string{tilefloor.SecondGround, tilefloor.LayerGround}) {
		t.Fatalf("the grounds are then drawn in the order %q", got)
	}
	back, err := moved.Moved(tilefloor.LayerGround, 1)
	if err != nil || !slices.Equal(back.Listed, start.Listed) {
		t.Fatalf("moved back down: %q %v", layerNames(back), err)
	}
	for id, places := range map[string]int{
		tilefloor.LayerGround: 1, tilefloor.SecondGround: -1, tilefloor.LayerThings: 1, tilefloor.LayerTop: 1, "nowhere": 1,
	} {
		if _, err := start.Moved(id, places); !errors.Is(err, tilefloor.ErrLayers) {
			t.Fatalf("moving %q by %d is refused: %v", id, places, err)
		}
	}
}

// TestAGroundLayerIsTakenOut: a ground layer is taken out of the list, but
// not the first ground layer, Things or Walls and doors.
func TestAGroundLayerIsTakenOut(t *testing.T) {
	t.Parallel()
	start := tilefloor.StartingLayers()
	without, err := start.Without(tilefloor.SecondGround)
	if err != nil || !slices.Equal(layerNames(without), []string{"Things", "Walls and doors", "Ground 1"}) {
		t.Fatalf("without Ground 2: %q %v", layerNames(without), err)
	}
	if len(start.Listed) != 4 {
		t.Fatal("the list asked is left as it was")
	}
	for _, id := range []string{tilefloor.LayerGround, tilefloor.LayerThings, tilefloor.LayerTop, "nowhere"} {
		if _, err := start.Without(id); !errors.Is(err, tilefloor.ErrLayers) {
			t.Fatalf("taking out %q is refused: %v", id, err)
		}
	}
}
