package pixelview_test

import (
	"image"
	"strings"
	"testing"

	"github.com/bradhannah/berad-engine/editor/client"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/editor/views/pixelview"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// selecting opens Lantern with a figure of five pixels in two colours, each
// touching the next side by side or corner to corner, one pixel apart from
// it, and Select in hand:
//
//	. . . . . . . .
//	. . 3 . . . 5 .
//	. 3 4 . . . . .
//	. . . 4 . . . .
//	. . . 4 . . . .
func selecting(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t)
	f.ctx.Clipboard = &memoryClipboard{text: ""}
	f.setPixels(grey(3), image.Pt(2, 1), image.Pt(1, 2))
	f.setPixels(grey(4), image.Pt(2, 2), image.Pt(3, 3), image.Pt(3, 4))
	f.setPixels(grey(5), image.Pt(6, 1))
	f.keys("S")
	f.settle()

	return f
}

// shows reports whether the tile holds exactly these pixels painted, each
// written "<col>,<row>:<grey>".
func (f *fixture) shows(want string) bool {
	f.t.Helper()

	return f.drawn() == want
}

// drawn lists the tile's painted pixels, row by row.
func (f *fixture) drawn() string {
	f.t.Helper()
	var said []string
	for row := range tileSize {
		for col := range tileSize {
			for number := 1; number <= 5; number++ {
				if f.pixel(col, row) == grey(number) {
					said = append(said, itoa(col)+","+itoa(row)+":"+itoa(number))
				}
			}
		}
	}

	return strings.Join(said, " ")
}

const (
	figureDrawn   = "2,1:3 6,1:5 1,2:3 2,2:4 3,3:4 3,4:4"
	figureOneUp   = "2,0:3 1,1:3 2,1:4 6,1:5 3,2:4 3,3:4"
	figureTwoUp   = "1,0:3 2,0:4 3,1:4 6,1:5 3,2:4"
	figureRemoved = "6,1:5"
)

// undo takes the last step back as the orchestrator would: each paint of
// its gesture is turned round and applied, and the window is told.
func (f *fixture) undo() {
	f.t.Helper()
	f.settle()
	commands := f.requests.Of(artplugin.PaintEdit)
	last := commands[len(commands)-1].Command.Gesture
	f.restore(func(gesture string) bool { return gesture != last })
}

// restore makes the tile what the paints of the gestures kept make of it,
// from the figure as it was drawn.
func (f *fixture) restore(keep func(gesture string) bool) {
	f.t.Helper()
	f.restoreHolding("", keep)
}

// restoreHolding restores the tile while a key is held down.
func (f *fixture) restoreHolding(holding ui.Key, keep func(gesture string) bool) {
	f.t.Helper()
	tile, err := art.NewTile(tileSize)
	if err != nil {
		f.t.Fatal(err)
	}
	set := func(col, row int, color art.ColorRef) {
		if _, err := tile.Set(col, row, color); err != nil {
			f.t.Fatal(err)
		}
	}
	for _, pixel := range []artplugin.Pixel{
		{Col: 2, Row: 1, Color: grey(3)}, {Col: 1, Row: 2, Color: grey(3)}, {Col: 2, Row: 2, Color: grey(4)},
		{Col: 3, Row: 3, Color: grey(4)}, {Col: 3, Row: 4, Color: grey(4)}, {Col: 6, Row: 1, Color: grey(5)},
	} {
		set(pixel.Col, pixel.Row, pixel.Color)
	}
	for _, command := range f.requests.Of(artplugin.PaintEdit) {
		var args artplugin.PaintArgs
		if err := command.Decode(&args); err != nil {
			f.t.Fatal(err)
		}
		if keep(command.Command.Gesture) {
			for _, pixel := range args.Pixels {
				set(pixel.Col, pixel.Row, pixel.Color)
			}
		}
	}
	f.docs.Put(tileID, "Tile 1", &artplugin.TileDocument{Tile: tile})
	f.changed(tileID)
	input := ui.NewInput(image.Pt(0, 0))
	if holding != "" {
		input.Keys = []ui.Key{holding}
	}
	f.frame(input)
}

func (f *fixture) changed(document ids.ULID) {
	f.state.Changed(client.Update{Event: &protocol.Event{Document: document}}, f.ctx)
}

// steps is how many steps of undo the paints sent make.
func (f *fixture) steps() int {
	f.t.Helper()
	_, gestures := f.paints()

	return len(gestures)
}

// TestAClickSelectsAWholeThingAndTheArrowsMoveIt: a click on a drawing
// selects every painted pixel that touches it, whatever its colour, and
// paints nothing; an arrow key moves all of it a pixel, as one step of undo
// said in the Pixel editor's words, and it stays selected (increment 92).
func TestAClickSelectsAWholeThingAndTheArrowsMoveIt(t *testing.T) {
	t.Parallel()
	f := selecting(t)
	if f.state.Tool() != pixelview.ToolSelect || !f.has("selected:0") {
		t.Fatal("S takes Select, with nothing selected yet")
	}
	f.click("pixel:3,4")
	if !f.has("selected:5") || !f.has("selected-at:1,1") || len(f.requests.Commands) != 0 ||
		f.status() != "Selected 5 pixels of Lantern" {
		t.Fatalf("a click selects the five that touch, and paints nothing: %q, %d sent", f.status(), len(f.requests.Commands))
	}
	if _, said := f.ctx.Frame.LocateStatus("state:hand:Lantern · Select · 5 pixels selected"); !said {
		t.Fatal("the status bar says how many pixels are selected")
	}
	f.keys("Up")
	f.settle()
	if !f.shows(figureOneUp) || !f.has("selected:5") || !f.has("selected-at:1,0") {
		t.Fatalf("Up moves all five a pixel up, and they stay selected: %s", f.drawn())
	}
	if said := f.said(artplugin.PaintEdit); said != "Moved 5 pixels up by 1 on Lantern" || f.steps() != 1 {
		t.Fatalf("the move is one step, said in words: %q in %d", said, f.steps())
	}
	f.keys("Down")
	f.settle()
	f.keys("Right")
	f.settle()
	f.keys("Left")
	f.settle()
	if !f.shows(figureDrawn) || f.steps() != 4 {
		t.Fatalf("four presses are four steps, and end where they began: %s in %d", f.drawn(), f.steps())
	}
}

// TestWhatIsPassedOverComesBack: what lies under what is selected shows
// again once it moves on, and is lost only when it is let go there.
func TestWhatIsPassedOverComesBack(t *testing.T) {
	t.Parallel()
	f := selecting(t)
	f.click("pixel:2,1")
	f.keys("Right", "Right", "Right", "Right")
	f.settle()
	if f.pixel(6, 1) != grey(3) || !f.has("selected:5") {
		t.Fatalf("the figure covers the pixel apart from it: %s", f.drawn())
	}
	f.keys("Left")
	f.settle()
	if f.pixel(6, 1) != grey(5) {
		t.Fatalf("moving on uncovers it: %s", f.drawn())
	}
	f.keys("Right")
	f.settle()
	f.keys("Escape")
	f.click("pixel:6,1")
	if !f.has("selected:5") {
		t.Fatal("let go there, what it covered is gone, and the figure is selected again as it is")
	}
	f.keys("Left")
	f.settle()
	if !f.pixel(6, 1).IsClear() {
		t.Fatalf("nothing is left under it: %s", f.drawn())
	}
}

// dragOut presses on a pixel and drags so many pixels across and down,
// off the tile if it is that far.
func (f *fixture) dragOut(from string, across, down int) {
	f.t.Helper()
	start := f.at(from)
	press := ui.NewInput(start)
	press.Pressed, press.Down = true, true
	f.frame(press)
	end := ui.NewInput(start.Add(image.Pt(across, down).Mul(f.state.Zoom())))
	end.Down = true
	f.frame(end)
	f.applyAll()
	end.Down, end.Released = false, true
	f.frame(end)
	f.settle()
}

// TestADragMovesWhatIsSelectedAsOneStep: pressed on what is selected, a
// drag moves it with the pointer, as one step of undo; and a press anywhere
// else lets go of it, painting nothing.
func TestADragMovesWhatIsSelectedAsOneStep(t *testing.T) {
	t.Parallel()
	f := selecting(t)
	f.click("pixel:2,2")
	f.drag("pixel:2,2", "pixel:2,1", "pixel:3,3", "pixel:4,4")
	f.settle()
	if !f.shows("6,1:5 4,3:3 3,4:3 4,4:4 5,5:4 5,6:4") || f.steps() != 1 || !f.has("selected:5") {
		t.Fatalf("the figure follows the pointer, as one step: %s in %d", f.drawn(), f.steps())
	}
	if said := f.said(artplugin.PaintEdit); said != "Moved 5 pixels down by 2 and right by 2 on Lantern" {
		t.Fatalf("the drag is said as a whole: %q", said)
	}
	f.dragOut("pixel:4,4", 0, -6)
	if !f.shows("5,0:4 6,1:5") || !f.has("selected-lost:4") {
		t.Fatalf("a drag goes on past the tile's edge: %s", f.drawn())
	}
	f.dragOut("pixel:5,0", 0, 6)
	if !f.shows("6,1:5 4,3:3 3,4:3 4,4:4 5,5:4 5,6:4") || f.steps() != 3 {
		t.Fatalf("dragged back, it is all there: %s", f.drawn())
	}
	f.click("pixel:0,7")
	if !f.has("selected:0") || f.steps() != 3 {
		t.Fatal("a click on a clear pixel selects nothing and lets go")
	}
}

// TestADragBeginningElsewhereSelectsABox: every painted pixel in the box is
// selected, whatever it belongs to; the box stays a box as it moves, and
// its clear pixels move nothing and cover nothing.
func TestADragBeginningElsewhereSelectsABox(t *testing.T) {
	t.Parallel()
	f := selecting(t)
	f.drag("pixel:2,1", "pixel:4,2", "pixel:6,3")
	if !f.has("selected:4") || !f.has("selected-at:2,1") || len(f.requests.Commands) != 0 ||
		f.status() != "Selected 4 pixels in a box of 5 × 3 of Lantern" {
		t.Fatalf("a drag selects what is painted in the box: %q", f.status())
	}
	f.drag("pixel:4,1", "pixel:4,0")
	f.settle()
	if !f.shows("2,0:3 6,0:5 2,1:4 1,2:3 3,2:4 3,4:4") || !f.has("selected-at:2,0") {
		t.Fatalf("a box is dragged by any of it, a clear pixel too, and covers nothing there: %s", f.drawn())
	}
	f.drag("pixel:0,6", "pixel:1,7")
	if !f.has("selected:0") || f.status() != "Nothing is painted in that box, so nothing is selected" {
		t.Fatalf("an empty box selects nothing, and says so: %q", f.status())
	}
}

// TestPastTheEdgeAndBack: what is moved past the tile's edge is painted
// nowhere but kept, counted in the status bar, and comes back when it is
// moved back; let go there it is lost, and that is said.
func TestPastTheEdgeAndBack(t *testing.T) {
	t.Parallel()
	f := selecting(t)
	f.click("pixel:2,2")
	f.keys("Up")
	f.settle()
	f.keys("Up")
	f.settle()
	if !f.shows(figureTwoUp) || !f.has("selected:5") || !f.has("selected-lost:1") {
		t.Fatalf("two up, one pixel is past the edge: %s", f.drawn())
	}
	want := "1 pixel past the tile's edge, lost when you let go unless you move it back."
	if _, said := f.ctx.Frame.LocateStatus("state:hand:Lantern · Select · 5 selected, 1 past the edge"); !said ||
		f.state.SelectedNote(f.docs) != want {
		t.Fatalf("the status bar counts what is past the edge, and under the canvas it says what becomes of it: %q",
			f.state.SelectedNote(f.docs))
	}
	f.keys("Down")
	f.settle()
	if !f.shows(figureOneUp) || !f.has("selected-lost:0") {
		t.Fatalf("moved back, it is all there: %s", f.drawn())
	}
	f.keys("Up")
	f.settle()
	f.keys("B")
	want = "Let go: 1 pixel past the tile's edge is lost. Undo brings it back."
	if f.status() != want || !f.has("selected:0") || !f.has("tool:pencil") {
		t.Fatalf("another tool lets go, and says what is lost: %q", f.status())
	}
}

// TestUndoKeepsWhatIsSelectedWhereItIs: after an undo the selection is
// where the drawing now is, so it can be moved on from there; undone past
// where it was selected, or painted over by something else, it is let go.
func TestUndoKeepsWhatIsSelectedWhereItIs(t *testing.T) {
	t.Parallel()
	f := selecting(t)
	f.click("pixel:2,2")
	f.keys("Up")
	f.settle()
	f.keys("Up")
	f.settle()
	f.undo()
	if !f.shows(figureOneUp) || !f.has("selected:5") || !f.has("selected-at:1,0") || !f.has("selected-lost:0") {
		t.Fatalf("undone, what is selected is one up: %s", f.drawn())
	}
	f.restore(func(string) bool { return true })
	if !f.shows(figureTwoUp) || !f.has("selected-at:1,-1") || !f.has("selected-lost:1") {
		t.Fatalf("redone, it is two up again: %s", f.drawn())
	}
	f.restore(func(string) bool { return false })
	if !f.shows(figureDrawn) || !f.has("selected-at:1,1") {
		t.Fatalf("undone twice, it is where it was picked up: %s", f.drawn())
	}
	f.setPixels(grey(1), image.Pt(7, 7))
	f.changed(tileID)
	f.idle(1)
	if !f.has("selected:5") {
		t.Fatal("it waits, in case more of an undo is on its way")
	}
	f.idle(10)
	if !f.has("selected:0") {
		t.Fatal("something else painting the tile lets go of it")
	}
}

// TestCutCopyAndPaste: Cut takes what is selected off the tile and Paste
// puts it back where it was, still selected and over what is there; Copy
// leaves it. Each is one step of undo.
func TestCutCopyAndPaste(t *testing.T) {
	t.Parallel()
	f := selecting(t)
	f.click("pixel:2,2")
	f.keys("Cmd+X")
	f.settle()
	want := "Cut 5 pixels from Lantern. Cmd+V pastes them in the same place, in any frame or sprite."
	if !f.shows(figureRemoved) || !f.has("selected:0") || f.status() != want || f.steps() != 1 {
		t.Fatalf("Cut takes the figure off: %s, %q", f.drawn(), f.status())
	}
	f.keys("B")
	f.keys("Cmd+V")
	f.settle()
	if !f.shows(figureDrawn) || !f.has("selected:5") || !f.has("tool:select") || f.steps() != 2 ||
		f.said(artplugin.PaintEdit) != "Pasted 5 pixels on Lantern" {
		t.Fatalf("Paste puts it back where it was, selected, with Select in hand: %s", f.drawn())
	}
	f.keys("Cmd+C")
	f.keys("Cmd+V")
	f.settle()
	if f.steps() != 2 || !f.has("selected:5") {
		t.Fatal("pasted over itself, nothing is painted and the copy is selected")
	}
	f.click("ui:flip-horizontal")
	f.settle()
	f.keys("Up")
	f.settle()
	if !f.shows("2,0:3 2,1:4 3,1:3 6,1:5 1,2:4 2,2:4 1,3:4 3,3:4 3,4:4") {
		t.Fatalf("the copy is flipped and moved a pixel up, over the figure it was copied from: %s", f.drawn())
	}
	for range 4 {
		f.keys("Up")
		f.settle()
	}
	if !f.shows(figureDrawn) || !f.has("selected-lost:5") {
		t.Fatalf("moved off the tile, the copy leaves the figure as it was: %s", f.drawn())
	}
}

// TestPasteLandsInTheSamePlaceInAnotherFrame: a thing copied in one frame
// lands in the same place in another, over what is there, and moving it
// there leaves the first frame alone: how a figure is made to bob.
func TestPasteLandsInTheSamePlaceInAnotherFrame(t *testing.T) {
	t.Parallel()
	f := selecting(t)
	f.click("ui:frame-add")
	f.settle()
	f.click("pixel:2,2")
	if f.status() != "Selected 5 pixels of frame 2 of Lantern" {
		t.Fatalf("it says which frame: %q", f.status())
	}
	f.keys("Up")
	f.settle()
	f.keys("Up")
	f.settle()
	f.keys("Cmd+C")
	f.click("frame:1")
	want := "Let go: 1 pixel past the tile's edge is lost. Undo brings it back."
	if !f.shows(figureDrawn) || !f.has("selected:0") || f.status() != want {
		t.Fatalf("another frame lets go, and says what is lost, and the first is as it was: %q, %s", f.status(), f.drawn())
	}
	f.keys("Cmd+V")
	f.settle()
	if !f.shows("1,0:3 2,0:4 2,1:3 3,1:4 6,1:5 1,2:3 2,2:4 3,2:4 3,3:4 3,4:4") || !f.has("selected-lost:1") ||
		f.status() != "Pasted 5 pixels on frame 1 of Lantern, 1 pixel past the tile's edge" {
		t.Fatalf("pasted in the first frame where it was in the second: %q, %s", f.status(), f.drawn())
	}
}

// TestSelectAcrossAPattern: a pattern is one picture, so a thing is
// selected and moved across its tiles, each painted in its own document as
// one step of undo; and what is copied from another of its tiles than the
// first lands at the same place on a sprite of one.
func TestSelectAcrossAPattern(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.ctx.Clipboard = &memoryClipboard{text: ""}
	f.makeIt(art.ArrangePattern)
	f.click("ui:across-more")
	f.settle()
	f.click("swatch:gloomy / grey 4")
	f.drag("pixel:9,2", "pixel:12,2")
	f.settle()
	f.keys("S")
	f.click("pixel:10,2")
	if !f.has("selected:4") || f.status() != "Selected 4 pixels of Lantern" {
		t.Fatalf("a thing on the second tile is selected: %q", f.status())
	}
	before := len(f.requests.Commands)
	f.drag("pixel:9,2", "pixel:6,2")
	f.settle()
	tiles, gestures := map[ids.ULID]bool{}, map[string]bool{}
	for _, sent := range f.requests.Commands[before:] {
		tiles[sent.Command.Document], gestures[sent.Command.Gesture] = true, true
	}
	if len(tiles) != 2 || len(gestures) != 1 || !f.has("pixel:6,2:gloomy / grey 4") ||
		!f.has("pixel:9,2:gloomy / grey 4") || !f.has("pixel:10,2:clear") || !f.has("selected:4") {
		t.Fatalf("it is dragged across the two tiles, as one step: %d tiles, %d gestures", len(tiles), len(gestures))
	}
	f.keys("Down")
	f.settle()
	f.drag("pixel:7,3", "pixel:11,3")
	f.settle()
	f.keys("Cmd+C")
	copied, err := f.ctx.Clipboard.Read()
	if err != nil {
		t.Fatal(err)
	}
	one := newFixture(t)
	one.ctx.Clipboard = &memoryClipboard{text: copied}
	one.keys("Cmd+V")
	one.settle()
	if !one.shows("2,3:4 3,3:4 4,3:4 5,3:4") || !one.has("selected-lost:0") {
		t.Fatalf("pasted on a sprite of one tile, it lands at the same place on it: %s", one.drawn())
	}
}

// TestWhatTheTemplateDoesNotAllowIsNotPainted: what is moved where the
// sprite's template allows no painting is painted nowhere, counted, and
// comes back; and what was painted there before may go back.
func TestWhatTheTemplateDoesNotAllowIsNotPainted(t *testing.T) {
	t.Parallel()
	f := withTemplates(t, pickupID)
	f.setPixels(grey(3), image.Pt(0, 3), image.Pt(1, 3), image.Pt(2, 3))
	f.keys("S")
	f.click("pixel:1,3")
	f.keys("Down")
	f.settle()
	if !f.shows("1,4:3 2,4:3") || !f.has("selected:3") || !f.has("selected-lost:1") ||
		f.status() != "1 pixel skipped: Pickup does not allow painting there" {
		t.Fatalf("the pixel at the side is painted nowhere: %s, %q", f.drawn(), f.status())
	}
	f.keys("Up")
	f.settle()
	if !f.shows("0,3:3 1,3:3 2,3:3") || !f.has("selected-lost:0") {
		t.Fatalf("moved back, it is as it was: %s", f.drawn())
	}
}

// TestCutWithNothingSelectedTakesTheWholeTile: Cut then copies the tile in
// hand and clears it, as one step, to be pasted over a tile as a copied one
// is; a tile with nothing on it is refused, and the clipboard is kept.
func TestCutWithNothingSelectedTakesTheWholeTile(t *testing.T) {
	t.Parallel()
	f := selecting(t)
	f.keys("Cmd+X")
	f.settle()
	if !f.shows("") || f.steps() != 1 || f.status() != "Cut Tile 1 of Lantern" {
		t.Fatalf("the tile is cut whole: %s, %q", f.drawn(), f.status())
	}
	f.click("ui:tile-cut")
	want := "Refused: Nothing is painted on Tile 1 of Lantern, so there is nothing to cut."
	if f.status() != want {
		t.Fatalf("an empty tile is not cut: %q", f.status())
	}
	f.keys("Cmd+V")
	f.settle()
	if !f.shows(figureDrawn) || f.steps() != 2 || !f.has("selected:0") {
		t.Fatalf("and is pasted back whole: %s", f.drawn())
	}
}

// TestAnArrowStopsTheFramesAndMovesNothing: while the frames play the frame
// showing is not the one in hand, so an arrow key only stops them, as a
// press on the canvas does.
func TestAnArrowStopsTheFramesAndMovesNothing(t *testing.T) {
	t.Parallel()
	f := selecting(t)
	f.click("ui:frame-add")
	f.settle()
	f.click("pixel:2,2")
	f.click("ui:frames-play")
	f.keys("Up")
	f.settle()
	if f.has("playing") || !f.shows(figureDrawn) || !f.has("selected:5") || len(f.requests.Of(artplugin.PaintEdit)) != 0 {
		t.Fatal("Up stops the frames, and the figure is where it was, still selected")
	}
	f.keys("Up")
	f.settle()
	if len(f.requests.Of(artplugin.PaintEdit)) != 1 {
		t.Fatal("and then moves it")
	}
}

// TestAPiecePutTogetherIsNotSelectedFrom: a wall's piece put together from
// the others has no tile of its own to pick up from, and says so.
func TestAPiecePutTogetherIsNotSelectedFrom(t *testing.T) {
	t.Parallel()
	f := selecting(t)
	f.makeIt(art.ArrangePieces)
	f.click("piece:6")
	f.click("pixel:4,4")
	want := "Refused: This piece is put together from the others, with no tile of its own. Draw it by hand first."
	if f.status() != want || !f.has("selected:0") {
		t.Fatalf("refused: %q", f.status())
	}
}

// TestThePanelsButtonsFitAShortWindow: the five buttons stand one under
// another, above the status bar and clear of each other, in a window of
// 1200 × 832 at 150%, which leaves a view 800 × 522 points under its tabs,
// with a rectangle's choice above them.
func TestThePanelsButtonsFitAShortWindow(t *testing.T) {
	t.Parallel()
	f := selecting(t)
	f.keys("R")
	for _, size := range []image.Point{image.Pt(1200, 800), image.Pt(800, 522)} {
		f.resize(size)
		above := image.Rect(0, 0, 0, 0)
		for _, part := range f.state.Toolbar() {
			switch part.Name {
			case "Filled", "Cut", "Copy", "Paste", "Flip horizontal", "Flip vertical":
				if part.Rect.Empty() || part.Rect.Overlaps(above) || part.Rect.Max.Y > size.Y-frame.StatusHeight || part.Rect.Min.Y < above.Max.Y {
					t.Fatalf("%s at %v, after %v, in a window of %v", part.Name, part.Rect, above, size)
				}
				above = part.Rect
			}
		}
	}
}

// TestAFlipTurnsOverWhatIsSelected: a flip turns what is selected over
// within the box round it, and nothing else on the tile.
func TestAFlipTurnsOverWhatIsSelected(t *testing.T) {
	t.Parallel()
	f := selecting(t)
	f.click("pixel:2,2")
	f.keys("H")
	f.settle()
	if !f.shows("2,1:3 6,1:5 2,2:4 3,2:3 1,3:4 1,4:4") || !f.has("selected-at:1,1") ||
		f.said(artplugin.PaintEdit) != "Flipped 5 pixels left to right on Lantern" {
		t.Fatalf("flipped left to right where it is: %s", f.drawn())
	}
	f.keys("V")
	f.settle()
	if !f.shows("1,1:4 6,1:5 1,2:4 2,3:4 3,3:3 2,4:3") || f.steps() != 2 {
		t.Fatalf("flipped top to bottom where it is: %s", f.drawn())
	}
}

// TestEscapePutsBackWhatIsBeingDragged: Escape in the middle of a drag
// undoes the drag, which leaves the thing selected where it was, and drops
// a box being dragged out; Escape again lets go.
func TestEscapePutsBackWhatIsBeingDragged(t *testing.T) {
	t.Parallel()
	f := selecting(t)
	f.click("pixel:2,2")
	press := func(name string, first bool) {
		input := ui.NewInput(f.at(name))
		input.Down, input.Pressed = true, first
		f.frame(input)
		f.applyAll()
	}
	press("pixel:2,2", true)
	press("pixel:2,4", false)
	escape := ui.NewInput(f.at("pixel:2,4"))
	escape.Down, escape.Presses = true, []ui.Press{ui.ParsePress("Escape")}
	f.frame(escape)
	if f.requests.Undos != 1 {
		t.Fatalf("Escape undoes the drag: %d", f.requests.Undos)
	}
	f.undo()
	press("pixel:5,5", false)
	if !f.shows(figureDrawn) || !f.has("selected:5") {
		t.Fatalf("the figure is back, selected, and the button still held moves nothing: %s", f.drawn())
	}
	f.frame(ui.NewInput(image.Pt(0, 0)))
	press("pixel:0,0", true)
	press("pixel:4,4", false)
	f.frame(escape)
	f.frame(ui.NewInput(image.Pt(0, 0)))
	if !f.has("selected:0") {
		t.Fatal("a box dropped with Escape selects nothing")
	}
}

// TestAHeldArrowKeyIsOneStep: the repeats of an arrow key held down go on
// with one step of undo.
func TestAHeldArrowKeyIsOneStep(t *testing.T) {
	t.Parallel()
	f := selecting(t)
	f.click("pixel:2,2")
	hold := func(key ui.Key, repeat bool) {
		input := ui.NewInput(image.Pt(0, 0))
		input.Keys = []ui.Key{key}
		if repeat {
			input.Presses = []ui.Press{{Key: key, Mods: ui.Plain()}}
		}
		f.frame(input)
		f.applyAll()
	}
	hold(ui.KeyDown, true)
	hold(ui.KeyDown, false)
	hold(ui.KeyDown, true)
	hold(ui.KeyDown, true)
	f.settle()
	if f.steps() != 1 || !f.has("selected-at:1,4") || f.said(artplugin.PaintEdit) != "Moved 5 pixels down by 3 on Lantern" {
		t.Fatalf("held for three pixels, one step: %d, %q", f.steps(), f.said(artplugin.PaintEdit))
	}
	hold(ui.KeyDown, true)
	if f.steps() != 2 {
		t.Fatal("pressed again, another step")
	}
}

// putBack makes the tile what the first paints sent make of it, as many as
// said, and tells the window: an undo or a redo arrives a paint at a time.
func (f *fixture) putBack(paints int) {
	f.t.Helper()
	left := paints
	f.restore(func(string) bool {
		left--

		return left >= 0
	})
}

// TestAnUndoThatArrivesInPartsKeepsWhatIsSelected: a drag is several paints
// and one step of undo, and an undo of it reaches the window a paint at a
// time. A frame between two of them shows the drawing where no step had it:
// what is selected waits for the rest, moves nothing meanwhile, and is where
// the drawing is once it is all there.
func TestAnUndoThatArrivesInPartsKeepsWhatIsSelected(t *testing.T) {
	t.Parallel()
	f := selecting(t)
	f.click("pixel:2,2")
	f.drag("pixel:2,2", "pixel:2,3", "pixel:2,4", "pixel:4,4")
	f.settle()
	sent := len(f.requests.Commands)
	if sent != 3 || f.steps() != 1 {
		t.Fatalf("the drag is three paints and one step: %d, %d", sent, f.steps())
	}
	for _, paints := range []int{2, 1} {
		f.putBack(paints)
		if !f.has("selected:5") {
			t.Fatalf("with %d of the paints still there, the figure stays selected", paints)
		}
		f.keys("Up")
		f.keys("H")
		f.keys("Cmd+X")
		if len(f.requests.Commands) != sent {
			t.Fatal("nothing is moved, flipped or cut until the undo is all there")
		}
	}
	f.putBack(0)
	if !f.shows(figureDrawn) || !f.has("selected:5") || !f.has("selected-at:1,1") {
		t.Fatalf("the undo all there, it is selected where it was: %s", f.drawn())
	}
	f.keys("Up")
	f.settle()
	if !f.shows(figureOneUp) {
		t.Fatalf("and moves on from there: %s", f.drawn())
	}
}

// TestEscapeUndoesOnlyTheDrag: a drag that has painted nothing, since all it
// drags is past the edge, is no step of undo. Escape puts it back without
// undoing the step before it.
func TestEscapeUndoesOnlyTheDrag(t *testing.T) {
	t.Parallel()
	f := selecting(t)
	f.click("pixel:6,1")
	f.keys("Up")
	f.settle()
	f.keys("Up")
	f.settle()
	if !f.has("selected-lost:1") || !f.has("selected-at:6,-1") {
		t.Fatal("the pixel is past the edge")
	}
	start := f.at("pixel:6,0").Sub(image.Pt(0, f.at("pixel:6,1").Y-f.at("pixel:6,0").Y))
	press := ui.NewInput(start)
	press.Pressed, press.Down = true, true
	f.frame(press)
	further := ui.NewInput(start.Add(image.Pt(f.at("pixel:7,0").X-f.at("pixel:6,0").X, 0)))
	further.Down = true
	f.frame(further)
	if !f.has("selected-at:7,-1") {
		t.Fatal("it is dragged on past the edge")
	}
	further.Presses = []ui.Press{ui.ParsePress("Escape")}
	f.frame(further)
	if f.requests.Undos != 0 || !f.has("selected-at:6,-1") {
		t.Fatalf("Escape puts it back where the drag began, and undoes nothing else: %d", f.requests.Undos)
	}
}

// TestWhatIsLostIsSaidWithWhatFollows: selecting or pasting something else
// lets go of what is selected, and says what is lost by it with its own
// words, which would otherwise take its place in the status bar.
func TestWhatIsLostIsSaidWithWhatFollows(t *testing.T) {
	t.Parallel()
	twoUp := func() *fixture {
		f := selecting(t)
		f.click("pixel:2,2")
		f.keys("Cmd+C")
		f.keys("Up")
		f.settle()
		f.keys("Up")
		f.settle()

		return f
	}
	for _, each := range []struct {
		does func(f *fixture)
		want string
	}{
		{
			func(f *fixture) { f.click("pixel:6,1") },
			"Selected 1 pixel of Lantern. 1 pixel past the tile's edge is lost.",
		},
		{
			func(f *fixture) { f.drag("pixel:5,0", "pixel:7,2") },
			"Selected 1 pixel in a box of 3 × 3 of Lantern. 1 pixel past the tile's edge is lost.",
		},
		{
			func(f *fixture) { f.keys("Cmd+V") },
			"Pasted 5 pixels on Lantern. 1 pixel past the tile's edge is lost.",
		},
		{
			func(f *fixture) {
				other := selecting(t)
				other.keys("Cmd+C")
				f.ctx.Clipboard = other.ctx.Clipboard
				f.keys("Cmd+V")
				f.settle()
			},
			"Pasted over Tile 1 of Lantern. 1 pixel past the tile's edge is lost.",
		},
	} {
		f := twoUp()
		each.does(f)
		if f.status() != each.want {
			t.Errorf("said %q, not %q", f.status(), each.want)
		}
	}
}

// TestNothingIsCutWhileABoxIsDraggedOut: Cmd+X, Cmd+V and the flips wait
// until the button is let go.
func TestNothingIsCutWhileABoxIsDraggedOut(t *testing.T) {
	t.Parallel()
	f := selecting(t)
	press := ui.NewInput(f.at("pixel:0,0"))
	press.Pressed, press.Down = true, true
	f.frame(press)
	for _, key := range []string{"Cmd+X", "H", "V", "Cmd+V"} {
		held := ui.NewInput(f.at("pixel:4,4"))
		held.Down, held.Presses = true, []ui.Press{ui.ParsePress(key)}
		f.frame(held)
	}
	if sent := f.requests.Of(artplugin.PaintEdit); len(sent) != 0 {
		t.Fatalf("nothing is painted while a box is dragged out: %d", len(sent))
	}
}

// TestAnArrowKeyHeldThroughAnUndoStartsAStep: an undo ends the step a held
// arrow key was going on with, so its next repeat is a step of its own.
func TestAnArrowKeyHeldThroughAnUndoStartsAStep(t *testing.T) {
	t.Parallel()
	f := selecting(t)
	f.click("pixel:2,2")
	hold := func() {
		input := ui.NewInput(image.Pt(0, 0))
		input.Keys, input.Presses = []ui.Key{ui.KeyDown}, []ui.Press{{Key: ui.KeyDown, Mods: ui.Plain()}}
		f.frame(input)
		f.applyAll()
	}
	f.keys("Up")
	f.settle()
	hold()
	hold()
	before := f.steps()
	commands := f.requests.Of(artplugin.PaintEdit)
	last := commands[len(commands)-1].Command.Gesture
	f.restoreHolding(ui.KeyDown, func(gesture string) bool { return gesture != last })
	hold()
	if f.steps() != before+1 {
		t.Fatalf("the repeat after the undo is another step: %d then %d", before, f.steps())
	}
}
