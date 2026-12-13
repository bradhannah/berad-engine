package art

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/bradhannah/berad-engine/engine/ids"
)

// A figure (increment 86) ties a character's sprites together. A sprite
// stays one picture and knows nothing of facing or action; a figure has a
// slot for each action, standing and walking, and each of the four facings,
// and a slot holds a sprite. The player and an NPC shown by a figure show
// the sprite of the slot for what they are doing and the way they face.
//
// A slot need not hold a sprite, and one whose sprite has nothing painted
// on it yet counts as holding none, so a character is never missing where
// a sprite has yet to be drawn. Such a slot shows, in order: for west or
// east, its opposite, flipped left to right; for walking, what standing
// shows for the same facing; and for standing, standing facing south. So a
// figure that holds that one sprite already shows a character every way.

// Action is what a character is doing, as a figure tells it apart.
type Action int

// The actions, in the order a figure lists them: standing still, and
// walking, which is taking a step.
const (
	ActionStand Action = iota
	ActionWalk
)

// ActionCount is how many actions a figure has a row of slots for.
const ActionCount = 2

// TheActions returns the actions, in the order they are listed and held.
func TheActions() []Action { return []Action{ActionStand, ActionWalk} }

// String names an action: "stand" or "walk".
func (a Action) String() string {
	if a == ActionWalk {
		return "walk"
	}

	return "stand"
}

// Opposite returns the facing that looks the other way along the same
// line, for west and east: one is the other turned over left to right.
// South and north have none, since a back is not a front turned over.
func (f Facing) Opposite() (Facing, bool) {
	switch f {
	case FacingWest:
		return FacingEast, true
	case FacingEast:
		return FacingWest, true
	case FacingSouth, FacingNorth:
	}

	return f, false
}

// Slot is one place in a figure: an action and a facing.
type Slot struct {
	Action Action
	Facing Facing
}

// TheSlots returns every slot of a figure, an action at a time, each
// action's facings in their order.
func TheSlots() []Slot {
	slots := make([]Slot, 0, ActionCount*FacingCount)
	for _, action := range TheActions() {
		for _, facing := range TheFacings() {
			slots = append(slots, Slot{Action: action, Facing: facing})
		}
	}

	return slots
}

// Valid reports whether the slot is one a figure has.
func (s Slot) Valid() bool {
	return s.Action >= 0 && s.Action < ActionCount && s.Facing >= 0 && s.Facing < FacingCount
}

// String names a slot as saved data and scripts do, as "walk:east".
func (s Slot) String() string { return s.Action.String() + ":" + s.Facing.String() }

// SlotNamed returns the slot a name such as "walk:east" names.
func SlotNamed(name string) (Slot, bool) {
	for _, slot := range TheSlots() {
		if slot.String() == name {
			return slot, true
		}
	}

	return Slot{Action: ActionStand, Facing: FacingSouth}, false
}

// Figure is a character's sprites, one for each slot that holds one. It
// is a value: copying it copies its slots.
type Figure struct {
	slots [ActionCount][FacingCount]ids.ULID
}

// NewFigure returns a figure with every slot empty.
func NewFigure() Figure { return Figure{slots: [ActionCount][FacingCount]ids.ULID{}} }

// Sprite returns the sprite a slot holds, or zero for an empty slot.
func (f Figure) Sprite(slot Slot) ids.ULID {
	if !slot.Valid() {
		return ids.ULID{}
	}

	return f.slots[slot.Action][slot.Facing]
}

// With returns the figure with a sprite put in a slot, or with a zero
// sprite the slot emptied.
func (f Figure) With(slot Slot, sprite ids.ULID) (Figure, error) {
	if !slot.Valid() {
		return f, fmt.Errorf("%w: a figure has no slot %d, %d", ErrData, slot.Action, slot.Facing)
	}
	f.slots[slot.Action][slot.Facing] = sprite

	return f, nil
}

// Sprites returns every sprite the figure holds, each once, in the order
// of its slots.
func (f Figure) Sprites() []ids.ULID {
	var held []ids.ULID
	for _, slot := range TheSlots() {
		if sprite := f.Sprite(slot); !sprite.IsZero() && !slices.Contains(held, sprite) {
			held = append(held, sprite)
		}
	}

	return held
}

// SlotsOf returns the slots that hold a sprite, in their order.
func (f Figure) SlotsOf(sprite ids.ULID) []Slot {
	var found []Slot
	if sprite.IsZero() {
		return found
	}
	for _, slot := range TheSlots() {
		if f.Sprite(slot) == sprite {
			found = append(found, slot)
		}
	}

	return found
}

// Undrawn says whether a sprite has nothing painted on it yet. A nil
// Undrawn says none is.
type Undrawn func(sprite ids.ULID) bool

// Shown is what a slot shows: a sprite, whether it is turned over left to
// right, and the slot the sprite is held in, which is the slot asked about
// when it shows a sprite of its own.
type Shown struct {
	Sprite  ids.ULID
	Flipped bool
	From    Slot
}

// Own reports whether what is shown is the sprite of the slot asked about
// itself, neither borrowed from another nor turned over.
func (s Shown) Own(slot Slot) bool { return s.From == slot && !s.Flipped }

// Said tells a scripted walk what shows a character facing a way: the
// facing, then the slot whose sprite is drawn, with ":flipped" when it is
// turned over, as "east:walk:east" and "west:walk:east:flipped".
func (s Shown) Said(facing Facing) string {
	flipped := ""
	if s.Flipped {
		flipped = ":flipped"
	}

	return facing.String() + ":" + s.From.String() + flipped
}

// SaidOfOneSprite tells a scripted walk what shows a character that one
// sprite shows: the facing and "sprite", as "east:sprite". The character
// turns, and its one sprite shows it every way.
func SaidOfOneSprite(facing Facing) string { return facing.String() + ":sprite" }

// Shows returns what a character shows in a slot: the slot's own sprite,
// or the first that serves of its opposite turned over, for west and east;
// what standing shows for the same facing, for walking; and standing
// facing south. It reports false when none of them is drawn, and the
// character then shows as one with no sprite does.
func (f Figure) Shows(slot Slot, undrawn Undrawn) (Shown, bool) {
	if !slot.Valid() {
		return Shown{Sprite: ids.ULID{}, Flipped: false, From: slot}, false
	}
	actions := []Action{slot.Action}
	if slot.Action != ActionStand {
		actions = append(actions, ActionStand)
	}
	for _, action := range actions {
		if shown, ok := f.faced(Slot{Action: action, Facing: slot.Facing}, undrawn); ok {
			return shown, true
		}
	}
	first := Slot{Action: ActionStand, Facing: FacingSouth}
	if sprite, ok := f.drawn(first, undrawn); ok {
		return Shown{Sprite: sprite, Flipped: false, From: first}, true
	}

	return Shown{Sprite: ids.ULID{}, Flipped: false, From: slot}, false
}

// faced returns a slot's own sprite, or for west and east its opposite's
// turned over.
func (f Figure) faced(slot Slot, undrawn Undrawn) (Shown, bool) {
	if sprite, ok := f.drawn(slot, undrawn); ok {
		return Shown{Sprite: sprite, Flipped: false, From: slot}, true
	}
	if opposite, turns := slot.Facing.Opposite(); turns {
		from := Slot{Action: slot.Action, Facing: opposite}
		if sprite, ok := f.drawn(from, undrawn); ok {
			return Shown{Sprite: sprite, Flipped: true, From: from}, true
		}
	}

	return Shown{Sprite: ids.ULID{}, Flipped: false, From: slot}, false
}

// drawn returns the sprite a slot holds, when it holds one with something
// painted on it.
func (f Figure) drawn(slot Slot, undrawn Undrawn) (ids.ULID, bool) {
	sprite := f.Sprite(slot)
	if sprite.IsZero() || (undrawn != nil && undrawn(sprite)) {
		return ids.ULID{}, false
	}

	return sprite, true
}

// wireFacings is one action's slots as saved, an empty one left out.
type wireFacings struct {
	South ids.ULID `json:"south,omitzero"`
	West  ids.ULID `json:"west,omitzero"`
	North ids.ULID `json:"north,omitzero"`
	East  ids.ULID `json:"east,omitzero"`
}

// wireFigure is a figure as saved, an action with no sprite left out.
type wireFigure struct {
	Stand wireFacings `json:"stand,omitzero"`
	Walk  wireFacings `json:"walk,omitzero"`
}

// facings returns one action's slots as saved.
func (f Figure) facings(action Action) wireFacings {
	held := f.slots[action]

	return wireFacings{
		South: held[FacingSouth], West: held[FacingWest], North: held[FacingNorth], East: held[FacingEast],
	}
}

// slots returns saved slots as a figure holds them.
func (w wireFacings) slots() [FacingCount]ids.ULID {
	var held [FacingCount]ids.ULID
	held[FacingSouth], held[FacingWest], held[FacingNorth], held[FacingEast] = w.South, w.West, w.North, w.East

	return held
}

// Encode returns the figure's saved data.
func (f Figure) Encode() (json.RawMessage, error) {
	data, err := json.Marshal(wireFigure{Stand: f.facings(ActionStand), Walk: f.facings(ActionWalk)})
	if err != nil {
		return nil, fmt.Errorf("encode figure: %w", err)
	}

	return data, nil
}

// DecodeFigure reads saved figure data in the current format.
func DecodeFigure(data json.RawMessage) (Figure, error) {
	var wire wireFigure
	if err := json.Unmarshal(data, &wire); err != nil {
		return NewFigure(), fmt.Errorf("%w: %w", ErrData, err)
	}
	figure := NewFigure()
	figure.slots[ActionStand], figure.slots[ActionWalk] = wire.Stand.slots(), wire.Walk.slots()

	return figure, nil
}
