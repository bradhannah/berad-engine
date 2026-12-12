package mapview_test

import (
	"image"
	"testing"

	"github.com/bradhannah/berad-engine/editor/plugins/definition"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame/frametest"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// TestTheMapReadsTheProjectsOwnDefinitions gives the project definitions of
// its own (increment 71): a ground its author made, known to floors by its
// document's ID, and a wall that took over the name the fixture's walls
// hold. The Ground tool offers the author's ground and paints with it, by
// its name; the walls are read as the project's wall; and the built-in
// grass is no longer anything the project has.
func TestTheMapReadsTheProjectsOwnDefinitions(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	mossID, brickID := frametest.ID(60), frametest.ID(61)
	brick := definition.New(tiles.KindWall, 0x9b5a48)
	brick.Definition.ID = "wall.a"
	f.docs.Put(mossID, "Moss", definition.New(tiles.KindGround, 0x335533))
	f.docs.Put(brickID, "Old brick", brick)
	f.docs.Put(project.IndexID(), "Project", project.NewIndex([]project.Entry{
		{ID: zoneID, Name: "Town", Format: "zone"}, {ID: groundID, Name: "Ground", Format: floor.FormatName},
		{ID: upperID, Name: "Upper", Format: floor.FormatName},
		{ID: mossID, Name: "Moss", Format: tiles.FormatName}, {ID: brickID, Name: "Old brick", Format: tiles.FormatName},
	}))
	f.frame(ui.NewInput(image.Pt(0, 0)))
	f.click("tile:" + mossID.String())
	f.press("cell:9,8", false)
	f.release("cell:9,8")
	painted := f.requests.Of(tilefloor.PaintEdit)
	var args tilefloor.PaintArgs
	if len(painted) != 1 || painted[0].Decode(&args) != nil || args.Cells[0].Tile != mossID.String() ||
		painted[0].Command.Says != "Painted 1 cell of Moss on Ground 1 of Ground" {
		t.Fatalf("a ground layer is painted with the author's own ground, by its name: %+v", painted)
	}
	if _, offered := f.state.Locate("tile:grass", f.ctx.Docs); offered {
		t.Fatal("grass is not among the project's own definitions, so it is not offered")
	}
	f.press("layer:top", false)
	if _, offered := f.state.Locate("tile:wall.a", f.ctx.Docs); !offered {
		t.Fatal("the project's own wall is offered with Walls and doors in hand")
	}
	f.press("layer:ground", false)
	f.press("cell:2,4", false)
	f.release("cell:2,4")
	painted = f.requests.Of(tilefloor.PaintEdit)
	if says := painted[len(painted)-1].Command.Says; says != "Painted 1 cell of Moss on Ground 1 of Ground · hidden under a wall" {
		t.Fatalf("the fixture's walls are read as the project's own wall, so ground under one is hidden: %q", says)
	}
}
