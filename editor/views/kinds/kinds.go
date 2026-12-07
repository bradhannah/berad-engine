// Package kinds gives the editor's views the project's definitions
// (increment 71): the grounds, walls, doors, stairs and pickups its author
// has made, as the documents a window holds, in the form the engine reads a
// floor by. A view subscribes to the documents Documents lists, and asks Of
// for the set each frame.
package kinds

import (
	"slices"
	"strconv"

	"github.com/bradhannah/berad-engine/editor/client"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/definition"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// Held is a definition with the document that holds it and the folder its
// author keeps that in, "" at the top of the definitions.
type Held struct {
	Document   ids.ULID
	Definition tiles.Definition
	Folder     string
}

// entries lists the project's definition documents as the project index
// does.
func entries(docs frame.Docs) []project.Entry {
	var listed []project.Entry
	docs.View(project.IndexID(), func(document client.Document) {
		if index, ok := document.Model.(*project.Index); ok {
			listed = index.OfFormat(tiles.FormatName)
		}
	})

	return listed
}

// Documents lists the project's definition documents, in the order the
// project index lists them.
func Documents(docs frame.Docs) []ids.ULID {
	listed := entries(docs)
	documents := make([]ids.ULID, 0, len(listed))
	for _, entry := range listed {
		documents = append(documents, entry.ID)
	}

	return documents
}

// Arrived reports whether every definition the project index lists has
// arrived in the window, so what is missing from All is truly gone.
func Arrived(docs frame.Docs) bool { return len(All(docs)) == len(entries(docs)) }

// Watched lists the documents a view subscribes to so as to read floors by
// the project's definitions and its layers: each definition, the order they
// are listed in, and the list of layers.
func Watched(docs frame.Docs) []ids.ULID {
	return append(Documents(docs), definition.OrderID(), floor.LayersID())
}

// Layers returns the project's layers (increment 78), or the layers every
// project starts with until its own have arrived.
func Layers(docs frame.Docs) floor.Layers {
	layers, _ := LayersHeld(docs)

	return layers
}

// LayersHeld returns the project's layers and whether the window holds
// them: until they have arrived, and while they cannot be read, it gives
// the layers every project starts with and says so, so a view can keep
// the list it had.
func LayersHeld(docs frame.Docs) (floor.Layers, bool) {
	layers, arrived := floor.StartingLayers(), false
	docs.View(floor.LayersID(), func(document client.Document) {
		if held, ok := document.Model.(*tilefloor.LayersDocument); ok {
			layers, arrived = held.Layers, true
		}
	})

	return layers, arrived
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
	listed := entries(docs)
	held := make([]Held, 0, len(listed))
	for _, entry := range listed {
		docs.View(entry.ID, func(document client.Document) {
			if found, ok := document.Model.(*definition.Document); ok {
				held = append(held, Held{
					Document: entry.ID, Definition: found.Definition.Held(entry.ID, document.Name), Folder: entry.Folder,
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

// Blank reads from the window's documents whether a tile has nothing
// painted on it. A tile that has not arrived is taken to have something.
func Blank(docs frame.Docs) art.Blank {
	return func(tileID ids.ULID) bool {
		empty := false
		docs.View(tileID, func(document client.Document) {
			if tile, ok := document.Model.(*artplugin.TileDocument); ok {
				empty = tile.Tile.Empty()
			}
		})

		return empty
	}
}

// PiecesLine says how many of a wall's pieces are drawn in the sprite that
// holds them (increment 73): how many of the four, and how many of the
// other twelve by hand.
func PiecesLine(sprite art.Sprite, empty art.Blank) string {
	if sprite.Arrange == art.ArrangeGroundPieces {
		// A ground's pieces are its five, none by hand (increment 77).
		return strconv.Itoa(sprite.GroundPiecesDrawn(empty)) + " of the five drawn"
	}
	four, byHand := sprite.PiecesDrawn(empty)
	line := strconv.Itoa(four) + " of the four drawn"
	if byHand > 0 {
		line += ", " + strconv.Itoa(byHand) + " more by hand"
	}

	return line
}
