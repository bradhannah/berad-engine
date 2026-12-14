package art

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/bradhannah/berad-engine/editor/model"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// A figure in the editor (increment 86): a document that ties a
// character's sprites together, and the one edit that changes it, putting
// a sprite in a slot or emptying it.

// SlotEdit is the edit kind that puts a sprite in a figure's slot.
const SlotEdit = "art.figure.slot"

// slotPrefix names a slot for undo clashes.
const slotPrefix = "slot:"

// ActionLabel names an action as the editor shows it: "Stand" or "Walk".
func ActionLabel(action art.Action) string {
	if action == art.ActionWalk {
		return "Walk"
	}

	return "Stand"
}

// FacingLabel names a facing as the editor shows it, as "Facing east".
func FacingLabel(facing art.Facing) string { return "Facing " + facing.String() }

// SlotLabel names a slot as the editor shows it, as "Walk · Facing east".
func SlotLabel(slot art.Slot) string {
	return ActionLabel(slot.Action) + " · " + FacingLabel(slot.Facing)
}

// SlotSpriteName is the name a sprite made new in a figure's slot is
// given: the figure's name, then the action and the facing, as "Hero walk
// east".
func SlotSpriteName(figure string, slot art.Slot) string {
	return strings.TrimSpace(figure) + " " + slot.Action.String() + " " + slot.Facing.String()
}

// FigureDocument is a figure held by the editor.
type FigureDocument struct {
	Figure art.Figure
}

// Format names the document format.
func (d *FigureDocument) Format() string { return art.FigureFormatName }

// Encode returns the saved data.
func (d *FigureDocument) Encode() (json.RawMessage, error) {
	data, err := d.Figure.Encode()
	if err != nil {
		return nil, fmt.Errorf("figure document: %w", err)
	}

	return data, nil
}

// Clone returns an independent copy.
//
//nolint:ireturn // Documents are polymorphic; callers hold them as model.Document.
func (d *FigureDocument) Clone() model.Document { return &FigureDocument{Figure: d.Figure} }

// References lists the sprite in each slot, by the slot's name, so a
// sprite says which figures hold it and where, and deleting one shows
// them.
func (d *FigureDocument) References() []model.Reference {
	var references []model.Reference
	for _, slot := range art.TheSlots() {
		if sprite := d.Figure.Sprite(slot); !sprite.IsZero() {
			references = append(references, model.Reference{Document: sprite, Item: "", Label: SlotLabel(slot)})
		}
	}

	return references
}

// DecodeFigure reads a saved figure.
//
//nolint:ireturn // Decoders return the polymorphic model.Document.
func DecodeFigure(data json.RawMessage) (model.Document, error) {
	figure, err := art.DecodeFigure(data)
	if err != nil {
		return nil, fmt.Errorf("figure document: %w", err)
	}

	return &FigureDocument{Figure: figure}, nil
}

// SlotArgs puts a sprite in a figure's slot, named as "walk:east"; a zero
// sprite empties the slot.
type SlotArgs struct {
	Slot   string   `json:"slot"`
	Sprite ids.ULID `json:"sprite"`
}

// SetSlot is the edit kind that puts a sprite in a figure's slot, or
// empties it.
type SetSlot struct{}

// Name identifies the edit kind.
func (SetSlot) Name() string { return SlotEdit }

// Format names the document format the edit applies to.
func (SetSlot) Format() string { return art.FigureFormatName }

// Apply sets the slot's sprite; its inverse restores the previous one.
func (SetSlot) Apply(document model.Document, args json.RawMessage) (model.Applied, error) {
	return change(document, args, "", func(target *FigureDocument, set SlotArgs) (any, []string, error) {
		slot, named := art.SlotNamed(set.Slot)
		if !named {
			return nil, nil, fmt.Errorf("%w: a figure has no slot %q", art.ErrData, set.Slot)
		}
		previous := target.Figure.Sprite(slot)
		changed, err := target.Figure.With(slot, set.Sprite)
		if err != nil {
			return nil, nil, fmt.Errorf("figure: %w", err)
		}
		target.Figure = changed

		return SlotArgs{Slot: set.Slot, Sprite: previous}, []string{slotPrefix + set.Slot}, nil
	})
}
