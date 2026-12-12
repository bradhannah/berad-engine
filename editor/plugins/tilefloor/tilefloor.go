// Package tilefloor is the editor half of the tile floor feature: its document
// type, painting any layer of its cells, resizing, and adding, changing and
// removing anchors; and the list of layers every project holds.
package tilefloor

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"slices"
	"strconv"
	"strings"

	"github.com/bradhannah/berad-engine/editor/model"
	"github.com/bradhannah/berad-engine/editor/plugin"
	"github.com/bradhannah/berad-engine/engine/ids"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
)

// PluginName identifies the plug-in.
const PluginName = "tilefloor"

// Edit kind names.
const (
	PaintEdit        = "tilefloor.paint"
	ResizeEdit       = "tilefloor.resize"
	AddAnchorEdit    = "tilefloor.anchor.add"
	RemoveAnchorEdit = "tilefloor.anchor.remove"
	UpdateAnchorEdit = "tilefloor.anchor.update"
)

// Layer names used in paint arguments: the first ground layer, the layer of
// walls, doors and stairs, and the layer of pickups. Any other name is
// another ground layer's ID (increment 78).
const (
	LayerGround = floor.LayerGround
	LayerTop    = floor.LayerTop
	LayerThings = floor.LayerThings
)

// MaxCells bounds the cells one paint command may change.
const MaxCells = 4096

// MaxResizeCells bounds the cells one resize may add and remove together.
const MaxResizeCells = 1 << 16

// BoundsKey names a floor's bounds for undo-clash detection.
const BoundsKey = "bounds"

// ErrNotFloor reports a document that is not a tile floor.
var ErrNotFloor = errors.New("document is not a tile floor")

// Document is a tile floor held by the editor.
type Document struct {
	Floor *floor.Floor
}

// Format names the document format.
func (d *Document) Format() string { return floor.FormatName }

// Encode returns the saved data.
func (d *Document) Encode() (json.RawMessage, error) {
	data, err := d.Floor.Encode()
	if err != nil {
		return nil, fmt.Errorf("tile floor document: %w", err)
	}

	return data, nil
}

// Clone returns an independent copy.
//
//nolint:ireturn // Documents are polymorphic; callers hold them as model.Document.
func (d *Document) Clone() model.Document {
	return &Document{Floor: d.Floor.Clone()}
}

// Decode reads a saved tile floor.
//
//nolint:ireturn // Decoders return the polymorphic model.Document.
func Decode(data json.RawMessage) (model.Document, error) {
	decoded, err := floor.Decode(data)
	if err != nil {
		return nil, fmt.Errorf("tile floor document: %w", err)
	}

	return &Document{Floor: decoded}, nil
}

// NewDocument returns a tile floor document whose top-left cell is the zone
// origin, with every cell's ground set.
func NewDocument(width, height int, ground string) (*Document, error) {
	return NewDocumentAt(image.Rect(0, 0, width, height), ground)
}

// NewDocumentAt returns a tile floor document covering the given bounds, with
// every cell's ground set.
func NewDocumentAt(bounds image.Rectangle, ground string) (*Document, error) {
	created, err := floor.NewAt(bounds, ground)
	if err != nil {
		return nil, fmt.Errorf("new tile floor: %w", err)
	}

	return &Document{Floor: created}, nil
}

// PickAnchor is what a pick of an anchor asks for; it matches the protocol.
const PickAnchor = "anchor"

// CanPick reports whether the floor holds something of the kind a pick asks
// for.
func (d *Document) CanPick(what string) bool {
	return what == PickAnchor && len(d.Floor.Anchors()) > 0
}

func target(document model.Document) (*Document, error) {
	floorDoc, ok := document.(*Document)
	if !ok {
		return nil, fmt.Errorf("%w: %w", model.ErrWrongDocument, ErrNotFloor)
	}

	return floorDoc, nil
}

//nolint:ireturn // T is the caller-chosen concrete argument type.
func decodeArgs[T any](args json.RawMessage) (T, error) {
	var decoded T
	if err := json.Unmarshal(args, &decoded); err != nil {
		return decoded, fmt.Errorf("%w: %w", model.ErrArgs, err)
	}

	return decoded, nil
}

func encodeArgs(args any) (json.RawMessage, error) {
	data, err := json.Marshal(args)
	if err != nil {
		return nil, fmt.Errorf("encode inverse: %w", err)
	}

	return data, nil
}

// Cell is one painted position on one layer.
type Cell struct {
	Col   int    `json:"col"`
	Row   int    `json:"row"`
	Layer string `json:"layer"`
	Tile  string `json:"tile"`
}

// PaintArgs sets tiles at positions, applied in order.
type PaintArgs struct {
	Cells []Cell `json:"cells"`
}

// journalledPaint is a paint as the journal may hold it. A window sends
// the cells alone.
type journalledPaint struct {
	PaintArgs

	// Single marks a paint journalled by an editor from before layers
	// (increment 78), when a cell held one thing where walls stand, a
	// pickup among them: each cell it paints where walls stand loses the
	// pickup it holds, as it did then. Upgrade sets it for such a paint;
	// Apply goes by it wherever it comes from.
	Single bool `json:"single,omitempty"`
}

// journalBeforeLayers is the last version of the journal's entries written
// by an editor from before layers.
const journalBeforeLayers = 1

// Paint is the paint edit kind.
type Paint struct{}

// Name identifies the edit kind.
func (Paint) Name() string { return PaintEdit }

// Format names the document format the edit applies to.
func (Paint) Format() string { return floor.FormatName }

// Apply paints every cell, or none if any cell is invalid.
func (Paint) Apply(document model.Document, args json.RawMessage) (model.Applied, error) {
	floorDoc, err := target(document)
	if err != nil {
		return model.Applied{}, err
	}
	paint, err := decodeArgs[journalledPaint](args)
	if err != nil {
		return model.Applied{}, err
	}
	if len(paint.Cells) == 0 || len(paint.Cells) > MaxCells {
		return model.Applied{}, fmt.Errorf("%w: %d cells", model.ErrArgs, len(paint.Cells))
	}
	for _, cell := range paint.Cells {
		if !floorDoc.Floor.In(cell.Col, cell.Row) {
			return model.Applied{}, fmt.Errorf("%w: (%d, %d) is outside the floor", model.ErrArgs, cell.Col, cell.Row)
		}
	}
	cells := paint.Cells
	if paint.Single {
		cells = singled(paint.Cells)
	}
	if err := checkLayers(floorDoc.Floor, cells); err != nil {
		return model.Applied{}, err
	}

	inverse := make([]Cell, 0, len(cells))
	touched := make([]string, 0, len(cells))
	for _, cell := range cells {
		previous, err := floorDoc.Floor.SetOn(cell.Layer, cell.Col, cell.Row, cell.Tile)
		if err != nil {
			return model.Applied{}, fmt.Errorf("paint after validation: %w", err)
		}
		inverse = append(inverse, Cell{Col: cell.Col, Row: cell.Row, Layer: cell.Layer, Tile: previous})
		touched = append(touched, CellKey(cell.Layer, cell.Col, cell.Row))
	}
	slices.Reverse(inverse)
	inverseArgs, err := encodeArgs(PaintArgs{Cells: inverse})
	if err != nil {
		return model.Applied{}, err
	}

	return model.Applied{Inverse: inverseArgs, InverseEdit: "", Touched: touched, Covers: nil}, nil
}

// singled returns a paint's cells as an editor from before layers meant
// them: before each cell painted where walls stand its pickup is cleared,
// since the two were one thing then.
func singled(cells []Cell) []Cell {
	meant := make([]Cell, 0, len(cells))
	for _, cell := range cells {
		if cell.Layer == LayerTop {
			meant = append(meant, Cell{Col: cell.Col, Row: cell.Row, Layer: LayerThings, Tile: ""})
		}
		meant = append(meant, cell)
	}

	return meant
}

// Upgrade marks a paint journalled by an editor from before layers, so
// that replaying it leaves the floor as that editor left it.
func (Paint) Upgrade(args json.RawMessage, journal int) (json.RawMessage, error) {
	if journal > journalBeforeLayers {
		return args, nil
	}
	paint, err := decodeArgs[PaintArgs](args)
	if err != nil {
		return nil, err
	}
	upgraded, err := json.Marshal(journalledPaint{PaintArgs: paint, Single: true})
	if err != nil {
		return nil, fmt.Errorf("upgrade paint: %w", err)
	}

	return upgraded, nil
}

// Needs names the ground layers a paint puts something on, so that
// nothing is painted, by the edit, by an undo or by a redo, on a layer the
// project no longer lists. A cell that is cleared needs no layer.
func (Paint) Needs(_ model.Document, args json.RawMessage) ([]model.Reference, error) {
	paint, err := decodeArgs[PaintArgs](args)
	if err != nil {
		return nil, err
	}

	return layersNeeded(paint.Cells), nil
}

// layersNeeded names, once each, the ground layers that cells put
// something on, as a floor's references name them.
func layersNeeded(cells []Cell) []model.Reference {
	var needed []model.Reference
	seen := map[string]bool{}
	for _, cell := range cells {
		if cell.Tile == "" || !floor.IsGroundLayer(cell.Layer) || seen[cell.Layer] {
			continue
		}
		seen[cell.Layer] = true
		needed = append(needed, layerNeeded(cell.Layer))
	}

	return needed
}

// layerNeeded names one layer as what something is put on.
func layerNeeded(layer string) model.Reference {
	return model.Reference{Document: floor.LayersID(), Item: layer, Label: "the layer " + layer}
}

// checkLayers reports cells a floor cannot take: one on a layer whose ID no
// layer can have, or grounds on more ground layers than a project may have.
// It is asked before any cell is changed, so a paint changes every cell or
// none.
func checkLayers(target *floor.Floor, cells []Cell) error {
	rows := target.Rows()
	const fixed = 2
	grounds := len(rows) - fixed
	for _, cell := range cells {
		if err := floor.CheckLayer(cell.Layer); err != nil {
			return fmt.Errorf("%w: layer %q", model.ErrArgs, cell.Layer)
		}
		if cell.Tile == "" || !floor.IsGroundLayer(cell.Layer) || slices.Contains(rows, cell.Layer) {
			continue
		}
		rows = append(rows, cell.Layer)
		if grounds++; grounds > floor.MaxGroundLayers {
			return fmt.Errorf("%w: a floor holds at most %d ground layers", model.ErrArgs, floor.MaxGroundLayers)
		}
	}

	return nil
}

// Bounds is a floor's extent: its top-left cell and its size.
type Bounds struct {
	Col    int `json:"col"`
	Row    int `json:"row"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// Rect returns the bounds as a rectangle of cells.
func (b Bounds) Rect() image.Rectangle {
	return image.Rect(b.Col, b.Row, b.Col+b.Width, b.Row+b.Height)
}

// BoundsOf returns a rectangle of cells as Bounds.
func BoundsOf(rect image.Rectangle) Bounds {
	return Bounds{Col: rect.Min.X, Row: rect.Min.Y, Width: rect.Dx(), Height: rect.Dy()}
}

// ResizeArgs changes a floor's bounds, adding or removing rows and columns on
// any side. Added cells get Ground on the first ground layer and nothing
// else; then Cells, which may be on any layer, Anchors,
// Placements, Sounds and Portals, which must lie in added cells, are put
// back. Undo uses them to restore what a resize removed.
type ResizeArgs struct {
	Bounds     Bounds             `json:"bounds"`
	Ground     string             `json:"ground"`
	Cells      []Cell             `json:"cells,omitempty"`
	Anchors    []AddAnchorArgs    `json:"anchors,omitempty"`
	Placements []AddPlacementArgs `json:"placements,omitempty"`
	Sounds     []AddSoundArgs     `json:"sounds,omitempty"`
	Portals    []AddPortalArgs    `json:"portals,omitempty"`
}

// Resize is the edit kind that changes a floor's bounds.
type Resize struct{}

// Name identifies the edit kind.
func (Resize) Name() string { return ResizeEdit }

// Format names the document format the edit applies to.
func (Resize) Format() string { return floor.FormatName }

// Apply resizes the floor. Its inverse resizes back and restores the removed
// cells and anchors, so undo brings back exactly what was there.
func (Resize) Apply(document model.Document, args json.RawMessage) (model.Applied, error) {
	floorDoc, err := target(document)
	if err != nil {
		return model.Applied{}, err
	}
	resize, err := decodeArgs[ResizeArgs](args)
	if err != nil {
		return model.Applied{}, err
	}
	old, next := floorDoc.Floor.Bounds(), resize.Bounds.Rect()
	if err := checkResize(old, next, resize); err != nil {
		return model.Applied{}, err
	}
	inverse := resizeInverse(floorDoc.Floor, next)
	working := floorDoc.Floor.Clone()
	if _, err := working.Resize(next, resize.Ground); err != nil {
		return model.Applied{}, fmt.Errorf("%w: %w", model.ErrArgs, err)
	}
	if err := checkLayers(working, resize.Cells); err != nil {
		return model.Applied{}, err
	}
	for _, cell := range resize.Cells {
		if _, err := working.SetOn(cell.Layer, cell.Col, cell.Row, cell.Tile); err != nil {
			return model.Applied{}, fmt.Errorf("restore after validation: %w", err)
		}
	}
	if err := restore(working, resize); err != nil {
		return model.Applied{}, fmt.Errorf("%w: %w", model.ErrArgs, err)
	}
	inverseArgs, err := encodeArgs(inverse)
	if err != nil {
		return model.Applied{}, err
	}
	floorDoc.Floor = working

	return model.Applied{
		Inverse: inverseArgs, InverseEdit: "", Touched: resizeTouched(old, next, working.Rows(), inverse, resize),
		Covers: nil,
	}, nil
}

// Needs names the ground layers a resize puts cells back on, as an undo
// of one that removed them does, so that nothing comes back on a layer the
// project no longer lists.
func (Resize) Needs(_ model.Document, args json.RawMessage) ([]model.Reference, error) {
	resize, err := decodeArgs[ResizeArgs](args)
	if err != nil {
		return nil, err
	}

	return layersNeeded(resize.Cells), nil
}

// restore puts back the anchors, placements, sounds and portals a resize
// names, each at its place in its stored order.
func restore(working *floor.Floor, resize ResizeArgs) error {
	for _, restored := range resize.Anchors {
		if err := working.InsertAnchor(restored.Index, restored.Anchor); err != nil {
			return fmt.Errorf("restore anchor: %w", err)
		}
	}
	for _, restored := range resize.Placements {
		if err := working.InsertPlacement(restored.Index, restored.Placement); err != nil {
			return fmt.Errorf("restore placement: %w", err)
		}
	}
	for _, restored := range resize.Sounds {
		if err := working.InsertSound(restored.Index, restored.Sound); err != nil {
			return fmt.Errorf("restore sound: %w", err)
		}
	}
	for _, restored := range resize.Portals {
		if err := working.InsertPortal(restored.Index, restored.Portal); err != nil {
			return fmt.Errorf("restore portal: %w", err)
		}
	}

	return nil
}

// checkResize validates a resize: real new bounds, a bounded number of cells
// added and removed, and restored cells and anchors only in added cells.
func checkResize(old, next image.Rectangle, resize ResizeArgs) error {
	if err := floor.CheckBounds(next); err != nil {
		return fmt.Errorf("%w: %w", model.ErrArgs, err)
	}
	if next == old {
		return fmt.Errorf("%w: the floor already has bounds %v", model.ErrArgs, next)
	}
	kept := area(old.Intersect(next))
	if changed := area(old) - kept + area(next) - kept; changed > MaxResizeCells {
		return fmt.Errorf("%w: a resize may add and remove at most %d cells, not %d", model.ErrArgs, MaxResizeCells, changed)
	}
	added := func(col, row int) bool {
		cell := image.Pt(col, row)

		return cell.In(next) && !cell.In(old)
	}
	if len(resize.Cells) > floor.MaxLayers*MaxResizeCells {
		return fmt.Errorf("%w: %d restored cells", model.ErrArgs, len(resize.Cells))
	}
	for _, cell := range resize.Cells {
		if !added(cell.Col, cell.Row) {
			return fmt.Errorf("%w: restored cell %+v is not a new cell", model.ErrArgs, cell)
		}
	}

	return checkRestored(resize, added)
}

// checkRestored reports a restored anchor, placement, sound or portal that
// is not on a cell the resize adds.
func checkRestored(resize ResizeArgs, added func(col, row int) bool) error {
	for _, restored := range resize.Anchors {
		if !added(restored.Anchor.Col, restored.Anchor.Row) {
			return fmt.Errorf("%w: restored anchor %q is not on a new cell", model.ErrArgs, restored.Anchor.Name)
		}
	}
	for _, restored := range resize.Placements {
		if !added(restored.Placement.Col, restored.Placement.Row) {
			return fmt.Errorf("%w: restored placement %s is not on a new cell", model.ErrArgs, restored.Placement.ID)
		}
	}
	for _, restored := range resize.Sounds {
		if !added(restored.Sound.Col, restored.Sound.Row) {
			return fmt.Errorf("%w: restored sound %s is not on a new cell", model.ErrArgs, restored.Sound.ID)
		}
	}
	for _, restored := range resize.Portals {
		if !added(restored.Portal.Col, restored.Portal.Row) {
			return fmt.Errorf("%w: restored portal %s is not on a new cell", model.ErrArgs, restored.Portal.ID)
		}
	}

	return nil
}

func area(rect image.Rectangle) int { return rect.Dx() * rect.Dy() }

// cellsOutside returns the cells of from that lie outside other, row by row.
func cellsOutside(from, other image.Rectangle) []image.Point {
	var cells []image.Point
	for row := from.Min.Y; row < from.Max.Y; row++ {
		for col := from.Min.X; col < from.Max.X; col++ {
			if cell := image.Pt(col, row); !cell.In(other) {
				cells = append(cells, cell)
			}
		}
	}

	return cells
}

// resizeInverse returns the resize that undoes resizing current to next: back
// to the current bounds, with the most common removed ground of the first
// ground layer as the fill and every other removed tile, on every layer,
// and every removed anchor and placement restored.
func resizeInverse(current *floor.Floor, next image.Rectangle) ResizeArgs {
	removed := cellsOutside(current.Bounds(), next)
	fill := commonGround(current, removed)
	var cells []Cell
	rows := current.Rows()
	for _, cell := range removed {
		for _, layer := range rows {
			tile, _ := current.On(layer, cell.X, cell.Y) //nolint:errcheck // The cell is on the floor.
			if layer == LayerGround && tile != fill || layer != LayerGround && tile != "" {
				cells = append(cells, Cell{Col: cell.X, Row: cell.Y, Layer: layer, Tile: tile})
			}
		}
	}
	inverse := ResizeArgs{
		Bounds: BoundsOf(current.Bounds()), Ground: fill, Cells: cells, Anchors: nil, Placements: nil, Sounds: nil,
		Portals: nil,
	}
	for index, anchor := range current.Anchors() {
		if !image.Pt(anchor.Col, anchor.Row).In(next) {
			inverse.Anchors = append(inverse.Anchors, AddAnchorArgs{Anchor: anchor, Index: index})
		}
	}
	for index, placement := range current.Placements() {
		if !image.Pt(placement.Col, placement.Row).In(next) {
			inverse.Placements = append(inverse.Placements, AddPlacementArgs{Placement: placement, Index: index})
		}
	}
	inverse.Sounds, inverse.Portals = removedMarks(current, next)

	return inverse
}

// commonGround returns the ground most of the cells hold on the first
// ground layer, the first by name among equals.
func commonGround(current *floor.Floor, cells []image.Point) string {
	counts := map[string]int{}
	for _, cell := range cells {
		ground, _ := current.GroundOn(LayerGround, cell.X, cell.Y) //nolint:errcheck // The cell is on the floor.
		counts[ground]++
	}
	fill, best := "", 0
	for ground, count := range counts {
		if count > best || (count == best && cmp.Less(ground, fill)) {
			fill, best = ground, count
		}
	}

	return fill
}

// removedMarks lists the sounds and portals a resize to next takes off a
// floor, each with its place in its stored order, for putting them back.
func removedMarks(current *floor.Floor, next image.Rectangle) ([]AddSoundArgs, []AddPortalArgs) {
	var sounds []AddSoundArgs
	for index, sound := range current.Sounds() {
		if !image.Pt(sound.Col, sound.Row).In(next) {
			sounds = append(sounds, AddSoundArgs{Sound: sound, Index: index})
		}
	}
	var portals []AddPortalArgs
	for index, portal := range current.Portals() {
		if !image.Pt(portal.Col, portal.Row).In(next) {
			portals = append(portals, AddPortalArgs{Portal: portal, Index: index})
		}
	}

	return sounds, portals
}

// resizeTouched lists what a resize changes: the bounds, every layer the
// floor holds cells for of every cell added or removed, and every anchor
// and placement removed or restored.
func resizeTouched(old, next image.Rectangle, rows []string, inverse, resize ResizeArgs) []string {
	touched := []string{BoundsKey}
	for _, cells := range [][]image.Point{cellsOutside(old, next), cellsOutside(next, old)} {
		for _, cell := range cells {
			for _, layer := range rows {
				touched = append(touched, CellKey(layer, cell.X, cell.Y))
			}
		}
	}
	for _, anchors := range [][]AddAnchorArgs{inverse.Anchors, resize.Anchors} {
		for _, anchor := range anchors {
			touched = append(touched, AnchorKey(anchor.Anchor.ID))
		}
	}
	for _, placements := range [][]AddPlacementArgs{inverse.Placements, resize.Placements} {
		for _, placement := range placements {
			touched = append(touched, PlacementKey(placement.Placement.ID))
		}
	}
	for _, sounds := range [][]AddSoundArgs{inverse.Sounds, resize.Sounds} {
		for _, sound := range sounds {
			touched = append(touched, SoundKey(sound.Sound.ID))
		}
	}
	for _, portals := range [][]AddPortalArgs{inverse.Portals, resize.Portals} {
		for _, portal := range portals {
			touched = append(touched, PortalKey(portal.Portal.ID))
		}
	}

	return touched
}

// CellKey names one layer of a cell for undo-clash detection.
func CellKey(layer string, col, row int) string {
	return layer + ":" + strconv.Itoa(col) + "," + strconv.Itoa(row)
}

// AnchorKey names an anchor for undo-clash detection.
func AnchorKey(id ids.ULID) string {
	return anchorPrefix + id.String()
}

// AnchorOfKey is the anchor an AnchorKey names.
func AnchorOfKey(key string) (ids.ULID, bool) { return idOfKey(key, anchorPrefix) }

// idOfKey is the ID a key with a prefix names.
func idOfKey(key, prefix string) (ids.ULID, bool) {
	text, ok := strings.CutPrefix(key, prefix)
	if !ok {
		return ids.ULID{}, false
	}
	id, err := ids.Parse(text)

	return id, err == nil
}

// The prefixes of the keys of anchors and placements.
const (
	anchorPrefix    = "anchor:"
	placementPrefix = "placement:"
)

// AddAnchorArgs adds an anchor at a position in the floor's anchor order. The
// orchestrator assigns the ID when it is missing.
type AddAnchorArgs struct {
	Anchor floor.Anchor `json:"anchor"`
	Index  int          `json:"index"`
}

// RemoveAnchorArgs removes an anchor.
type RemoveAnchorArgs struct {
	ID ids.ULID `json:"id"`
}

// UpdateAnchorArgs renames or moves an anchor.
type UpdateAnchorArgs struct {
	Anchor floor.Anchor `json:"anchor"`
}

// AddAnchor is the edit kind that adds an anchor.
type AddAnchor struct{}

// Name identifies the edit kind.
func (AddAnchor) Name() string { return AddAnchorEdit }

// Format names the document format the edit applies to.
func (AddAnchor) Format() string { return floor.FormatName }

// Prepare gives a new anchor its permanent ID.
func (AddAnchor) Prepare(_ model.Document, args json.RawMessage, newID model.IDSource) (json.RawMessage, error) {
	add, err := decodeArgs[AddAnchorArgs](args)
	if err != nil {
		return nil, err
	}
	if !add.Anchor.ID.IsZero() {
		return args, nil
	}
	add.Anchor.ID, err = newID()
	if err != nil {
		return nil, fmt.Errorf("anchor id: %w", err)
	}

	return encodeArgs(add)
}

// Apply adds the anchor.
func (AddAnchor) Apply(document model.Document, args json.RawMessage) (model.Applied, error) {
	floorDoc, err := target(document)
	if err != nil {
		return model.Applied{}, err
	}
	add, err := decodeArgs[AddAnchorArgs](args)
	if err != nil {
		return model.Applied{}, err
	}
	if err := floorDoc.Floor.InsertAnchor(add.Index, add.Anchor); err != nil {
		return model.Applied{}, fmt.Errorf("%w: %w", model.ErrArgs, err)
	}
	inverse, err := encodeArgs(RemoveAnchorArgs{ID: add.Anchor.ID})
	if err != nil {
		return model.Applied{}, err
	}

	return model.Applied{
		Inverse: inverse, InverseEdit: RemoveAnchorEdit, Touched: []string{AnchorKey(add.Anchor.ID)}, Covers: nil,
	}, nil
}

// RemoveAnchor is the edit kind that removes an anchor.
type RemoveAnchor struct{}

// Name identifies the edit kind.
func (RemoveAnchor) Name() string { return RemoveAnchorEdit }

// Format names the document format the edit applies to.
func (RemoveAnchor) Format() string { return floor.FormatName }

// Apply removes the anchor; its inverse puts it back in the same place.
func (RemoveAnchor) Apply(document model.Document, args json.RawMessage) (model.Applied, error) {
	floorDoc, err := target(document)
	if err != nil {
		return model.Applied{}, err
	}
	remove, err := decodeArgs[RemoveAnchorArgs](args)
	if err != nil {
		return model.Applied{}, err
	}
	removed, index, err := floorDoc.Floor.RemoveAnchor(remove.ID)
	if err != nil {
		return model.Applied{}, fmt.Errorf("%w: %w", model.ErrArgs, err)
	}
	inverse, err := encodeArgs(AddAnchorArgs{Anchor: removed, Index: index})
	if err != nil {
		return model.Applied{}, err
	}

	return model.Applied{
		Inverse: inverse, InverseEdit: AddAnchorEdit, Touched: []string{AnchorKey(remove.ID)}, Covers: nil,
	}, nil
}

// UpdateAnchor is the edit kind that renames or moves an anchor.
type UpdateAnchor struct{}

// Name identifies the edit kind.
func (UpdateAnchor) Name() string { return UpdateAnchorEdit }

// Format names the document format the edit applies to.
func (UpdateAnchor) Format() string { return floor.FormatName }

// Apply changes the anchor; its inverse restores the previous name and place.
func (UpdateAnchor) Apply(document model.Document, args json.RawMessage) (model.Applied, error) {
	floorDoc, err := target(document)
	if err != nil {
		return model.Applied{}, err
	}
	update, err := decodeArgs[UpdateAnchorArgs](args)
	if err != nil {
		return model.Applied{}, err
	}
	previous, err := floorDoc.Floor.UpdateAnchor(update.Anchor)
	if err != nil {
		return model.Applied{}, fmt.Errorf("%w: %w", model.ErrArgs, err)
	}
	inverse, err := encodeArgs(UpdateAnchorArgs{Anchor: previous})
	if err != nil {
		return model.Applied{}, err
	}

	return model.Applied{
		Inverse: inverse, InverseEdit: "", Touched: []string{AnchorKey(update.Anchor.ID)}, Covers: nil,
	}, nil
}

// Plugin returns the tile floor plug-in.
func Plugin() plugin.Plugin {
	return plugin.Plugin{
		Name: PluginName,
		Documents: []model.DocumentType{
			{Format: floor.Format(), Decode: Decode, Layout: nil, Prepare: nil},
			{Format: floor.LayersFormat(), Decode: DecodeLayers, Layout: nil, Prepare: nil},
		},
		Edits: []model.EditKind{
			Paint{}, Resize{}, AddAnchor{}, RemoveAnchor{}, UpdateAnchor{},
			AddPlacement{}, RemovePlacement{}, UpdatePlacement{}, AddSound{}, RemoveSound{}, UpdateSound{},
			AddPortal{}, RemovePortal{}, UpdatePortal{}, SetLayers{},
		},
		Required: []model.RequiredDocument{{
			ID: floor.LayersID(), Format: floor.LayersFormatName, Name: floor.LayersName,
			Data: floor.StartingLayers().Encode, ReadOnly: false,
		}},
		Starters: nil,
	}
}
