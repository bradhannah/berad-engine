package mapview_test

import (
	"image"
	"strconv"
	"testing"

	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/ui/pen"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
)

// panAt is a frame with the middle button held at a point.
func panAt(at image.Point) ui.Input {
	input := ui.NewInput(at)
	input.PanDown = true

	return input
}

// The middle button held on the floor moves it with the pointer, at 100% and
// at 150% for text and controls.
//
//nolint:paralleltest // It sets the window's scale.
func TestTheMiddleButtonPansTheMap(t *testing.T) {
	t.Cleanup(func() { pen.SetScale(1, 1) })
	for _, author := range []float64{1, 1.5} {
		pen.SetScale(1, author)
		f := newFixture(t)
		from, moved := f.at("cell:5,5"), image.Pt(40, 30)
		f.frame(panAt(from))
		f.frame(panAt(from.Add(moved)))
		f.frame(ui.NewInput(from.Add(moved)))
		if got := f.at("cell:5,5"); got != from.Add(moved) {
			t.Fatalf("at %s%%, the cell went from %v to %v, want %v",
				strconv.Itoa(int(author*100)), from, got, from.Add(moved))
		}
	}
}

// TestMovingTheMapAboutBeginsOverTheMap holds the middle button, and then
// the space bar with the main button, while the pointer is over the left
// panel: the map is not moved about from there. Once the pointer is over
// the map it is moved about from where the pointer came onto it, and not
// thrown across by the way the pointer had come. And begun over the map,
// the moving about goes on while the pointer is over the panel: the cell
// the pointer began on stays under it.
func TestMovingTheMapAboutBeginsOverTheMap(t *testing.T) {
	t.Parallel()
	step := image.Pt(0, 30)
	for _, with := range []struct {
		name string
		held func(image.Point) ui.Input
	}{
		{"the middle button", panAt},
		{"the space bar and the main button", func(at image.Point) ui.Input { return spaced(at, true, false) }},
	} {
		t.Run(with.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			panel, began, far := f.at("layer:"+floor.LayerGround), f.at("cell:5,5"), f.at("cell:11,9")
			f.frame(with.held(panel))
			f.frame(with.held(panel.Add(step)))
			if got := f.at("cell:11,9"); got != far {
				t.Fatalf("the map is not moved about from the left panel: a cell went from %v to %v", far, got)
			}
			f.frame(with.held(began))
			if got := f.at("cell:11,9"); got != far {
				t.Fatalf("the map is not thrown across as the pointer comes onto it: a cell went from %v to %v", far, got)
			}
			f.frame(with.held(began.Add(step)))
			if got := f.at("cell:11,9"); got != far.Add(step) {
				t.Fatalf("the map is moved about from where the pointer came onto it: a cell went from %v to %v", far, got)
			}
			f.frame(with.held(panel))
			f.frame(with.held(panel.Add(step)))
			if got, want := f.at("cell:11,9"), far.Add(panel.Add(step).Sub(began)); got != want {
				t.Fatalf("moving the map about goes on over the left panel: a cell is at %v, want %v", got, want)
			}
			f.frame(ui.NewInput(panel.Add(step)))
			if got := f.state.Drag(); got != "" || f.state.MenuItems() != nil || len(f.requests.Commands) != 0 {
				t.Fatalf("nothing is dragged, no menu is open and nothing is asked of the project after it: %q", got)
			}
		})
	}
}
