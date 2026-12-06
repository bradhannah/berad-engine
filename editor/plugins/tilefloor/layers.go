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
