package definition

import (
	"github.com/bradhannah/berad-engine/editor/model"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/engine/ids"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// Pickups have a layer of their own since increment 78: the layer of
// things, so one can lie in a doorway or on stairs. A floor saved before
// kept a pickup where walls stand. When a project opens, each such pickup
// is moved, by the project's definitions, which say what is a pickup. It
// keeps no record of having run: a floor with none left to move is left as
// it is, so a second run changes nothing. A game reading a project this
// has not run on does the same in memory. A project with no definitions is
// read by the built-in stand-ins, by a game and by the editor's views, so
// its pickups are known by those here too.

// settlePickups moves every pickup a floor keeps where walls stand to the
// layer of things. It runs after the project's first definitions are made.
func settlePickups(project model.Held) (model.Started, error) {
	started := model.Started{Add: nil, Change: map[ids.ULID]model.Document{}}
	var defined []tiles.Definition
	for _, documentID := range project.OfFormat(tiles.FormatName) {
		document, _ := project.Document(documentID)
		if definitionDoc, ok := document.(*Document); ok {
			defined = append(defined, definitionDoc.Definition.Held(documentID, ""))
		}
	}
	kinds := tiles.BuiltIn()
	if len(defined) > 0 {
		kinds = tiles.NewSet(defined)
	}
	for _, floorID := range project.OfFormat(floor.FormatName) {
		document, _ := project.Document(floorID)
		floorDoc, ok := document.(*tilefloor.Document)
		if !ok {
			continue
		}
		if settled := floorDoc.Floor.Clone(); settled.SettlePickups(kinds) > 0 {
			started.Change[floorID] = &tilefloor.Document{Floor: settled}
		}
	}

	return started, nil
}
