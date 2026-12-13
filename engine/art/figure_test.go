package art_test

import (
	"slices"
	"testing"

	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// slotSprite is the sprite a test's figure holds in a slot.
func slotSprite(slot art.Slot) ids.ULID {
	return ids.MustParse("01J000000000000000000F1G" + string(rune('0'+int(slot.Action))) + string(rune('0'+int(slot.Facing))))
}

// at is a slot, by its action and facing.
func at(action art.Action, facing art.Facing) art.Slot {
	return art.Slot{Action: action, Facing: facing}
}

// figureOf returns a figure holding its own sprite in each slot given.
func figureOf(t *testing.T, slots ...art.Slot) art.Figure {
	t.Helper()
	figure := art.NewFigure()
	for _, slot := range slots {
		changed, err := figure.With(slot, slotSprite(slot))
		if err != nil {
			t.Fatalf("a sprite in %v is refused: %v", slot, err)
		}
		figure = changed
	}

	return figure
}

// TestAFigureShowsTheSpriteOfItsSlot holds the first rule of increment 86:
// a figure has a slot for each action and each facing, and a character
// shows the sprite of the slot for what it is doing and the way it faces.
func TestAFigureShowsTheSpriteOfItsSlot(t *testing.T) {
	t.Parallel()
	figure := figureOf(t, art.TheSlots()...)
	if count := len(art.TheSlots()); count != art.ActionCount*art.FacingCount {
		t.Fatalf("a figure has %d slots, want %d", count, art.ActionCount*art.FacingCount)
	}
	for _, slot := range art.TheSlots() {
		shown, ok := figure.Shows(slot, nil)
		if !ok || shown.Sprite != slotSprite(slot) || shown.Flipped || !shown.Own(slot) {
			t.Fatalf("%v shows %+v, %t; want its own sprite, as drawn", slot, shown, ok)
		}
		if named, found := art.SlotNamed(slot.String()); !found || named != slot {
			t.Fatalf("%q names %v, %t; want %v", slot.String(), named, found, slot)
		}
	}
	if got := at(art.ActionWalk, art.FacingEast).String(); got != "walk:east" {
		t.Fatalf("walking east is named %q, want walk:east", got)
	}
	if _, found := art.SlotNamed("swim:east"); found {
		t.Fatal("a slot is found for an action a figure does not have")
	}
}

// TestAnEmptySlot holds what an empty slot shows, in order: for west or
// east its opposite, turned over; for walking what standing shows for the
// same facing; and for standing, standing facing south.
func TestAnEmptySlot(t *testing.T) {
	t.Parallel()
	stand, walk := art.ActionStand, art.ActionWalk
	south, west, north, east := art.FacingSouth, art.FacingWest, art.FacingNorth, art.FacingEast
	for _, check := range []struct {
		name    string
		holds   []art.Slot
		asked   art.Slot
		from    art.Slot
		flipped bool
		shows   bool
	}{
		{"west shows east, turned over", []art.Slot{at(stand, south), at(stand, east)}, at(stand, west), at(stand, east), true, true},
		{"east shows west, turned over", []art.Slot{at(stand, south), at(stand, west)}, at(stand, east), at(stand, west), true, true},
		{"north is not south turned over", []art.Slot{at(stand, south)}, at(stand, north), at(stand, south), false, true},
		{"west with no east shows south", []art.Slot{at(stand, south)}, at(stand, west), at(stand, south), false, true},
		{
			"walking west shows walking east turned over before standing west",
			[]art.Slot{at(stand, south), at(stand, west), at(walk, east)}, at(walk, west), at(walk, east), true, true,
		},
		{"walking shows standing, the same facing", []art.Slot{at(stand, south), at(stand, north)}, at(walk, north), at(stand, north), false, true},
		{
			"walking west shows what standing west shows, east turned over",
			[]art.Slot{at(stand, south), at(stand, east)}, at(walk, west), at(stand, east), true, true,
		},
		{"walking with nothing else shows standing south", []art.Slot{at(stand, south)}, at(walk, east), at(stand, south), false, true},
		{"a walk does not stand in for standing", []art.Slot{at(walk, north)}, at(stand, north), at(stand, north), false, false},
		{"nothing shows where standing south is empty", []art.Slot{at(stand, east)}, at(stand, north), at(stand, north), false, false},
		{"an empty figure shows nothing", nil, at(stand, south), at(stand, south), false, false},
	} {
		figure := figureOf(t, check.holds...)
		shown, ok := figure.Shows(check.asked, nil)
		if ok != check.shows {
			t.Fatalf("%s: shows %t, want %t", check.name, ok, check.shows)
		}
		if !ok {
			continue
		}
		if shown.From != check.from || shown.Flipped != check.flipped || shown.Sprite != slotSprite(check.from) {
			t.Fatalf("%s: shows %+v, want the sprite of %v, flipped %t", check.name, shown, check.from, check.flipped)
		}
		if shown.Own(check.asked) {
			t.Fatalf("%s: what an empty slot shows is called its own", check.name)
		}
	}
}

// TestASpriteNotYetDrawn holds that a slot whose sprite has nothing painted
// on it shows what an empty slot does, so a character is never missing
// where a sprite has yet to be drawn.
func TestASpriteNotYetDrawn(t *testing.T) {
	t.Parallel()
	west, east := at(art.ActionWalk, art.FacingWest), at(art.ActionWalk, art.FacingEast)
	figure := figureOf(t, at(art.ActionStand, art.FacingSouth), west, east)
	undrawn := func(sprite ids.ULID) bool { return sprite == slotSprite(west) }
	shown, ok := figure.Shows(west, undrawn)
	if !ok || shown.From != east || !shown.Flipped {
		t.Fatalf("a sprite not drawn yet shows %+v, %t; want walking east, turned over", shown, ok)
	}
	if shown, ok = figure.Shows(west, nil); !ok || !shown.Own(west) {
		t.Fatalf("once drawn it shows %+v, %t; want its own sprite", shown, ok)
	}
	everything := func(ids.ULID) bool { return true }
	if _, ok = figure.Shows(east, everything); ok {
		t.Fatal("a figure with nothing drawn shows something")
	}
}

// TestAFiguresSlots holds how a figure is filled and read: a sprite goes
// in a slot and comes out again, the same sprite can sit in several, and a
// slot a figure does not have is refused.
func TestAFiguresSlots(t *testing.T) {
	t.Parallel()
	south, west := at(art.ActionStand, art.FacingSouth), at(art.ActionStand, art.FacingWest)
	figure := figureOf(t, south)
	shared, err := figure.With(west, slotSprite(south))
	if err != nil {
		t.Fatalf("one sprite in two slots is refused: %v", err)
	}
	if !figure.Sprite(west).IsZero() {
		t.Fatal("putting a sprite in a copy changed the figure it was copied from")
	}
	if got := shared.SlotsOf(slotSprite(south)); !slices.Equal(got, []art.Slot{south, west}) {
		t.Fatalf("the sprite sits in %v, want both slots", got)
	}
	if got := shared.Sprites(); !slices.Equal(got, []ids.ULID{slotSprite(south)}) {
		t.Fatalf("the figure's sprites are %v, want the one, once", got)
	}
	emptied, err := shared.With(west, ids.ULID{})
	if err != nil || emptied != figure {
		t.Fatalf("emptying a slot gave %+v, %v; want the figure as it was", emptied, err)
	}
	if len(figure.SlotsOf(ids.ULID{})) != 0 {
		t.Fatal("no sprite is found in every empty slot")
	}
	for _, slot := range []art.Slot{{Action: art.ActionCount, Facing: art.FacingSouth}, {Action: art.ActionStand, Facing: -1}} {
		if _, err := figure.With(slot, slotSprite(south)); err == nil {
			t.Fatalf("a sprite went in slot %+v, which a figure does not have", slot)
		}
		if _, ok := figure.Shows(slot, nil); ok || !figure.Sprite(slot).IsZero() {
			t.Fatalf("slot %+v, which a figure does not have, shows something", slot)
		}
	}
	for _, check := range []struct {
		facing, want art.Facing
		turns        bool
	}{
		{art.FacingWest, art.FacingEast, true}, {art.FacingEast, art.FacingWest, true},
		{art.FacingSouth, art.FacingSouth, false}, {art.FacingNorth, art.FacingNorth, false},
	} {
		if got, turns := check.facing.Opposite(); got != check.want || turns != check.turns {
			t.Fatalf("the opposite of %v is %v, %t; want %v, %t", check.facing, got, turns, check.want, check.turns)
		}
	}
}

// TestAFigureIsSavedAndRead holds the saved form: each action's sprites by
// the name of their facing, an empty slot and an empty action left out,
// and read back exactly.
func TestAFigureIsSavedAndRead(t *testing.T) {
	t.Parallel()
	empty, err := art.NewFigure().Encode()
	if err != nil || string(empty) != "{}" {
		t.Fatalf("an empty figure is saved as %s, %v; want {}", empty, err)
	}
	east := at(art.ActionWalk, art.FacingEast)
	one := figureOf(t, east)
	saved, err := one.Encode()
	want := `{"walk":{"east":"` + slotSprite(east).String() + `"}}`
	if err != nil || string(saved) != want {
		t.Fatalf("a figure is saved as %s, %v; want %s", saved, err, want)
	}
	for _, figure := range []art.Figure{art.NewFigure(), one, figureOf(t, art.TheSlots()...)} {
		data, err := figure.Encode()
		if err != nil {
			t.Fatalf("encode: %v", err)
		}
		read, err := art.DecodeFigure(data)
		if err != nil || read != figure {
			t.Fatalf("%s read back as %+v, %v", data, read, err)
		}
	}
	if _, err := art.DecodeFigure([]byte(`{"stand":{"south":"not an id"}}`)); err == nil {
		t.Fatal("a slot that names no sprite is read")
	}
	if _, err := art.DecodeFigure([]byte(`[]`)); err == nil {
		t.Fatal("data that is not a figure is read")
	}
	if format := art.FigureFormat(); format.Name != art.FigureFormatName || format.Current != art.FigureVersion {
		t.Fatalf("the figure's format is %+v", format)
	}
}
