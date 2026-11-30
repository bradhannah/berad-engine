package tiles

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/bradhannah/berad-engine/engine/content"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// A definition is a document of its own (increment 71): a project's author
// makes grounds, walls, doors, stairs and pickups, and its floors' cells
// name them. The built-in stand-ins are where a project's definitions
// start from, and what a project that has made none is read by.

// FormatName identifies definitions inside saved envelopes.
const FormatName = "definition"

// FormatVersion is the definition format version this package writes.
const FormatVersion = 1

// maxColor is the largest flat colour, 0xRRGGBB.
const maxColor = 0xffffff

// ErrData reports saved definition data that cannot be read.
var ErrData = errors.New("invalid definition data")

// Kind is what sort of thing a definition is, as its author sees it. The
// five are fixed; stairs up and down are both stairs, and a small and a
// medium pickup both pickups.
type Kind string

// The kinds of thing.
const (
	KindGround Kind = "ground"
	KindWall   Kind = "wall"
	KindDoor   Kind = "door"
	KindStairs Kind = "stairs"
	KindPickup Kind = "pickup"
)

// Kinds lists the kinds in the order they are offered.
func Kinds() []Kind { return []Kind{KindGround, KindWall, KindDoor, KindStairs, KindPickup} }

// Kind returns the kind of thing a category is, or none for a category no
// definition can have.
func (c Category) Kind() Kind {
	switch c {
	case CategoryGround:
		return KindGround
	case CategoryWall:
		return KindWall
	case CategoryDoor:
		return KindDoor
	case CategoryStairsUp, CategoryStairsDown:
		return KindStairs
	case CategoryPickupSmall, CategoryPickupMedium:
		return KindPickup
	}

	return ""
}

// wireDefinition is the saved form. Key is what floors store for a
// definition that began as a built-in stand-in, such as "grass"; one its
// author made has none, and floors store its document's ID. The name is
// the document's own and is not saved here.
type wireDefinition struct {
	Key         string   `json:"key,omitempty"`
	Category    Category `json:"category"`
	Color       uint32   `json:"color"`
	Passable    bool     `json:"passable,omitempty"`
	BlocksSight bool     `json:"blocksSight,omitempty"`
	Gettable    bool     `json:"gettable,omitempty"`
	Sprite      ids.ULID `json:"sprite,omitzero"`
}

// Settled returns the definition with what its kind fixes put right: its
// layer; a wall never walked on; a door and stairs always walked on;
// stairs and pickups never blocking sight; only a pickup picked up.
func (d Definition) Settled() Definition {
	d.Layer = LayerTop
	switch d.Category.Kind() {
	case KindGround:
		d.Layer, d.Gettable = LayerGround, false
	case KindWall:
		d.Passable, d.Gettable = false, false
	case KindDoor:
		d.Passable, d.Gettable = true, false
	case KindStairs:
		d.Passable, d.BlocksSight, d.Gettable = true, false, false
	case KindPickup:
		d.Passable, d.BlocksSight = true, false
	}

	return d
}

// Held returns the definition as a project holds it under a document: named
// as the document is, and known to floors by its key, or by the document's
// ID for one its author made.
func (d Definition) Held(document ids.ULID, name string) Definition {
	d.Name = name
	if d.ID == "" {
		d.ID = document.String()
	}

	return d
}

// Encode returns the definition's saved data. An ID that is a document's
// ID is not a key and is not saved.
func (d Definition) Encode() (json.RawMessage, error) {
	key := d.ID
	if _, err := ids.Parse(key); err == nil {
		key = ""
	}
	data, err := json.Marshal(wireDefinition{
		Key: key, Category: d.Category, Color: d.Color, Passable: d.Passable, BlocksSight: d.BlocksSight,
		Gettable: d.Gettable, Sprite: d.Sprite,
	})
	if err != nil {
		return nil, fmt.Errorf("encode definition: %w", err)
	}

	return data, nil
}

// Decode reads saved definition data in the current format. The definition
// has its key for an ID, or none, and no name: Held completes it.
func Decode(data json.RawMessage) (Definition, error) {
	var wire wireDefinition
	if err := json.Unmarshal(data, &wire); err != nil {
		var none Definition

		return none, fmt.Errorf("%w: %w", ErrData, err)
	}
	definition := Definition{
		ID: wire.Key, Name: "", Layer: LayerTop, Category: wire.Category, Color: wire.Color, Passable: wire.Passable,
		BlocksSight: wire.BlocksSight, Gettable: wire.Gettable, Sprite: wire.Sprite,
	}
	if err := definition.Validate(); err != nil {
		return definition, err
	}

	return definition.Settled(), nil
}

// Validate reports a definition of no kind, or with a colour out of range.
func (d Definition) Validate() error {
	if d.Category.Kind() == "" {
		return fmt.Errorf("%w: a definition cannot be %q", ErrData, d.Category)
	}
	if d.Color > maxColor {
		return fmt.Errorf("%w: colour %#x", ErrData, d.Color)
	}

	return nil
}

// Format returns the definition format registration.
func Format() content.Format {
	return content.Format{Name: FormatName, Current: FormatVersion, Migrations: nil}
}

// builtInIDs is the ID of the document each built-in stand-in becomes,
// written with its place in StandIns from 1.
const builtInIDs = "00000000000000000000DEF0%02d"

// BuiltInID returns the ID of the document a built-in stand-in becomes when
// a project takes the stand-ins as its own definitions. It is the same in
// every project, so a floor's cell can be traced to its definition.
func BuiltInID(key string) (ids.ULID, bool) {
	for place, definition := range StandIns() {
		if definition.ID == key {
			return ids.MustParse(fmt.Sprintf(builtInIDs, place+1)), true
		}
	}

	return ids.ULID{}, false
}

// BuiltInKey returns the stand-in whose own document an ID is, the reverse
// of BuiltInID.
func BuiltInKey(document ids.ULID) (string, bool) {
	for _, definition := range StandIns() {
		if fixed, _ := BuiltInID(definition.ID); fixed == document {
			return definition.ID, true
		}
	}

	return "", false
}

// DocumentOf returns the ID of the document that holds the definition a
// floor's cell names: a built-in stand-in's own, or the ID the cell itself
// holds for a definition its author made.
func DocumentOf(key string) (ids.ULID, bool) {
	if fixed, ok := BuiltInID(key); ok {
		return fixed, true
	}
	parsed, err := ids.Parse(key)

	return parsed, err == nil && !parsed.IsZero()
}
