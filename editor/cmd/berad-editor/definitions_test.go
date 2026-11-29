package main_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// TestADefinitionOfTheAuthorsOwn makes a ground in a real Project window
// (increment 71): Definitions lists what the project had, New ▾ makes a
// ground, and unticking Can be walked on sets it at once. In the Map the
// new ground is in the Ground tool's list, a cell is painted with it, and
// in a Preview the player cannot step onto that cell but can step beside
// it. The saved floor names the ground by its document, and the saved
// definition is a ground that cannot be walked on.
func TestADefinitionOfTheAuthorsOwn(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	listed, painted := shotPath(t, "definitions.png"), shotPath(t, "definition-painted.png")
	browserScript := script(
		click("place:Definitions"), must("row:Grass", 600), must("row:Wall family A", 60),
		click("ui:new"), must("menu:new-definition:ground", 60), click("menu:new-definition:ground"),
		must("row:Ground 1", 300), wait(10), must("state:definition-kind=Ground", 120),
		must("state:definition-shown=flat colour", 60), must("state:definition-used=No map uses it yet.", 300),
		click("ui:definition-walk"), wait(30), shoot(listed), wait(10),
		browseZone(),
	)
	mapScript := script(
		expect("state:loaded", 600), wait(5),
		must("tile:Ground 1", 600), click("tile:Ground 1"), wait(5), click("cell:3,-2"), wait(10),
		must("state:said:Painted 1 cell of Ground 1 on Ground floor", 120), shoot(painted),
		keys("P"), click("cell:2,-2"), expect("state:previewing", 300),
		walk("Right"), wait(40), must("state:player:2,-2", 60),
		walk("Down"), must("state:player:2,-1", 120),
		keys("P"), wait(60), quit(),
	)
	runEditor(t, binary, project, scripts{"map": {mapScript}, "browser": {browserScript}})
	noCrashes(t, project)

	made := readEnvelope(t, project, "definitions/ground-1--*.json")
	held, err := tiles.Decode(made.Data)
	if err != nil || held.Category != tiles.CategoryGround || held.Passable {
		t.Fatalf("Ground 1 is a ground that cannot be walked on: %+v %v", held, err)
	}
	ground, _ := readFloor(t, project, "ground-floor")
	if got := cellOf(t, ground, tilefloor.LayerGround, 3, -2); got != made.ID.String() {
		t.Fatalf("the painted cell names %q, want the new ground's document %s", got, made.ID)
	}
	if got := cellOf(t, ground, tilefloor.LayerGround, 2, -2); got != "floor" {
		t.Fatalf("the cell beside it became %q", got)
	}
	for _, shot := range []string{listed, painted} {
		if _, err := os.Stat(shot); err != nil {
			t.Fatalf("missing screenshot: %v", err)
		}
		t.Logf("screenshot: %s", shot)
	}
}
