package mapview_test

import (
	"image"
	"testing"

	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/editor/ui"
)

// A drag begun with a tool lasts only while the tool has each frame of it
// (increment 82): a box or a move with Select (cells_test.go), a stroke of
// paint and a drag of the floor's edge, here.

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

// TestAStrokeBrokenOffIsNotCarriedOn begins a stroke of paint and breaks it
// off with the button still held, each way that hands a frame to something
// other than the layer in hand: the key that starts a preview, a right-click
// and the sheet of keys. Once that is over the pointer has moved on, and the
// stroke is not carried on to where it now is: the cells between, which the
// pointer never painted over, are left as they were. A stroke that the map
// is moved about in the middle of is carried on, and a stroke that nothing
// breaks off paints as before.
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
	pan := pointer(f.at("cell:9,8"), false, true, false)
	pan.Space = true
	f.frame(pan)
	f.frame(pan)
	if got := f.state.Drag(); got != "stroke 9,8" {
		t.Fatalf("the map moved about in the middle of a stroke leaves it being painted: %q", got)
	}
	f.hold("cell:11,8")
	f.release("cell:11,8")
	if got := len(paints(t, f.requests)); got != painted+2 {
		t.Fatalf("a stroke is carried on after the map is moved about: %d cells more, want 2", got-painted)
	}
	begun := pointer(f.at("cell:9,8"), false, true, false)
	begun.Space = true
	begun.Presses = append(begun.Presses, ui.ParsePress("P"))
	painted = begin()
	f.frame(pan)
	f.frame(begun)
	left("the start of a preview ends a stroke though the space bar is held", painted, "Escape")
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
// keys, the key of a tool and another floor. The floor is not resized, then
// or once what broke the drag off is over, and nor is the floor gone to. A
// drag that the map is moved about in the middle of resizes the floor when
// the button is let go.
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
	pan := pointer(out, false, true, false)
	pan.Space = true
	f.frame(pan)
	f.frame(pan)
	f.heldWith(out)
	f.frame(pointer(out, false, false, true))
	want := tilefloor.Bounds{Col: -2, Row: 0, Width: 14, Height: 10}
	if got := resizes(t, f.requests); len(got) != 1 || got[0].Bounds != want {
		t.Fatalf("an edge is still dragged after the map is moved about in the middle of it: %+v", got)
	}
}
