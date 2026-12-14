// Package figureart is what the Figure editor and the Pixel editor share of
// a figure (increments 86 and 87): the pictures of the sprites in its
// slots, what each slot holds and shows, how an empty slot and a picture
// turned over are drawn, and the making of a new sprite for a slot.
package figureart

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/client"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/ui/pen"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/editor/views/tileart"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// SlotArt is the pictures of the sprites in a figure's slots: the first
// tile of each, which is what a character shows. Each picture is kept
// until its tile or a palette changes, so a stroke made in the Pixel editor
// shows wherever the figure does as it is drawn.
type SlotArt struct {
	pictures map[ids.ULID]*tileart.Picture
	// held is this frame's sprites that can show: those loaded, with every
	// tile loaded and of the project's tile size, as the Map and a game
	// hold them.
	held map[ids.ULID]art.Sprite
	// turns remembers the order each tile's sequences show in (increment
	// 91).
	turns *art.Turns
}

// New returns the pictures of no figure yet.
func New() *SlotArt {
	return &SlotArt{pictures: map[ids.ULID]*tileart.Picture{}, held: map[ids.ULID]art.Sprite{}, turns: art.NewTurns()}
}

// Refresh redraws the pictures whose tile or palette changed, for the
// sprites in a figure's slots, and frees those no slot shows any more. It
// runs before anything is drawn, since a document is viewed one at a time.
func (a *SlotArt) Refresh(docs frame.Docs, figure art.Figure, tileSize int) {
	clear(a.held)
	used := map[ids.ULID]bool{}
	for _, spriteID := range figure.Sprites() {
		sprite, ok := SpriteOf(docs, spriteID)
		if !ok {
			continue
		}
		whole := true
		for _, tileID := range sprite.Held() {
			used[tileID] = true
			picture, made := a.pictures[tileID]
			if !made {
				picture = tileart.NewPicture()
				a.pictures[tileID] = picture
			}
			whole = picture.Refresh(docs, tileID) && picture.Size() == tileSize && whole
		}
		if whole {
			a.held[spriteID] = sprite
		}
	}
	for tileID, picture := range a.pictures {
		if !used[tileID] {
			picture.Deallocate()
			delete(a.pictures, tileID)
		}
	}
}

// Undrawn reports a sprite in a slot that shows nothing: one not held this
// frame, or one whose first tile has nothing painted on it. Such a slot
// counts as empty, as it does in a game.
func (a *SlotArt) Undrawn(sprite ids.ULID) bool {
	held, ok := a.held[sprite]

	return !ok || a.pictures[held.Tile].Blank()
}

// Picture returns the picture a held sprite shows, its first tile.
func (a *SlotArt) Picture(sprite ids.ULID) (*ebiten.Image, bool) {
	held, ok := a.held[sprite]
	if !ok {
		return nil, false
	}

	return a.pictures[held.Tile].Image(), true
}

// PictureAt returns the picture a held sprite shows once a character has
// shown it since a tick: the frame of its first tile that the frames'
// lengths give then (increment 90), in the sequence that shows then
// (increment 91).
func (a *SlotArt) PictureAt(sprite ids.ULID, since art.Since) (*ebiten.Image, bool) {
	held, ok := a.held[sprite]
	if !ok {
		return nil, false
	}

	return a.pictures[a.turns.DrawingAt(held, 0, a.turns.Reads(held, 0, since))].Image(), true
}

// FrameAt is which frame of its first tile a held sprite shows once a
// character has shown it since a tick, counted from zero.
func (a *SlotArt) FrameAt(sprite ids.ULID, since art.Since) int {
	held := a.held[sprite]

	return a.turns.FrameAt(held, 0, a.turns.Reads(held, 0, since))
}

// Holding is what one slot holds and what it shows.
type Holding struct {
	Slot art.Slot
	// Sprite is the slot's own sprite, zero for an empty slot; Tiles is
	// how many tiles that sprite holds, and Drawn whether it has
	// something painted on it.
	Sprite ids.ULID
	Tiles  int
	Drawn  bool
	// Shown is what a character shows in the slot, and Shows whether
	// that is anything at all.
	Shown art.Shown
	Shows bool
}

// HoldingOf says what a slot holds and what it shows.
func (a *SlotArt) HoldingOf(figure art.Figure, slot art.Slot) Holding {
	sprite := figure.Sprite(slot)
	shown, shows := figure.Shows(slot, a.Undrawn)

	return Holding{
		Slot: slot, Sprite: sprite, Tiles: len(a.held[sprite].Tiles()), Drawn: !sprite.IsZero() && !a.Undrawn(sprite),
		Shown: shown, Shows: shows,
	}
}

// Borrowed says what a slot that shows another's sprite shows, in the
// words of the board: the facing alone when the action is the slot's own,
// as "Facing east, flipped", and otherwise the whole slot, as "Stand ·
// Facing north".
func Borrowed(slot art.Slot, shown art.Shown) string {
	words := artplugin.SlotLabel(shown.From)
	if shown.From.Action == slot.Action {
		words = artplugin.FacingLabel(shown.From.Facing)
	}
	if shown.Flipped {
		words += ", flipped"
	}

	return words
}

// BorrowedWhole names the slot whose sprite is shown in full, as "Walk ·
// Facing east, flipped".
func BorrowedWhole(shown art.Shown) string {
	if shown.Flipped {
		return artplugin.SlotLabel(shown.From) + ", flipped"
	}

	return artplugin.SlotLabel(shown.From)
}

// Drawing sizes, in screen pixels.
const (
	// paleAlpha is how strongly a picture a slot borrows is drawn, of
	// 255: pale enough to read as not the slot's own.
	paleAlpha = 0x70
	// opaque is a colour's whole alpha.
	opaque = 0xff
	// dashLength is a dash of an empty slot's outline, and dashStep the
	// dash with the gap after it.
	dashLength = 4
	dashStep   = 7
	// FlipMark is how long the mark of a picture turned over is, and
	// FlipHead its arrowheads.
	FlipMark = 12
	FlipHead = 3
)

// DrawPicture draws a tile's picture in the middle of a box at the largest
// whole number of screen pixels to each of its own that fits, so every
// pixel of the art is the same size; flipped turns it over left to right,
// and pale draws it faint. A picture larger than the box is made smaller
// to fit.
func DrawPicture(screen, picture *ebiten.Image, box image.Rectangle, flipped, pale bool) {
	if picture == nil {
		return
	}
	area := pen.PixelRect(box)
	side := max(picture.Bounds().Dx(), picture.Bounds().Dy(), 1)
	room := min(area.Dx(), area.Dy())
	scale := float64(room) / float64(side)
	var place ebiten.DrawImageOptions
	if scale >= 1 {
		scale = float64(room / side)
	} else {
		place.Filter = ebiten.FilterLinear
	}
	width, height := float64(picture.Bounds().Dx())*scale, float64(picture.Bounds().Dy())*scale
	left := float64(area.Min.X) + float64(int(float64(area.Dx())-width)/ui.Half)
	top := float64(area.Min.Y) + float64(int(float64(area.Dy())-height)/ui.Half)
	if flipped {
		place.GeoM.Scale(-scale, scale)
		place.GeoM.Translate(left+width, top)
	} else {
		place.GeoM.Scale(scale, scale)
		place.GeoM.Translate(left, top)
	}
	if pale {
		place.ColorScale.ScaleAlpha(float32(paleAlpha) / opaque)
	}
	screen.DrawImage(picture, &place)
}

// DrawDashed draws an empty slot's outline: dashes along each side of a
// rectangle.
func DrawDashed(screen *ebiten.Image, rect image.Rectangle, ink color.Color) {
	for across := rect.Min.X + dashLength; across < rect.Max.X-dashLength; across += dashStep {
		end := min(across+dashLength, rect.Max.X-dashLength)
		ui.Line(screen, image.Pt(across, rect.Min.Y), image.Pt(end, rect.Min.Y), ui.Hairline, ink)
		ui.Line(screen, image.Pt(across, rect.Max.Y-1), image.Pt(end, rect.Max.Y-1), ui.Hairline, ink)
	}
	for down := rect.Min.Y + dashLength; down < rect.Max.Y-dashLength; down += dashStep {
		end := min(down+dashLength, rect.Max.Y-dashLength)
		ui.Line(screen, image.Pt(rect.Min.X, down), image.Pt(rect.Min.X, end), ui.Hairline, ink)
		ui.Line(screen, image.Pt(rect.Max.X-1, down), image.Pt(rect.Max.X-1, end), ui.Hairline, ink)
	}
}

// DrawFlipMark draws the mark of a picture turned over left to right: a
// line with an arrowhead at each end, from its left end.
func DrawFlipMark(screen *ebiten.Image, from image.Point, ink color.Color) {
	to := from.Add(image.Pt(FlipMark, 0))
	ui.Line(screen, from, to, ui.Hairline, ink)
	for _, head := range []struct {
		tip  image.Point
		back int
	}{{from, FlipHead}, {to, -FlipHead}} {
		ui.Line(screen, head.tip, head.tip.Add(image.Pt(head.back, -FlipHead)), ui.Hairline, ink)
		ui.Line(screen, head.tip, head.tip.Add(image.Pt(head.back, FlipHead)), ui.Hairline, ink)
	}
}

// SpriteOf returns a sprite, once it is loaded.
func SpriteOf(docs frame.Docs, sprite ids.ULID) (art.Sprite, bool) {
	var held art.Sprite
	docs.View(sprite, func(document client.Document) {
		if spriteDoc, ok := document.Model.(*artplugin.SpriteDocument); ok {
			held = spriteDoc.Sprite
		}
	})

	return held, !held.Tile.IsZero()
}

// FigureOf returns a figure, once it is loaded.
func FigureOf(docs frame.Docs, figure ids.ULID) (art.Figure, bool) {
	found, loaded := art.NewFigure(), false
	docs.View(figure, func(document client.Document) {
		if figureDoc, ok := document.Model.(*artplugin.FigureDocument); ok {
			found, loaded = figureDoc.Figure, true
		}
	})

	return found, loaded
}

// TileSize returns the project's tile size, or the default until the art
// settings load.
func TileSize(docs frame.Docs) int {
	size := art.DefaultTileSize
	docs.View(art.SettingsID(), func(document client.Document) {
		if settings, ok := document.Model.(*artplugin.SettingsDocument); ok {
			size = settings.Settings.TileSize
		}
	})

	return size
}

// IndexOf returns the project index, once it is loaded.
func IndexOf(docs frame.Docs) (*project.Index, bool) {
	var index *project.Index
	docs.View(project.IndexID(), func(document client.Document) {
		if found, ok := document.Model.(*project.Index); ok {
			index = found
		}
	})

	return index, index != nil
}

// Listed reports whether the project lists a document: one that was
// deleted is listed no more, though a slot may still name it.
func Listed(docs frame.Docs, document ids.ULID) bool {
	index, ok := IndexOf(docs)
	if !ok {
		return false
	}
	_, found := index.Entry(document)

	return found
}

// Name names a document from the project index.
func Name(docs frame.Docs, document ids.ULID, fallback string) string {
	if index, ok := IndexOf(docs); ok {
		return index.Name(document, fallback)
	}

	return fallback
}
