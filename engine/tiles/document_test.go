package tiles_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

func documentID(number byte) ids.ULID {
	var made ids.ULID
	made[len(made)-1] = number

	return made
}

// TestADefinitionIsSavedAndRead saves a definition and reads it back
// (increment 71): one that began as a stand-in keeps the name floors hold
// for it, and one its author made is known by its document's ID, which is
// not saved in it. Its name is its document's.
func TestADefinitionIsSavedAndRead(t *testing.T) {
	t.Parallel()
	grass, _ := tiles.BuiltIn().Lookup("grass")
	grass.Sprite = documentID(9)
	data, err := grass.Encode()
	if err != nil {
		t.Fatal(err)
	}
	read, err := tiles.Decode(data)
	if err != nil || read.ID != "grass" || read.Name != "" || read.Sprite != documentID(9) || read.Layer != tiles.LayerGround {
		t.Fatalf("a stand-in's definition read back: %+v %v", read, err)
	}
	if held := read.Held(documentID(20), "Meadow"); held.ID != "grass" || held.Name != "Meadow" {
		t.Fatalf("held under a document it keeps its key and takes the document's name: %+v", held)
	}

	made := tiles.Definition{Category: tiles.CategoryWall, Color: 0x9b5a48, Passable: true, BlocksSight: true, Gettable: true}
	data, err = made.Held(documentID(30), "Old brick").Encode()
	if err != nil || strings.Contains(string(data), "key") || strings.Contains(string(data), "Old brick") {
		t.Fatalf("a definition its author made saves no key and no name: %s %v", data, err)
	}
	read, err = tiles.Decode(data)
	if err != nil || read.ID != "" || read.Passable || read.Gettable || !read.BlocksSight || read.Layer != tiles.LayerTop {
		t.Fatalf("a wall is never walked on or picked up, whatever was saved: %+v %v", read, err)
	}
	if held := read.Held(documentID(30), "Old brick"); held.ID != documentID(30).String() {
		t.Fatalf("floors know it by its document's ID: %q", held.ID)
	}
	for name, bad := range map[string]string{
		"no category":         `{"color":1}`,
		"an unknown category": `{"category":"lava","color":1}`,
		"a colour too large":  `{"category":"ground","color":16777216}`,
		"not an object":       `[]`,
	} {
		if _, err := tiles.Decode([]byte(bad)); !errors.Is(err, tiles.ErrData) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// TestEachKindSettlesItsOwnSettings puts right what a kind fixes, and
// leaves what its author sets.
func TestEachKindSettlesItsOwnSettings(t *testing.T) {
	t.Parallel()
	all := tiles.Definition{Passable: true, BlocksSight: true, Gettable: true}
	for category, want := range map[tiles.Category][3]bool{
		tiles.CategoryGround:       {true, true, false},
		tiles.CategoryWall:         {false, true, false},
		tiles.CategoryDoor:         {true, true, false},
		tiles.CategoryStairsUp:     {true, false, false},
		tiles.CategoryPickupMedium: {true, false, true},
	} {
		all.Category = category
		settled := all.Settled()
		if got := [3]bool{settled.Passable, settled.BlocksSight, settled.Gettable}; got != want {
			t.Errorf("%s: walked on, blocks sight, picked up %v, want %v", category, got, want)
		}
		if ground := category == tiles.CategoryGround; (settled.Layer == tiles.LayerGround) != ground {
			t.Errorf("%s: only a ground is on the ground layer", category)
		}
	}
	if kinds := tiles.Kinds(); len(kinds) != 5 || tiles.CategoryStairsDown.Kind() != tiles.KindStairs ||
		tiles.CategoryPickupSmall.Kind() != tiles.KindPickup || tiles.Category("lava").Kind() != "" {
		t.Fatalf("five kinds, stairs either way one of them: %v", kinds)
	}
}

// TestACellIsTracedToItsDefinitionsDocument finds the document that holds
// the definition a floor's cell names: a stand-in's own, the same in every
// project, or the ID the cell holds.
func TestACellIsTracedToItsDefinitionsDocument(t *testing.T) {
	t.Parallel()
	seen := map[ids.ULID]string{}
	for _, standIn := range tiles.StandIns() {
		fixed, ok := tiles.BuiltInID(standIn.ID)
		if other, taken := seen[fixed]; !ok || fixed.IsZero() || taken {
			t.Fatalf("%s has a document ID of its own: %v %q", standIn.ID, fixed, other)
		}
		seen[fixed] = standIn.ID
		if traced, found := tiles.DocumentOf(standIn.ID); !found || traced != fixed {
			t.Fatalf("%s is traced to %v, want %v", standIn.ID, traced, fixed)
		}
	}
	if traced, found := tiles.DocumentOf(documentID(30).String()); !found || traced != documentID(30) {
		t.Fatalf("a definition its author made is traced by the ID the cell holds: %v", traced)
	}
	for _, none := range []string{"", "lava", ids.ULID{}.String()} {
		if _, found := tiles.DocumentOf(none); found {
			t.Fatalf("%q names no document", none)
		}
	}
}
