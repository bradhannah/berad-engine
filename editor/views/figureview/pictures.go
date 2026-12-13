package figureview

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/ui/pen"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/editor/views/tileart"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// slotArt is the pictures of the sprites in a figure's slots: the first
// tile of each, which is what a character shows. Each picture is kept
// until its tile or a palette changes, so a stroke made in the Pixel editor
// shows here as it is drawn.
type slotArt struct {
	pictures map[ids.ULID]*tileart.Picture
	// held is this frame's sprites that can show: those loaded, with every
	// tile loaded and of the project's tile size, as the Map and a game
	// hold them.
	held map[ids.ULID]art.Sprite
}

func newSlotArt() *slotArt {
	return &slotArt{pictures: map[ids.ULID]*tileart.Picture{}, held: map[ids.ULID]art.Sprite{}}
}

// refresh redraws the pictures whose tile or palette changed, for the
// sprites in a figure's slots, and frees those no slot shows any more. It
// runs before anything is drawn, since a document is viewed one at a time.
func (a *slotArt) refresh(docs frame.Docs, figure art.Figure, tileSize int) {
	clear(a.held)
	used := map[ids.ULID]bool{}
	for _, spriteID := range figure.Sprites() {
		sprite, ok := spriteOf(docs, spriteID)
		if !ok {
			continue
		}
		whole := true
		for _, tileID := range sprite.Tiles() {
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

// undrawn reports a sprite in a slot that shows nothing: one not held this
// frame, or one whose first tile has nothing painted on it. Such a slot
// counts as empty, as it does in a game.
func (a *slotArt) undrawn(sprite ids.ULID) bool {
	held, ok := a.held[sprite]

	return !ok || a.pictures[held.Tile].Blank()
}

// picture returns the picture a held sprite shows, its first tile.
func (a *slotArt) picture(sprite ids.ULID) (*ebiten.Image, bool) {
	held, ok := a.held[sprite]
	if !ok {
		return nil, false
	}

	return a.pictures[held.Tile].Image(), true
}

// holding is what one slot holds and what it shows.
type holding struct {
	slot art.Slot
	// sprite is the slot's own sprite, zero for an empty slot; tiles is
	// how many tiles that sprite holds, and drawn whether it has
	// something painted on it.
	sprite ids.ULID
	tiles  int
	drawn  bool
	// shown is what a character shows in the slot, and shows whether
	// that is anything at all.
	shown art.Shown
	shows bool
}

// holdingOf says what a slot holds and what it shows.
func (a *slotArt) holdingOf(figure art.Figure, slot art.Slot) holding {
	sprite := figure.Sprite(slot)
	shown, shows := figure.Shows(slot, a.undrawn)

	return holding{
		slot: slot, sprite: sprite, tiles: len(a.held[sprite].Tiles()), drawn: !sprite.IsZero() && !a.undrawn(sprite),
		shown: shown, shows: shows,
	}
}

// borrowed says what a slot that shows another's sprite shows, in the
// words of the board: the facing alone when the action is the slot's own,
// as "Facing east, flipped", and otherwise the whole slot, as "Stand ·
// Facing north".
func borrowed(slot art.Slot, shown art.Shown) string {
	words := artplugin.SlotLabel(shown.From)
	if shown.From.Action == slot.Action {
		words = artplugin.FacingLabel(shown.From.Facing)
	}
	if shown.Flipped {
		words += ", flipped"
	}

	return words
}

// borrowedWhole names the slot whose sprite is shown in full, as "Walk ·
// Facing east, flipped".
func borrowedWhole(shown art.Shown) string {
	if shown.Flipped {
		return artplugin.SlotLabel(shown.From) + ", flipped"
	}

	return artplugin.SlotLabel(shown.From)
}

// paleAlpha is how strongly a picture a slot borrows is drawn, of 255: pale
// enough to read as not the slot's own.
const paleAlpha = 0x70

// drawPicture draws a tile's picture in the middle of a box at the largest
// whole number of screen pixels to each of its own that fits, so every
// pixel of the art is the same size; flipped turns it over left to right,
// and pale draws it faint. A picture larger than the box is made smaller
// to fit.
func drawPicture(screen, picture *ebiten.Image, box image.Rectangle, flipped, pale bool) {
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

// opaque is a colour's whole alpha.
const opaque = 0xff
