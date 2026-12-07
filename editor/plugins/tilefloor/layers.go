package tilefloor

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/bradhannah/berad-engine/editor/model"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
)

// LayersDocument is a project's list of layers held by the editor
// (increment 78): one list for every floor of every zone. A game reads it
// too.
type LayersDocument struct {
	Layers floor.Layers
}

// Format names the document format.
func (d *LayersDocument) Format() string { return floor.LayersFormatName }

// Encode returns the saved data.
func (d *LayersDocument) Encode() (json.RawMessage, error) {
	data, err := d.Layers.Encode()
	if err != nil {
		return nil, fmt.Errorf("layers document: %w", err)
	}

	return data, nil
}

// Clone returns an independent copy.
//
//nolint:ireturn // Documents are polymorphic; callers hold them as model.Document.
func (d *LayersDocument) Clone() model.Document {
	return &LayersDocument{Layers: floor.Layers{Listed: slices.Clone(d.Layers.Listed)}}
}

// DecodeLayers reads a saved list of layers.
//
//nolint:ireturn // Decoders return the polymorphic model.Document.
func DecodeLayers(data json.RawMessage) (model.Document, error) {
	layers, err := floor.DecodeLayers(data)
	if err != nil {
		return nil, fmt.Errorf("layers document: %w", err)
	}

	return &LayersDocument{Layers: layers}, nil
}

// LayersEdit is the edit kind that sets a project's whole list of layers
// (increment 81): a layer added, renamed, moved or taken out is the list
// before with that one change, and its undo is the list before.
const LayersEdit = "floor-layer.set"

// LayerItemPrefix starts the item that names one layer to another window,
// as the Map names the layer in hand to the Project window.
const LayerItemPrefix = "layer:"

// layersItem is what an edit to the list touches.
const layersItem = "layers"

// LayersArgs is the whole list of layers, top first.
type LayersArgs struct {
	Listed []floor.Layer `json:"listed"`
}

// SetLayers is the edit kind that sets a project's list of layers.
type SetLayers struct{}

// Name identifies the edit kind.
func (SetLayers) Name() string { return LayersEdit }

// Format names the document format the edit applies to.
func (SetLayers) Format() string { return floor.LayersFormatName }

// Removes names the layers the new list leaves out, as a floor's
// references name the layers its cells are on, so a layer is not taken
// out, by the edit or by an undo, while a floor still holds cells on it.
func (SetLayers) Removes(document model.Document, args json.RawMessage) ([]string, error) {
	target, ok := document.(*LayersDocument)
	if !ok {
		return nil, fmt.Errorf("%w: %s is not a list of layers", model.ErrWrongDocument, document.Format())
	}
	set, err := decodeArgs[LayersArgs](args)
	if err != nil {
		return nil, err
	}
	next := floor.Layers{Listed: set.Listed}
	var removed []string
	for _, layer := range target.Layers.Listed {
		if _, _, kept := next.Find(layer.ID); !kept {
			removed = append(removed, layer.ID)
		}
	}

	return removed, nil
}

// Apply sets the list; its inverse restores the list there was. A list
// that is not allowed is refused whole.
func (SetLayers) Apply(document model.Document, args json.RawMessage) (model.Applied, error) {
	none := model.Applied{Inverse: nil, InverseEdit: "", Touched: nil, Covers: nil}
	target, ok := document.(*LayersDocument)
	if !ok {
		return none, fmt.Errorf("%w: %s is not a list of layers", model.ErrWrongDocument, document.Format())
	}
	set, err := decodeArgs[LayersArgs](args)
	if err != nil {
		return none, err
	}
	next := floor.Layers{Listed: slices.Clone(set.Listed)}
	if err := next.Validate(); err != nil {
		return none, fmt.Errorf("%w: %w", model.ErrArgs, err)
	}
	inverse, err := encodeArgs(LayersArgs{Listed: slices.Clone(target.Layers.Listed)})
	if err != nil {
		return none, err
	}
	target.Layers = next

	return model.Applied{Inverse: inverse, InverseEdit: "", Touched: []string{layersItem}, Covers: nil}, nil
}
