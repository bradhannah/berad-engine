// Package definition is the plug-in for definitions (increment 71): the
// grounds, walls, doors, stairs and pickups a project's author makes, which
// the cells of its floors name. Each is a document of its own, named, filed
// and tagged like any other. Making and deleting one are edits to the
// project index; this plug-in sets what one is.
package definition

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/bradhannah/berad-engine/editor/model"
	"github.com/bradhannah/berad-engine/editor/plugin"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// PluginName names the plug-in.
const PluginName = "definition"

// SetEdit is the edit kind that sets a definition.
const SetEdit = "definition.set"

// item is what an edit to a definition touches.
const item = "definition"

// ErrWrongDocument reports an edit applied to a document that is not a
// definition.
var ErrWrongDocument = errors.New("not a definition")

// ErrKind reports an edit that would make a definition another kind of
// thing: a ground stays a ground.
var ErrKind = errors.New("a definition keeps its kind")

// Document is a definition held by the editor. Its ID is the name a
// built-in stand-in had, or empty for one its author made, which floors
// know by the document's own ID; its name is the document's.
type Document struct {
	Definition tiles.Definition
}

// New returns the document of a new definition of a kind, with a flat
// colour, set as that kind starts: a ground walked on, a wall blocking
// sight, stairs leading up, a pickup small and picked up.
func New(kind tiles.Kind, color uint32) *Document {
	definition := tiles.Definition{
		ID: "", Name: "", Layer: tiles.LayerTop, Category: tiles.CategoryGround, Color: color, Passable: true,
		BlocksSight: false, Gettable: false, Sprite: ids.ULID{},
	}
	switch kind {
	case tiles.KindGround:
	case tiles.KindWall:
		definition.Category, definition.BlocksSight = tiles.CategoryWall, true
	case tiles.KindDoor:
		definition.Category, definition.BlocksSight = tiles.CategoryDoor, true
	case tiles.KindStairs:
		definition.Category = tiles.CategoryStairsUp
	case tiles.KindPickup:
		definition.Category, definition.Gettable = tiles.CategoryPickupSmall, true
	}

	return &Document{Definition: definition.Settled()}
}

// Format names the document format.
func (d *Document) Format() string { return tiles.FormatName }

// Encode returns the saved data.
func (d *Document) Encode() (json.RawMessage, error) {
	data, err := d.Definition.Encode()
	if err != nil {
		return nil, fmt.Errorf("definition document: %w", err)
	}

	return data, nil
}

// Clone returns an independent copy.
//
//nolint:ireturn // Documents are polymorphic; callers hold them as model.Document.
func (d *Document) Clone() model.Document { return &Document{Definition: d.Definition} }

// References lists the sprite that shows the definition, so deleting the
// sprite shows what it shows.
func (d *Document) References() []model.Reference {
	if d.Definition.Sprite.IsZero() {
		return nil
	}

	return []model.Reference{{Document: d.Definition.Sprite, Item: "", Label: "shown by it"}}
}

// KeptWhileUsed keeps a definition while a floor's cell names it: the cells
// are painted with another, or cleared, first.
func (d *Document) KeptWhileUsed() bool { return true }

// Decode reads a saved definition.
//
//nolint:ireturn // Decoders return the polymorphic model.Document.
func Decode(data json.RawMessage) (model.Document, error) {
	definition, err := tiles.Decode(data)
	if err != nil {
		return nil, fmt.Errorf("definition document: %w", err)
	}

	return &Document{Definition: definition}, nil
}

// SetArgs is everything of a definition its author sets, but its name,
// which is its document's. Category changes only within the definition's
// kind: stairs lead up or down, and a pickup is small or medium.
type SetArgs struct {
	Category    tiles.Category `json:"category"`
	Color       uint32         `json:"color"`
	Passable    bool           `json:"passable,omitempty"`
	BlocksSight bool           `json:"blocksSight,omitempty"`
	Gettable    bool           `json:"gettable,omitempty"`
	Sprite      ids.ULID       `json:"sprite,omitzero"`
}

// ArgsOf returns the arguments that set a definition as it is, to change
// one of them from.
func ArgsOf(definition tiles.Definition) SetArgs {
	return SetArgs{
		Category: definition.Category, Color: definition.Color, Passable: definition.Passable,
		BlocksSight: definition.BlocksSight, Gettable: definition.Gettable, Sprite: definition.Sprite,
	}
}

// Set is the edit kind that sets a definition.
type Set struct{}

// Name identifies the edit kind.
func (Set) Name() string { return SetEdit }

// Format names the document format the edit applies to.
func (Set) Format() string { return tiles.FormatName }

// Apply sets the definition, keeping its kind and what the kind fixes; its
// inverse restores what it was.
func (Set) Apply(document model.Document, args json.RawMessage) (model.Applied, error) {
	none := model.Applied{Inverse: nil, InverseEdit: "", Touched: nil, Covers: nil}
	target, ok := document.(*Document)
	if !ok {
		return none, fmt.Errorf("%w: %w: %s", model.ErrWrongDocument, ErrWrongDocument, document.Format())
	}
	var set SetArgs
	if err := json.Unmarshal(args, &set); err != nil {
		return none, fmt.Errorf("%w: %w", model.ErrArgs, err)
	}
	next := target.Definition
	next.Category, next.Color, next.Sprite = set.Category, set.Color, set.Sprite
	next.Passable, next.BlocksSight, next.Gettable = set.Passable, set.BlocksSight, set.Gettable
	if next.Category.Kind() != target.Definition.Category.Kind() {
		return none, fmt.Errorf("%w: %w: a %s cannot become %q", model.ErrArgs, ErrKind,
			target.Definition.Category.Kind(), set.Category)
	}
	if err := next.Validate(); err != nil {
		return none, fmt.Errorf("%w: %w", model.ErrArgs, err)
	}
	inverse, err := json.Marshal(ArgsOf(target.Definition))
	if err != nil {
		return none, fmt.Errorf("encode inverse: %w", err)
	}
	target.Definition = next.Settled()

	return model.Applied{Inverse: inverse, InverseEdit: "", Touched: []string{item}, Covers: nil}, nil
}

// Plugin returns the definition plug-in.
func Plugin() plugin.Plugin {
	return plugin.Plugin{
		Name: PluginName,
		Documents: []model.DocumentType{
			{Format: tiles.Format(), Decode: Decode, Layout: nil, Prepare: nil},
			{Format: orderFormat(), Decode: DecodeOrder, Layout: nil, Prepare: nil},
		},
		Edits: []model.EditKind{Set{}, SetOrder{}},
		Required: []model.RequiredDocument{
			{ID: OrderID(), Format: OrderFormatName, Name: OrderName, Data: newOrder, ReadOnly: false},
		},
		Starters: []model.Starter{{Name: "definitions", Run: first}, {Name: "pickups", Run: settlePickups}},
	}
}
