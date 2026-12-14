package main_test

import (
	"path/filepath"
	"testing"

	"github.com/bradhannah/berad-engine/engine/art"
)

// TestPixelEditorDrawsShapes makes a sprite and opens it in a real Pixel
// editor (increment 69). Its tools are listed down the left. A rectangle
// dragged out is painted in outline on letting go and said as one; an
// ellipse told to be filled is painted whole, without its box's corners; a
// line follows; and one undo takes the line back and nothing else. Folded,
// the panel is a rail, and its B takes the Pencil. The saved tile holds the
// rectangle and the ellipse.
func TestPixelEditorDrawsShapes(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	drawn, folded := shotPath(t, "pixel-shapes.png"), shotPath(t, "pixel-shapes-folded.png")
	browserScript := script(
		expect("row:Sample zone", 600), wait(5),
		rightClick("section:sprites"), must("menu:new-sprite", 60), click("menu:new-sprite"), click("menu:new-sprite:one"),
		must("row:Sprite 1", 300), wait(30), click("ui:open"), quitWhenAlone(),
	)
	spriteScript := script(
		must("state:loaded", 600), wait(5),
		click("swatch:Default / grey 3"), must("state:color:Default / grey 3", 60),
		click("ui:tool-rectangle"), must("state:tool:rectangle", 60),
		drag("pixel:2,2", "pixel:9,6"), must("state:pixel:9,6:Default / grey 3", 120),
		must("state:pixel:5,4:clear", 60),
		must("state:said:Drew a rectangle of 22 pixels in Default / grey 3 on Sprite 1", 120),
		keys("O"), must("state:tool:ellipse", 60), click("ui:shape-filled"), must("state:filled:ellipse", 60),
		click("swatch:Default / grey 5"),
		drag("pixel:12,10", "pixel:19,17"), must("state:pixel:15,13:Default / grey 5", 120),
		must("state:pixel:12,10:clear", 60),
		keys("L"), drag("pixel:2,20", "pixel:20,22"), must("state:pixel:20,22:Default / grey 5", 120),
		shoot(drawn),
		keys("Cmd+Z"), must("state:pixel:20,22:clear", 120), must("state:pixel:15,13:Default / grey 5", 60),
		keys("Cmd+Shift+I"), must("ui:rail-pencil", 120), click("ui:rail-pencil"), must("state:tool:pencil", 60),
		shoot(folded), quit(),
	)
	runEditor(t, binary, project, scripts{"browser": {browserScript}, "sprite": {spriteScript}})
	noCrashes(t, project)

	tileFile := readEnvelope(t, project, "tiles/tile-1--*.json")
	tile, err := art.DecodeTile(tileFile.Data)
	if err != nil {
		t.Fatal(err)
	}
	for _, check := range []struct {
		col, row int
		painted  bool
	}{{2, 2, true}, {9, 6, true}, {5, 4, false}, {15, 13, true}, {12, 10, false}, {20, 22, false}} {
		if ref, _ := tile.At(check.col, check.row); ref.IsClear() == check.painted {
			t.Fatalf("pixel %d,%d saved painted=%v, want %v", check.col, check.row, !ref.IsClear(), check.painted)
		}
	}
	t.Logf("screenshots: %s %s", drawn, folded)
}
