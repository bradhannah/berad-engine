package main_test

import (
	"image"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bradhannah/berad-engine/engine/art"
)

// paintedAt lists where a saved tile is painted, as the rows of a picture:
// a dot for a clear pixel and a hash for a painted one.
func paintedAt(t *testing.T, project, pattern string, area image.Rectangle) string {
	t.Helper()
	tile, err := art.DecodeTile(readEnvelope(t, project, pattern).Data)
	if err != nil {
		t.Fatal(err)
	}
	rows := make([]string, 0, area.Dy())
	for row := area.Min.Y; row < area.Max.Y; row++ {
		line := ""
		for col := area.Min.X; col < area.Max.X; col++ {
			ref, atErr := tile.At(col, row)
			if atErr != nil {
				t.Fatal(atErr)
			}
			if ref.IsClear() {
				line += "."
			} else {
				line += "#"
			}
		}
		rows = append(rows, line)
	}

	return strings.Join(rows, " ")
}

// TestSelectMovesADrawingInAWindow draws a figure of two colours in a real
// window, gives it a second frame and moves it up there (increment 92): a
// click selects all of it, the arrow keys and a drag move it, past the
// tile's edge and back, and undo and redo take what is selected with them.
// A drag beside it selects a box. What is cut in one frame is pasted in the
// same place in the other. Let go past the edge, what is there is lost, and
// undo brings it back. The saved frames hold the figure where it was put.
func TestSelectMovesADrawingInAWindow(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	thingShot, edgeShot := shotPath(t, "select-thing.png"), shotPath(t, "select-edge.png")
	boxShot, pastedShot := shotPath(t, "select-box.png"), shotPath(t, "select-pasted.png")
	red, green := "Default / red 6", "Default / green 6"
	browserScript := script(
		must("row:Sample zone", 600), wait(5), click("ui:new-sprite"), must("menu:new-sprite:one", 60),
		click("menu:new-sprite:one"), must("row:Sprite 1", 300), wait(30), click("ui:open"),
		must("state:tabs:2", 600), quitWhenAlone(),
	)
	spriteScript := script(
		must("state:loaded", 600), wait(5), must("state:selected:0", 60),
		// A head of 4 by 2 on a body of 2 by 3, and a pixel apart from them.
		click("swatch:"+red), keys("R"), keys("F"), must("state:filled:rectangle", 60), drag("pixel:10,4", "pixel:13,5"),
		must("state:pixel:13,5:"+red, 300), click("swatch:"+green), drag("pixel:11,6", "pixel:12,8"),
		must("state:pixel:12,8:"+green, 300), keys("B"), click("pixel:20,20"), must("state:pixel:20,20:"+green, 300),
		click("ui:frame-add"), must("state:frames:2", 600), must("state:frame:2", 60),
		keys("S"), must("state:tool:select", 60), click("pixel:12,8"), must("state:selected:14", 60), wait(10),
		shoot(thingShot),
		keys("Up"), must("state:selected-at:10,3", 60), must("state:pixel:12,8:clear", 300),
		must("state:pixel:10,3:"+red, 300),
		drag("pixel:11,6", "pixel:11,4", "pixel:11,1"), must("state:selected-at:10,-2", 60),
		must("state:selected-lost:8", 60), must("state:pixel:11,0:"+green, 300), wait(10), shoot(edgeShot),
		keys("Cmd+Z"), must("state:selected-at:10,3", 600), must("state:selected:14", 60),
		must("state:pixel:10,3:"+red, 60),
		keys("Cmd+Shift+Z"), must("state:selected-at:10,-2", 600), must("state:selected-lost:8", 60),
		keys("Escape"), must("state:selected:0", 60), keys("Cmd+Z"), must("state:pixel:10,3:"+red, 600),
		must("state:selected:0", 60),
		drag("pixel:9,2", "pixel:11,4", "pixel:14,4"), must("state:selected:8", 60), must("state:selected-at:9,2", 60),
		wait(10), shoot(boxShot),
		keys("Cmd+X"), must("state:selected:0", 60), must("state:pixel:10,3:clear", 300),
		must("state:pixel:11,5:"+green, 60),
		click("frame:1"), must("state:frame:1", 60), click("ui:tile-paste"), must("state:selected:8", 600),
		must("state:pixel:10,3:"+red, 300), must("state:pixel:10,5:"+red, 60), wait(10), shoot(pastedShot),
		keys("Up"), must("state:pixel:10,2:"+red, 300), wait(30), quit(),
	)
	runEditor(t, binary, project, scripts{"browser": {browserScript}, "sprite": {spriteScript}})
	noCrashes(t, project)

	saved, err := art.DecodeSprite(readEnvelope(t, project, "sprites/sprite-1--*.json").Data)
	if err != nil || len(saved.Moves) != 1 || len(saved.Moves[0].Next) != 1 {
		t.Fatalf("the sprite is saved with two frames: %+v, %v", saved, err)
	}
	around := image.Rect(9, 0, 15, 10)
	first := paintedAt(t, project, "tiles/tile-1--*.json", around)
	second := paintedAt(t, project, "tiles/frame-2--*.json", around)
	if first != "...... ...... .####. .####. .####. .####. ..##.. ..##.. ..##.. ......" {
		t.Fatalf("the first frame holds the head it had and the one pasted, a pixel up: %s", first)
	}
	if second != "...... ...... ...... ...... ...... ..##.. ..##.. ..##.. ...... ......" {
		t.Fatalf("the second frame holds the body a pixel up, its head cut: %s", second)
	}
	t.Logf("screenshots: %s %s %s %s", thingShot, edgeShot, boxShot, pastedShot)
}

// TestSelectFitsASmallWindow selects and moves in a small window with text
// at 150% (increment 92), to be looked at: the tools with Select first, a
// rectangle's choice under them and the five buttons with their keys all
// fit, and can be pressed.
func TestSelectFitsASmallWindow(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	choiceShot, edgeShot := shotPath(t, "small-select-choice.png"), shotPath(t, "small-select-edge.png")
	red := "Default / red 6"
	browserScript := script(
		must("row:Sample zone", 600), wait(5), click("ui:new-sprite"), must("menu:new-sprite:one", 60),
		click("menu:new-sprite:one"), must("row:Sprite 1", 300), wait(30), click("ui:open"),
		must("state:tabs:2", 600), quitWhenAlone(),
	)
	spriteScript := script(
		must("state:loaded", 600), wait(5), click("swatch:"+red), keys("R"), click("ui:shape-filled"),
		must("state:filled:rectangle", 60), drag("pixel:4,1", "pixel:9,8"), must("state:pixel:9,8:"+red, 300), wait(10),
		shoot(choiceShot),
		click("ui:flip-vertical"), must("state:pixel:4,22:"+red, 300), keys("Cmd+Z"), must("state:pixel:4,1:"+red, 600),
		click("ui:tool-select"), must("state:tool:select", 60), click("pixel:5,5"), must("state:selected:48", 60),
		keys("Up"), wait(3), keys("Up"), wait(3), keys("Up"), must("state:selected-lost:12", 120), wait(10),
		shoot(edgeShot), click("ui:tile-cut"), must("state:selected:0", 60), must("state:pixel:5,3:clear", 300),
		click("ui:tile-paste"), must("state:selected-lost:12", 300), must("state:pixel:5,3:"+red, 300), wait(10), quit(),
	)
	runEditorWith(t, binary, project, scripts{"browser": {browserScript}, "sprite": {spriteScript}}, smallWindow()...)
	noCrashes(t, project)
	t.Logf("screenshots: %s %s", choiceShot, edgeShot)
}
