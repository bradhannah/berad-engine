package pixelview_test

import (
	"image"
	"slices"
	"testing"

	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/pixelview"
)

// TestShapePixels holds what each shape tool paints (increment 69): a
// rectangle's outline or all of it, and an ellipse that fits its box, one
// pixel thick, the same on every side.
func TestShapePixels(t *testing.T) {
	t.Parallel()
	from, to := image.Pt(2, 1), image.Pt(5, 3)
	if got := pixelview.ShapePixels(pixelview.ToolRectangle, from, to, false); len(got) != 10 ||
		slices.Contains(got, image.Pt(3, 2)) || !slices.Contains(got, image.Pt(5, 3)) {
		t.Fatalf("a 4 by 3 rectangle's outline is its 10 edge pixels: %v", got)
	}
	if got := pixelview.ShapePixels(pixelview.ToolRectangle, to, from, true); len(got) != 12 {
		t.Fatalf("a 4 by 3 rectangle, filled, dragged the other way: %v", got)
	}
	ring := pixelview.ShapePixels(pixelview.ToolEllipse, image.Pt(0, 0), image.Pt(3, 3), false)
	if len(ring) != 8 || slices.Contains(ring, image.Pt(0, 0)) || slices.Contains(ring, image.Pt(1, 1)) {
		t.Fatalf("a 4 by 4 ellipse's outline is a ring of 8, with no corner and no middle: %v", ring)
	}
	if disc := pixelview.ShapePixels(pixelview.ToolEllipse, image.Pt(0, 0), image.Pt(3, 3), true); len(disc) != 12 {
		t.Fatalf("a 4 by 4 ellipse, filled, is all but its corners: %v", disc)
	}
	wide := pixelview.ShapePixels(pixelview.ToolEllipse, image.Pt(1, 1), image.Pt(9, 6), false)
	for _, pixel := range wide {
		if !slices.Contains(wide, image.Pt(10-pixel.X, pixel.Y)) || !slices.Contains(wide, image.Pt(pixel.X, 7-pixel.Y)) {
			t.Fatalf("a 9 by 6 ellipse is the same left and right, top and bottom: %v has no mirror", pixel)
		}
	}
	if !slices.Contains(wide, image.Pt(1, 3)) || !slices.Contains(wide, image.Pt(5, 1)) || slices.Contains(wide, image.Pt(1, 1)) {
		t.Fatalf("an ellipse touches the middle of each side of its box, and not its corners: %v", wide)
	}
	if got := pixelview.ShapePixels(pixelview.ToolEllipse, image.Pt(2, 0), image.Pt(2, 4), false); len(got) != 5 {
		t.Fatalf("an ellipse one pixel wide is a line: %v", got)
	}
	if got := pixelview.ShapePixels(pixelview.ToolLine, image.Pt(0, 0), image.Pt(4, 2), false); len(got) != 5 ||
		got[0] != image.Pt(0, 0) || got[4] != image.Pt(4, 2) {
		t.Fatalf("a line runs from one end to the other with no gap: %v", got)
	}
	if got := pixelview.ShapePixels(pixelview.ToolPencil, from, to, false); got != nil {
		t.Fatalf("the pencil draws no shape: %v", got)
	}
}

// TestShiftKeepsAShapeRegular makes a rectangle or an ellipse as wide as it
// is tall, and a line flat, upright or at 45 degrees.
func TestShiftKeepsAShapeRegular(t *testing.T) {
	t.Parallel()
	start := image.Pt(4, 4)
	for _, check := range []struct {
		tool     pixelview.Tool
		to, want image.Point
	}{
		{pixelview.ToolRectangle, image.Pt(9, 6), image.Pt(9, 9)},
		{pixelview.ToolEllipse, image.Pt(1, 5), image.Pt(1, 7)},
		{pixelview.ToolRectangle, image.Pt(4, 1), image.Pt(7, 1)},
		{pixelview.ToolLine, image.Pt(11, 5), image.Pt(11, 4)},
		{pixelview.ToolLine, image.Pt(5, 0), image.Pt(4, 0)},
		{pixelview.ToolLine, image.Pt(9, 8), image.Pt(9, 9)},
		{pixelview.ToolLine, image.Pt(1, 6), image.Pt(1, 7)},
	} {
		if got := pixelview.Regular(check.tool, start, check.to); got != check.want {
			t.Errorf("%s from %v to %v: kept regular it ends at %v, want %v", check.tool, start, check.to, got, check.want)
		}
	}
}

// TestARectangleIsDrawnOnLettingGo drags a rectangle out with R: nothing is
// painted while it is dragged, letting go paints its outline as one command
// said as a rectangle, and Filled paints all of it.
func TestARectangleIsDrawnOnLettingGo(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.click("swatch:gloomy / grey 3")
	f.keys("R")
	if !f.has("tool:rectangle") || f.has("filled:rectangle") {
		t.Fatal("R takes the Rectangle, in outline")
	}
	hold := ui.NewInput(f.at("pixel:1,1"))
	hold.Down, hold.Pressed = true, true
	f.frame(hold)
	move := ui.NewInput(f.at("pixel:4,3"))
	move.Down = true
	f.frame(move)
	if sent := f.requests.Of(artplugin.PaintEdit); len(sent) != 0 {
		t.Fatalf("a shape being dragged out paints nothing yet: %v", sent)
	}
	release := ui.NewInput(f.at("pixel:4,3"))
	release.Released = true
	f.frame(release)
	f.applyAll()
	sent := f.requests.Of(artplugin.PaintEdit)
	pixels, _ := f.paints()
	if len(sent) != 1 || len(pixels) != 10 || f.pixel(2, 2) == grey(3) || f.pixel(4, 3) != grey(3) {
		t.Fatalf("letting go paints the outline as one command: %d commands, %v", len(sent), pixels)
	}
	if says := sent[0].Command.Says; says != "Drew a rectangle of 10 pixels in gloomy / grey 3 on Lantern" {
		t.Fatalf("said %q", says)
	}

	f.click("ui:shape-filled")
	if !f.has("filled:rectangle") || f.has("filled:ellipse") {
		t.Fatal("Filled is the rectangle's own choice")
	}
	f.drag("pixel:1,5", "pixel:3,6")
	f.applyAll()
	sent = f.requests.Of(artplugin.PaintEdit)
	_, gestures := f.paints()
	if len(sent) != 2 || len(gestures) != 2 || f.pixel(2, 5) != grey(3) || f.pixel(2, 6) != grey(3) {
		t.Fatalf("a filled rectangle is one more command and one more step: %d %v", len(sent), gestures)
	}
	if says := sent[1].Command.Says; says != "Drew a rectangle of 6 pixels in gloomy / grey 3 on Lantern" {
		t.Fatalf("said %q", says)
	}
}

// TestEscapeDropsAShape presses Escape while an ellipse is dragged out:
// letting go then paints nothing, and the next drag starts afresh.
func TestEscapeDropsAShape(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.click("swatch:gloomy / grey 3")
	f.keys("O")
	hold := ui.NewInput(f.at("pixel:1,1"))
	hold.Down, hold.Pressed = true, true
	f.frame(hold)
	escape := ui.NewInput(f.at("pixel:5,5"))
	escape.Down = true
	escape.Presses = append(escape.Presses, ui.ParsePress("Escape"))
	f.frame(escape)
	still := ui.NewInput(f.at("pixel:6,6"))
	still.Down = true
	f.frame(still)
	release := ui.NewInput(f.at("pixel:6,6"))
	release.Released = true
	f.frame(release)
	if sent := f.requests.Of(artplugin.PaintEdit); len(sent) != 0 {
		t.Fatalf("Escape drops the shape, and letting go paints nothing: %v", sent)
	}
	f.drag("pixel:0,0", "pixel:3,3")
	if pixels, _ := f.paints(); len(pixels) != 8 {
		t.Fatalf("the next ellipse is drawn: %v", pixels)
	}
}

// TestShiftAndTheLine drags a line with Shift held: it is kept flat, and
// painted where it was kept, not where the pointer was let go.
func TestShiftAndTheLine(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.click("swatch:gloomy / grey 3")
	f.keys("L")
	hold := ui.NewInput(f.at("pixel:1,2"))
	hold.Down, hold.Pressed = true, true
	f.frame(hold)
	move := ui.NewInput(f.at("pixel:6,3"))
	move.Down, move.Held.Shift = true, true
	f.frame(move)
	release := ui.NewInput(f.at("pixel:6,3"))
	release.Released = true
	f.frame(release)
	f.applyAll()
	pixels, _ := f.paints()
	if len(pixels) != 6 || f.pixel(6, 2) != grey(3) || f.pixel(6, 3) == grey(3) {
		t.Fatalf("a line kept flat: %v", pixels)
	}
	sent := f.requests.Of(artplugin.PaintEdit)
	if says := sent[0].Command.Says; says != "Drew a line of 6 pixels in gloomy / grey 3 on Lantern" {
		t.Fatalf("said %q", says)
	}
}

// TestAShapeInClearCutsOut draws an ellipse in clear over painted pixels:
// they are cleared, and the sentence says it was cut out.
func TestAShapeInClearCutsOut(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.setPixels(grey(2), image.Pt(1, 0), image.Pt(2, 0), image.Pt(0, 1), image.Pt(5, 5))
	f.click("swatch:clear")
	f.keys("O")
	f.drag("pixel:0,0", "pixel:3,3")
	f.applyAll()
	sent := f.requests.Of(artplugin.PaintEdit)
	if len(sent) != 1 || sent[0].Command.Says != "Cut an ellipse of 3 pixels out of Lantern" {
		t.Fatalf("only the painted pixels on the ring are cleared, and said as cut out: %v", sent)
	}
	if !f.pixel(1, 0).IsClear() || f.pixel(5, 5) != grey(2) {
		t.Fatal("the ring's pixels are clear and the rest are left")
	}
}

// TestAShapeLeavesOutWhatTheTemplateDoesNotAllow draws a rectangle round
// the whole tile of a sprite drawn to Pickup, which keeps the outermost
// ring clear: nothing is painted, and the status bar says how many pixels
// were left out. One ring in, all of it is painted.
func TestAShapeLeavesOutWhatTheTemplateDoesNotAllow(t *testing.T) {
	t.Parallel()
	f := withTemplates(t, pickupID)
	f.click("swatch:gloomy / grey 3")
	f.keys("R")
	f.drag("pixel:0,0", "pixel:7,7")
	if sent := f.requests.Of(artplugin.PaintEdit); len(sent) != 0 {
		t.Fatalf("Pickup does not allow its outermost ring: %v", sent)
	}
	if status := f.status(); status != "28 pixels skipped: Pickup does not allow painting there" {
		t.Fatalf("status %q", status)
	}
	f.drag("pixel:0,1", "pixel:6,6")
	if pixels, _ := f.paints(); len(pixels) != 16 {
		t.Fatalf("a rectangle with one side on the ring paints the 16 pixels off it: %d", len(pixels))
	}
}

// TestTheLeftPanelListsTheToolsAndFolds picks tools from the left panel by
// a click and by their keys, and from the rail once the panel is folded,
// which gives the canvas the room.
func TestTheLeftPanelListsTheToolsAndFolds(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.click("ui:tool-ellipse")
	if !f.has("tool:ellipse") {
		t.Fatal("a click on a tool's row takes it")
	}
	for key, tool := range map[string]string{"L": "line", "R": "rectangle", "O": "ellipse", "B": "pencil", "G": "fill"} {
		if f.keys(key); !f.has("tool:" + tool) {
			t.Fatalf("%s takes the %s", key, tool)
		}
	}
	edge, shows := f.state.LeftEdge()
	if !shows || edge != pixelview.PanelWidth {
		t.Fatalf("the panel shows, %d wide: %d %v", pixelview.PanelWidth, edge, shows)
	}
	wide := f.state.Toolbar()[7].Rect
	f.ctx.Frame.ShowLeft.On = false
	f.frame(ui.NewInput(image.Pt(0, 0)))
	if _, shows := f.state.LeftEdge(); shows {
		t.Fatal("folded, the panel has no edge to drag")
	}
	if canvas := f.state.Toolbar()[7].Rect; canvas.Min.X >= wide.Min.X {
		t.Fatalf("folding gives the canvas room: %v, was %v", canvas, wide)
	}
	f.click("ui:rail-line")
	if !f.has("tool:line") {
		t.Fatal("the rail's L takes the Line")
	}
	f.click("ui:fold-left")
	if !f.ctx.Frame.ShowLeft.On {
		t.Fatal("the fold button unfolds the panel")
	}
}

// TestTheEraserTakesAPixelOrABox erases one pixel at a time as it always
// did, and, set to a box, clears every painted pixel in a box dragged from
// corner to corner on letting go, as one step said in its own words. The
// colour chosen does not matter to it, and Escape drops the box.
func TestTheEraserTakesAPixelOrABox(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.setPixels(grey(2), image.Pt(1, 1), image.Pt(2, 1), image.Pt(2, 2), image.Pt(5, 5), image.Pt(6, 6))
	f.click("swatch:gloomy / grey 4")
	f.keys("E")
	if f.has("filled:eraser") {
		t.Fatal("the Eraser starts taking a pixel")
	}
	f.drag("pixel:5,5")
	f.applyAll()
	if !f.pixel(5, 5).IsClear() || f.pixel(6, 6) != grey(2) {
		t.Fatal("taking a pixel, the Eraser clears the pixel dragged over and no other")
	}
	f.click("ui:shape-filled")
	if !f.has("filled:eraser") {
		t.Fatal("A box is chosen under the tools")
	}
	before := len(f.requests.Of(artplugin.PaintEdit))
	f.drag("pixel:0,0", "pixel:3,3")
	f.applyAll()
	sent := f.requests.Of(artplugin.PaintEdit)[before:]
	if len(sent) != 1 || sent[0].Command.Says != "Erased a box of 3 pixels from Lantern" {
		t.Fatalf("the box clears its painted pixels as one step: %+v", sent)
	}
	if !f.pixel(1, 1).IsClear() || !f.pixel(2, 2).IsClear() || f.pixel(6, 6) != grey(2) {
		t.Fatal("every pixel in the box is clear, and those outside are left")
	}
	press := ui.NewInput(f.at("pixel:5,5"))
	press.Pressed, press.Down = true, true
	f.frame(press)
	hold := ui.NewInput(f.at("pixel:7,7"))
	hold.Down = true
	f.frame(hold)
	f.keys("Escape")
	f.frame(ui.NewInput(f.at("pixel:7,7")))
	f.applyAll()
	if len(f.requests.Of(artplugin.PaintEdit)) != before+1 || f.pixel(6, 6) != grey(2) {
		t.Fatal("Escape drops the box, and nothing is erased")
	}
	f.click("ui:shape-outline")
	if f.has("filled:eraser") {
		t.Fatal("A pixel is chosen again")
	}
}

// TestFSwitchesAToolsChoice presses F with a tool that has a choice of two
// in hand (increment 75): a rectangle and an ellipse go between outline and
// filled, each its own, and the Eraser between a pixel and a box. It says
// which in the status bar, since the panel may be folded. With another
// tool in hand it does nothing.
func TestFSwitchesAToolsChoice(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("R")
	f.keys("F")
	if got := f.status(); !f.has("filled:rectangle") || got != "The Rectangle is filled" {
		t.Fatalf("F fills the Rectangle: %q", got)
	}
	f.keys("O")
	if f.has("filled:ellipse") {
		t.Fatal("the Ellipse keeps its own choice")
	}
	f.keys("F")
	f.keys("F")
	if got := f.status(); f.has("filled:ellipse") || !f.has("filled:rectangle") || got != "The Ellipse is in outline" {
		t.Fatalf("F again puts the Ellipse back in outline, and leaves the Rectangle: %q", got)
	}
	f.keys("E")
	f.keys("F")
	if got := f.status(); !f.has("filled:eraser") || got != "The Eraser takes a box" {
		t.Fatalf("F sets the Eraser to a box: %q", got)
	}
	f.keys("F")
	if got := f.status(); f.has("filled:eraser") || got != "The Eraser takes a pixel" {
		t.Fatalf("F again sets the Eraser to a pixel: %q", got)
	}
	f.keys("B")
	f.keys("F")
	if got := f.status(); f.has("filled:pencil") || got != "The Eraser takes a pixel" {
		t.Fatalf("with the Pencil in hand F does nothing: %q", got)
	}
}
