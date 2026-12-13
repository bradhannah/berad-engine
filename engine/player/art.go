package player

import (
	"image"
	"math"
	"slices"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/gameload"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tilefloor"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// Art is the art a game shows: the tiles of the sprite each stand-in, the
// player and each NPC shows, drawn once when the game starts, so a change
// made to a tile while the game runs changes nothing until it starts again.
type Art struct {
	// shown is the sprite that shows each key, and drawn the picture of each
	// of their tiles.
	shown map[string]art.Sprite
	drawn map[ids.ULID]*ebiten.Image
	// blank says which of the tiles drawn are empty: a wall's piece still
	// empty is shown as the piece that joins nothing (increment 73).
	blank map[ids.ULID]bool
}

// NewArt returns art with nothing drawn yet.
func NewArt() *Art {
	return &Art{shown: map[string]art.Sprite{}, drawn: map[ids.ULID]*ebiten.Image{}, blank: map[ids.ULID]bool{}}
}

// Draw draws the tiles a game shows again, from a project's documents: the
// tiles of each sprite under the key it shows, as gameload gathers them.
// Only tiles of the project's tile size are kept; a sprite with any other
// shows as its stand-in does without art.
func (a *Art) Draw(source gameload.Source, sprites map[string]art.Sprite, tileSize int) {
	a.Deallocate()
	for key, sprite := range sprites {
		whole := true
		for _, tileID := range sprite.Tiles() {
			whole = a.draw(source, tileID, tileSize) && whole
		}
		if whole {
			a.shown[key] = sprite
		}
	}
}

// draw draws one tile, once, and reports whether it is of the project's
// tile size and so kept.
func (a *Art) draw(source gameload.Source, tileID ids.ULID, tileSize int) bool {
	if _, done := a.drawn[tileID]; done {
		return true
	}
	colors := art.Palettes{}
	for _, paletteID := range gameload.TilePalettes(source, tileID) {
		source.View(paletteID, func(document gameload.Document) {
			if palette, ok := document.Value.(*art.Palette); ok {
				colors[paletteID] = palette.Clone()
			}
		})
	}
	source.View(tileID, func(document gameload.Document) {
		tile, ok := document.Value.(*art.Tile)
		if !ok || tile.Size() != tileSize {
			return
		}
		drawn, _ := tile.Image(colors)
		picture := ebiten.NewImage(drawn.Bounds().Dx(), drawn.Bounds().Dy())
		picture.WritePixels(Premultiply(drawn.Pix))
		a.drawn[tileID], a.blank[tileID] = picture, tile.Empty()
	})
	_, kept := a.drawn[tileID]

	return kept
}

// Image returns the art that shows a key, if a sprite does: its first
// tile, which is what a character shows when nothing says which way it
// faces.
func (a *Art) Image(key string) (*ebiten.Image, bool) {
	sprite, ok := a.shown[key]
	if !ok {
		return nil, false
	}
	picture, drawn := a.drawn[sprite.Tile]

	return picture, drawn
}

// Facing returns the art that shows a key for a character facing a way, a
// step of one cell: the tile of that facing when its sprite is arranged as
// facings, or the first while that one is empty; for any other sprite its
// first tile, as Image does (increment 85).
func (a *Art) Facing(key string, faces image.Point) (*ebiten.Image, bool) {
	sprite, ok := a.shown[key]
	if !ok {
		return nil, false
	}
	picture, drawn := a.drawn[sprite.FacingTile(art.FacingOf(faces), a.empty)]

	return picture, drawn
}

// Faces says, for a key and the way a character faces, a step of one cell,
// the facing and which of its sprite's tiles shows for it, counted from
// one, as "east:4": what a scripted walk waits on. It is empty when no
// sprite shows the key.
func (a *Art) Faces(key string, faces image.Point) string {
	sprite, ok := a.shown[key]
	if !ok {
		return ""
	}
	facing := art.FacingOf(faces)
	number := slices.Index(sprite.Tiles(), sprite.FacingTile(facing, a.empty)) + 1

	return facing.String() + ":" + strconv.Itoa(number)
}

// ImageAt returns the art that shows a key on the cell of a map at a column
// and row: the tile of its sprite that cell chooses, by the sprite's
// pattern or at random (increment 70).
func (a *Art) ImageAt(key string, col, row int) (*ebiten.Image, bool) {
	sprite, ok := a.shown[key]
	if !ok {
		return nil, false
	}
	picture, drawn := a.drawn[sprite.TileAt(col, row)]

	return picture, drawn
}

// GroundPlain returns what shows a ground drawn as pieces where it has no
// neighbours to go by, behind a wall or under another ground's edge
// (increment 77): as much as lies in a rectangle of the cell of what a cell
// with more of the same all round shows.
func (a *Art) GroundPlain(key string, within image.Rectangle, tileSize int) ([]Part, bool) {
	sprite, ok := a.shown[key]
	if !ok || !sprite.Pieced() {
		return nil, false
	}

	return a.parts(art.PartsWithin(sprite.PlainParts(tileSize, a.empty), within))
}

// empty reports whether a tile drawn has nothing painted on it.
func (a *Art) empty(tile ids.ULID) bool { return a.blank[tile] }

// Part is a part of a picture drawn in a cell: a rectangle of the cell, and
// where in the picture that much is taken from.
type Part struct {
	Picture *ebiten.Image
	Rect    image.Rectangle
	From    image.Point
}

// Pieces returns what a cell of a wall shows for what it joins, when a
// sprite arranged as a wall's pieces shows the key (increment 73): the
// piece drawn for those joins whole, or four quarters of the pieces it is
// put together from.
func (a *Art) Pieces(key string, joins tiles.Mask, tileSize int) ([]Part, bool) {
	sprite, ok := a.shown[key]
	if !ok || sprite.Arrange != art.ArrangePieces {
		return nil, false
	}

	return a.parts(sprite.PieceParts(joins, tileSize, a.empty))
}

// GroundPieces returns what a cell of a ground shows for the neighbours
// that are more of it, when a sprite arranged as pieces shows the key
// (increment 77): one of its five pieces whole, or four quarters of them.
// A wall's pieces shown by a ground are read as a ground's.
func (a *Art) GroundPieces(key string, around [tilefloor.Quarters]tiles.Mask, tileSize int) ([]Part, bool) {
	sprite, ok := a.shown[key]
	if !ok || !sprite.Pieced() {
		return nil, false
	}

	return a.parts(sprite.GroundQuarterParts(around, tileSize, a.empty))
}

// parts returns the pictures of a cell's pieces, when all are drawn.
func (a *Art) parts(pieces []art.PiecePart) ([]Part, bool) {
	parts := make([]Part, 0, len(pieces))
	for _, piece := range pieces {
		picture, drawn := a.drawn[piece.Tile]
		if !drawn {
			return nil, false
		}
		parts = append(parts, Part{Picture: picture, Rect: piece.Rect, From: piece.From})
	}

	return parts, true
}

// Deallocate frees the art's images.
func (a *Art) Deallocate() {
	for _, picture := range a.drawn {
		picture.Deallocate()
	}
	clear(a.shown)
	clear(a.drawn)
	clear(a.blank)
}

// Premultiply returns colours with straight alpha, as a tile draws them,
// with each channel scaled by its alpha, as Ebitengine takes them.
func Premultiply(straight []byte) []byte {
	const channels, alpha = 4, 3
	scaled := make([]byte, len(straight))
	for start := 0; start+alpha < len(straight); start += channels {
		opacity := uint32(straight[start+alpha])
		for channel := range alpha {
			value := uint32(straight[start+channel]) * opacity / math.MaxUint8
			scaled[start+channel] = byte(value) //nolint:gosec // A channel times an alpha, over 255, is at most 255.
		}
		scaled[start+alpha] = straight[start+alpha]
	}

	return scaled
}
