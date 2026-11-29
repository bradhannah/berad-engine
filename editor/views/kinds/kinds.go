// Package kinds gives the editor's views the project's definitions
// (increment 71): the grounds, walls, doors, stairs and pickups its author
// has made, as the documents a window holds, in the form the engine reads a
// floor by. A view subscribes to the documents Documents lists, and asks Of
// for the set each frame.
package kinds

import (
	"slices"

	"github.com/bradhannah/berad-engine/editor/client"
	"github.com/bradhannah/berad-engine/editor/plugins/definition"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// Held is a definition with the document that holds it.
type Held struct {
	Document   ids.ULID
	Definition tiles.Definition
}

// Documents lists the project's definition documents, in the order the
// project index lists them.
func Documents(docs frame.Docs) []ids.ULID {
	var listed []ids.ULID
	docs.View(project.IndexID(), func(document client.Document) {
		if index, ok := document.Model.(*project.Index); ok {
			for _, entry := range index.OfFormat(tiles.FormatName) {
				listed = append(listed, entry.ID)
			}
		}
	})

	return listed
}

// Watched lists the documents a view subscribes to so as to read floors by
// the project's definitions: each definition, and the order they are
// listed in.
func Watched(docs frame.Docs) []ids.ULID {
	return append(Documents(docs), definition.OrderID())
}

// order returns the place each definition has in the order its author
// keeps them in, by the name floors hold for it.
func order(docs frame.Docs) map[string]int {
	places := map[string]int{}
	docs.View(definition.OrderID(), func(document client.Document) {
		if kept, ok := document.Model.(*definition.OrderDocument); ok {
			for place, name := range kept.Listed {
				places[name] = place
			}
		}
	})

	return places
}

// All returns the project's definitions that have arrived, each named as
// its document is and known by the name floors hold for it. They come in
// the order their author keeps them in, which the first definitions start
// in the order the built-in stand-ins had; one not yet given a place comes
// after those, in the order the project index lists it.
func All(docs frame.Docs) []Held {
	listed := Documents(docs)
	held := make([]Held, 0, len(listed))
	for _, documentID := range listed {
		docs.View(documentID, func(document client.Document) {
			if found, ok := document.Model.(*definition.Document); ok {
				held = append(held, Held{
					Document: documentID, Definition: found.Definition.Held(documentID, document.Name),
				})
			}
		})
	}
	places := order(docs)
	placeOf := func(each Held) int {
		if place, placed := places[each.Definition.ID]; placed {
			return place
		}

		return len(places)
	}
	slices.SortStableFunc(held, func(one, other Held) int { return placeOf(one) - placeOf(other) })

	return held
}

// Of returns the definitions a view reads floors by: the project's own, or
// the built-in stand-ins while it has none, or none of its own has arrived.
func Of(docs frame.Docs) *tiles.Set {
	held := All(docs)
	if len(held) == 0 {
		return tiles.BuiltIn()
	}
	definitions := make([]tiles.Definition, 0, len(held))
	for _, each := range held {
		definitions = append(definitions, each.Definition)
	}

	return tiles.NewSet(definitions)
}

// Owned reports whether the project has definitions of its own.
func Owned(docs frame.Docs) bool { return len(Documents(docs)) > 0 }

// Sprites returns the sprite that shows each definition that has one, by
// the name floors hold for the definition.
func Sprites(docs frame.Docs) map[string]ids.ULID {
	shown := map[string]ids.ULID{}
	for _, each := range All(docs) {
		if !each.Definition.Sprite.IsZero() {
			shown[each.Definition.ID] = each.Definition.Sprite
		}
	}

	return shown
}
