package figureview

import (
	"encoding/json"
	"image"
	"strconv"
	"strings"
	"time"

	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/ui"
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

// firstTile is the name of the tile a new sprite is made with, as the
// Project window names it.
const firstTile = "Tile 1"

// openChoose asks which sprite the slot in hand holds: No sprite first,
// which empties it, then the project's sprites.
func (s *State) openChoose(docs frame.Docs, figure art.Figure) {
	selected := noSprite
	if current := figure.Sprite(s.slot); !current.IsZero() {
		selected = current.String()
	}
	list := ui.NewList(spriteList, selected)
	list.Rows = append(list.Rows, ui.NewRow(noSprite, "No sprite"))
	if index, ok := indexOf(docs); ok {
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
	s.setSlot(ctx, s.slot, sprite, s.gesture(), nil, nil)
}

// newSpriteName is the name New sprite here gives the sprite it makes for
// a slot: the figure's name, the action and the facing, as "Hero walk
// west", numbered from 2 when a sprite already has that name.
func (s *State) newSpriteName(docs frame.Docs, slot art.Slot) string {
	base := artplugin.SlotSpriteName(name(docs, s.figure, "Figure"), slot)
	taken := map[string]bool{}
	if index, ok := indexOf(docs); ok {
		for _, entry := range index.OfFormat(art.SpriteFormatName) {
			taken[strings.ToLower(entry.Name)] = true
		}
	}
	candidate := base
	for number := 2; taken[strings.ToLower(candidate)]; number++ {
		candidate = base + " " + strconv.Itoa(number)
	}

	return candidate
}

// newDocument returns the arguments that create a document; the
// orchestrator assigns its ID and version.
func newDocument(format, named string, data json.RawMessage) project.DocumentArgs {
	return project.DocumentArgs{
		ID: ids.ULID{}, Format: format, Name: named, Version: 0, Revision: 0, Scope: ids.ULID{}, Folder: "", Tags: nil,
		Kind: "", Data: data, Layout: nil, Changed: time.Time{},
	}
}

// newSpriteHere makes a sprite of one empty tile, named for the slot in
// hand, puts it in the slot and opens it in the Pixel editor, all as one
// undo step.
func (s *State) newSpriteHere(ctx *frame.Context) {
	slot, named := s.slot, s.newSpriteName(ctx.Docs, s.slot)
	tile, err := art.NewTile(tileSize(ctx.Docs))
	if err != nil {
		ctx.Frame.Status(err.Error())

		return
	}
	data, err := tile.Encode()
	if err != nil {
		ctx.Frame.Status(err.Error())

		return
	}
	gesture := s.gesture()
	s.command(ctx, project.IndexID(), project.CreateEdit, gesture, newDocument(art.TileFormatName, firstTile, data),
		func(result protocol.Result) { s.addSprite(ctx, slot, named, gesture, result.Created) }, nil)
}

// remove deletes a document made earlier in a gesture, when a later part
// of the gesture is refused, so nothing is left half made.
func (s *State) remove(ctx *frame.Context, gesture string, document ids.ULID) {
	deletion := newDocument("", "", nil)
	deletion.ID = document
	s.command(ctx, project.IndexID(), project.DeleteEdit, gesture, deletion, nil, nil)
}

// addSprite makes the sprite that shows a new tile and puts it in a slot.
// When the sprite or the slot is refused, what was made is deleted again.
func (s *State) addSprite(ctx *frame.Context, slot art.Slot, named, gesture string, tileID ids.ULID) {
	data, err := art.OneTile(tileID, ids.ULID{}).Encode()
	if err != nil {
		ctx.Frame.Status(err.Error())
		s.remove(ctx, gesture, tileID)

		return
	}
	s.command(ctx, project.IndexID(), project.CreateEdit, gesture, newDocument(art.SpriteFormatName, named, data),
		func(result protocol.Result) {
			sprite := result.Created
			s.setSlot(ctx, slot, sprite, gesture, func() {
				ctx.Frame.Status("Made “" + named + "” for " + artplugin.SlotLabel(slot))
				ctx.Requests.Open(spriteView, sprite, false)
			}, func() {
				s.remove(ctx, gesture, sprite)
				s.remove(ctx, gesture, tileID)
			})
		}, func() { s.remove(ctx, gesture, tileID) })
}
