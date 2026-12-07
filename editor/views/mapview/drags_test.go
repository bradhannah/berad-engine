package mapview_test

import (
	"image"
	"strings"
	"testing"

	"github.com/bradhannah/berad-engine/editor/client"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame/frametest"
	"github.com/bradhannah/berad-engine/engine/ids"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
)

// A drag begun with a tool lasts only while the button is held and the tool
// has each frame of it (increment 82): a box or a move with Select
// (cells_test.go), a stroke of paint and a drag of the floor's edge, here.

// heldWith is a frame with the main button held at a point, and the keys
// pressed in it.
func (f *fixture) heldWith(at image.Point, keys ...string) {
	f.t.Helper()
	input := pointer(at, false, true, false)
	for _, key := range keys {
		input.Presses = append(input.Presses, ui.ParsePress(key))
	}
	f.frame(input)
}

// spaced is a frame with the space bar held: the main button held with
// it, which moves the map about, or let go in it.
func spaced(at image.Point, down, released bool) ui.Input {
	input := pointer(at, false, down, released)
	input.Space = true

	return input
}

// movedAbout moves the map about with the space bar and the main button
// held, from a point and by a distance, and returns where the pointer then
// is. The cell named is seen to have gone along with the pointer.
func (f *fixture) movedAbout(from, by image.Point, cell string) image.Point {
	f.t.Helper()
	was := f.at(cell)
	f.frame(spaced(from, true, false))
	f.frame(spaced(from.Add(by), true, false))
	if got := f.at(cell); got != was.Add(by) {
		f.t.Fatalf("the map is moved about by %v: %s went from %v to %v", by, cell, was, got)
	}

	return from.Add(by)
}

// pickFor starts a pick for another tab, as the project sends one.
func (f *fixture) pickFor() {
	f.t.Helper()
	start := protocol.PickStart{
		Pick: "drag", What: protocol.PickAnchor, Label: "x", Window: ids.ULID{}, Zone: ids.ULID{}, From: frametest.ID(7),
	}
	f.state.Changed(client.Update{PickStart: &start}, f.ctx)
	if !f.state.Picking() {
		f.t.Fatal("a pick for another tab has started")
	}
}

// TestAStrokeBrokenOffIsNotCarriedOn begins a stroke of paint and breaks it
// off with the button still held, each way that takes a frame from the
// layer in hand or changes what is in hand: the key that starts a preview, a
// right-click, the sheet of keys, the key of another tool, the key that
// steps the layer in hand, another floor and a pick for another tab. Once
// that is over the pointer has moved on, and the stroke is not carried on to
// where it now is: the cells between, which the pointer never painted over,
// are left as they were, on that floor and on the one gone to. A stroke that
// the map is moved about in the middle of is carried on, and a stroke that
// nothing breaks off paints as before.
func TestAStrokeBrokenOffIsNotCarriedOn(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("3")
	begin := func() int {
		t.Helper()
		f.press("cell:8,8", false)
		f.hold("cell:9,8")
		if got := f.state.Drag(); got != "stroke 9,8" {
			t.Fatalf("a stroke is being painted: %q", got)
		}

		return len(paints(t, f.requests))
	}
	// What broke the stroke off is ended with the button still held and the
	// pointer three cells on; two frames more go by before it is let go.
	left := func(why string, painted int, after ...string) {
		t.Helper()
		if got := f.state.Drag(); got != "" {
			t.Errorf("%s: a stroke is still being painted, %q", why, got)
		}
		f.holding("cell:11,8", after...)
		f.holding("cell:11,8")
		f.holding("cell:11,9")
		f.release("cell:11,9")
		if got := len(paints(t, f.requests)); got != painted {
			t.Fatalf("%s: %d cells more were painted", why, got-painted)
		}
	}
	painted := begin()
	f.holding("cell:9,8", "P")
	if left("the start of a preview ends a stroke", painted, "Escape"); f.status() != "Preview cancelled" {
		t.Fatalf("the preview's start was cancelled: %q", f.status())
	}
	painted = begin()
	menu := pointer(f.at("cell:9,8"), false, true, false)
	menu.Secondary = true
	f.frame(menu)
	if f.state.MenuItems() == nil {
		t.Fatal("a right-click in the middle of a stroke opens the menu of its cell")
	}
	left("a right-click ends a stroke", painted, "Escape")
	// The sheet has the frames after the one its key was pressed in.
	painted = begin()
	f.holding("cell:9,8", "Shift+Slash")
	if f.holding("cell:9,8"); !f.has("keys") {
		t.Fatal("? opens the sheet of keys")
	}
	if left("the sheet of keys ends a stroke", painted, "Escape"); f.has("keys") {
		t.Fatal("Escape closed the sheet")
	}
	painted = begin()
	f.holding("cell:9,8", "E")
	left("the key of another tool ends a stroke, which Erase does not carry on", painted)
	f.press("layer:"+floor.LayerGround, false)
	// Ground 2 is given a paint, so that a stroke carried on to it would
	// show.
	f.keys("]")
	f.keys("2")
	f.keys("[")
	painted = begin()
	f.holding("cell:9,8", "]")
	if left("the key that steps the layer in hand ends a stroke", painted); !f.has("layer=" + floor.SecondGround) {
		t.Fatal("] took Ground 2 in hand")
	}
	f.keys("[")
	painted = begin()
	f.holding("cell:9,8", "PageUp")
	if left("another floor ends a stroke, and is not painted by it", painted); f.state.Floor() != upperID {
		t.Fatal("PageUp went to the upper floor")
	}
	f.keys("PageDown")
	painted = begin()
	f.pickFor()
	f.holding("cell:9,8")
	if left("a pick for another tab ends a stroke", painted, "Escape"); f.state.Picking() {
		t.Fatal("Escape cancelled the pick")
	}

	// The map goes two cells across and one down with the pointer, which
	// is over the same cell after it as before.
	by := image.Pt(2*f.cellSize(), f.cellSize())
	painted = begin()
	f.movedAbout(f.at("cell:9,8"), by, "cell:9,8")
	if got := f.state.Drag(); got != "stroke 9,8" {
		t.Fatalf("the map moved about in the middle of a stroke leaves it being painted: %q", got)
	}
	f.hold("cell:11,8")
	f.release("cell:11,8")
	if got := len(paints(t, f.requests)); got != painted+2 {
		t.Fatalf("a stroke is carried on after the map is moved about: %d cells more, want 2", got-painted)
	}
	painted = begin()
	begun := spaced(f.movedAbout(f.at("cell:9,8"), by, "cell:9,8"), true, false)
	begun.Presses = append(begun.Presses, ui.ParsePress("P"))
	f.frame(begun)
	left("the start of a preview ends a stroke though the space bar is held", painted, "Escape")
}

// TestAStrokeEndsWithItsButton changes the paint of the layer of things
// from a pickup to the anchor, by its number, in the middle of a stroke:
// the anchor is not painted by a stroke, and when the button is let go no
// stroke is left. So a press that begins beyond the floor, with the pickup
// taken in hand again while it is held, paints nothing when the pointer
// comes onto the floor, as a press that begins there never does.
func TestAStrokeEndsWithItsButton(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.press("layer:things", false)
	f.keys("1")
	f.press("cell:8,8", false)
	f.hold("cell:9,8")
	f.holding("cell:9,8", "3")
	if got := f.state.HandLine(f.ctx.Docs); !strings.Contains(got, "Things · Anchor") {
		t.Fatalf("3 takes the anchor in hand in the middle of the stroke: %q", got)
	}
	f.release("cell:9,8")
	if got := f.state.Drag(); got != "" {
		t.Errorf("no stroke is left once the button is let go: %q", got)
	}
	beyond := f.at("cell:11,8").Add(image.Pt(3*f.cellSize(), 0))
	f.frame(pointer(beyond, true, true, false))
	if _, outside := f.state.Outside(); !outside {
		t.Fatalf("the press is on the map, beyond the floor: %v", beyond)
	}
	f.heldWith(beyond, "1")
	painted := len(paints(t, f.requests))
	f.hold("cell:11,8")
	f.hold("cell:10,8")
	f.release("cell:10,8")
	if got := len(paints(t, f.requests)); got != painted {
		t.Fatalf("a press that began beyond the floor painted %d cells when it came onto it", got-painted)
	}
}

// TestTheButtonLetGoWhileTheMapIsMovedAboutEndsTheDrag lets the button go
// in the middle of a drag while the map is being moved about under it, with
// the space bar or the middle button held: the drag ends there and then, as
// it does with the map still. A stroke is over, a box is selected, a thing
// is moved to the cell it was let go over and an edge resizes the floor.
// The map really moves, two cells across and one down, and the pointer
// with it, so each drag ends on the cell it was over, which the pointer
// has brought along. Where the middle button moves the map in the very
// frame the main button is let go in, the place of the pointer and the
// place of the map are both new in that frame: a box and a thing are let
// go in such a frame, and end on the cell under the pointer and not on the
// one that was under that place before the map moved. Nothing of
// the drag is left for the next press to carry on: a press with the map
// still being moved about, then the bar let go with the button held and
// the pointer moved on, paints nothing, selects nothing more and resizes
// nothing more; and a thing is not moved to where the pointer has gone to
// by the time the bar is let go. With nothing being dragged, a frame with
// the button up still goes to moving the map about, as it did before.
func TestTheButtonLetGoWhileTheMapIsMovedAboutEndsTheDrag(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	by := image.Pt(2*f.cellSize(), f.cellSize())
	// The map is moved about with the space bar held and the button let go
	// where the pointer has got to. It is then pressed again with the bar
	// held, which moves the map about and is no press of the tool's, and is
	// still held when the bar is let go.
	letGo := func(at image.Point) image.Point {
		t.Helper()
		to := f.movedAbout(at, by, "cell:0,0")
		f.frame(spaced(to, false, true))

		return to
	}
	again := func(at image.Point) {
		t.Helper()
		press := spaced(at, true, false)
		press.Pressed = true
		f.frame(press)
	}
	f.keys("3")
	f.press("cell:8,8", false)
	f.hold("cell:9,8")
	painted := len(paints(t, f.requests))
	letGo(f.at("cell:9,8"))
	if got := f.state.Drag(); got != "" {
		t.Errorf("the button let go while the map is moved about ends a stroke: %q", got)
	}
	again(f.at("cell:9,8"))
	f.hold("cell:11,8")
	f.release("cell:11,8")
	if got := len(paints(t, f.requests)); got != painted {
		t.Fatalf("a stroke whose button was let go is not carried on: %d cells more were painted", got-painted)
	}
	// The middle button moves the map about as the space bar does, also in
	// the frame the main button is let go in.
	f.press("cell:8,8", false)
	f.hold("cell:9,8")
	painted = len(paints(t, f.requests))
	middle := pointer(f.at("cell:9,8"), false, true, false)
	middle.PanDown = true
	f.frame(middle)
	middle.Cursor = middle.Cursor.Add(by)
	f.frame(middle)
	middle.Cursor = middle.Cursor.Add(by)
	middle.Down, middle.Released = false, true
	f.frame(middle)
	if got := f.state.Drag(); got != "" || f.at("cell:9,8") != middle.Cursor {
		t.Errorf("the button let go while the middle button moves the map about ends a stroke: %q", got)
	}
	middle.Pressed, middle.Down, middle.Released = true, true, false
	f.frame(middle)
	f.hold("cell:11,8")
	f.release("cell:11,8")
	if got := len(paints(t, f.requests)); got != painted {
		t.Fatalf("a stroke whose button was let go is not carried on: %d cells more were painted", got-painted)
	}

	f.keys("S")
	f.frame(pointer(f.at("cell:8,7"), true, true, false))
	f.holding("cell:10,8")
	letGo(f.at("cell:10,8"))
	if got := f.status(); !f.has("cells-box=8,7:10,8") || got != "Selected 6 cells" || f.state.Drag() != "" {
		t.Fatalf("the button let go while the map is moved about selects the box: %q, %q", got, f.state.Drag())
	}
	again(f.at("cell:10,8"))
	f.holding("cell:11,9")
	f.release("cell:11,9")
	if !f.has("cells-box=8,7:10,8") || !f.has("cells=6") {
		t.Fatalf("a box whose button was let go is not carried on: %q", f.status())
	}
	// A frame with the button up and no release seen, as an input script
	// may send one, ends the drag in the same way.
	f.frame(pointer(f.at("cell:8,7"), true, true, false))
	f.holding("cell:9,8")
	f.frame(spaced(f.at("cell:9,8"), true, false))
	f.frame(spaced(f.at("cell:9,8"), false, false))
	if got := f.status(); got != "Selected 4 cells" || f.state.Drag() != "" {
		t.Fatalf("the button seen to be up while the map is moved about selects the box: %q, %q", got, f.state.Drag())
	}
	// The middle button moves the map in the very frame the main button is
	// let go in: the box reaches to the cell the pointer has brought along,
	// and not two cells further across and one further down, to the cell
	// that was under that place before the map moved.
	f.frame(pointer(f.at("cell:8,7"), true, true, false))
	f.holding("cell:9,9")
	lifted := pointer(f.at("cell:9,9"), false, true, false)
	lifted.PanDown = true
	f.frame(lifted)
	lifted.Cursor = lifted.Cursor.Add(by)
	lifted.Down, lifted.Released = false, true
	f.frame(lifted)
	if got := f.status(); !f.has("cells-box=8,7:9,9") || got != "Selected 6 cells" || f.at("cell:9,9") != lifted.Cursor {
		t.Errorf("the button let go in a frame that moves the map selects the box up to the cell it is over: %q, %v",
			got, f.has("cells-box=8,7:9,9"))
	}
	f.frame(pointer(lifted.Cursor, false, false, false))

	moves := func() []floor.Anchor {
		t.Helper()
		var moved []floor.Anchor
		for _, command := range f.requests.Of(tilefloor.UpdateAnchorEdit) {
			var args tilefloor.UpdateAnchorArgs
			if err := command.Decode(&args); err != nil {
				t.Fatal(err)
			}
			moved = append(moved, args.Anchor)
		}

		return moved
	}
	f.frame(pointer(f.at("cell:4,4"), true, true, false))
	f.holding("cell:9,8")
	if got := f.state.Drag(); got != "move 4,4" {
		t.Fatalf("the Desk is being dragged: %q", got)
	}
	letGo(f.at("cell:9,8"))
	if got := moves(); len(got) != 1 || got[0].Col != 9 || got[0].Row != 8 || f.state.Drag() != "" {
		t.Fatalf("the button let go while the map is moved about moves the thing to the cell it is over: %+v", got)
	}
	// The pointer goes elsewhere with nothing held before the bar is let go.
	f.frame(spaced(f.at("cell:10,4"), false, false))
	f.frame(pointer(f.at("cell:10,4"), false, false, false))
	if got := moves(); len(got) != 1 {
		t.Fatalf("a thing is not moved again to where the pointer is when the space bar is let go: %+v", got)
	}
	// The middle button moves the map in the very frame the main button is
	// let go in: the thing goes to the cell the pointer has brought along.
	f.frame(pointer(f.at("cell:4,4"), true, true, false))
	f.holding("cell:9,7")
	carried := pointer(f.at("cell:9,7"), false, true, false)
	carried.PanDown = true
	f.frame(carried)
	carried.Cursor = carried.Cursor.Add(by)
	carried.Down, carried.Released = false, true
	f.frame(carried)
	if got := moves(); len(got) != 2 || got[1].Col != 9 || got[1].Row != 7 || f.at("cell:9,7") != carried.Cursor {
		t.Fatalf("the button let go in a frame that moves the map moves the thing to the cell it is over: %+v", got)
	}
	f.frame(pointer(carried.Cursor, false, false, false))

	f.keys("R")
	out := letGo(f.edgeDrag())
	want := tilefloor.Bounds{Col: -2, Row: 0, Width: 14, Height: 10}
	if got := resizes(t, f.requests); len(got) != 1 || got[0].Bounds != want || f.state.Drag() != "" {
		t.Fatalf("the button let go while the map is moved about resizes the floor: %+v", got)
	}
	again(out)
	further := out.Add(image.Pt(-2*f.cellSize(), 0))
	f.heldWith(further)
	f.frame(pointer(further, false, false, true))
	if got := resizes(t, f.requests); len(got) != 1 {
		t.Fatalf("an edge whose button was let go is not dragged on: %+v", got)
	}

	// With nothing being dragged, the space bar or the middle button held
	// keeps a frame with the button up for moving the map about, as before:
	// a right-click then opens no menu, as it does with neither held. And
	// the space bar alone, with no button, moves no map.
	f.keys("S")
	menu := spaced(f.at("cell:6,6"), false, false)
	menu.Secondary = true
	if f.frame(menu); f.state.MenuItems() != nil {
		t.Fatalf("a right-click with the space bar held opens no menu: %q", f.menu())
	}
	menu = pointer(f.at("cell:6,6"), false, false, false)
	menu.PanDown, menu.Secondary = true, true
	if f.frame(menu); f.state.MenuItems() != nil {
		t.Fatalf("a right-click with the middle button held opens no menu: %q", f.menu())
	}
	f.frame(pointer(f.at("cell:6,6"), false, false, false))
	was := f.at("cell:6,6")
	f.frame(spaced(was, false, false))
	f.frame(spaced(was.Add(by), false, false))
	if got := f.at("cell:6,6"); got != was {
		t.Fatalf("the space bar alone moves no map: cell 6,6 went from %v to %v", was, got)
	}
	if f.rightClick("cell:6,6"); f.state.MenuItems() == nil {
		t.Fatal("a right-click with neither held opens the menu of its cell")
	}
}

// edgeDrag begins a drag of the floor's left edge two cells outwards with
// Resize floor, and returns where the pointer then is.
func (f *fixture) edgeDrag() image.Point {
	f.t.Helper()
	from := f.at("edge:left")
	out := from.Add(image.Pt(-2*f.cellSize(), 0))
	f.frame(pointer(from, true, true, false))
	f.heldWith(out)
	if got := f.state.Drag(); got != "edge -2,0:11,9" {
		f.t.Fatalf("the floor's left edge is being dragged two cells out: %q", got)
	}

	return out
}

// TestAnEdgeBrokenOffResizesNothing drags an edge of the floor with Resize
// floor and breaks the drag off before the button is let go, each way that
// can be done: the key that starts a preview, a right-click, the sheet of
// keys, the key of a tool, another floor and a pick for another tab. The
// floor is not resized, then or once what broke the drag off is over, and
// nor is the floor gone to. A drag that the map is moved about in the middle
// of resizes the floor when the button is let go; and a floor that another
// window resizes in the middle of the drag is not resized by it, since the
// edge dragged was that of the floor as it was.
func TestAnEdgeBrokenOffResizesNothing(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("R")
	// The button is let go, then what broke the drag off is ended, and a
	// frame more goes by.
	none := func(why string, out image.Point, after ...string) {
		t.Helper()
		if got := f.state.Drag(); got != "" {
			t.Errorf("%s: the edge is still being dragged, %q", why, got)
		}
		f.frame(pointer(out, false, false, true))
		f.keys(after...)
		f.keys()
		if got := resizes(t, f.requests); len(got) != 0 {
			t.Fatalf("%s: the floor was resized, %+v", why, got)
		}
	}
	out := f.edgeDrag()
	f.heldWith(out, "P")
	if none("the start of a preview ends the drag of an edge", out, "Escape"); f.status() != "Preview cancelled" {
		t.Fatalf("the preview's start was cancelled: %q", f.status())
	}
	out = f.edgeDrag()
	menu := pointer(f.at("cell:0,4"), false, true, false)
	menu.Secondary = true
	f.frame(menu)
	if f.state.MenuItems() == nil {
		t.Fatal("a right-click in the middle of a drag opens the menu of its cell")
	}
	none("a right-click ends the drag of an edge", out, "Escape")
	out = f.edgeDrag()
	f.heldWith(out, "Shift+Slash")
	if f.heldWith(out); !f.has("keys") {
		t.Fatal("? opens the sheet of keys")
	}
	none("the sheet of keys ends the drag of an edge", out, "Escape")
	out = f.edgeDrag()
	f.heldWith(out, "R")
	none("the key of the tool in hand ends the drag of an edge", out)
	out = f.edgeDrag()
	f.heldWith(out, "PageUp")
	if none("another floor ends the drag of an edge, and is not resized by it", out); f.state.Floor() != upperID {
		t.Fatal("PageUp went to the upper floor")
	}
	f.keys("PageDown")
	out = f.edgeDrag()
	f.pickFor()
	f.heldWith(out)
	if none("a pick for another tab ends the drag of an edge", out, "Escape"); f.state.Picking() {
		t.Fatal("Escape cancelled the pick")
	}

	// The map is first moved four cells across, so that the place the edge
	// is dragged to is on the map and not over the left panel, where no
	// moving about begins. In the middle of the drag it then goes two cells
	// across and one down with the pointer, which is as far from the
	// floor's edge after it as before.
	shifted := f.movedAbout(f.at("cell:5,5"), image.Pt(4*f.cellSize(), 0), "cell:0,0")
	f.frame(spaced(shifted, false, true))
	f.frame(pointer(shifted, false, false, false))
	out = f.movedAbout(f.edgeDrag(), image.Pt(2*f.cellSize(), f.cellSize()), "cell:0,0")
	f.heldWith(out)
	f.frame(pointer(out, false, false, true))
	want := tilefloor.Bounds{Col: -2, Row: 0, Width: 14, Height: 10}
	if got := resizes(t, f.requests); len(got) != 1 || got[0].Bounds != want {
		t.Fatalf("an edge is still dragged after the map is moved about in the middle of it: %+v", got)
	}
	out = f.edgeDrag()
	smaller := groundFloor(t)
	if _, err := smaller.Floor.Resize(image.Rect(0, 0, 12, 8), ""); err != nil {
		t.Fatal(err)
	}
	f.docs.Put(groundID, "Ground", smaller)
	f.heldWith(out)
	f.frame(pointer(out, false, false, true))
	if got := resizes(t, f.requests); len(got) != 1 || f.state.Drag() != "" {
		t.Fatalf("a floor another window resized in the middle of the drag of an edge is not resized by it: %+v", got)
	}
}

// TestAQuestionEndsTheDragOfAnEdge drags an edge of the floor while the
// project is still being asked where an anchor is used that an earlier
// resize would remove. The answer brings the question about that resize in
// the middle of the drag, and the drag ends there: closing the question by
// its key, with the button still held, and letting go resizes nothing.
func TestAQuestionEndsTheDragOfAnEdge(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("R")
	shrunk, err := tilefloor.NewDocument(12, 5, "grass")
	if err != nil {
		t.Fatal(err)
	}
	if err := shrunk.Floor.InsertAnchor(0, floor.Anchor{ID: deskID, Name: "Desk", Col: 4, Row: 4}); err != nil {
		t.Fatal(err)
	}
	f.docs.Put(groundID, "Ground", shrunk)
	f.click("ui:shrink-bottom")
	if len(f.requests.Uses) != 1 || len(resizes(t, f.requests)) != 0 {
		t.Fatal("removing the row with the anchor asks where it is used first")
	}
	from := f.at("edge:left")
	out := from.Add(image.Pt(-2*f.cellSize(), 0))
	f.frame(pointer(from, true, true, false))
	f.heldWith(out)
	if got := f.state.Drag(); got != "edge -2,0:11,4" {
		t.Fatalf("the floor's left edge is being dragged two cells out: %q", got)
	}
	f.requests.Uses[0](nil, nil)
	f.heldWith(out)
	if f.state.DialogLines() == nil {
		t.Fatal("the answer brings the question about the earlier resize")
	}
	if got := f.state.Drag(); got != "" {
		t.Errorf("a question ends the drag of an edge: %q", got)
	}
	f.heldWith(out, "Escape")
	f.heldWith(out)
	f.frame(pointer(out, false, false, true))
	f.keys()
	if got := resizes(t, f.requests); len(got) != 0 || f.state.DialogLines() != nil {
		t.Fatalf("an edge is not dragged on once the question is closed: %+v", got)
	}
}

// TestClosingInTheMiddleOfADragAsksAndEndsIt leaves an anchor's name typed
// and not saved, and then drags with a tool that selects nothing: a stroke
// of paint, and an edge of the floor. The tab is asked to close in the
// middle of the drag, as its key asks it with the button held, and the
// question about the name comes. The drag ends there: nothing is being
// dragged under the question. That is the check that fails where the end
// of the frame does not let go while the question is up, since the frame
// that closes the question lets go in any case. Once the question is
// closed by its key and the pointer has moved on, nothing more is painted
// and the floor is not resized, as a drag that outlived the question
// would paint or resize.
func TestClosingInTheMiddleOfADragAsksAndEndsIt(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("S")
	f.click("cell:4,4")
	f.click("ui:anchor-name")
	f.typed(" two")
	f.keys("Escape")
	closed := false
	asked := func(why string, held image.Point) {
		t.Helper()
		if _, asking := f.state.Locate("ui:cancel", f.ctx.Docs); asking || f.state.Unsaved(f.ctx.Docs) != 1 {
			t.Fatalf("%s: the anchor's name is typed and not saved, and nothing is asked yet", why)
		}
		f.state.Leave(f.ctx, func() { closed = true })
		f.heldWith(held)
		if _, asking := f.state.Locate("ui:cancel", f.ctx.Docs); !asking {
			t.Fatalf("%s: closing asks about the unsaved name", why)
		}
		if got := f.state.Drag(); got != "" {
			t.Errorf("%s: the question ends the drag, and %q is still being dragged under it", why, got)
		}
		f.heldWith(held, "Escape")
		if _, asking := f.state.Locate("ui:cancel", f.ctx.Docs); asking || closed || f.state.Unsaved(f.ctx.Docs) != 1 {
			t.Fatalf("%s: Escape closes the question, and leaves the tab open and the name unsaved", why)
		}
	}
	f.press("layer:"+floor.LayerGround, false)
	f.keys("3")
	f.press("cell:8,8", false)
	f.hold("cell:9,8")
	if got := f.state.Drag(); got != "stroke 9,8" {
		t.Fatalf("a stroke is being painted: %q", got)
	}
	painted := len(paints(t, f.requests))
	asked("in the middle of a stroke", f.at("cell:9,8"))
	f.hold("cell:11,8")
	f.release("cell:11,8")
	if got := len(paints(t, f.requests)); got != painted {
		t.Fatalf("a stroke that the question ended is not carried on: %d cells more were painted", got-painted)
	}
	f.keys("R")
	out := f.edgeDrag()
	asked("in the middle of the drag of an edge", out)
	further := out.Add(image.Pt(-f.cellSize(), 0))
	f.heldWith(further)
	f.frame(pointer(further, false, false, true))
	f.keys()
	if got := resizes(t, f.requests); len(got) != 0 {
		t.Fatalf("an edge that the question ended resizes nothing: %+v", got)
	}
}
