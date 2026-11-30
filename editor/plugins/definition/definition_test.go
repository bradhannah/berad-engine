package definition_test

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/bradhannah/berad-engine/editor/model"
	"github.com/bradhannah/berad-engine/editor/plugin"
	"github.com/bradhannah/berad-engine/editor/plugins/definition"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

func id(number byte) ids.ULID {
	var made ids.ULID
	made[len(made)-1] = number

	return made
}

func encode(t *testing.T, args definition.SetArgs) json.RawMessage {
	t.Helper()
	data, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}

	return data
}

// TestSettingADefinitionMeetsTheUndoContract sets a definition and undoes
// it: the shared test that every edit kind passes (increment 71).
func TestSettingADefinitionMeetsTheUndoContract(t *testing.T) {
	t.Parallel()
	registry, err := plugin.NewRegistry(definition.Plugin())
	if err != nil {
		t.Fatal(err)
	}
	for kind, set := range map[tiles.Kind]definition.SetArgs{
		tiles.KindGround: {Category: tiles.CategoryGround, Color: 0x335533, Passable: false, BlocksSight: true, Sprite: id(9)},
		tiles.KindWall:   {Category: tiles.CategoryWall, Color: 0x9b5a48, BlocksSight: false},
		tiles.KindStairs: {Category: tiles.CategoryStairsDown, Color: 0x55468f, Passable: true},
		tiles.KindPickup: {Category: tiles.CategoryPickupMedium, Color: 0x3f8f8a, Passable: true, Gettable: false},
	} {
		if err := model.VerifyUndo(definition.New(kind, 0x808080), definition.Set{}, encode(t, set), registry.Edit); err != nil {
			t.Errorf("%s: %v", kind, err)
		}
	}
}

// TestADefinitionKeepsItsKind refuses to make a ground a wall, puts right
// what a kind fixes whatever is asked, and refuses a colour out of range.
func TestADefinitionKeepsItsKind(t *testing.T) {
	t.Parallel()
	ground := definition.New(tiles.KindGround, 0x808080)
	_, err := definition.Set{}.Apply(ground, encode(t, definition.SetArgs{Category: tiles.CategoryWall, Color: 1}))
	if !errors.Is(err, definition.ErrKind) || ground.Definition.Category != tiles.CategoryGround {
		t.Fatalf("a ground cannot become a wall: %v", err)
	}
	wall := definition.New(tiles.KindWall, 0x808080)
	asked := definition.SetArgs{Category: tiles.CategoryWall, Color: 2, Passable: true, Gettable: true, BlocksSight: true}
	if _, err := (definition.Set{}).Apply(wall, encode(t, asked)); err != nil || wall.Definition.Passable ||
		wall.Definition.Gettable || !wall.Definition.BlocksSight || wall.Definition.Color != 2 {
		t.Fatalf("a wall is never walked on or picked up: %+v %v", wall.Definition, err)
	}
	if _, err := (definition.Set{}).Apply(wall, encode(t, definition.SetArgs{Category: tiles.CategoryWall, Color: 1 << 24})); !errors.Is(err, model.ErrArgs) {
		t.Fatalf("a colour out of range: %v", err)
	}
	if !wall.KeptWhileUsed() || len(wall.References()) != 0 {
		t.Fatal("a definition is kept while used, and one with no sprite refers to nothing")
	}
	wall.Definition.Sprite = id(9)
	if refs := wall.References(); len(refs) != 1 || refs[0].Document != id(9) {
		t.Fatalf("a definition refers to the sprite that shows it: %+v", refs)
	}
	data, err := wall.Encode()
	if err != nil {
		t.Fatal(err)
	}
	read, err := definition.Decode(data)
	if again, ok := read.(*definition.Document); err != nil || !ok || again.Definition != wall.Definition {
		t.Fatalf("a definition saved and read: %+v %v", read, err)
	}
}

// TestSettingTheOrderMeetsTheUndoContract sets the order definitions are
// listed in and undoes it (increment 72), refuses an order that names one
// twice, and moves one definition to the place of another.
func TestSettingTheOrderMeetsTheUndoContract(t *testing.T) {
	t.Parallel()
	registry, err := plugin.NewRegistry(definition.Plugin())
	if err != nil {
		t.Fatal(err)
	}
	order := &definition.OrderDocument{Made: true, Listed: []string{"grass", "floor", "road"}}
	args, err := json.Marshal(definition.OrderArgs{Listed: []string{"road", "grass", "floor", "water"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := model.VerifyUndo(order, definition.SetOrder{}, args, registry.Edit); err != nil {
		t.Fatal(err)
	}
	if _, err := (definition.SetOrder{}).Apply(order, args); err != nil || !order.Made ||
		!slices.Equal(order.Listed, []string{"road", "grass", "floor", "water"}) {
		t.Fatalf("the order is set, and the record still says the first were made: %+v %v", order, err)
	}
	twice, err := json.Marshal(definition.OrderArgs{Listed: []string{"road", "road"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := (definition.SetOrder{}).Apply(order, twice); !errors.Is(err, definition.ErrOrder) {
		t.Fatalf("an order names each definition once: %v", err)
	}
	all := []string{"grass", "floor", "road", "water"}
	for _, each := range []struct {
		name, onto string
		want       []string
	}{
		{"road", "floor", []string{"grass", "road", "floor", "water"}},
		{"grass", "road", []string{"floor", "road", "grass", "water"}},
		{"water", "water", all}, {"moss", "grass", all},
	} {
		if got := definition.Moved(all, each.name, each.onto); !slices.Equal(got, each.want) {
			t.Errorf("%s moved to where %s was: %v, want %v", each.name, each.onto, got, each.want)
		}
	}
}
