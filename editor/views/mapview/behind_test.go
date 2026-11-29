package mapview_test

import (
	"image"
	"testing"

	"github.com/bradhannah/berad-engine/editor/views/mapview"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
)

// TestTheMapDrawsAWallsGroundByQuarter draws behind a wall the ground of the
// cells beside it, each over its own quarter of the cell and from the same
// quarter of its art, cut where the art is (increment 68).
func TestTheMapDrawsAWallsGroundByQuarter(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	level, err := floor.New(3, 3, "grass")
	if err != nil {
		t.Fatal(err)
	}
	for col := range 3 {
		if _, err := level.SetTop(col, 1, "wall"); err != nil {
			t.Fatal(err)
		}
		if _, err := level.SetGround(col, 2, "floor"); err != nil {
			t.Fatal(err)
		}
	}
	cell := image.Rect(100, 200, 148, 248)
	rects, sources, grounds := f.state.GroundParts(level, mapview.Cell{X: 1, Y: 1}, cell)
	wantRects := []image.Rectangle{
		image.Rect(100, 200, 124, 224), image.Rect(124, 200, 148, 224),
		image.Rect(100, 224, 124, 248), image.Rect(124, 224, 148, 248),
	}
	wantSources := []image.Rectangle{
		image.Rect(0, 0, 12, 12), image.Rect(12, 0, 24, 12), image.Rect(0, 12, 12, 24), image.Rect(12, 12, 24, 24),
	}
	wantGrounds := []string{"grass", "grass", "floor", "floor"}
	for index := range wantRects {
		if len(rects) != len(wantRects) || rects[index] != wantRects[index] || sources[index] != wantSources[index] ||
			grounds[index] != wantGrounds[index] {
			t.Fatalf("a wall between grass and floor, at twice its size: %v %v %v", rects, sources, grounds)
		}
	}
	rects, sources, grounds = f.state.GroundParts(level, mapview.Cell{X: 1, Y: 0}, cell)
	if len(rects) != 1 || rects[0] != cell || sources[0] != image.Rect(0, 0, 24, 24) || grounds[0] != "grass" {
		t.Fatalf("open ground is drawn whole: %v %v %v", rects, sources, grounds)
	}
}
