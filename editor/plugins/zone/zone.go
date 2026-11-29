// Package zone is the editor half of zones: the zone document and the edits
// that add, remove and reorder its floors, list the palettes it uses, give it
// a path name and notes, choose its zone loop, declare its own values and
// apply templates to it.
package zone

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/bradhannah/berad-engine/editor/model"
	"github.com/bradhannah/berad-engine/editor/plugin"
	stateplugin "github.com/bradhannah/berad-engine/editor/plugins/worldstate"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/worldstate"
	"github.com/bradhannah/berad-engine/engine/zone"
)

// PluginName identifies the plug-in.
const PluginName = "zone"

// Edit kind names.
const (
	InsertFloorEdit = "zone.floor.insert"
	RemoveFloorEdit = "zone.floor.remove"
	MoveFloorEdit   = "zone.floor.move"

	InsertPaletteEdit = "zone.palette.insert"
	RemovePaletteEdit = "zone.palette.remove"

	InsertSoundEdit = "zone.sound.insert"
	RemoveSoundEdit = "zone.sound.remove"

	SetPathEdit  = "zone.path.set"
	SetNotesEdit = "zone.notes.set"
	SetLoopEdit  = "zone.loop.set"
	// ChangeValuesEdit changes the zone's own values; ApplyTemplateEdit and
	// UnapplyTemplateEdit put a template on it and take one off.
	ChangeValuesEdit    = "zone.values.change"
	ApplyTemplateEdit   = "zone.template.apply"
	UnapplyTemplateEdit = "zone.template.unapply"
	// SetConstantEdit sets or clears its own value of a constant of one of
	// its templates.
	SetConstantEdit = "zone.constant.set"
)

// floorsItem is the undo-clash item for the order of a zone's floors,
// palettesItem for the palettes it lists, soundsItem for its sounds,
// pathItem for its path name and notesItem for its notes.
const (
	floorsItem   = "floors"
	palettesItem = "palettes"
	soundsItem   = "sounds"
	pathItem     = "path"
	notesItem    = "notes"
	loopItem     = "loop"
)

// LoopLabel labels a zone's reference to its zone loop, so the loop's uses
// say which zones run it.
const LoopLabel = "zone loop"

// ErrNotZone reports a document that is not a zone.
var ErrNotZone = errors.New("document is not a zone")

// Document is a zone held by the editor.
type Document struct {
	Zone *zone.Zone
}

// NewDocument returns a zone with no floors.
func NewDocument() *Document {
	return &Document{Zone: zone.New()}
}

// Format names the document format.
func (d *Document) Format() string { return zone.FormatName }

// Encode returns the saved data.
func (d *Document) Encode() (json.RawMessage, error) {
	data, err := d.Zone.Encode()
	if err != nil {
		return nil, fmt.Errorf("zone document: %w", err)
	}

	return data, nil
}

// Clone returns an independent copy.
//
//nolint:ireturn // Documents are polymorphic; callers hold them as model.Document.
func (d *Document) Clone() model.Document {
	return &Document{Zone: d.Zone.Clone()}
}

// Parts lists the floors: floor names are unique within their zone.
func (d *Document) Parts() []ids.ULID { return d.Zone.Floors() }

// References lists the zone's floors, the palettes it lists, so a palette a
// zone lists is not deleted from under it, the cues it plays throughout and
// the templates applied to it and its zone loop.
func (d *Document) References() []model.Reference {
	floors, palettes, sounds := d.Zone.Floors(), d.Zone.Palettes(), d.Zone.Sounds()
	references := stateplugin.TemplateReferences(d.Zone.Owned)
	if !d.Zone.Loop.IsZero() {
		references = append(references, model.Reference{Document: d.Zone.Loop, Item: "", Label: LoopLabel})
	}
	for index, floor := range floors {
		references = append(references, model.Reference{
			Document: floor, Item: "", Label: "floor " + strconv.Itoa(index+1) + " from the bottom",
		})
	}
	for _, palette := range palettes {
		references = append(references, model.Reference{Document: palette, Item: "", Label: "listed by the zone"})
	}
	for _, cue := range sounds {
		references = append(references, model.Reference{
			Document: model.AudioLibraryID(), Item: cue, Label: "played throughout the zone",
		})
	}

	return references
}

// Decode reads a saved zone.
//
//nolint:ireturn // Decoders return the polymorphic model.Document.
func Decode(data json.RawMessage) (model.Document, error) {
	decoded, err := zone.Decode(data)
	if err != nil {
		return nil, fmt.Errorf("zone document: %w", err)
	}

	return &Document{Zone: decoded}, nil
}

// FloorArgs names a floor and, for insert and move, its position from the
// bottom.
type FloorArgs struct {
	Floor ids.ULID `json:"floor"`
	Index int      `json:"index"`
}

// InsertFloor is the edit kind that adds a floor to a zone.
type InsertFloor struct{}

// Name identifies the edit kind.
func (InsertFloor) Name() string { return InsertFloorEdit }

// Format names the document format the edit applies to.
func (InsertFloor) Format() string { return zone.FormatName }

// Apply inserts the floor.
func (InsertFloor) Apply(document model.Document, args json.RawMessage) (model.Applied, error) {
	return change(document, args, func(z *zone.Zone, floor FloorArgs) (string, FloorArgs, error) {
		return RemoveFloorEdit, FloorArgs{Floor: floor.Floor, Index: 0}, z.Insert(floor.Index, floor.Floor)
	})
}

// RemoveFloor is the edit kind that takes a floor out of a zone.
type RemoveFloor struct{}

// Name identifies the edit kind.
func (RemoveFloor) Name() string { return RemoveFloorEdit }

// Format names the document format the edit applies to.
func (RemoveFloor) Format() string { return zone.FormatName }

// Apply removes the floor.
func (RemoveFloor) Apply(document model.Document, args json.RawMessage) (model.Applied, error) {
	return change(document, args, func(z *zone.Zone, floor FloorArgs) (string, FloorArgs, error) {
		index, err := z.Remove(floor.Floor)
		if err != nil {
			return "", FloorArgs{Floor: floor.Floor, Index: 0}, fmt.Errorf("remove floor: %w", err)
		}

		return InsertFloorEdit, FloorArgs{Floor: floor.Floor, Index: index}, nil
	})
}

// MoveFloor is the edit kind that changes a floor's position.
type MoveFloor struct{}

// Name identifies the edit kind.
func (MoveFloor) Name() string { return MoveFloorEdit }

// Format names the document format the edit applies to.
func (MoveFloor) Format() string { return zone.FormatName }

// Apply moves the floor.
func (MoveFloor) Apply(document model.Document, args json.RawMessage) (model.Applied, error) {
	return change(document, args, func(z *zone.Zone, floor FloorArgs) (string, FloorArgs, error) {
		previous, err := z.Move(floor.Floor, floor.Index)
		if err != nil {
			return "", FloorArgs{Floor: floor.Floor, Index: 0}, fmt.Errorf("move floor: %w", err)
		}

		return "", FloorArgs{Floor: floor.Floor, Index: previous}, nil
	})
}

// PaletteArgs names a palette a zone lists and, for insert, its place in the
// list.
type PaletteArgs struct {
	Palette ids.ULID `json:"palette"`
	Index   int      `json:"index"`
}

// InsertPalette is the edit kind that lists a palette for a zone.
type InsertPalette struct{}

// Name identifies the edit kind.
func (InsertPalette) Name() string { return InsertPaletteEdit }

// Format names the document format the edit applies to.
func (InsertPalette) Format() string { return zone.FormatName }

// Apply lists the palette; its inverse takes it off again.
func (InsertPalette) Apply(document model.Document, args json.RawMessage) (model.Applied, error) {
	return changePalettes(document, args, func(z *zone.Zone, listed PaletteArgs) (string, PaletteArgs, error) {
		if err := z.InsertPalette(listed.Index, listed.Palette); err != nil {
			return "", listed, fmt.Errorf("list palette: %w", err)
		}

		return RemovePaletteEdit, PaletteArgs{Palette: listed.Palette, Index: 0}, nil
	})
}

// RemovePalette is the edit kind that takes a palette off a zone's list.
type RemovePalette struct{}

// Name identifies the edit kind.
func (RemovePalette) Name() string { return RemovePaletteEdit }

// Format names the document format the edit applies to.
func (RemovePalette) Format() string { return zone.FormatName }

// Apply takes the palette off; its inverse lists it again where it was.
func (RemovePalette) Apply(document model.Document, args json.RawMessage) (model.Applied, error) {
	return changePalettes(document, args, func(z *zone.Zone, listed PaletteArgs) (string, PaletteArgs, error) {
		index, err := z.RemovePalette(listed.Palette)
		if err != nil {
			return "", listed, fmt.Errorf("remove palette: %w", err)
		}

		return InsertPaletteEdit, PaletteArgs{Palette: listed.Palette, Index: index}, nil
	})
}

// SoundArgs names a cue a zone plays throughout and, for insert, its place
// in the list.
type SoundArgs struct {
	Cue   string `json:"cue"`
	Index int    `json:"index"`
}

// InsertSound is the edit kind that has a zone play a cue throughout.
type InsertSound struct{}

// Name identifies the edit kind.
func (InsertSound) Name() string { return InsertSoundEdit }

// Format names the document format the edit applies to.
func (InsertSound) Format() string { return zone.FormatName }

// Apply lists the cue; its inverse takes it off again.
func (InsertSound) Apply(document model.Document, args json.RawMessage) (model.Applied, error) {
	return changeZone(document, args, soundsItem, func(z *zone.Zone, listed SoundArgs) (string, SoundArgs, error) {
		if err := z.InsertSound(listed.Index, listed.Cue); err != nil {
			return "", listed, fmt.Errorf("list sound: %w", err)
		}

		return RemoveSoundEdit, SoundArgs{Cue: listed.Cue, Index: 0}, nil
	})
}

// RemoveSound is the edit kind that takes a cue off a zone's sounds.
type RemoveSound struct{}

// Name identifies the edit kind.
func (RemoveSound) Name() string { return RemoveSoundEdit }

// Format names the document format the edit applies to.
func (RemoveSound) Format() string { return zone.FormatName }

// Apply takes the cue off; its inverse lists it again where it was.
func (RemoveSound) Apply(document model.Document, args json.RawMessage) (model.Applied, error) {
	return changeZone(document, args, soundsItem, func(z *zone.Zone, listed SoundArgs) (string, SoundArgs, error) {
		index, err := z.RemoveSound(listed.Cue)
		if err != nil {
			return "", listed, fmt.Errorf("remove sound: %w", err)
		}

		return InsertSoundEdit, SoundArgs{Cue: listed.Cue, Index: index}, nil
	})
}

func change(
	document model.Document, args json.RawMessage,
	apply func(*zone.Zone, FloorArgs) (string, FloorArgs, error),
) (model.Applied, error) {
	return changeZone(document, args, floorsItem, apply)
}

func changePalettes(
	document model.Document, args json.RawMessage,
	apply func(*zone.Zone, PaletteArgs) (string, PaletteArgs, error),
) (model.Applied, error) {
	return changeZone(document, args, palettesItem, apply)
}

// changeZone applies one edit to a zone; apply returns the inverse edit's
// name, when it is another kind, and its arguments.
func changeZone[A any](
	document model.Document, args json.RawMessage, touched string,
	apply func(*zone.Zone, A) (string, A, error),
) (model.Applied, error) {
	zoneDoc, ok := document.(*Document)
	if !ok {
		return model.Applied{}, fmt.Errorf("%w: %w", model.ErrWrongDocument, ErrNotZone)
	}
	var decoded A
	if err := json.Unmarshal(args, &decoded); err != nil {
		return model.Applied{}, fmt.Errorf("%w: %w", model.ErrArgs, err)
	}
	inverseEdit, inverse, err := apply(zoneDoc.Zone, decoded)
	if err != nil {
		return model.Applied{}, fmt.Errorf("%w: %w", model.ErrArgs, err)
	}
	inverseArgs, err := json.Marshal(inverse)
	if err != nil {
		return model.Applied{}, fmt.Errorf("encode inverse: %w", err)
	}

	return model.Applied{Inverse: inverseArgs, InverseEdit: inverseEdit, Touched: []string{touched}, Covers: nil}, nil
}

// SetPathArgs gives a zone its path name; "" takes it away.
type SetPathArgs struct {
	Path string `json:"path"`
}

// SetPath is the edit kind that gives a zone its path name.
type SetPath struct{}

// Name identifies the edit kind.
func (SetPath) Name() string { return SetPathEdit }

// Format names the document format the edit applies to.
func (SetPath) Format() string { return zone.FormatName }

// Apply sets the path name; its inverse restores the previous one.
func (SetPath) Apply(document model.Document, args json.RawMessage) (model.Applied, error) {
	var set SetPathArgs

	return changeText(document, args, &set, pathItem, func(changed *zone.Zone) (any, error) {
		if err := zone.CheckPath(set.Path); err != nil {
			return nil, fmt.Errorf("set path name: %w", err)
		}
		previous := SetPathArgs{Path: changed.Path}
		changed.Path = set.Path

		return previous, nil
	})
}

// SetNotesArgs replaces a zone's notes.
type SetNotesArgs struct {
	Notes string `json:"notes"`
}

// SetNotes is the edit kind that changes a zone's notes.
type SetNotes struct{}

// Name identifies the edit kind.
func (SetNotes) Name() string { return SetNotesEdit }

// Format names the document format the edit applies to.
func (SetNotes) Format() string { return zone.FormatName }

// Apply sets the notes; its inverse restores the previous notes.
func (SetNotes) Apply(document model.Document, args json.RawMessage) (model.Applied, error) {
	var set SetNotesArgs

	return changeText(document, args, &set, notesItem, func(changed *zone.Zone) (any, error) {
		if err := zone.CheckNotes(set.Notes); err != nil {
			return nil, fmt.Errorf("set notes: %w", err)
		}
		previous := SetNotesArgs{Notes: changed.Notes}
		changed.Notes = set.Notes

		return previous, nil
	})
}

// SetLoopArgs chooses a zone's zone loop; zero is none.
type SetLoopArgs struct {
	Loop ids.ULID `json:"loop"`
}

// SetLoop is the edit kind that chooses a zone's zone loop.
type SetLoop struct{}

// Name identifies the edit kind.
func (SetLoop) Name() string { return SetLoopEdit }

// Format names the document format the edit applies to.
func (SetLoop) Format() string { return zone.FormatName }

// Apply sets the loop; its inverse restores the previous one.
func (SetLoop) Apply(document model.Document, args json.RawMessage) (model.Applied, error) {
	var set SetLoopArgs

	return changeText(document, args, &set, loopItem, func(changed *zone.Zone) (any, error) {
		previous := SetLoopArgs{Loop: changed.Loop}
		changed.Loop = set.Loop

		return previous, nil
	})
}

// changeText reads an edit's arguments into target and applies it to the
// zone's path name, notes or loop, whose previous setting apply returns as
// the inverse's arguments.
func changeText(
	document model.Document, args json.RawMessage, target any, item string, apply func(*zone.Zone) (any, error),
) (model.Applied, error) {
	zoneDoc, ok := document.(*Document)
	if !ok {
		return model.Applied{}, fmt.Errorf("%w: %w", model.ErrWrongDocument, ErrNotZone)
	}
	if err := json.Unmarshal(args, target); err != nil {
		return model.Applied{}, fmt.Errorf("%w: %w", model.ErrArgs, err)
	}
	inverse, err := apply(zoneDoc.Zone)
	if err != nil {
		return model.Applied{}, fmt.Errorf("%w: %w", model.ErrArgs, err)
	}
	inverseArgs, err := json.Marshal(inverse)
	if err != nil {
		return model.Applied{}, fmt.Errorf("encode inverse: %w", err)
	}

	return model.Applied{Inverse: inverseArgs, InverseEdit: "", Touched: []string{item}, Covers: nil}, nil
}

// owned is what a zone document owns, for the edits that change it.
func owned(document model.Document) (*worldstate.Owned, error) {
	zoneDoc, ok := document.(*Document)
	if !ok {
		return nil, fmt.Errorf("%w: %w", model.ErrWrongDocument, ErrNotZone)
	}

	return &zoneDoc.Zone.Owned, nil
}

// Plugin returns the zone plug-in.
func Plugin() plugin.Plugin {
	return plugin.Plugin{
		Name:      PluginName,
		Documents: []model.DocumentType{{Format: zone.Format(), Decode: Decode, Layout: nil, Prepare: nil}},
		Edits: append([]model.EditKind{
			InsertFloor{}, RemoveFloor{}, MoveFloor{}, InsertPalette{}, RemovePalette{}, InsertSound{}, RemoveSound{},
			SetPath{}, SetNotes{}, SetLoop{},
		}, stateplugin.OwnerEdits("zone", zone.FormatName, owned)...),
		Required: nil,
		Starters: nil,
	}
}
