// Package tilefloor is a tile floor: a rectangular grid whose cells each hold
// a ground on each ground layer, at most one tile on top and at most one
// pickup, plus the anchors that mark named points on it, the placements that
// put NPCs on it and the ambient sounds placed on its cells. The layers
// themselves, their names and their order, are a project's: see Layers.
//
// A floor is one level of a zone. Every floor of a zone is positioned from the
// same zone origin, cell 0,0: columns count to the right and rows downwards,
// and cells left of or above the origin have negative numbers. A floor's
// bounds are the rectangle of cells it covers, so it can grow or shrink on any
// side without moving what is already on it. Richer world structure, such as
// areas, arrives as games need it.
package tilefloor

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"maps"
	"slices"
	"strings"

	"github.com/bradhannah/berad-engine/engine/content"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// FormatName identifies tile floors inside saved envelopes.
const FormatName = "tilefloor"

// FormatVersion is the tile floor format version this package writes.
// Version 2 split cells into ground and top layers and added anchors; version
// 3 placed the floor relative to the zone origin; version 4 added NPC
// placements; version 5 added ambient sounds, and reads version 4 unchanged; version 6
// added portals, and reads version 5 unchanged; version 7 added the ground
// layers above the first and a row for pickups (increment 78), and reads
// version 6 unchanged, its ground being the first layer's.
const FormatVersion = 7

// The layers of a floor's cells (increment 78). A cell holds a ground on
// each ground layer, what stands on it (a wall, a door or stairs) and a
// pickup. Which ground layers there are, and in what order, is the
// project's to say: see Layers. The first ground layer and the layer of
// walls keep the names floors have always saved them under, and any other
// name is a ground layer.
const (
	// LayerGround is the ground layer every floor holds a row for.
	LayerGround = "ground"
	// LayerTop is the layer of walls, doors and stairs.
	LayerTop = "top"
	// LayerThings is the layer of pickups, with the things beside the cells:
	// NPCs and anchors.
	LayerThings = "things"
)

// MaxSide bounds a floor's width and height.
const MaxSide = 1024

// MaxReach bounds how far from the zone origin a floor's cells may lie.
const MaxReach = 1 << 20

// MaxNameLength bounds an anchor name, in bytes.
const MaxNameLength = 200

// MaxLayerID bounds a layer's ID, in bytes.
const MaxLayerID = 64

// ErrSize reports invalid floor dimensions.
var ErrSize = errors.New("invalid floor size")

// ErrBounds reports coordinates outside the floor.
var ErrBounds = errors.New("position outside floor")

// ErrData reports saved floor data that does not match its dimensions.
var ErrData = errors.New("invalid floor data")

// ErrLayer reports a layer a cell cannot be read or changed on.
var ErrLayer = errors.New("no such layer")

// ErrAnchor reports an invalid anchor change.
var ErrAnchor = errors.New("invalid anchor")

// ErrNoAnchor reports an anchor ID the floor does not hold.
var ErrNoAnchor = errors.New("no such anchor")

// Anchor is a single named point on a floor that other content refers to.
type Anchor struct {
	ID   ids.ULID `json:"id"`
	Name string   `json:"name"`
	Col  int      `json:"col"`
	Row  int      `json:"row"`
}

// AnchorRef refers to an anchor: the floor that holds it and its ID.
type AnchorRef struct {
	Floor  ids.ULID `json:"floor"`
	Anchor ids.ULID `json:"anchor"`
}

// IsZero reports whether the reference points at nothing.
func (r AnchorRef) IsZero() bool { return r.Floor.IsZero() && r.Anchor.IsZero() }

// Floor is a grid of tile IDs in row-major order, a row of cells for each
// layer, covering its bounds. The empty ID is no tile.
type Floor struct {
	bounds image.Rectangle
	ground []string
	// over holds the cells of the ground layers other than LayerGround, by
	// layer, each as long as ground. A layer nothing was ever put on has
	// none.
	over       map[string][]string
	top        []string
	pickups    []string
	anchors    []Anchor
	placements []Placement
	sounds     []Sound
	portals    []Portal
	// kinds is the definitions the floor's cells are read by: what blocks,
	// what walls join, where stairs lead. It is never saved. Whoever loads a
	// floor gives it the project's with Use; until then it is read by the
	// built-in stand-ins (increment 71).
	kinds *tiles.Set
	// order is the project's ground layers, lowest first, given with
	// UseLayers and never saved. ranked is every ground layer the floor is
	// read by, lowest first, worked out from it whenever either changes.
	order  []string
	ranked []string
}

// wireOver is the saved cells of one ground layer above the first.
type wireOver struct {
	Layer string   `json:"layer"`
	Cells []string `json:"cells"`
}

// wireFloor is the saved form. MinCol and MinRow are the floor's top-left
// cell.
type wireFloor struct {
	MinCol     int         `json:"minCol"`
	MinRow     int         `json:"minRow"`
	Width      int         `json:"width"`
	Height     int         `json:"height"`
	Ground     []string    `json:"ground"`
	Over       []wireOver  `json:"over,omitempty"`
	Top        []string    `json:"top"`
	Pickups    []string    `json:"pickups,omitempty"`
	Anchors    []Anchor    `json:"anchors"`
	Placements []Placement `json:"placements"`
	Sounds     []Sound     `json:"sounds,omitempty"`
	Portals    []Portal    `json:"portals,omitempty"`
}

// New returns a floor of the given size whose top-left cell is the zone
// origin, with every cell's ground set to one tile and nothing on top.
func New(width, height int, ground string) (*Floor, error) {
	return NewAt(image.Rect(0, 0, width, height), ground)
}

// NewAt returns a floor covering the given bounds, with every cell's ground
// set to one tile and nothing on top.
func NewAt(bounds image.Rectangle, ground string) (*Floor, error) {
	if err := CheckBounds(bounds); err != nil {
		return nil, err
	}
	cells := make([]string, bounds.Dx()*bounds.Dy())
	for index := range cells {
		cells[index] = ground
	}

	return &Floor{
		bounds: bounds, ground: cells, over: map[string][]string{}, top: make([]string, len(cells)),
		pickups: make([]string, len(cells)), anchors: []Anchor{}, placements: []Placement{},
		sounds: []Sound{}, portals: []Portal{}, kinds: nil, order: nil, ranked: []string{LayerGround},
	}, nil
}

// Centered returns bounds of the given size around the zone origin, which
// sits in the middle cell (left of and above the middle for even sizes).
func Centered(width, height int) image.Rectangle {
	const half = 2

	return image.Rect(-width/half, -height/half, width-width/half, height-height/half)
}

// CheckBounds reports whether bounds can hold a floor: at least one cell, at
// most MaxSide on each side, and within MaxReach of the zone origin.
func CheckBounds(bounds image.Rectangle) error {
	width, height := bounds.Dx(), bounds.Dy()
	if width < 1 || height < 1 || width > MaxSide || height > MaxSide {
		return fmt.Errorf("%w: %dx%d", ErrSize, width, height)
	}
	if bounds.Min.X < -MaxReach || bounds.Min.Y < -MaxReach || bounds.Max.X > MaxReach || bounds.Max.Y > MaxReach {
		return fmt.Errorf("%w: %v is too far from the origin", ErrSize, bounds)
	}

	return nil
}

// Bounds returns the cells the floor covers: Min is its top-left cell and Max
// is one past its bottom-right cell.
func (f *Floor) Bounds() image.Rectangle { return f.bounds }

// Width returns the number of columns.
func (f *Floor) Width() int { return f.bounds.Dx() }

// Height returns the number of rows.
func (f *Floor) Height() int { return f.bounds.Dy() }

// In reports whether a position is on the floor.
func (f *Floor) In(col, row int) bool {
	return image.Pt(col, row).In(f.bounds)
}

// Ground returns the ground that counts at a position: the one on the
// highest ground layer that holds one there, or none. It is the ground that
// is walked on, so water over grass is water and a bridge over water is a
// bridge.
func (f *Floor) Ground(col, row int) (string, error) {
	index, err := f.index(col, row)
	if err != nil {
		return "", err
	}
	if len(f.over) == 0 {
		return f.ground[index], nil
	}
	if layer := f.counted(index); layer != "" {
		return f.cells(layer)[index], nil
	}

	return "", nil
}

// Shown returns what a cell shows where there is room for one thing, as on
// a map drawn a pixel a cell: its pickup, else what stands on it, else the
// ground that counts. It is empty for a cell with none, and off the floor.
func (f *Floor) Shown(col, row int) string {
	index, err := f.index(col, row)
	if err != nil {
		return ""
	}
	if f.pickups[index] != "" {
		return f.pickups[index]
	}
	if f.top[index] != "" {
		return f.top[index]
	}
	if layer := f.counted(index); layer != "" {
		return f.cells(layer)[index]
	}

	return ""
}

// GroundLayerOf returns the ground layer whose ground counts at a position:
// the highest that holds one there. It is empty where no layer holds one,
// and off the floor.
func (f *Floor) GroundLayerOf(col, row int) string {
	index, err := f.index(col, row)
	if err != nil {
		return ""
	}

	return f.counted(index)
}

// counted returns the highest ground layer that holds a ground in a cell,
// or none.
func (f *Floor) counted(index int) string {
	for place := len(f.ranked) - 1; place >= 0; place-- {
		if cells := f.cells(f.ranked[place]); cells != nil && cells[index] != "" {
			return f.ranked[place]
		}
	}

	return ""
}

// GroundOn returns the ground at a position on one ground layer; empty
// means none.
func (f *Floor) GroundOn(layer string, col, row int) (string, error) {
	index, err := f.index(col, row)
	if err != nil {
		return "", err
	}
	if !IsGroundLayer(layer) {
		return "", fmt.Errorf("%w: %q holds no ground", ErrLayer, layer)
	}
	if cells := f.cells(layer); cells != nil {
		return cells[index], nil
	}

	return "", nil
}

// Top returns the tile on top at a position; empty means nothing.
func (f *Floor) Top(col, row int) (string, error) {
	return f.at(f.top, col, row)
}

// Pickup returns the pickup at a position; empty means none.
func (f *Floor) Pickup(col, row int) (string, error) {
	return f.at(f.pickups, col, row)
}

// On returns what a cell holds on a layer: LayerTop is what stands on it,
// LayerThings its pickup and any other name a ground layer.
func (f *Floor) On(layer string, col, row int) (string, error) {
	switch layer {
	case LayerTop:
		return f.Top(col, row)
	case LayerThings:
		return f.Pickup(col, row)
	}

	return f.GroundOn(layer, col, row)
}

// SetGround changes the ground at a position on the first ground layer and
// returns the previous one.
func (f *Floor) SetGround(col, row int, tile string) (string, error) {
	return f.set(f.ground, col, row, tile)
}

// SetGroundOn changes the ground at a position on one ground layer and
// returns the previous one. A layer gets its cells when the first ground is
// put on it, and a floor holds cells for no more ground layers than a
// project may have.
func (f *Floor) SetGroundOn(layer string, col, row int, tile string) (string, error) {
	index, err := f.index(col, row)
	if err != nil {
		return "", err
	}
	if !IsGroundLayer(layer) {
		return "", fmt.Errorf("%w: %q holds no ground", ErrLayer, layer)
	}
	cells := f.cells(layer)
	if cells == nil {
		if tile == "" {
			return "", nil
		}
		if err := f.CanHold(layer); err != nil {
			return "", err
		}
		cells = make([]string, len(f.ground))
		f.over[layer] = cells
		f.rerank()
	}
	previous := cells[index]
	cells[index] = tile

	return previous, nil
}

// SetTop changes the tile on top at a position and returns the previous one.
func (f *Floor) SetTop(col, row int, tile string) (string, error) {
	return f.set(f.top, col, row, tile)
}

// SetPickup changes the pickup at a position and returns the previous one.
func (f *Floor) SetPickup(col, row int, tile string) (string, error) {
	return f.set(f.pickups, col, row, tile)
}

// SetOn changes what a cell holds on a layer and returns what it held: see
// On.
func (f *Floor) SetOn(layer string, col, row int, tile string) (string, error) {
	switch layer {
	case LayerTop:
		return f.SetTop(col, row, tile)
	case LayerThings:
		return f.SetPickup(col, row, tile)
	}

	return f.SetGroundOn(layer, col, row, tile)
}

// IsGroundLayer reports whether a layer's name is a ground layer's: any name
// but the layer of walls' and the layer of things'.
func IsGroundLayer(layer string) bool {
	return layer != "" && layer != LayerTop && layer != LayerThings
}

// CheckLayer reports an ID no layer can have: an empty one, one with space
// at either end, or one longer than MaxLayerID.
func CheckLayer(layer string) error {
	if layer == "" || strings.TrimSpace(layer) != layer || len(layer) > MaxLayerID {
		return fmt.Errorf("%w: %q", ErrLayer, layer)
	}

	return nil
}

// CanHold reports why the floor cannot hold cells on a layer: an ID no
// layer can have, or one ground layer more than a project may have. A layer
// the floor already holds cells for can always be held.
func (f *Floor) CanHold(layer string) error {
	if err := CheckLayer(layer); err != nil {
		return err
	}
	if !IsGroundLayer(layer) || f.cells(layer) != nil || len(f.over)+1 < MaxGroundLayers {
		return nil
	}

	return fmt.Errorf("%w: a floor holds at most %d ground layers", ErrLayer, MaxGroundLayers)
}

// UseLayers gives the floor the project's ground layers, lowest first: the
// order its grounds are drawn in, and the one Ground reads them by.
func (f *Floor) UseLayers(grounds []string) {
	if !slices.Equal(f.order, grounds) {
		f.order = slices.Clone(grounds)
		f.rerank()
	}
}

// GroundLayers returns the ground layers the floor is read by, lowest
// first: the project's, once given with UseLayers, then any other the floor
// holds cells for, by name. Until then it is LayerGround and those.
func (f *Floor) GroundLayers() []string { return slices.Clone(f.ranked) }

// Rows returns every layer the floor holds cells for: its ground layers,
// lowest first, then LayerTop and LayerThings.
func (f *Floor) Rows() []string {
	rows := make([]string, 0, len(f.over)+3) //nolint:mnd // The first ground layer, walls and things.
	for _, layer := range f.ranked {
		if f.cells(layer) != nil {
			rows = append(rows, layer)
		}
	}

	return append(rows, LayerTop, LayerThings)
}

// rerank works out the ground layers the floor is read by, lowest first:
// the project's, with the first ground layer below them if the project does
// not name it, then any other the floor holds cells for, by name.
func (f *Floor) rerank() {
	ranked := slices.Clone(f.order)
	if !slices.Contains(ranked, LayerGround) {
		ranked = slices.Insert(ranked, 0, LayerGround)
	}
	others := make([]string, 0, len(f.over))
	for layer := range f.over {
		if !slices.Contains(ranked, layer) {
			others = append(others, layer)
		}
	}
	slices.Sort(others)
	f.ranked = slices.Concat(ranked, others)
}

// cells returns the cells of a ground layer, or nil for one the floor
// holds none for.
func (f *Floor) cells(layer string) []string {
	if layer == LayerGround {
		return f.ground
	}

	return f.over[layer]
}

// SettlePickups moves each pickup that stands where walls do to the layer
// of things, where pickups have been kept since increment 78, and returns
// how many it moved. It knows a pickup by the definitions given, or with
// none by the floor's own. A cell that already holds a pickup keeps both.
func (f *Floor) SettlePickups(kinds *tiles.Set) int {
	if kinds == nil {
		kinds = f.Kinds()
	}
	moved := 0
	for index, tile := range f.top {
		if tile == "" || f.pickups[index] != "" || !kinds.IsPickup(tile) {
			continue
		}
		f.pickups[index], f.top[index] = tile, ""
		moved++
	}

	return moved
}

// Joins returns which neighbours of a cell hold a tile walls join to. Art for
// a wall family uses it to choose the cell's variant.
func (f *Floor) Joins(col, row int) tiles.Mask {
	joined := func(c, r int) bool {
		if !f.In(c, r) {
			return false
		}

		return f.Kinds().Joins(f.top[f.offset(c, r)])
	}

	return tiles.MaskOf(joined(col, row-1), joined(col+1, row), joined(col, row+1), joined(col-1, row))
}

// Anchors returns the floor's anchors in their stored order.
func (f *Floor) Anchors() []Anchor {
	return slices.Clone(f.anchors)
}

// Anchor returns an anchor by ID and its position in the stored order.
func (f *Floor) Anchor(id ids.ULID) (Anchor, int, bool) {
	index := slices.IndexFunc(f.anchors, func(anchor Anchor) bool { return anchor.ID == id })
	if index < 0 {
		return noAnchor(), -1, false
	}

	return f.anchors[index], index, true
}

// AnchorAt returns the anchor at a position, if any.
func (f *Floor) AnchorAt(col, row int) (Anchor, bool) {
	for _, anchor := range f.anchors {
		if anchor.Col == col && anchor.Row == row {
			return anchor, true
		}
	}

	return noAnchor(), false
}

func noAnchor() Anchor {
	var none Anchor

	return none
}

// InsertAnchor adds an anchor at a position in the stored order; an index past
// the end appends. IDs and names must be unique on the floor and the anchor
// must lie on it.
func (f *Floor) InsertAnchor(index int, anchor Anchor) error {
	if anchor.ID.IsZero() {
		return fmt.Errorf("%w: missing ID", ErrAnchor)
	}
	if _, _, exists := f.Anchor(anchor.ID); exists {
		return fmt.Errorf("%w: ID %s already used", ErrAnchor, anchor.ID)
	}
	if err := f.checkAnchor(anchor, ids.ULID{}); err != nil {
		return err
	}
	index = min(max(index, 0), len(f.anchors))
	f.anchors = slices.Insert(f.anchors, index, anchor)

	return nil
}

// RemoveAnchor deletes an anchor and returns it with its former position.
func (f *Floor) RemoveAnchor(id ids.ULID) (Anchor, int, error) {
	anchor, index, ok := f.Anchor(id)
	if !ok {
		return noAnchor(), -1, fmt.Errorf("%w: %s", ErrNoAnchor, id)
	}
	f.anchors = slices.Delete(f.anchors, index, index+1)

	return anchor, index, nil
}

// UpdateAnchor changes an anchor's name and position, returning its previous
// state.
func (f *Floor) UpdateAnchor(changed Anchor) (Anchor, error) {
	previous, index, ok := f.Anchor(changed.ID)
	if !ok {
		return noAnchor(), fmt.Errorf("%w: %s", ErrNoAnchor, changed.ID)
	}
	if err := f.checkAnchor(changed, changed.ID); err != nil {
		return noAnchor(), err
	}
	f.anchors[index] = changed

	return previous, nil
}

// checkAnchor validates an anchor's name and position, ignoring the anchor
// with the given ID when checking that names are unique.
func (f *Floor) checkAnchor(anchor Anchor, self ids.ULID) error {
	name := strings.TrimSpace(anchor.Name)
	if name == "" || name != anchor.Name || len(name) > MaxNameLength {
		return fmt.Errorf("%w: name %q", ErrAnchor, anchor.Name)
	}
	if !f.In(anchor.Col, anchor.Row) {
		return fmt.Errorf("%w: (%d, %d) is outside the floor", ErrAnchor, anchor.Col, anchor.Row)
	}
	for _, other := range f.anchors {
		if other.ID != self && strings.EqualFold(other.Name, name) {
			return fmt.Errorf("%w: another anchor is already called %q", ErrAnchor, name)
		}
	}

	return nil
}

// Removed is what a resize took off a floor: anchors, placements, sounds and
// portals outside its new bounds, in their stored order.
type Removed struct {
	Anchors    []Anchor
	Placements []Placement
	Sounds     []Sound
	Portals    []Portal
}

// Resize changes the floor's bounds. Cells inside both the old and the new
// bounds keep their tiles; new cells get the ground tile on the first ground
// layer and nothing else.
// Anchors, placements, sounds and portals outside the new bounds are removed
// and returned.
func (f *Floor) Resize(bounds image.Rectangle, ground string) (Removed, error) {
	var removed Removed
	resized, err := NewAt(bounds, ground)
	if err != nil {
		return removed, err
	}
	resized.kinds, resized.order = f.kinds, f.order
	for layer := range f.over {
		resized.over[layer] = make([]string, len(resized.ground))
	}
	kept := f.bounds.Intersect(bounds)
	for row := kept.Min.Y; row < kept.Max.Y; row++ {
		for col := kept.Min.X; col < kept.Max.X; col++ {
			from, to := f.offset(col, row), resized.offset(col, row)
			resized.ground[to], resized.top[to], resized.pickups[to] = f.ground[from], f.top[from], f.pickups[from]
			for layer, cells := range f.over {
				resized.over[layer][to] = cells[from]
			}
		}
	}
	resized.rerank()
	for _, anchor := range f.anchors {
		if resized.In(anchor.Col, anchor.Row) {
			resized.anchors = append(resized.anchors, anchor)
		} else {
			removed.Anchors = append(removed.Anchors, anchor)
		}
	}
	for _, placement := range f.placements {
		if resized.In(placement.Col, placement.Row) {
			resized.placements = append(resized.placements, placement)
		} else {
			removed.Placements = append(removed.Placements, placement)
		}
	}
	for _, sound := range f.sounds {
		if resized.In(sound.Col, sound.Row) {
			resized.sounds = append(resized.sounds, sound)
		} else {
			removed.Sounds = append(removed.Sounds, sound)
		}
	}
	for _, portal := range f.portals {
		if resized.In(portal.Col, portal.Row) {
			resized.portals = append(resized.portals, portal)
		} else {
			removed.Portals = append(removed.Portals, portal)
		}
	}
	*f = *resized

	return removed, nil
}

// Clone returns an independent copy.
func (f *Floor) Clone() *Floor {
	over := make(map[string][]string, len(f.over))
	for layer, cells := range f.over {
		over[layer] = slices.Clone(cells)
	}

	return &Floor{
		bounds: f.bounds, ground: slices.Clone(f.ground), over: over, top: slices.Clone(f.top),
		pickups: slices.Clone(f.pickups), anchors: slices.Clone(f.anchors),
		placements: slices.Clone(f.placements), sounds: slices.Clone(f.sounds), portals: slices.Clone(f.portals),
		kinds: f.kinds, order: f.order, ranked: slices.Clone(f.ranked),
	}
}

// Counts returns how many of the floor's cells name each definition, as a
// ground on any layer, as what stands on them or as their pickup. Cells
// with nothing are not counted.
func (f *Floor) Counts() map[string]int {
	counts := map[string]int{}
	count := func(cells []string) {
		for _, tile := range cells {
			if tile != "" {
				counts[tile]++
			}
		}
	}
	count(f.ground)
	count(f.top)
	count(f.pickups)
	for _, cells := range f.over {
		count(cells)
	}

	return counts
}

// CellsOn returns how many of the floor's cells hold something on each
// layer. A layer nothing is on is not counted.
func (f *Floor) CellsOn() map[string]int {
	held := map[string]int{}
	count := func(layer string, cells []string) {
		for _, tile := range cells {
			if tile != "" {
				held[layer]++
			}
		}
	}
	count(LayerGround, f.ground)
	count(LayerTop, f.top)
	count(LayerThings, f.pickups)
	for layer, cells := range f.over {
		count(layer, cells)
	}

	return held
}

// Use gives the floor the definitions its cells are read by. A nil set is
// the built-in stand-ins.
func (f *Floor) Use(kinds *tiles.Set) { f.kinds = kinds }

// Kinds returns the definitions the floor's cells are read by: the
// project's, once given with Use, or the built-in stand-ins.
func (f *Floor) Kinds() *tiles.Set {
	if f.kinds == nil {
		return tiles.BuiltIn()
	}

	return f.kinds
}

// Equal reports whether two floors hold the same bounds, tiles, anchors,
// placements, sounds and portals.
func (f *Floor) Equal(other *Floor) bool {
	return f.bounds == other.bounds &&
		slices.Equal(f.ground, other.ground) && slices.Equal(f.top, other.top) &&
		slices.Equal(f.pickups, other.pickups) && sameOver(f.over, other.over) &&
		slices.Equal(f.anchors, other.anchors) && slices.Equal(f.placements, other.placements) &&
		slices.Equal(f.sounds, other.sounds) && slices.Equal(f.portals, other.portals)
}

// sameOver reports whether two floors hold the same grounds above the first
// layer. A layer with nothing on it is the same as one never used.
func sameOver(one, other map[string][]string) bool {
	for layer, cells := range one {
		theirs, held := other[layer]
		if held && !slices.Equal(cells, theirs) || !held && !bare(cells) {
			return false
		}
	}
	for layer, cells := range other {
		if _, held := one[layer]; !held && !bare(cells) {
			return false
		}
	}

	return true
}

// bare reports whether a layer's cells hold nothing.
func bare(cells []string) bool {
	return !slices.ContainsFunc(cells, func(tile string) bool { return tile != "" })
}

// Encode returns the floor's saved data. A ground layer with nothing on it
// and a floor with no pickups save nothing for them.
func (f *Floor) Encode() (json.RawMessage, error) {
	var over []wireOver
	for _, layer := range slices.Sorted(maps.Keys(f.over)) {
		if !bare(f.over[layer]) {
			over = append(over, wireOver{Layer: layer, Cells: f.over[layer]})
		}
	}
	pickups := f.pickups
	if bare(pickups) {
		pickups = nil
	}
	data, err := json.Marshal(wireFloor{
		MinCol: f.bounds.Min.X, MinRow: f.bounds.Min.Y, Width: f.Width(), Height: f.Height(),
		Ground: f.ground, Over: over, Top: f.top, Pickups: pickups, Anchors: f.anchors, Placements: f.placements,
		Sounds: f.sounds, Portals: f.portals,
	})
	if err != nil {
		return nil, fmt.Errorf("encode floor: %w", err)
	}

	return data, nil
}

// Decode reads saved floor data in the current format.
func Decode(data json.RawMessage) (*Floor, error) {
	var wire wireFloor
	if err := json.Unmarshal(data, &wire); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrData, err)
	}
	floor, err := NewAt(image.Rect(wire.MinCol, wire.MinRow, wire.MinCol+wire.Width, wire.MinRow+wire.Height), "")
	if err != nil {
		return nil, err
	}
	cells := wire.Width * wire.Height
	if len(wire.Ground) != cells || len(wire.Top) != cells {
		return nil, fmt.Errorf("%w: %d ground and %d top cells for %dx%d",
			ErrData, len(wire.Ground), len(wire.Top), wire.Width, wire.Height)
	}
	copy(floor.ground, wire.Ground)
	copy(floor.top, wire.Top)
	if err := floor.readLayers(wire, cells); err != nil {
		return nil, err
	}
	for _, anchor := range wire.Anchors {
		if err := floor.InsertAnchor(len(floor.anchors), anchor); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrData, err)
		}
	}
	for _, placement := range wire.Placements {
		if err := floor.InsertPlacement(len(floor.placements), placement); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrData, err)
		}
	}
	for _, sound := range wire.Sounds {
		if err := floor.InsertSound(len(floor.sounds), sound); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrData, err)
		}
	}
	for _, portal := range wire.Portals {
		if err := floor.InsertPortal(len(floor.portals), portal); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrData, err)
		}
	}

	return floor, nil
}

// readLayers reads a saved floor's ground layers above the first and its
// pickups, each of which must cover the floor.
func (f *Floor) readLayers(wire wireFloor, cells int) error {
	if len(wire.Pickups) != 0 && len(wire.Pickups) != cells {
		return fmt.Errorf("%w: %d pickup cells for %dx%d", ErrData, len(wire.Pickups), wire.Width, wire.Height)
	}
	copy(f.pickups, wire.Pickups)
	for _, saved := range wire.Over {
		_, twice := f.over[saved.Layer]
		if twice || saved.Layer == LayerGround || !IsGroundLayer(saved.Layer) || len(saved.Cells) != cells {
			return fmt.Errorf("%w: %d cells of ground layer %q for %dx%d",
				ErrData, len(saved.Cells), saved.Layer, wire.Width, wire.Height)
		}
		f.over[saved.Layer] = slices.Clone(saved.Cells)
	}
	f.rerank()

	return nil
}

// Format returns the tile floor format registration.
func Format() content.Format {
	return content.Format{
		Name:    FormatName,
		Current: FormatVersion,
		Migrations: map[int]content.Migration{
			1: upgradeFrom1, 2: upgradeFrom2, 3: upgradeFrom3,
			4: unchanged, 5: unchanged, 6: unchanged,
		},
	}
}

// wireFloor1 is version 1: one tile per cell and no anchors.
type wireFloor1 struct {
	Width  int      `json:"width"`
	Height int      `json:"height"`
	Tiles  []string `json:"tiles"`
}

// wireFloor2 is version 2: ground and top layers and anchors, with the
// floor's top-left cell always at the origin.
type wireFloor2 struct {
	Width   int      `json:"width"`
	Height  int      `json:"height"`
	Ground  []string `json:"ground"`
	Top     []string `json:"top"`
	Anchors []Anchor `json:"anchors"`
}

// wireFloor3 is version 3: bounds around the zone origin, before placements.
type wireFloor3 struct {
	MinCol  int      `json:"minCol"`
	MinRow  int      `json:"minRow"`
	Width   int      `json:"width"`
	Height  int      `json:"height"`
	Ground  []string `json:"ground"`
	Top     []string `json:"top"`
	Anchors []Anchor `json:"anchors"`
}

// upgradeFrom1 moves each cell's tile to the ground layer. Version 1 walls
// become walls with no family on top of plain floor.
func upgradeFrom1(data json.RawMessage) (json.RawMessage, error) {
	var old wireFloor1
	if err := json.Unmarshal(data, &old); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrData, err)
	}
	upgraded := wireFloor2{
		Width: old.Width, Height: old.Height,
		Ground: make([]string, len(old.Tiles)), Top: make([]string, len(old.Tiles)), Anchors: []Anchor{},
	}
	for index, tile := range old.Tiles {
		upgraded.Ground[index] = tile
		if tile == tiles.UnassignedWall {
			upgraded.Ground[index] = "floor"
			upgraded.Top[index] = tiles.UnassignedWall
		}
	}
	encoded, err := json.Marshal(upgraded)
	if err != nil {
		return nil, fmt.Errorf("upgrade floor: %w", err)
	}

	return encoded, nil
}

// upgradeFrom2 places a version 2 floor's top-left cell at the origin, which
// keeps every cell, anchor and reference at the same column and row.
func upgradeFrom2(data json.RawMessage) (json.RawMessage, error) {
	var old wireFloor2
	if err := json.Unmarshal(data, &old); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrData, err)
	}
	encoded, err := json.Marshal(wireFloor3{
		MinCol: 0, MinRow: 0, Width: old.Width, Height: old.Height,
		Ground: old.Ground, Top: old.Top, Anchors: old.Anchors,
	})
	if err != nil {
		return nil, fmt.Errorf("upgrade floor: %w", err)
	}

	return encoded, nil
}

// upgradeFrom3 gives a version 3 floor an empty list of placements.
func upgradeFrom3(data json.RawMessage) (json.RawMessage, error) {
	var old wireFloor3
	if err := json.Unmarshal(data, &old); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrData, err)
	}
	encoded, err := json.Marshal(wireFloor{
		MinCol: old.MinCol, MinRow: old.MinRow, Width: old.Width, Height: old.Height,
		Ground: old.Ground, Over: nil, Top: old.Top, Pickups: nil, Anchors: old.Anchors, Placements: []Placement{},
		Sounds: nil, Portals: nil,
	})
	if err != nil {
		return nil, fmt.Errorf("upgrade floor: %w", err)
	}

	return encoded, nil
}

// unchanged reads a version whose data the next version reads as it is.
func unchanged(data json.RawMessage) (json.RawMessage, error) { return data, nil }

func (f *Floor) at(layer []string, col, row int) (string, error) {
	index, err := f.index(col, row)
	if err != nil {
		return "", err
	}

	return layer[index], nil
}

func (f *Floor) set(layer []string, col, row int, tile string) (string, error) {
	index, err := f.index(col, row)
	if err != nil {
		return "", err
	}
	previous := layer[index]
	layer[index] = tile

	return previous, nil
}

func (f *Floor) index(col, row int) (int, error) {
	if !f.In(col, row) {
		return 0, fmt.Errorf("%w: (%d, %d) outside %v", ErrBounds, col, row, f.bounds)
	}

	return f.offset(col, row), nil
}

// offset returns where a cell on the floor sits in the layer slices.
func (f *Floor) offset(col, row int) int {
	return (row-f.bounds.Min.Y)*f.bounds.Dx() + col - f.bounds.Min.X
}
