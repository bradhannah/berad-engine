package pixelview

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// The left panel's buttons under the tools (increment 85) cut, copy, paste
// and turn over what Select has selected (increment 92), or with nothing
// selected the tile in hand as a whole, so a character drawn facing east in
// one sprite becomes, in another, the one facing west. Each of Cut, Paste
// and a flip is one paint of the pixels it changes, so one step of undo,
// and leaves out, and counts, the pixels the sprite's template does not
// allow. The keys on the buttons work while the panel is folded.

// The keys that flip what is selected, or the tile in hand.
const (
	flipAcrossKey = ui.Key("H")
	flipDownKey   = ui.Key("V")
)

// leastButtonH is how low the buttons get in a short window: a key's label
// with its cap still fits.
const leastButtonH = 18

// whole is the left panel's buttons that act on what is selected or on the
// tile in hand as a whole, and where their heading is.
type whole struct {
	heading                              image.Point
	cut, copyIt, paste, across, downward *ui.Button
}

func newWhole() whole {
	made := whole{
		heading: image.Pt(0, 0), cut: ui.NewQuietButton("tile-cut", "Cut"),
		copyIt: ui.NewQuietButton("tile-copy-whole", "Copy"), paste: ui.NewQuietButton("tile-paste", "Paste"),
		across:   ui.NewQuietButton("flip-horizontal", "Flip horizontal"),
		downward: ui.NewQuietButton("flip-vertical", "Flip vertical"),
	}
	made.cut.Key, made.copyIt.Key, made.paste.Key = "Cmd+X", "Cmd+C", "Cmd+V"
	made.across.Key, made.downward.Key = string(flipAcrossKey), string(flipDownKey)

	return made
}

// buttons lists the buttons, top to bottom.
func (w *whole) buttons() []*ui.Button {
	return []*ui.Button{w.cut, w.copyIt, w.paste, w.across, w.downward}
}

// layoutWhole places the buttons one under another, below whatever the left
// panel shows above. In a window too short for them they close up, and then
// are less high, so that all five show above the status bar.
func (s *State) layoutWhole(top int) {
	buttons := s.whole.buttons()
	for _, button := range buttons {
		button.Rect = ui.Zero()
	}
	if s.fold.Folded {
		return
	}
	top += panelGap
	s.whole.heading = image.Pt(ui.Inset, top+ui.Gap)
	top += headingSpace
	room := s.size.Y - frame.StatusHeight - top
	each := max(leastButtonH, min(ui.ButtonH+ui.Gap, room/len(buttons)))
	for _, button := range buttons {
		button.Rect = image.Rect(ui.Inset, top, s.panelFull()-ui.Inset, top+min(ui.ButtonH, each))
		top += each
	}
}

// updateWhole handles the buttons.
func (s *State) updateWhole(input *ui.Input, ctx *frame.Context) {
	switch {
	case s.whole.cut.Update(input):
		s.cutIt(ctx)
	case s.whole.copyIt.Update(input):
		s.copyIt(ctx)
	case s.whole.paste.Update(input):
		s.pasteIt(ctx)
	case s.whole.across.Update(input):
		s.flipIt(ctx, true)
	case s.whole.downward.Update(input):
		s.flipIt(ctx, false)
	}
}

// wholeKeys handles the buttons' keys. None does anything while what is
// selected is being dragged, or a box dragged out.
func (s *State) wholeKeys(input *ui.Input, ctx *frame.Context) {
	if s.pointer.doing != pointingNothing {
		return
	}
	switch {
	case input.Consume(ui.KeyX, ui.Cmd()):
		s.cutIt(ctx)
	case input.Consume(ui.KeyC, ui.Cmd()):
		s.copyIt(ctx)
	case input.Consume(ui.KeyV, ui.Cmd()):
		s.pasteIt(ctx)
	case input.Consume(flipAcrossKey, ui.Plain()):
		s.flipIt(ctx, true)
	case input.Consume(flipDownKey, ui.Plain()):
		s.flipIt(ctx, false)
	}
}

// drawWhole draws the heading and the buttons.
func (s *State) drawWhole(screen *ebiten.Image) {
	if s.whole.copyIt.Rect.Empty() {
		return
	}
	heading := "THE TILE IN HAND"
	if s.selected != nil {
		heading = "WHAT IS SELECTED"
	}
	s.theme.Heading(screen, heading, s.whole.heading.X, s.whole.heading.Y)
	for _, button := range s.whole.buttons() {
		button.Draw(screen, s.theme)
	}
}

// inHandName names the tile in hand as its sprite's strip does: a wall's
// or a ground's piece, or "Tile 2"; and which of its frames is in hand,
// for a tile of several.
func (s *State) inHandName(docs frame.Docs) string {
	sprite, ok := s.spriteNow(docs)
	if !ok {
		return "the tile"
	}
	index := min(s.current, len(sprite.More))
	name := s.tileNames(docs, sprite.Tiles()[index:index+1])[0]
	if sprite.Pieced() {
		name = pieceName(s.strip.piece)
	}

	return name + s.frameSaid(sprite, index)
}

// wholeTile returns the tile in hand, to cut, copy, paste over or flip, or
// refuses: a piece put together from the others has no tile of its own.
func (s *State) wholeTile(ctx *frame.Context) (ids.ULID, *art.Tile, bool) {
	if s.putTogether(ctx.Docs) {
		ctx.Frame.Refuse("This piece is put together from the others, with no tile of its own. Draw it by hand first.")

		return ids.ULID{}, nil, false
	}
	tileID, ok := s.tileID(ctx.Docs)
	if !ok {
		return ids.ULID{}, nil, false
	}
	held := s.tileOf(ctx.Docs, tileID)
	if held == nil {
		ctx.Frame.Refuse("The tile has not arrived yet")

		return ids.ULID{}, nil, false
	}

	return tileID, held, true
}

// flipTile turns the tile in hand over, left to right or top to bottom,
// as one step of undo.
func (s *State) flipTile(ctx *frame.Context, across bool) {
	tileID, held, ok := s.wholeTile(ctx)
	if !ok {
		return
	}
	last := held.Size() - 1
	name, way := s.wholeSaid(ctx.Docs), "top to bottom"
	if across {
		way = "left to right"
	}
	s.repaint(ctx, tileID, held, func(pixel image.Point) (art.ColorRef, error) {
		if across {
			return held.At(last-pixel.X, pixel.Y)
		}

		return held.At(pixel.X, last-pixel.Y)
	}, repainted{step: "Flipped " + name + " " + way, same: name + " is the same flipped " + way, also: ""})
}

// repainted is what is said of a tile painted as a whole: the step, as
// History lists it too; a tile that is already so; and what the status bar
// adds to either.
type repainted struct{ step, same, also string }

// repaint paints a tile so that each of its pixels is what wanted gives,
// as one paint and one step of undo, and says so. A pixel the sprite's template does not allow is
// left as it is, and counted, unless it is to be cleared.
func (s *State) repaint(
	ctx *frame.Context, tileID ids.ULID, held *art.Tile, wanted func(image.Point) (art.ColorRef, error),
	says repainted,
) {
	size := held.Size()
	limits := s.barrier(ctx.Docs, size)
	limits.erasing = false
	var painted []artplugin.Pixel
	skipped := 0
	for row := range size {
		for col := range size {
			pixel := image.Pt(col, row)
			now, nowErr := held.At(col, row)
			next, nextErr := wanted(pixel)
			switch {
			case nowErr != nil || nextErr != nil || now == next:
			case !next.IsClear() && limits.blocks(pixel):
				skipped++
			default:
				painted = append(painted, artplugin.Pixel{Col: col, Row: row, Color: next})
			}
		}
	}
	if len(painted) == 0 && skipped == 0 {
		ctx.Frame.Status(says.same + says.also)

		return
	}
	s.newStep()
	if len(painted) == 0 {
		s.skipped(ctx, skipped)

		return
	}
	s.commandSaying(ctx, tileID, artplugin.PaintEdit, s.gesture(), says.step, artplugin.PaintArgs{Pixels: painted},
		func() {
			ctx.Frame.Status(says.step + says.also)
			s.skipped(ctx, skipped)
		})
}
