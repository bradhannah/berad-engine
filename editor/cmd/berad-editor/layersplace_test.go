package main_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
)

// TestTheLayersPlaceInAWindow names and orders a project's layers in real
// windows (increment 81). In the Project window's Layers place a ground
// layer is added above Ground 2 and comes selected; it is named Water,
// which waits for Enter, and moved down under Ground 2. The sample zone is
// then opened: the Map lists Water among its layers, a stroke paints water
// on it, and Edit layers… brings the Project window forward at Layers with
// Water selected, where its row says how many cells of how many floors it
// holds. Delete is pressed and the layer stays, since a floor holds cells
// on it. Moved up again, the Map lists it over Ground 2 at once. The saved
// project holds the list as it was left and the water on the new layer.
func TestTheLayersPlaceInAWindow(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	naming, place, painted := shotPath(t, "layers-naming.png"), shotPath(t, "layers-place.png"),
		shotPath(t, "layers-map.png")
	const under, over = "Things, Walls and doors, Ground 2, Water, Ground 1", "Things, Walls and doors, Water, Ground 2, Ground 1"
	browserScript := script(
		expect("row:Sample zone", 600), wait(5),
		click("place:Layers"), must("state:layers=Things, Walls and doors, Ground 2, Ground 1", 300),
		click("row:Ground 2"), wait(5), click("ui:layer-add"),
		must("state:layers=Things, Walls and doors, Ground 3, Ground 2, Ground 1", 300), wait(10),
		click("ui:name"), keys("Cmd+A"), typed("Water"), wait(5), shoot(naming),
		must("state:layers=Things, Walls and doors, Ground 3, Ground 2, Ground 1", 60), keys("Enter"),
		must("state:layers="+over, 300), wait(5),
		click("ui:layer-down"), must("state:layers="+under, 300),
		openZone(), expect("state:tabs:2", 600),
		must("state:layer-used:Water=Holds grounds · 3 cells on 1 floor", 3600), wait(10), shoot(place),
		click("ui:delete"), wait(60), must("state:layers="+under, 60),
		click("ui:layer-up"), must("state:layers="+over, 300),
		quitWhenAlone(),
	)
	mapScript := script(
		expect("state:loaded", 600), wait(5), must("state:layers="+under, 600),
		click("layer:Water"), must("state:layer=Water", 60), click("tile:Water"), wait(5),
		drag("cell:7,0", "cell:8,0", "cell:9,0"), wait(10),
		must("state:said:Painted 3 cells of Water on Water of Ground floor", 120),
		must("state:on:ground-3@8,0=water", 300), wait(10), shoot(painted),
		click("ui:edit-layers"), must("state:layers="+over, 3600), wait(10), quit(),
	)
	runEditor(t, binary, project, scripts{"browser": {browserScript}, "map": {mapScript}})
	noCrashes(t, project)

	saved, err := floor.DecodeLayers(readEnvelope(t, project, "floor-layers/*.json").Data)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(saved.Listed))
	for _, layer := range saved.Listed {
		names = append(names, layer.Name)
	}
	if want := []string{"Things", "Walls and doors", "Water", "Ground 2", "Ground 1"}; !slices.Equal(names, want) {
		t.Fatalf("the saved layers are %q, want %q", names, want)
	}
	if got := saved.Grounds(); !slices.Equal(got, []string{floor.LayerGround, floor.SecondGround, "ground-3"}) {
		t.Fatalf("the grounds are drawn lowest first as %q", got)
	}
	ground, _ := readFloor(t, project, "ground-floor")
	for col := 7; col <= 9; col++ {
		if got := cellOf(t, ground, "ground-3", col, 0); got != "water" {
			t.Fatalf("the saved floor holds %q on the new layer at %d, 0", got, col)
		}
	}
	for _, shot := range []string{naming, place, painted} {
		if _, err := os.Stat(shot); err != nil {
			t.Fatalf("no screenshot: %v", err)
		}
	}
	t.Logf("screenshots: %s %s %s", naming, place, painted)
}
