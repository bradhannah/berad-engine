package art_test

import (
	"errors"
	"testing"

	"github.com/bradhannah/berad-engine/editor/model"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// TestAFiguresSlotMeetsTheUndoContract holds the one edit that changes a
// figure (increment 86): a sprite put in a slot, another put in its place
// and the slot emptied each undo exactly.
func TestAFiguresSlotMeetsTheUndoContract(t *testing.T) {
	t.Parallel()
	document := &artplugin.FigureDocument{Figure: art.NewFigure()}
	verify(t, document, []check{
		{artplugin.SetSlot{}, encode(t, artplugin.SlotArgs{Slot: "stand:south", Sprite: id(1)})},
		{artplugin.SetSlot{}, encode(t, artplugin.SlotArgs{Slot: "walk:east", Sprite: id(2)})},
		{artplugin.SetSlot{}, encode(t, artplugin.SlotArgs{Slot: "walk:east", Sprite: id(3)})},
		{artplugin.SetSlot{}, encode(t, artplugin.SlotArgs{Slot: "stand:south", Sprite: ids.ULID{}})},
	})
	east := art.Slot{Action: art.ActionWalk, Facing: art.FacingEast}
	if got := document.Figure.Sprite(east); got != id(3) {
		t.Fatalf("walking east holds %v, want the sprite put there last", got)
	}
	if got := document.Figure.Sprites(); len(got) != 1 {
		t.Fatalf("the figure holds %v, want the one sprite left", got)
	}
	applied, err := (artplugin.SetSlot{}).Apply(document, encode(t, artplugin.SlotArgs{Slot: "walk:west", Sprite: id(4)}))
	if err != nil || len(applied.Touched) != 1 || applied.Touched[0] != "slot:walk:west" {
		t.Fatalf("a slot's change touches %v, %v; want that slot alone", applied.Touched, err)
	}
}

// TestAFigureSaysWhereItsSpritesSit holds what a figure refers to: each
// sprite it holds, by the name of its slot, so a sprite lists the figures
// it sits in and where.
func TestAFigureSaysWhereItsSpritesSit(t *testing.T) {
	t.Parallel()
	figure := art.NewFigure()
	for slot, sprite := range map[string]ids.ULID{"stand:south": id(1), "walk:east": id(2), "walk:west": id(2)} {
		named, _ := art.SlotNamed(slot)
		changed, err := figure.With(named, sprite)
		if err != nil {
			t.Fatal(err)
		}
		figure = changed
	}
	document := &artplugin.FigureDocument{Figure: figure}
	want := []model.Reference{
		{Document: id(1), Item: "", Label: "Stand · Facing south"},
		{Document: id(2), Item: "", Label: "Walk · Facing west"},
		{Document: id(2), Item: "", Label: "Walk · Facing east"},
	}
	got := document.References()
	if len(got) != len(want) {
		t.Fatalf("references %+v, want %+v", got, want)
	}
	for index, reference := range want {
		if got[index] != reference {
			t.Fatalf("reference %d is %+v, want %+v", index, got[index], reference)
		}
	}
	if len((&artplugin.FigureDocument{Figure: art.NewFigure()}).References()) != 0 {
		t.Fatal("an empty figure refers to something")
	}
	if got := artplugin.SlotSpriteName(" Hero ", art.Slot{Action: art.ActionWalk, Facing: art.FacingNorth}); got != "Hero walk north" {
		t.Fatalf("a sprite made in a slot is named %q, want Hero walk north", got)
	}
}

// TestAFigureDocumentIsSavedAndRead holds the document's saved form and
// its copy, which changes nothing of the one it was copied from.
func TestAFigureDocumentIsSavedAndRead(t *testing.T) {
	t.Parallel()
	south := art.Slot{Action: art.ActionStand, Facing: art.FacingSouth}
	figure, err := art.NewFigure().With(south, id(1))
	if err != nil {
		t.Fatal(err)
	}
	document := &artplugin.FigureDocument{Figure: figure}
	if document.Format() != art.FigureFormatName {
		t.Fatalf("a figure's format is %q", document.Format())
	}
	data, err := document.Encode()
	if err != nil {
		t.Fatal(err)
	}
	read, err := artplugin.DecodeFigure(data)
	if err != nil {
		t.Fatal(err)
	}
	held, ok := read.(*artplugin.FigureDocument)
	if !ok || held.Figure != figure {
		t.Fatalf("%s read back as %+v", data, read)
	}
	copied, ok := document.Clone().(*artplugin.FigureDocument)
	if !ok {
		t.Fatal("a figure's copy is not a figure")
	}
	if copied.Figure, err = copied.Figure.With(south, id(2)); err != nil {
		t.Fatal(err)
	}
	if document.Figure.Sprite(south) != id(1) {
		t.Fatal("changing a copy changed the figure it was copied from")
	}
	if _, err := artplugin.DecodeFigure([]byte(`{"stand":7}`)); err == nil {
		t.Fatal("data that is not a figure is read")
	}
}

// TestARefusedSlotLeavesTheFigureAlone holds that a slot a figure does not
// have, arguments that cannot be read and a document of another kind are
// each refused, changing nothing.
func TestARefusedSlotLeavesTheFigureAlone(t *testing.T) {
	t.Parallel()
	document := &artplugin.FigureDocument{Figure: art.NewFigure()}
	for name, args := range map[string][]byte{
		"a slot a figure does not have": encode(t, artplugin.SlotArgs{Slot: "swim:east", Sprite: id(1)}),
		"not JSON":                      []byte(`{`),
	} {
		if _, err := (artplugin.SetSlot{}).Apply(document, args); !errors.Is(err, model.ErrArgs) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if document.Figure != art.NewFigure() {
		t.Fatal("a refused slot changed the figure")
	}
	sprite := &artplugin.SpriteDocument{Sprite: art.OneTile(id(1), ids.ULID{})}
	args := encode(t, artplugin.SlotArgs{Slot: "stand:south", Sprite: id(1)})
	if _, err := (artplugin.SetSlot{}).Apply(sprite, args); !errors.Is(err, model.ErrWrongDocument) {
		t.Fatalf("a slot set on a sprite: %v", err)
	}
	for slot, want := range map[art.Slot]string{
		{Action: art.ActionStand, Facing: art.FacingSouth}: "Stand · Facing south",
		{Action: art.ActionWalk, Facing: art.FacingWest}:   "Walk · Facing west",
	} {
		if got := artplugin.SlotLabel(slot); got != want {
			t.Fatalf("a slot is called %q, want %q", got, want)
		}
	}
}
