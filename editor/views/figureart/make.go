package figureart

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// spriteView is the Pixel editor's view name, which draws a slot's sprite.
const spriteView = "sprite"

// firstTile is the name of the tile a new sprite is made with.
const firstTile = "Tile 1"

// Command sends an edit as part of a gesture, saying in the status bar why
// it was refused and then running failed.
func Command(
	ctx *frame.Context, document ids.ULID, edit, gesture string, args any, done func(protocol.Result), failed func(),
) {
	data, err := json.Marshal(args)
	if err != nil {
		ctx.Frame.Status(err.Error())

		return
	}
	command := protocol.Command{Document: document, Edit: edit, Gesture: gesture, Args: data, Says: ""}
	ctx.Requests.Command(command, func(result protocol.Result, err error) {
		if err != nil {
			ctx.Frame.Report("")(result, err)
			if failed != nil {
				failed()
			}

			return
		}
		if done != nil {
			done(result)
		}
	})
}

// SetSlot puts a sprite in a slot of a figure, or with a zero sprite
// empties it, and says so in the status bar; then runs once it is done,
// and failed when it is refused.
func SetSlot(
	ctx *frame.Context, figure ids.ULID, slot art.Slot, sprite ids.ULID, gesture string, then, failed func(),
) {
	args := artplugin.SlotArgs{Slot: slot.String(), Sprite: sprite}
	Command(ctx, figure, artplugin.SlotEdit, gesture, args, func(protocol.Result) {
		said := artplugin.SlotLabel(slot) + " is empty again"
		if !sprite.IsZero() {
			said = artplugin.SlotLabel(slot) + " holds “" + Name(ctx.Docs, sprite, "a sprite") + "”"
		}
		ctx.Frame.Status(said)
		if then != nil {
			then()
		}
	}, failed)
}

// NewSpriteName is the name a sprite made new for a slot of a figure is
// given: the figure's name, the action and the facing, as "Hero walk
// west", numbered from 2 when a sprite already has that name.
func NewSpriteName(docs frame.Docs, figure ids.ULID, slot art.Slot) string {
	base := artplugin.SlotSpriteName(Name(docs, figure, "Figure"), slot)
	taken := map[string]bool{}
	if index, ok := IndexOf(docs); ok {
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

// MakeSprite makes a sprite of one empty tile, named for a slot of a
// figure, puts it in the slot and opens it in the Pixel editor, all as the
// one undo step the gesture names. What was made is deleted again when a
// later part is refused, so nothing is left half made.
func MakeSprite(ctx *frame.Context, figure ids.ULID, slot art.Slot, gesture string) {
	named := NewSpriteName(ctx.Docs, figure, slot)
	tile, err := art.NewTile(TileSize(ctx.Docs))
	if err != nil {
		ctx.Frame.Status(err.Error())

		return
	}
	data, err := tile.Encode()
	if err != nil {
		ctx.Frame.Status(err.Error())

		return
	}
	made := making{figure: figure, slot: slot, named: named, gesture: gesture}
	Command(ctx, project.IndexID(), project.CreateEdit, gesture, newDocument(art.TileFormatName, firstTile, data),
		func(result protocol.Result) { made.addSprite(ctx, result.Created) }, nil)
}

// making is a sprite being made for a slot of a figure.
type making struct {
	figure  ids.ULID
	slot    art.Slot
	named   string
	gesture string
}

// remove deletes a document made earlier in the gesture, when a later part
// of it is refused.
func (m making) remove(ctx *frame.Context, document ids.ULID) {
	deletion := newDocument("", "", nil)
	deletion.ID = document
	Command(ctx, project.IndexID(), project.DeleteEdit, m.gesture, deletion, nil, nil)
}

// addSprite makes the sprite that shows the new tile and puts it in the
// slot. When the sprite or the slot is refused, what was made is deleted
// again.
func (m making) addSprite(ctx *frame.Context, tileID ids.ULID) {
	data, err := art.OneTile(tileID, ids.ULID{}).Encode()
	if err != nil {
		ctx.Frame.Status(err.Error())
		m.remove(ctx, tileID)

		return
	}
	Command(ctx, project.IndexID(), project.CreateEdit, m.gesture, newDocument(art.SpriteFormatName, m.named, data),
		func(result protocol.Result) {
			sprite := result.Created
			SetSlot(ctx, m.figure, m.slot, sprite, m.gesture, func() {
				ctx.Frame.Status("Made “" + m.named + "” for " + artplugin.SlotLabel(m.slot))
				ctx.Requests.Open(spriteView, sprite, false)
			}, func() {
				m.remove(ctx, sprite)
				m.remove(ctx, tileID)
			})
		}, func() { m.remove(ctx, tileID) })
}
