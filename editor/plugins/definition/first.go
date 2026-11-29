package definition

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/bradhannah/berad-engine/editor/model"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	gameplugin "github.com/bradhannah/berad-engine/editor/plugins/game"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/content"
	"github.com/bradhannah/berad-engine/engine/game"
	"github.com/bradhannah/berad-engine/engine/ids"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// A project's first definitions are made from the built-in stand-ins, once
// (increment 71), so a project made before keeps everything its maps name,
// and a new one can be laid out in flat colours before any art exists.
// After that they are the project's own: renamed, changed, or deleted once
// no map uses them, and never made again.

// OrderFormatName identifies the record of a project's definitions inside
// saved envelopes. A game does not read it.
const OrderFormatName = "definition-order"

// OrderVersion is the record's format version.
const OrderVersion = 1

// OrderName is the name of the record every project holds.
const OrderName = "Definitions"

// orderID is the record's fixed ID. Its time part is zero, so no generated
// ID ever equals it.
const orderID = "00000000000000000000000015"

// OrderID is the ID of the record of a project's definitions.
func OrderID() ids.ULID { return ids.MustParse(orderID) }

// OrderDocument is the record every project holds of its definitions:
// whether its first ones have been made, and the order they are listed in
// where a map is painted, by the names floors hold for them. A definition
// not listed comes after those that are.
type OrderDocument struct {
	Made   bool     `json:"made,omitempty"`
	Listed []string `json:"listed,omitempty"`
}

// Format names the document format.
func (d *OrderDocument) Format() string { return OrderFormatName }

// Encode returns the saved data.
func (d *OrderDocument) Encode() (json.RawMessage, error) {
	data, err := json.Marshal(d)
	if err != nil {
		return nil, fmt.Errorf("definitions record: %w", err)
	}

	return data, nil
}

// Clone returns an independent copy.
//
//nolint:ireturn // Documents are polymorphic; callers hold them as model.Document.
func (d *OrderDocument) Clone() model.Document {
	return &OrderDocument{Made: d.Made, Listed: slices.Clone(d.Listed)}
}

// DecodeOrder reads a saved record.
//
//nolint:ireturn // Decoders return the polymorphic model.Document.
func DecodeOrder(data json.RawMessage) (model.Document, error) {
	var order OrderDocument
	if err := json.Unmarshal(data, &order); err != nil {
		return nil, fmt.Errorf("definitions record: %w: %w", tiles.ErrData, err)
	}

	return &order, nil
}

// orderFormat returns the record's format registration.
func orderFormat() content.Format {
	return content.Format{Name: OrderFormatName, Current: OrderVersion, Migrations: nil}
}

// newOrder is the record of a project whose first definitions are still to
// be made.
func newOrder() (json.RawMessage, error) {
	return (&OrderDocument{Made: false, Listed: nil}).Encode()
}

// firstName is the name a stand-in's definition starts with: its own, but
// the wall of no family is simply Wall.
func firstName(standIn tiles.Definition) string {
	if standIn.ID == tiles.UnassignedWall {
		return "Wall"
	}

	return standIn.Name
}

// first makes a project's first definitions, once: one for each built-in
// stand-in, under the ID that stand-in always becomes, keeping the name the
// floors hold for it, so no cell changes. A lettered wall family comes
// across only where a floor uses it. A sprite that showed a stand-in
// becomes its definition's, the sprite that showed the player goes to the
// game's settings, and the record of stand-in sprites is left empty.
func first(project model.Held) (model.Started, error) {
	started := model.Started{Add: nil, Change: map[ids.ULID]model.Document{}}
	held, _ := project.Document(OrderID())
	if order, ok := held.(*OrderDocument); !ok || order.Made {
		return started, nil
	}
	used := map[string]int{}
	for _, floorID := range project.OfFormat(floor.FormatName) {
		document, _ := project.Document(floorID)
		if floorDoc, ok := document.(*tilefloor.Document); ok {
			for tile, cells := range floorDoc.Floor.Counts() {
				used[tile] += cells
			}
		}
	}
	shown := art.NewStandInSprites()
	if record, ok := project.Document(art.StandInsID()); ok {
		if standIns, isRecord := record.(*artplugin.StandInsDocument); isRecord {
			shown = standIns.Sprites
			started.Change[art.StandInsID()] = &artplugin.StandInsDocument{Sprites: art.NewStandInSprites()}
		}
	}
	made := &OrderDocument{Made: true, Listed: nil}
	for _, standIn := range tiles.StandIns() {
		if standIn.IsWall() && standIn.ID != tiles.UnassignedWall && used[standIn.ID] == 0 {
			continue
		}
		documentID, _ := tiles.BuiltInID(standIn.ID)
		standIn.Sprite, _ = shown.Sprite(standIn.ID)
		started.Add = append(started.Add, model.StartedDocument{
			ID: documentID, Name: firstName(standIn), Document: &Document{Definition: standIn},
		})
		made.Listed = append(made.Listed, standIn.ID)
	}
	started.Change[OrderID()] = made
	if player, chosen := shown.Sprite(art.Player); chosen {
		if settings, ok := project.Document(game.SettingsID()); ok {
			if settingsDoc, isSettings := settings.(*gameplugin.SettingsDocument); isSettings {
				changed := settingsDoc.Settings
				changed.Player = player
				started.Change[game.SettingsID()] = &gameplugin.SettingsDocument{Settings: changed}
			}
		}
	}

	return started, nil
}
