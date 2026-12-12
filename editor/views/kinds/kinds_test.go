package kinds_test

import (
	"slices"
	"testing"

	"github.com/bradhannah/berad-engine/editor/plugins/definition"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/editor/views/frame/frametest"
	"github.com/bradhannah/berad-engine/editor/views/kinds"
	"github.com/bradhannah/berad-engine/engine/ids"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// names lists a set's definitions by name, in its order.
func names(set *tiles.Set) []string {
	var listed []string
	for _, each := range set.All() {
		listed = append(listed, each.Name)
	}

	return listed
}

// TestDefinitionsComeInTheirAuthorsOrder reads a project's definitions in
// the order kept for them, not the order the project index lists them in;
// one with no place yet comes last, known to floors by its document. A
// project with none of its own is read by the built-in stand-ins.
func TestDefinitionsComeInTheirAuthorsOrder(t *testing.T) {
	t.Parallel()
	docs := frametest.NewDocs()
	if got := kinds.Of(docs); len(got.All()) != len(tiles.BuiltIn().All()) || kinds.Owned(docs) {
		t.Fatalf("a project with no definitions is read by the built-in ones: %v", names(got))
	}
	moss := frametest.ID(40)
	var entries []project.Entry
	put := func(documentID ids.ULID, name string, held tiles.Definition) {
		docs.Put(documentID, name, &definition.Document{Definition: held})
		entries = append(entries, project.Entry{ID: documentID, Name: name, Format: tiles.FormatName})
	}
	for _, key := range []string{"floor", "grass"} {
		standIn, _ := tiles.Lookup(key)
		documentID, _ := tiles.BuiltInID(key)
		put(documentID, standIn.Name, standIn)
	}
	put(moss, "Moss", definition.New(tiles.KindGround, 0x8fc06a).Definition)
	docs.Put(project.IndexID(), "Project", project.NewIndex(entries))
	if got := names(kinds.Of(docs)); !slices.Equal(got, []string{"Floor", "Grass", "Moss"}) {
		t.Fatalf("with no order kept, definitions come as the index lists them: %v", got)
	}
	docs.Put(definition.OrderID(), definition.OrderName, &definition.OrderDocument{
		Made: true, Listed: []string{"grass", "floor"},
	})
	set := kinds.Of(docs)
	if got := names(set); !slices.Equal(got, []string{"Grass", "Floor", "Moss"}) {
		t.Fatalf("definitions come in the order kept, and one with no place last: %v", got)
	}
	if held, found := set.Lookup(moss.String()); !found || held.Name != "Moss" || !set.Passable(moss.String()) {
		t.Fatalf("a definition its author made is known by its document: %+v %v", held, found)
	}
	watched := kinds.Watched(docs)
	if !slices.Contains(watched, definition.OrderID()) || !slices.Contains(watched, floor.LayersID()) || len(watched) != 5 {
		t.Fatalf("a view watches each definition, their order and the layers: %v", watched)
	}
}

// TestAViewReadsTheProjectsLayers gives a view the project's layers
// (increment 78): the ones every project starts with until its own have
// arrived, then its own.
func TestAViewReadsTheProjectsLayers(t *testing.T) {
	t.Parallel()
	docs := frametest.NewDocs()
	if got := kinds.Layers(docs).Grounds(); !slices.Equal(got, []string{floor.LayerGround, floor.SecondGround}) {
		t.Fatalf("until the project's layers arrive, a view reads floors by the starting ones: %v", got)
	}
	own := floor.StartingLayers()
	own.Listed = append(own.Listed[:2:2], own.Listed[3], own.Listed[2])
	docs.Put(floor.LayersID(), floor.LayersName, &tilefloor.LayersDocument{Layers: own})
	if got := kinds.Layers(docs).Grounds(); !slices.Equal(got, []string{floor.SecondGround, floor.LayerGround}) {
		t.Fatalf("a view reads floors by the project's own layers: %v", got)
	}
}
