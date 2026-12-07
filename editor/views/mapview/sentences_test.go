package mapview_test

import (
	"strings"
	"testing"

	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
)

// TestAStrokeIsSaidInTheMapsWords says each command of a stroke as the
// stroke so far: how many cells, of which tile, on which floor
// (increment 51).
func TestAStrokeIsSaidInTheMapsWords(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("3")
	f.press("cell:2,8", false)
	f.hold("cell:5,8")
	f.release("cell:5,8")
	commands := f.requests.Of(tilefloor.PaintEdit)
	first, last := commands[0].Command.Says, commands[len(commands)-1].Command.Says
	if !strings.HasPrefix(first, "Painted 1 cell of ") || !strings.HasPrefix(last, "Painted 4 cells of ") ||
		!strings.Contains(last, " on ") {
		t.Fatalf("each command says the stroke so far: %q, then %q", first, last)
	}
}

// TestGroundPaintedUnderAWallIsSaid counts the cells of a stroke of ground
// that went under a wall, where the ground of the cells beside the wall
// shows and theirs does not (increment 68).
func TestGroundPaintedUnderAWallIsSaid(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("3")
	f.press("cell:0,4", false)
	f.hold("cell:4,4")
	f.release("cell:4,4")
	commands := f.requests.Of(tilefloor.PaintEdit)
	last := commands[len(commands)-1].Command.Says
	if want := "Painted 5 cells of Road on Ground 1 of Ground · 1 hidden under a wall"; last != want {
		t.Fatalf("a stroke across a wall: %q, want %q", last, want)
	}
	f.press("cell:7,4", false)
	f.release("cell:7,4")
	commands = f.requests.Of(tilefloor.PaintEdit)
	if last, want := commands[len(commands)-1].Command.Says,
		"Painted 1 cell of Road on Ground 1 of Ground · hidden under a wall"; last != want {
		t.Fatalf("one cell under a wall: %q, want %q", last, want)
	}
}

// TestGroundRubbedOutUnderAWallIsNotSaidToBeHidden rubs ground out across
// a wall: what is rubbed out is gone, not hidden, so the sentence says
// only what was cleared.
func TestGroundRubbedOutUnderAWallIsNotSaidToBeHidden(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("E")
	f.press("cell:0,4", false)
	f.hold("cell:4,4")
	f.release("cell:4,4")
	commands := f.requests.Of(tilefloor.PaintEdit)
	if last, want := commands[len(commands)-1].Command.Says, "Cleared 5 cells of Ground 1 on Ground"; last != want {
		t.Fatalf("a stroke of Erase across a wall: %q, want %q", last, want)
	}
}

// TestWallsAreNotSaidToHideAnything leaves the sentence alone when the
// stroke draws walls, or paints ground with no wall over it.
func TestWallsAreNotSaidToHideAnything(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("3")
	f.press("cell:9,8", false)
	f.hold("cell:10,8")
	f.release("cell:10,8")
	commands := f.requests.Of(tilefloor.PaintEdit)
	if last := commands[len(commands)-1].Command.Says; strings.Contains(last, "under a wall") {
		t.Fatalf("open ground: %q", last)
	}
}
