package tilefloor

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/bradhannah/berad-engine/engine/content"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// A project's layers (increment 78). Every floor of every zone has the
// same layers, so they are one list a project holds: what each is called,
// what it holds and the order they lie in. A floor keeps its cells by a
// layer's ID, so a layer can be renamed and ground layers put in another
// order without touching a floor.

// LayersFormatName identifies a project's layers inside saved envelopes.
// The document's folder is the format's name with an s.
const LayersFormatName = "floor-layer"

// LayersVersion is the layers format version this package writes.
const LayersVersion = 1

// LayersName is the name of the list of layers every project holds.
const LayersName = "Layers"

// layersID is the layers' fixed ID. Its time part is zero, so no generated
// ID ever equals it.
const layersID = "00000000000000000000000016"

// SecondGround is the ground layer a project starts with above the first.
const SecondGround = "ground-2"

// MaxLayers bounds how many layers a project has.
const MaxLayers = 16

// MaxGroundLayers bounds how many of them are ground layers: all but the
// layer of things and the layer of walls.
const MaxGroundLayers = MaxLayers - 2

// ErrLayers reports a list of layers that is not allowed, or saved layers
// that cannot be read.
var ErrLayers = errors.New("invalid layers")

// LayersID is the ID of a project's layers.
func LayersID() ids.ULID { return ids.MustParse(layersID) }

// Holds is what a layer's cells hold.
type Holds string

// What a layer holds.
const (
	// HoldsGrounds is a ground layer: a ground in each cell, or none.
	HoldsGrounds Holds = "grounds"
	// HoldsWalls is the layer of walls, doors and stairs.
	HoldsWalls Holds = "walls"
	// HoldsThings is the layer of pickups, NPCs and anchors.
	HoldsThings Holds = "things"
)

// Layer is one layer of a project's floors. Its ID is permanent and is what
// floors keep their cells by.
type Layer struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Holds Holds  `json:"holds"`
}

// Layers is a project's layers, top first, as its author reads them: the
// layer of things, the layer of walls, then its ground layers, the highest
// first.
type Layers struct {
	Listed []Layer `json:"listed"`
}

// StartingLayers returns the layers a project starts with.
func StartingLayers() Layers {
	return Layers{Listed: []Layer{
		{ID: LayerThings, Name: "Things", Holds: HoldsThings},
		{ID: LayerTop, Name: "Walls and doors", Holds: HoldsWalls},
		{ID: SecondGround, Name: "Ground 2", Holds: HoldsGrounds},
		{ID: LayerGround, Name: "Ground 1", Holds: HoldsGrounds},
	}}
}

// Grounds returns the IDs of the ground layers, lowest first: the order a
// floor's grounds are drawn in. Give it to a floor with UseLayers.
func (l Layers) Grounds() []string {
	grounds := make([]string, 0, len(l.Listed))
	for place := len(l.Listed) - 1; place >= 0; place-- {
		if l.Listed[place].Holds == HoldsGrounds {
			grounds = append(grounds, l.Listed[place].ID)
		}
	}

	return grounds
}

// Find returns a layer by ID and its place in the list.
func (l Layers) Find(id string) (Layer, int, bool) {
	for place, layer := range l.Listed {
		if layer.ID == id {
			return layer, place, true
		}
	}

	return Layer{ID: "", Name: "", Holds: ""}, -1, false
}

// Validate reports a list that is not allowed. The layer of things is
// first and the layer of walls second, each once; every other layer is a
// ground layer, the first ground layer among them; and IDs and names are
// each used once.
func (l Layers) Validate() error {
	const fixed = 2
	if len(l.Listed) <= fixed || len(l.Listed) > MaxLayers {
		return fmt.Errorf("%w: a project has from %d to %d layers, not %d", ErrLayers, fixed+1, MaxLayers, len(l.Listed))
	}
	things, walls := l.Listed[0], l.Listed[1]
	if things.ID != LayerThings || things.Holds != HoldsThings || walls.ID != LayerTop || walls.Holds != HoldsWalls {
		return fmt.Errorf("%w: the layer of things is first and the layer of walls second", ErrLayers)
	}
	names := map[string]bool{}
	seen := map[string]bool{}
	for place, layer := range l.Listed {
		if err := layer.check(names, seen); err != nil {
			return err
		}
		if place >= fixed && (layer.Holds != HoldsGrounds || !IsGroundLayer(layer.ID)) {
			return fmt.Errorf("%w: %q is not a ground layer", ErrLayers, layer.Name)
		}
	}
	if !seen[LayerGround] {
		return fmt.Errorf("%w: the first ground layer is missing", ErrLayers)
	}

	return nil
}

// check reports a layer whose name or ID is not allowed, or is one of
// those already seen, and adds both to them.
func (l Layer) check(names, seen map[string]bool) error {
	name := strings.TrimSpace(l.Name)
	if name == "" || name != l.Name || len(name) > MaxNameLength {
		return fmt.Errorf("%w: name %q", ErrLayers, l.Name)
	}
	if names[strings.ToLower(name)] {
		return fmt.Errorf("%w: another layer is already called %q", ErrLayers, name)
	}
	if err := CheckLayer(l.ID); err != nil {
		return fmt.Errorf("%w: %w", ErrLayers, err)
	}
	if seen[l.ID] {
		return fmt.Errorf("%w: ID %q is used twice", ErrLayers, l.ID)
	}
	names[strings.ToLower(name)], seen[l.ID] = true, true

	return nil
}

// Encode returns the layers' saved data.
func (l Layers) Encode() (json.RawMessage, error) {
	data, err := json.Marshal(l)
	if err != nil {
		return nil, fmt.Errorf("encode layers: %w", err)
	}

	return data, nil
}

// DecodeLayers reads saved layers in the current format.
func DecodeLayers(data json.RawMessage) (Layers, error) {
	var layers Layers
	if err := json.Unmarshal(data, &layers); err != nil {
		return layers, fmt.Errorf("%w: %w", ErrLayers, err)
	}
	if err := layers.Validate(); err != nil {
		return layers, err
	}

	return layers, nil
}

// LayersFormat returns the layers format registration.
func LayersFormat() content.Format {
	return content.Format{Name: LayersFormatName, Current: LayersVersion, Migrations: map[int]content.Migration{}}
}
