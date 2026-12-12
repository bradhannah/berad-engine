package tilefloor_test

import (
	"testing"

	"github.com/bradhannah/berad-engine/engine/tilefloor"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// ownKinds is a project's own definitions: a ground called moss, a wall
// called brick and a door called gate, none of them built in.
func ownKinds() *tiles.Set {
	return tiles.NewSet([]tiles.Definition{
		{ID: "moss", Name: "Moss", Layer: tiles.LayerGround, Category: tiles.CategoryGround, Color: 0x224422, Passable: true},
		{ID: "brick", Name: "Brick", Layer: tiles.LayerTop, Category: tiles.CategoryWall, Color: 0x884422, BlocksSight: true},
		{ID: "gate", Name: "Gate", Layer: tiles.LayerTop, Category: tiles.CategoryDoor, Color: 0xaa8833, Passable: true},
	})
}

// TestAFloorIsReadByItsOwnDefinitions gives a floor a project's own
// definitions (increment 71): its walls join each other and its door, and
// the ground behind them comes from beside them, by those definitions;
// until it is given them, it is read by the built-in stand-ins, which know
// none of these names. A copy of the floor is read the same way.
func TestAFloorIsReadByItsOwnDefinitions(t *testing.T) {
	t.Parallel()
	floor, err := tilefloor.New(3, 3, "moss")
	if err != nil {
		t.Fatal(err)
	}
	for col, tile := range []string{"brick", "brick", "gate"} {
		setTop(t, floor, col, 1, tile)
	}
	if floor.Joins(1, 1) != 0 || !floor.ShowsOwnGround(1, 1) || floor.Kinds() != tiles.BuiltIn() {
		t.Fatal("until it is given its own, a floor is read by the built-in stand-ins")
	}
	floor.Use(ownKinds())
	if got := floor.Joins(1, 1); got != tiles.East|tiles.West {
		t.Fatalf("the middle wall joins the wall and the door beside it: %04b", got)
	}
	if floor.ShowsOwnGround(1, 1) || floor.GroundBehind(tilefloor.LayerGround, 1, 1) != [...]string{"moss", "moss", "moss", "moss"} {
		t.Fatal("a wall of the project's own takes its ground from the cells beside it")
	}
	if floor.ShowsOwnGround(2, 1) {
		t.Fatal("a door of the project's own takes its ground from the cells beside it, as a wall does")
	}
	if copied := floor.Clone(); copied.Joins(1, 1) != tiles.East|tiles.West || !copied.Equal(floor) {
		t.Fatal("a copy of a floor is read by the same definitions")
	}
	floor.Use(nil)
	if floor.Joins(1, 1) != 0 {
		t.Fatal("given none again, the floor is read by the built-in stand-ins")
	}
}

// TestASetAnswersWhatTheFixedListDid asks a set of the project's own what
// the built-in list was asked, and keeps the first of two definitions with
// one ID.
func TestASetAnswersWhatTheFixedListDid(t *testing.T) {
	t.Parallel()
	kinds := tiles.NewSet(append(ownKinds().All(),
		tiles.Definition{ID: "pit", Name: "Pit", Layer: tiles.LayerGround, Category: tiles.CategoryGround, Color: 1},
		tiles.Definition{ID: "ladder", Name: "Ladder", Layer: tiles.LayerTop, Category: tiles.CategoryStairsDown, Passable: true},
		tiles.Definition{ID: "moss", Name: "Other moss", Layer: tiles.LayerGround, Category: tiles.CategoryGround},
	))
	if len(kinds.All()) != 5 || kinds.All()[0].Name != "Moss" {
		t.Fatalf("the first definition with an ID is kept: %+v", kinds.All())
	}
	if !kinds.Passable("moss") || kinds.Passable("pit") || kinds.Passable("brick") || !kinds.Passable("unknown") ||
		!kinds.Passable("") {
		t.Fatal("what can be stood on follows the definitions; what none names never blocks")
	}
	if kinds.Climb("ladder") != -1 || kinds.Climb("gate") != 0 || !kinds.IsWall("brick") || kinds.IsWall("wall") ||
		!kinds.Joins("gate") || len(kinds.Walls()) != 1 {
		t.Fatal("stairs, walls and what walls join follow the definitions, and the built-in wall is not among them")
	}
	if kinds.ColorOf("brick") != 0x884422 || kinds.ColorOf("") == kinds.ColorOf("unknown") {
		t.Fatal("a definition has its flat colour; unassigned and unknown look different")
	}
	var none *tiles.Set
	if _, known := none.Lookup("grass"); !known || len(none.All()) != len(tiles.StandIns()) {
		t.Fatal("no set at all is the built-in stand-ins")
	}
}
