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

// TestAStrokeCountsItsOwnCellsAfterAnUndo undoes, and then redoes, by key
// in the middle of a stroke, with the button held. What is painted after
// each is a step of its own in the project, since a command joins only the
// latest step of its gesture, and its sentence counts only its own cells,
// and of those only its own that went under a wall (increment 83). Before,
// it went on counting the cells the undo had taken back: "Painted 4 cells"
// where two were painted.
func TestAStrokeCountsItsOwnCellsAfterAnUndo(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("3")
	said := func() (string, string) {
		t.Helper()
		commands := f.requests.Of(tilefloor.PaintEdit)
		if len(commands) == 0 {
			t.Fatal("nothing was painted")
		}
		last := commands[len(commands)-1].Command

		return last.Says, last.Gesture
	}
	const two = "Painted 2 cells of Road on Ground 1 of Ground"
	f.press("cell:8,8", false)
	f.hold("cell:9,8")
	says, begun := said()
	if says != two {
		t.Fatalf("a stroke over two cells: %q", says)
	}
	f.holding("cell:9,8", "Cmd+Z")
	if got := f.state.Drag(); f.requests.Undos != 1 || got != "stroke 9,8" {
		t.Fatalf("Cmd+Z undoes with the button held, and the stroke goes on: %d undos, dragging %q", f.requests.Undos, got)
	}
	f.hold("cell:11,8")
	says, undone := said()
	if says != two {
		t.Errorf("the two cells painted after the undo are counted alone: %q", says)
	}
	if undone == begun {
		t.Error("what is painted after the undo is a step of its own, with a gesture of its own")
	}
	f.holding("cell:11,8", "Cmd+Shift+Z")
	if f.requests.Redos != 1 {
		t.Fatalf("Cmd+Shift+Z redoes with the button held: %d redos", f.requests.Redos)
	}
	f.hold("cell:11,9")
	says, redone := said()
	if want := "Painted 1 cell of Road on Ground 1 of Ground"; says != want {
		t.Errorf("the cell painted after the redo is counted alone: %q", says)
	}
	if redone == undone || redone == begun {
		t.Error("what is painted after the redo is a step of its own, with a gesture of its own")
	}
	f.release("cell:11,9")

	// A stroke that begins under a wall and is carried on past it after an
	// undo no longer says that any of it is hidden.
	f.press("cell:2,2", false)
	if says, _ := said(); says != "Painted 1 cell of Road on Ground 1 of Ground · hidden under a wall" {
		t.Fatalf("a cell painted under a wall: %q", says)
	}
	f.holding("cell:2,2", "Cmd+Z")
	f.hold("cell:0,2")
	if says, _ := said(); says != two {
		t.Errorf("the two cells painted in the open after the undo: %q", says)
	}
	f.release("cell:0,2")
}
