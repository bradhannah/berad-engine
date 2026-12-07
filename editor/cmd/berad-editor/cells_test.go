package main_test

import (
	"path/filepath"
	"testing"

	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
)

// TestThePondIsMendedInAWindow mends, in a real window, a pond that lies as
// water painted before floors had layers lies: on Ground 1, in the grass's
// place (increment 82). The pond is painted beside the sample's building
// and a box is dragged round it with Select: the inspector says, top first,
// what each layer holds in the 25 cells. Select those… narrows them to the
// nine that hold water, Move to… lifts the water onto Ground 2, and Fill…
// puts grass under it on Ground 1. Moving the water back down is then
// refused, since Ground 1 holds something there. Undo takes back the fill
// and then the whole move, each as one step, and redo puts both back, with
// the cells selected throughout. A box round a corner of the building then
// hands its walls to Select, by Select walls on the card of their layer,
// and a family chosen on the left changes them. The saved floor holds the
// pond on Ground 2 with grass under it.
func TestThePondIsMendedInAWindow(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	boxShot, askShot := shotPath(t, "cells-box.png"), shotPath(t, "cells-ask.png")
	narrowShot, movedShot := shotPath(t, "cells-narrowed.png"), shotPath(t, "cells-moved.png")
	mendedShot, wallsShot := shotPath(t, "cells-mended.png"), shotPath(t, "cells-walls.png")
	mapScript := script(
		expect("state:loaded", 600), wait(5), must("state:layer=ground", 600), must("tile:Water", 600),
		click("tile:Water"), wait(5),
		drag("cell:8,-1", "cell:9,-1", "cell:10,-1"), wait(10), drag("cell:8,0", "cell:9,0", "cell:10,0"), wait(10),
		drag("cell:8,1", "cell:9,1", "cell:10,1"), wait(10),
		must("state:on:ground@10,1=water", 600), must("state:on:ground-2@9,0=", 60),
		keys("S"), wait(5), drag("cell:7,-2", "cell:11,2"),
		must("state:cells=25", 120), must("state:cells-box=7,-2:11,2", 60), must("state:said:Selected 25 cells", 60),
		must("state:cells-hold=things:nothing", 120), must("state:cells-hold=top:nothing", 60),
		must("state:cells-hold=ground-2:nothing", 60), must("state:cells-hold=ground:Grass in 16, Water in 9", 60),
		must("state:card=ground:fill,clear,move,those", 60), must("state:card=ground-2:fill", 60),
		wait(10), shoot(boxShot),
		click("ui:those:ground"), must("menu:those:ground:water", 120), must("menu:those:ground:grass", 10),
		wait(10), shoot(askShot),
		click("menu:those:ground:water"), must("state:cells=9", 120), must("state:cells-narrowed=ground", 60),
		must("state:said:Narrowed to the 9 cells where Ground 1 holds Water", 60),
		must("state:cells-hold=ground:Water in 9", 60), must("state:card=ground:fill,clear,move", 60),
		must("state:selected:cells:9,0", 60), wait(10), shoot(narrowShot),
		click("ui:move:ground"), must("menu:move:ground:ground-2", 120), click("menu:move:ground:ground-2"),
		must("state:on:ground-2@9,0=water", 600), must("state:on:ground@9,0=", 60),
		must("state:said:Moved 9 cells from Ground 1 to Ground 2 on Ground floor", 120),
		must("state:cells-hold=ground-2:Water in 9", 120), must("state:cells-hold=ground:nothing", 60),
		must("state:cells=9", 60), wait(10), shoot(movedShot),
		click("ui:fill:ground"), must("menu:fill:ground:grass", 120), click("menu:fill:ground:grass"),
		must("state:on:ground@9,0=grass", 600), must("state:on:ground-2@9,0=water", 60),
		must("state:said:Painted 9 cells of Grass on Ground 1 of Ground floor", 120),
		must("state:cells-hold=ground:Grass in 9", 120), wait(10), shoot(mendedShot),
		click("ui:move:ground-2"), must("menu:move:ground-2:ground", 120), click("menu:move:ground-2:ground"),
		must("state:refused", 120),
		must("state:said:Ground 2 cannot move to Ground 1: Ground 1 already holds something in all 9 cells to be moved", 60),
		must("state:on:ground-2@9,0=water", 60),
		keys("Cmd+Z"), must("state:on:ground@9,0=", 600), must("state:on:ground@10,1=", 60),
		must("state:on:ground-2@9,0=water", 60), must("state:cells-hold=ground:nothing", 120),
		keys("Cmd+Z"), must("state:on:ground@9,0=water", 600), must("state:on:ground@10,1=water", 60),
		must("state:on:ground-2@9,0=", 60), must("state:on:ground-2@8,-1=", 60),
		must("state:cells-hold=ground:Water in 9", 120), must("state:cells=9", 60),
		keys("Cmd+Shift+Z"), must("state:on:ground-2@9,0=water", 600), must("state:on:ground-2@8,-1=water", 60),
		must("state:on:ground@9,0=", 60),
		keys("Cmd+Shift+Z"), must("state:on:ground@9,0=grass", 600), must("state:on:ground@8,-1=grass", 60),
		keys("Escape"), must("state:cells=0", 120), must("state:selected:none", 60),
		drag("cell:-8,-6", "cell:-4,-2"), must("state:cells=25", 120),
		must("state:cells-hold=top:Wall family A in 5", 120), must("state:card=top:fill,clear,those", 60),
		click("ui:those:top"), must("state:said:Selected 5 walls", 120), must("state:cells=0", 60),
		wait(10), shoot(wallsShot),
		click("tile:wall.b"), must("state:on:top@-6,-4=wall.b", 600), must("state:on:top@-4,-4=wall.b", 60),
		must("state:on:top@-6,-2=wall.b", 60), must("state:on:top@-3,-4=wall.a", 60), must("state:on:top@-6,-1=wall.a", 60),
		wait(20), quit(),
	)
	runEditor(t, binary, project, scripts{"map": {mapScript}, "browser": {browseZone()}})
	noCrashes(t, project)

	ground, _ := readFloor(t, project, "ground-floor")
	for col := 8; col <= 10; col++ {
		for row := -1; row <= 1; row++ {
			above, below := cellOf(t, ground, floor.SecondGround, col, row), cellOf(t, ground, floor.LayerGround, col, row)
			if above != "water" || below != "grass" {
				t.Fatalf("the saved pond is water on Ground 2 over grass at %d,%d: %q over %q", col, row, above, below)
			}
		}
	}
	if beside := cellOf(t, ground, floor.SecondGround, 7, 0); beside != "" {
		t.Fatalf("nothing was moved beside the pond: %q", beside)
	}
	if corner, along := cellOf(t, ground, floor.LayerTop, -6, -4), cellOf(t, ground, floor.LayerTop, -3, -4); corner != "wall.b" ||
		along != "wall.a" {
		t.Fatalf("the walls in the box were given the family, and no others: %q and %q", corner, along)
	}
	t.Logf("screenshots: %s %s %s %s %s %s", boxShot, askShot, narrowShot, movedShot, mendedShot, wallsShot)
}
