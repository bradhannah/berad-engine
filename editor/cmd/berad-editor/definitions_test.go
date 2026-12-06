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
		must("state:said:Painted 1 cell of Ground 1 on Ground 1 of Ground floor", 120), shoot(painted),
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

// altClick presses and lets go at a place with Alt held.
func altClick(at string) []step {
	return []step{
		{Repeat: 2, At: at, Down: true, Pressed: true, Held: "Alt"}, {Repeat: 2, At: at, Released: true, Held: "Alt"},
	}
}

// TestDefinitionsInTheMap makes a ground without leaving a real Map
// (increment 72): the Ground tool lists the project's grounds in the order
// the built-in ones had, + New ground… makes Dry grass and takes it in
// hand, and a cell is painted with it. Move up puts it above Water, on
// every map, and undo puts it back. Alt-click on the painted cell takes
// its ground in hand again, and Show in Project brings the Project window
// forward with Dry grass selected. The saved floor names the new ground by
// its document.
func TestDefinitionsInTheMap(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	inMap, inProject := shotPath(t, "definitions-in-the-map.png"), shotPath(t, "definition-shown-in-project.png")
	mapScript := script(
		expect("state:loaded", 600), wait(5),
		must("state:listed=Grass,Floor,Road,Water,Unassigned", 600), must("state:in-hand=Grass", 60),
		must("state:hand-does=Can be walked on", 60),
		click("ui:new-definition"), must("state:making=Ground", 60), wait(5),
		keys("Cmd+A"), typed("Dry grass"), wait(5), click("ui:make-definition"),
		must("state:in-hand=Dry grass", 600), must("state:listed=Grass,Floor,Road,Water,Dry grass,Unassigned", 120),
		click("cell:3,-2"), wait(10), must("state:said:Painted 1 cell of Dry grass on Ground 1 of Ground floor", 120),
		rightClick("tile:Dry grass"), must("menu:definition-up", 60), click("menu:definition-up"),
		must("state:listed=Grass,Floor,Road,Dry grass,Water,Unassigned", 300), shoot(inMap),
		keys("Cmd+Z"), must("state:listed=Grass,Floor,Road,Water,Dry grass,Unassigned", 300),
		keys("1"), must("state:in-hand=Grass", 60), altClick("cell:3,-2"), must("state:in-hand=Dry grass", 60),
		wait(5), click("ui:show-in-project"), must("state:said:Showing “Dry grass” in the Project window", 120),
		wait(120), quit(),
	)
	browserScript := script(
		openZone(), expect("state:tabs:2", 600),
		must("state:place=Definitions", 1200), must("state:definition-kind=Ground", 120),
		must("state:definition-used=1 cell on 1 floor", 600), shoot(inProject), quitWhenAlone(),
	)
	runEditor(t, binary, project, scripts{"map": {mapScript}, "browser": {browserScript}})
	noCrashes(t, project)

	made := readEnvelope(t, project, "definitions/dry-grass--*.json")
	held, err := tiles.Decode(made.Data)
	if err != nil || held.Category != tiles.CategoryGround || !held.Passable {
		t.Fatalf("Dry grass is a ground that can be walked on: %+v %v", held, err)
	}
	ground, _ := readFloor(t, project, "ground-floor")
	if got := cellOf(t, ground, tilefloor.LayerGround, 3, -2); got != made.ID.String() {
		t.Fatalf("the painted cell names %q, want the new ground's document %s", got, made.ID)
	}
	for _, shot := range []string{inMap, inProject} {
		if _, err := os.Stat(shot); err != nil {
			t.Fatalf("missing screenshot: %v", err)
		}
		t.Logf("screenshot: %s", shot)
	}
}
