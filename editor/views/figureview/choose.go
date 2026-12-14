package figureview

import (
	"image"

	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/figureart"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// The dialog that chooses a slot's sprite: its list, the row for none and
// its Use button, for input scripts.
const (
	spriteList = "sprites"
	noSprite   = "none"
	useID      = "use"
)

// openChoose asks which sprite the slot in hand holds: No sprite first,
// which empties it, then the project's sprites.
func (s *State) openChoose(docs frame.Docs, figure art.Figure) {
	selected := noSprite
	if current := figure.Sprite(s.slot); !current.IsZero() {
		selected = current.String()
	}
	list := ui.NewList(spriteList, selected)
	list.Rows = append(list.Rows, ui.NewRow(noSprite, "No sprite"))
	if index, ok := figureart.IndexOf(docs); ok {
		for _, entry := range index.OfFormat(art.SpriteFormatName) {
			row := ui.NewRow(entry.ID.String(), entry.Name)
			row.Icon = ui.IconSprite
			list.Rows = append(list.Rows, row)
		}
	}
	s.dialog = ui.NewDialog("Which sprite goes in "+artplugin.SlotLabel(s.slot)+"?",
		[]string{"No sprite leaves the slot empty, and it shows what the rule gives it."},
		ui.DialogButton(useID, "Use"), ui.DialogButton(ui.DialogCancel, "Cancel"))
	s.dialog.List = list
}

// updateDialog handles the open dialog, which takes all input. Use sets
// the slot at once, as a wall's sprite is set.
func (s *State) updateDialog(input *ui.Input, ctx *frame.Context) {
	choice := s.dialog.Update(input, image.Rectangle{Min: image.Pt(0, 0), Max: s.size})
	if choice == "" {
		return
	}
	list := s.dialog.List
	s.dialog = nil
	if choice != useID || list == nil {
		return
	}
	var sprite ids.ULID
	if list.Selected != noSprite {
		parsed, err := ids.Parse(list.Selected)
		if err != nil {
			ctx.Frame.Status(err.Error())

			return
		}
		sprite = parsed
	}
	if figure, ok := s.current(ctx.Docs); ok && figure.Sprite(s.slot) == sprite {
		return
	}
	figureart.SetSlot(ctx, s.figure, s.slot, sprite, s.gesture(), nil, nil)
}
