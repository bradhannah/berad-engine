package pixelview

import (
	"encoding/json"
	"image"
	"strconv"

	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
)

// What Cut and Copy put on the clipboard and Paste takes from it
// (increment 92): what Select has selected, with where on the sheet it was,
// so that it lands in the same place in another frame or another sprite; or
// with nothing selected the tile in hand as a whole (increment 85).

const (
	// tileClipKind marks the clipboard's text as a whole tile copied here,
	// and pixelClipKind as pixels that were selected.
	tileClipKind  = "berad-engine/tile"
	pixelClipKind = "berad-engine/pixels"
)

// tileClip is a tile on the clipboard.
type tileClip struct {
	Kind string          `json:"kind"`
	Tile json.RawMessage `json:"tile"`
}

// pixelClip is what was selected on the clipboard: its pixels, each at its
// place on the sheet, and the box it was dragged round in, if it was.
type pixelClip struct {
	Kind   string            `json:"kind"`
	Boxed  bool              `json:"boxed"`
	Area   clipArea          `json:"area"`
	Pixels []artplugin.Pixel `json:"pixels"`
}

// clipArea is a box on the sheet, without its right column and bottom row.
type clipArea struct {
	Left   int `json:"left"`
	Top    int `json:"top"`
	Right  int `json:"right"`
	Bottom int `json:"bottom"`
}

// clipOf is what is selected, where it is now.
func clipOf(held *selection) pixelClip {
	step := held.step()
	area := step.area.Add(step.by)
	clip := pixelClip{
		Kind: pixelClipKind, Boxed: held.boxed,
		Area:   clipArea{Left: area.Min.X, Top: area.Min.Y, Right: area.Max.X, Bottom: area.Max.Y},
		Pixels: make([]artplugin.Pixel, 0, len(step.pixels)),
	}
	for _, each := range step.pixels {
		at := each.at.Add(step.by)
		clip.Pixels = append(clip.Pixels, artplugin.Pixel{Col: at.X, Row: at.Y, Color: each.color})
	}

	return clip
}

// held is the clipboard's pixels as Select holds them, moved so far,
// with the box round them: the one they were dragged round in, or for a
// thing the smallest that holds it.
func (c pixelClip) held(moved image.Point) ([]heldPixel, image.Rectangle) {
	pixels := make([]heldPixel, 0, len(c.Pixels))
	area := ui.Zero()
	if c.Boxed {
		area = image.Rect(c.Area.Left, c.Area.Top, c.Area.Right, c.Area.Bottom).Add(moved)
	}
	for _, each := range c.Pixels {
		if each.Color.IsClear() {
			continue
		}
		at := image.Pt(each.Col, each.Row).Add(moved)
		pixels = append(pixels, heldPixel{at: at, color: each.Color})
		area = area.Union(box(at, at))
	}

	return pixels, area
}

// ontoSheet is how far a box moves, by whole tiles, to show on the sheet:
// not at all when any of it does already, so that what is pasted lands
// where it was copied from.
func ontoSheet(area, sheet image.Rectangle, size int) image.Point {
	if area.Overlaps(sheet) {
		return image.Pt(0, 0)
	}

	return image.Pt(-floorDiv(area.Min.X, size)*size, -floorDiv(area.Min.Y, size)*size)
}

// write puts something copied on the clipboard, and reports whether it is
// there.
func (s *State) write(ctx *frame.Context, copied any) bool {
	if ctx.Clipboard == nil {
		return false
	}
	data, err := json.Marshal(copied)
	if err == nil {
		err = ctx.Clipboard.Write(string(data))
	}
	if err != nil {
		ctx.Frame.Refuse("Couldn't copy: " + err.Error())

		return false
	}

	return true
}

// copyIt puts what is selected on the clipboard, or with nothing selected
// the tile in hand.
func (s *State) copyIt(ctx *frame.Context) {
	if s.selected == nil {
		if _, held, ok := s.wholeTile(ctx); ok && s.writeTile(ctx, held) {
			ctx.Frame.Status("Copied " + s.wholeSaid(ctx.Docs) + ". Cmd+V pastes it over the tile in hand, in any sprite.")
		}

		return
	}
	if s.write(ctx, clipOf(s.selected)) {
		ctx.Frame.Status("Copied " + pixels(len(s.selected.step().pixels)) + " of " + s.drawingSaid(ctx.Docs) +
			s.pastesSaid())
	}
}

// pastesSaid says what Paste does with the pixels just cut or copied.
func (s *State) pastesSaid() string {
	return ". Cmd+V pastes " + itOrThem(len(s.selected.step().pixels)) + " in the same place, in any frame or sprite."
}

// writeTile puts a whole tile on the clipboard.
func (s *State) writeTile(ctx *frame.Context, held *art.Tile) bool {
	data, err := held.Encode()
	if err != nil {
		ctx.Frame.Refuse("Couldn't copy: " + err.Error())

		return false
	}

	return s.write(ctx, tileClip{Kind: tileClipKind, Tile: data})
}

// cutIt copies what is selected and takes it off the sheet, or with nothing
// selected copies the tile in hand and clears it, as one step of undo.
func (s *State) cutIt(ctx *frame.Context) {
	if s.selected == nil {
		s.cutTile(ctx)

		return
	}
	held := s.selected
	if held.unsettled() || !s.write(ctx, clipOf(held)) {
		return
	}
	says := "Cut " + pixels(len(held.step().pixels)) + " from " + s.drawingSaid(ctx.Docs)
	from := s.laid(ctx.Docs, held, held.step())
	s.newStep()
	s.paintSelected(ctx, held, s.sheetChanges(ctx.Docs, from, held.under), says)
	ctx.Frame.Status(says + s.pastesSaid())
	s.forget()
}

// cutTile copies the tile in hand and clears it. A tile with nothing
// painted on it is refused, and what is on the clipboard stays.
func (s *State) cutTile(ctx *frame.Context) {
	tileID, held, ok := s.wholeTile(ctx)
	if !ok {
		return
	}
	name := s.wholeSaid(ctx.Docs)
	if held.Empty() {
		ctx.Frame.Refuse("Nothing is painted on " + name + ", so there is nothing to cut.")

		return
	}
	if !s.writeTile(ctx, held) {
		return
	}
	s.repaint(ctx, tileID, held, func(image.Point) (art.ColorRef, error) { return clearColor(), nil },
		repainted{step: "Cut " + name, same: name + " is clear", also: ""})
}

// pasteIt pastes what was cut or copied: pixels that were selected in the
// place they were, still selected, or a whole tile over the tile in hand.
func (s *State) pasteIt(ctx *frame.Context) {
	if ctx.Clipboard == nil {
		return
	}
	text, err := ctx.Clipboard.Read()
	var copied struct {
		Kind string `json:"kind"`
	}
	if err != nil || json.Unmarshal([]byte(text), &copied) != nil {
		copied.Kind = ""
	}
	switch copied.Kind {
	case tileClipKind:
		s.pasteTile(ctx, []byte(text))
	case pixelClipKind:
		s.pastePixels(ctx, []byte(text))
	default:
		ctx.Frame.Refuse("Nothing from the Pixel editor is on the clipboard. Cut or copy there first.")
	}
}

// pastePixels lays the clipboard's pixels over the sheet where they were
// cut or copied, as one step of undo, and leaves them selected, with Select
// in hand to move them. Those copied from another tile of a pattern than
// the sheet shows land at the same place on the tile that it does.
func (s *State) pastePixels(ctx *frame.Context, text []byte) {
	var clip pixelClip
	if err := json.Unmarshal(text, &clip); err != nil {
		ctx.Frame.Refuse("What is on the clipboard cannot be read: " + err.Error())

		return
	}
	if _, _, ok := s.wholeTile(ctx); !ok {
		return
	}
	sheet, read := s.sheetNow(ctx.Docs)
	size, _ := s.tileSize(ctx.Docs)
	_, area := clip.held(image.Pt(0, 0))
	if !read || area.Empty() {
		ctx.Frame.Refuse("Nothing on the clipboard can be pasted here.")

		return
	}
	losing, _ := s.losing(ctx.Docs)
	s.setTool(ctx, ToolSelect)
	s.forget()
	pixels, area := clip.held(ontoSheet(area, sheet.bounds, size))
	s.lay(ctx, sheet, pixels, area, clip.Boxed, after(losing))
}

// wholeSaid names the tile in hand as a whole, with its sprite.
func (s *State) wholeSaid(docs frame.Docs) string {
	return s.inHandName(docs) + " of " + s.spriteName(docs)
}

// pasteTile paints the tile on the clipboard over the tile in hand, as one
// step of undo. A tile of another size is refused.
func (s *State) pasteTile(ctx *frame.Context, text []byte) {
	var copied tileClip
	err := json.Unmarshal(text, &copied)
	var source *art.Tile
	if err == nil {
		source, err = art.DecodeTile(copied.Tile)
	}
	if err != nil {
		ctx.Frame.Refuse("The tile on the clipboard cannot be read: " + err.Error())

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
	losing, _ := s.losing(ctx.Docs)
	s.forget()
	name := s.wholeSaid(ctx.Docs)
	s.repaint(ctx, tileID, held, func(pixel image.Point) (art.ColorRef, error) {
		return source.At(pixel.X, pixel.Y)
	}, repainted{
		step: "Pasted over " + name, same: name + " is already the same as the tile copied", also: after(losing),
	})
}

// flipIt turns what is selected over, or with nothing selected the tile in
// hand.
func (s *State) flipIt(ctx *frame.Context, across bool) {
	if s.selected != nil {
		if !s.selected.unsettled() {
			s.flipSelected(ctx, across)
		}

		return
	}
	s.flipTile(ctx, across)
}
