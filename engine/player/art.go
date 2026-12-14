package player

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/gameload"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tilefloor"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// Art is the art a game shows: the tiles of the sprite each stand-in, the
// player and each NPC shows, every frame of them, drawn once when the game
// starts, so a change made to a tile while the game runs changes nothing
// until it starts again.
type Art struct {
	// shown is the sprite that shows each key, and drawn the picture of each
	// of their tiles.
	shown map[string]art.Sprite
	// figures is the figure that shows a key, for the player and the NPCs
	// a figure shows and not one sprite (increment 86). The sprite in each
	// of its slots is in shown under the sprite's own key.
	figures map[string]art.Figure
	drawn   map[ids.ULID]*ebiten.Image
	// blank says which of the tiles drawn are empty: a wall's piece still
	// empty is shown as the piece that joins nothing (increment 73).
	blank map[ids.ULID]bool
	// turns remembers the order each tile's sequences show in (increment
	// 91).
	turns *art.Turns
}

// NewArt returns art with nothing drawn yet.
func NewArt() *Art {
	return &Art{
		shown: map[string]art.Sprite{}, figures: map[string]art.Figure{}, drawn: map[ids.ULID]*ebiten.Image{},
		blank: map[ids.ULID]bool{}, turns: art.NewTurns(),
	}
}

// Draw draws the tiles a game shows again, from a project's documents: the
// tiles of each sprite under the key it shows, as gameload gathers them,
// and notes the figure that shows a key. Only tiles of the project's tile
// size are kept; a sprite with any other shows as its stand-in does
// without art, and in a figure's slot as an empty slot does.
func (a *Art) Draw(
	source gameload.Source, sprites map[string]art.Sprite, figures map[string]art.Figure, tileSize int,
) {
	a.Deallocate()
	for key, sprite := range sprites {
		whole := true
		for _, tileID := range sprite.Held() {
			whole = a.draw(source, tileID, tileSize) && whole
		}
		if whole {
			a.shown[key] = sprite
		}
	}
	for key, figure := range figures {
		a.figures[key] = figure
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
// faces. A key a figure shows has what the figure shows standing and
// facing south.
func (a *Art) Image(key string) (*ebiten.Image, bool) {
	if _, isFigure := a.figures[key]; isFigure {
		pose, shown := a.Pose(key, art.ActionStand, art.FacingSouth.Step())

		return pose.Picture, shown
	}
	sprite, ok := a.shown[key]
	if !ok {
		return nil, false
	}
	picture, drawn := a.drawn[sprite.Tile]

	return picture, drawn
}

// Pose is what a character shows: a picture, and whether it is drawn
// turned over left to right, as a figure's empty west or east slot shows
// its opposite (increment 86). Sprite is the key of the sprite the picture
// is of, which tells whoever draws the character when it begins to show
// another (increment 90).
type Pose struct {
	Picture *ebiten.Image
	Flipped bool
	Sprite  string
}

// Turned returns a pose as it shows a number of ticks after its character
// began to show its sprite: the frame of the sprite's first tile that the
// clock gives (increment 90). A sprite that does not move shows as it did.
// A tile of several sequences is read from a showing of its first, picked
// by the tick the character began at (increment 91).
func (a *Art) Turned(pose Pose, since art.Since) Pose {
	sprite, ok := a.shown[pose.Sprite]
	if !ok || !sprite.Moving() {
		return pose
	}
	if picture, drawn := a.drawn[a.turns.DrawingAt(sprite, 0, a.turns.Reads(sprite, 0, since))]; drawn {
		pose.Picture = picture
	}

	return pose
}

// Pose returns what shows a key for a character doing something and
// facing a way, a step of one cell. A key a figure shows has the sprite of
// the slot for that action and facing, or what an empty slot shows in its
// place, which may be turned over (increment 86); a slot whose sprite is
// not drawn, or has nothing painted on it, counts as empty. A key one
// sprite shows has that sprite's first tile, whatever the character does
// and whichever way it faces. The picture is the tile's first frame:
// Turned gives the frame for a tick.
func (a *Art) Pose(key string, action art.Action, faces image.Point) (Pose, bool) {
	figure, isFigure := a.figures[key]
	if !isFigure {
		sprite, ok := a.shown[key]
		if !ok {
			return Pose{Picture: nil, Flipped: false, Sprite: ""}, false
		}
		picture, drawn := a.drawn[sprite.Tile]

		return Pose{Picture: picture, Flipped: false, Sprite: key}, drawn
	}
	shown, ok := figure.Shows(art.Slot{Action: action, Facing: art.FacingOf(faces)}, a.undrawn)
	if !ok {
		return Pose{Picture: nil, Flipped: false, Sprite: ""}, false
	}
	slot := gameload.SpriteKey(shown.Sprite)
	picture, drawn := a.drawn[a.shown[slot].Tile]

	return Pose{Picture: picture, Flipped: shown.Flipped, Sprite: slot}, drawn
}

// undrawn reports a sprite in a figure's slot that shows nothing: one that
// is not drawn, having not arrived or being of another tile size, or one
// whose first tile has nothing painted on it.
func (a *Art) undrawn(sprite ids.ULID) bool {
	held, drawn := a.shown[gameload.SpriteKey(sprite)]

	return !drawn || a.empty(held.Tile)
}

// Faces says, for a key, what a character is doing and the way it faces, a
// step of one cell, what shows it: what a scripted walk waits on. It is
// empty when nothing shows the key. For a key a figure shows it is the
// facing and the slot whose sprite is drawn, with ":flipped" when that is
// turned over, as "east:walk:east" and "west:walk:east:flipped". For a key
// one sprite shows it is the facing and "sprite", as "east:sprite": the
// character turns, and its one sprite shows it every way.
func (a *Art) Faces(key string, action art.Action, faces image.Point) string {
	facing := art.FacingOf(faces)
	if figure, isFigure := a.figures[key]; isFigure {
		shown, ok := figure.Shows(art.Slot{Action: action, Facing: facing}, a.undrawn)
		if !ok {
			return ""
		}

		return shown.Said(facing)
	}
	if _, ok := a.shown[key]; !ok {
		return ""
	}

	return art.SaidOfOneSprite(facing)
}

// Frame is which frame of its sprite a pose shows a number of ticks after
// its character began to show it, counted from one.
func (a *Art) Frame(pose Pose, since art.Since) int {
	sprite := a.shown[pose.Sprite]

	return a.turns.FrameAt(sprite, 0, a.turns.Reads(sprite, 0, since)) + 1
}

// FrameAt is which frame of its tile a cell of a map shows for a key at a
// tick, counted from one, when a sprite shows the key.
func (a *Art) FrameAt(key string, moment Moment) (int, bool) {
	sprite, ok := a.shown[key]
	if !ok {
		return 0, false
	}

	clock := sprite.CellClock(moment.Clock, moment.Col, moment.Row)

	return a.turns.FrameAt(sprite, sprite.IndexAt(moment.Col, moment.Row), clock) + 1, true
}

// Moment is the cell of a map at a column and row, at a tick of a game's
// clock: where and when art is shown. A sprite's frames turn by the clock,
// and its cells keep time together or each on their own (increment 90).
type Moment struct {
	Col, Row int
	Clock    uint64
}

// ImageAt returns the art that shows a key on a cell of a map at a tick:
// the tile of its sprite that cell chooses, by the sprite's pattern or at
// random (increment 70), at the frame the clock gives there (increment 90).
func (a *Art) ImageAt(key string, moment Moment) (*ebiten.Image, bool) {
	sprite, ok := a.shown[key]
	if !ok {
		return nil, false
	}
	picture, drawn := a.drawn[a.turns.ShownAt(sprite, moment.Col, moment.Row, moment.Clock)]

	return picture, drawn
}

// GroundPlain returns what shows a ground drawn as pieces where it has no
// neighbours to go by, behind a wall or under another ground's edge
// (increment 77): as much as lies in a rectangle of the cell of what a cell
// with more of the same all round shows.
func (a *Art) GroundPlain(key string, within image.Rectangle, tileSize int, moment Moment) ([]Part, bool) {
	sprite, ok := a.shown[key]
	if !ok || !sprite.Pieced() {
		return nil, false
	}

	return a.parts(sprite, moment, art.PartsWithin(sprite.PlainParts(tileSize, a.empty), within))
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
func (a *Art) Pieces(key string, joins tiles.Mask, tileSize int, moment Moment) ([]Part, bool) {
	sprite, ok := a.shown[key]
	if !ok || sprite.Arrange != art.ArrangePieces {
		return nil, false
	}

	return a.parts(sprite, moment, sprite.PieceParts(joins, tileSize, a.empty))
}

// GroundPieces returns what a cell of a ground shows for the neighbours
// that are more of it, when a sprite arranged as pieces shows the key
// (increment 77): one of its five pieces whole, or four quarters of them.
// A wall's pieces shown by a ground are read as a ground's.
func (a *Art) GroundPieces(
	key string, around [tilefloor.Quarters]tiles.Mask, tileSize int, moment Moment,
) ([]Part, bool) {
	sprite, ok := a.shown[key]
	if !ok || !sprite.Pieced() {
		return nil, false
	}

	return a.parts(sprite, moment, sprite.GroundQuarterParts(around, tileSize, a.empty))
}

// parts returns the pictures of a cell's pieces, when all are drawn: each
// piece at the frame the cell's clock gives it (increment 90).
func (a *Art) parts(sprite art.Sprite, moment Moment, pieces []art.PiecePart) ([]Part, bool) {
	clock := sprite.CellClock(moment.Clock, moment.Col, moment.Row)
	parts := make([]Part, 0, len(pieces))
	for _, piece := range pieces {
		picture, drawn := a.drawn[a.turns.Moved(sprite, piece.Tile, clock)]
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
	clear(a.figures)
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
