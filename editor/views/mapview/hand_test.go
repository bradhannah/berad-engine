package mapview_test

import (
	"testing"

	"github.com/bradhannah/berad-engine/editor/ui"
)

// TestTheStatusBarNamesWhatIsInHand names the floor, the layer in hand and
// its paint, and the cell under the pointer, in the status bar (increments
// 39 and 79); a tool names itself, and Erase the layer it rubs out.
func TestTheStatusBarNamesWhatIsInHand(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.frame(ui.NewInput(f.at("cell:2,3")))
	f.frame(ui.NewInput(f.at("cell:2,3")))
	for _, words := range []string{"Ground · Ground 1 · Grass", "cell 2, 3"} {
		if _, said := f.ctx.Frame.LocateStatus("state:hand:" + words); !said {
			t.Fatalf("the status bar names %q", words)
		}
	}
	f.anchors()
	f.frame(ui.NewInput(f.at("cell:2,3")))
	if _, said := f.ctx.Frame.LocateStatus("state:hand:Ground · Things · Anchor · cell"); !said {
		t.Fatal("with the anchor in hand it names Things and the anchor")
	}
	f.keys("E")
	f.frame(ui.NewInput(f.at("cell:2,3")))
	if _, said := f.ctx.Frame.LocateStatus("state:hand:Ground · Erase · Things · cell"); !said {
		t.Fatal("Erase names the layer it rubs out")
	}
	f.keys("S")
	f.frame(ui.NewInput(f.at("cell:2,3")))
	if _, said := f.ctx.Frame.LocateStatus("state:hand:Ground · Select · cell"); !said {
		t.Fatal("Select names itself alone")
	}
}
