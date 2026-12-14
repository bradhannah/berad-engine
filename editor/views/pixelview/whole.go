package pixelview

import (
	"encoding/json"
	"image"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"

	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// The tile in hand as a whole (increment 85): copied, pasted over and
// flipped, so a character drawn facing east in one sprite becomes, in
// another, the one facing west. Copy puts the tile in hand on the
// clipboard; Paste paints what was copied over the tile in hand, in this
// sprite or another; and a flip turns the tile in hand over, left to right
// or top to bottom. Each
// of Paste and a flip is one paint of the pixels it changes, so one step
// of undo, and leaves out, and counts, the pixels the sprite's template
// does not allow. The buttons are in the left panel under the tools; the
// keys work while it is folded.

const (
	// tileClipKind marks the clipboard's text as a tile copied here.
	tileClipKind = "berad-engine/tile"
	// The keys that flip the tile in hand.
	flipAcrossKey = ui.Key("H")
	flipDownKey   = ui.Key("V")
)

// tileClip is a tile on the clipboard.
type tileClip struct {
	Kind string          `json:"kind"`
	Tile json.RawMessage `json:"tile"`
}

// whole is the left panel's buttons that act on the tile in hand as a
// whole, and where their heading is.
type whole struct {
	heading                         image.Point
	copyIt, paste, across, downward *ui.Button
}

func newWhole() whole {
	across := ui.NewQuietButton("flip-horizontal", "Flip horizontal")
	downward := ui.NewQuietButton("flip-vertical", "Flip vertical")
	across.Key, downward.Key = string(flipAcrossKey), string(flipDownKey)

	return whole{
		heading: image.Pt(0, 0), copyIt: ui.NewQuietButton("tile-copy-whole", "Copy"),
		paste: ui.NewQuietButton("tile-paste", "Paste"), across: across, downward: downward,
	}
}

// buttons lists the buttons, for input scripts.
func (w *whole) buttons() []*ui.Button {
	return []*ui.Button{w.copyIt, w.paste, w.across, w.downward}
}

// layoutWhole places Copy and Paste side by side and the two flips under
// them, below whatever the left panel shows above.
func (s *State) layoutWhole(top int) {
	for _, button := range s.whole.buttons() {
		button.Rect = ui.Zero()
	}
	if s.fold.Folded {
		return
	}
	top += panelGap
	s.whole.heading = image.Pt(ui.Inset, top+ui.Gap)
	top += headingSpace
	left, right := ui.Inset, s.panelFull()-ui.Inset
	middle := (left + right) / ui.Half
	s.whole.copyIt.Rect = image.Rect(left, top, middle-ui.Gap/ui.Half, top+ui.ButtonH)
	s.whole.paste.Rect = image.Rect(middle+ui.Gap/ui.Half, top, right, top+ui.ButtonH)
	top += ui.ButtonH + ui.Gap
	s.whole.across.Rect = image.Rect(left, top, right, top+ui.ButtonH)
	top += ui.ButtonH + ui.Gap
	s.whole.downward.Rect = image.Rect(left, top, right, top+ui.ButtonH)
}

// updateWhole handles the buttons that copy, paste over and flip the tile
// in hand.
func (s *State) updateWhole(input *ui.Input, ctx *frame.Context) {
	switch {
	case s.whole.copyIt.Update(input):
		s.copyTile(ctx)
	case s.whole.paste.Update(input):
		s.pasteTile(ctx)
	case s.whole.across.Update(input):
		s.flipTile(ctx, true)
	case s.whole.downward.Update(input):
		s.flipTile(ctx, false)
	}
}

// wholeKeys handles Cmd+C and Cmd+V, which copy the tile in hand and paste
// over it, and the two keys that flip it.
func (s *State) wholeKeys(input *ui.Input, ctx *frame.Context) {
	switch {
	case input.Consume(ui.KeyC, ui.Cmd()):
		s.copyTile(ctx)
	case input.Consume(ui.KeyV, ui.Cmd()):
		s.pasteTile(ctx)
	case input.Consume(flipAcrossKey, ui.Plain()):
		s.flipTile(ctx, true)
	case input.Consume(flipDownKey, ui.Plain()):
		s.flipTile(ctx, false)
	}
}

// drawWhole draws the heading and the buttons.
func (s *State) drawWhole(screen *ebiten.Image) {
	if s.whole.copyIt.Rect.Empty() {
		return
	}
	s.theme.Heading(screen, "THE TILE IN HAND", s.whole.heading.X, s.whole.heading.Y)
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
	if len(sprite.Frames(index)) > 1 {
		name += ", frame " + strconv.Itoa(s.frameOf(sprite, index)+1)
	}

	return name
}

// wholeTile returns the tile in hand, to copy, paste over or flip, or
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

// copyTile puts the tile in hand on the clipboard.
func (s *State) copyTile(ctx *frame.Context) {
	_, held, ok := s.wholeTile(ctx)
	if !ok || ctx.Clipboard == nil {
		return
	}
	data, err := held.Encode()
	if err == nil {
		data, err = json.Marshal(tileClip{Kind: tileClipKind, Tile: data})
	}
	if err == nil {
		err = ctx.Clipboard.Write(string(data))
	}
	if err != nil {
		ctx.Frame.Status("Couldn't copy: " + err.Error())

		return
	}
	ctx.Frame.Status("Copied " + s.inHandName(ctx.Docs) + " of " + s.spriteName(ctx.Docs) +
		". Cmd+V pastes it over the tile in hand, in any sprite.")
}

// copied reads the tile on the clipboard, or refuses: nothing copied here
// is on it.
func (s *State) copied(ctx *frame.Context) (*art.Tile, bool) {
	if ctx.Clipboard == nil {
		return nil, false
	}
	text, err := ctx.Clipboard.Read()
	var held tileClip
	if err != nil || json.Unmarshal([]byte(text), &held) != nil || held.Kind != tileClipKind {
		ctx.Frame.Refuse("No tile is on the clipboard. Copy one in the Pixel editor first.")

		return nil, false
	}
	tile, err := art.DecodeTile(held.Tile)
	if err != nil {
		ctx.Frame.Refuse("The tile on the clipboard cannot be read: " + err.Error())

		return nil, false
	}

	return tile, true
}

// pasteTile paints the tile on the clipboard over the tile in hand, as one
// step of undo. A tile of another size is refused.
func (s *State) pasteTile(ctx *frame.Context) {
	source, ok := s.copied(ctx)
	if !ok {
		return
	}
	tileID, held, ok := s.wholeTile(ctx)
	if !ok {
		return
	}
	if source.Size() != held.Size() {
		ctx.Frame.Refuse("The tile copied is " + strconv.Itoa(source.Size()) + " pixels square and this one is " +
			strconv.Itoa(held.Size()) + ": nothing was pasted.")

		return
	}
	name := s.inHandName(ctx.Docs) + " of " + s.spriteName(ctx.Docs)
	s.repaint(ctx, tileID, held, func(pixel image.Point) (art.ColorRef, error) {
		return source.At(pixel.X, pixel.Y)
	}, "Pasted over "+name, name+" is already the same as the tile copied")
}

// flipTile turns the tile in hand over, left to right or top to bottom,
// as one step of undo.
func (s *State) flipTile(ctx *frame.Context, across bool) {
	tileID, held, ok := s.wholeTile(ctx)
	if !ok {
		return
	}
	last := held.Size() - 1
	name, way := s.inHandName(ctx.Docs)+" of "+s.spriteName(ctx.Docs), "top to bottom"
	if across {
		way = "left to right"
	}
	s.repaint(ctx, tileID, held, func(pixel image.Point) (art.ColorRef, error) {
		if across {
			return held.At(last-pixel.X, pixel.Y)
		}

		return held.At(pixel.X, last-pixel.Y)
	}, "Flipped "+name+" "+way, name+" is the same flipped "+way)
}

// repaint paints a tile so that each of its pixels is what wanted gives,
// as one paint and one step of undo, and says so; unchanged says it of a
// tile that is already so. A pixel the sprite's template does not allow is
// left as it is, and counted, unless it is to be cleared.
func (s *State) repaint(
	ctx *frame.Context, tileID ids.ULID, held *art.Tile, wanted func(image.Point) (art.ColorRef, error),
	says, unchanged string,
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
		ctx.Frame.Status(unchanged)

		return
	}
	s.stroke = stroke{active: false, count: s.stroke.count + 1, last: image.Pt(0, 0), skipped: 0, pixels: 0}
	if len(painted) == 0 {
		s.skipped(ctx, skipped)

		return
	}
	s.commandSaying(ctx, tileID, artplugin.PaintEdit, s.gesture(), says, artplugin.PaintArgs{Pixels: painted},
		func() {
			ctx.Frame.Status(says)
			s.skipped(ctx, skipped)
		})
}
