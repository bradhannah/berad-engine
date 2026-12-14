// Package player shows a game and lets it be played (increment 62): it
// draws what the engine's game runtime runs, the game's screen of a fixed
// number of cells with the player in the middle, fitted to the room it is
// given. The editor's Play tab and a game's own program both draw through it,
// so a game looks the same in both. It is the part of the engine that uses
// Ebitengine; the game runtime and everything under it do not.
package player

import (
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/game"
	"github.com/bradhannah/berad-engine/engine/gameload"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tilefloor"
	"github.com/bradhannah/berad-engine/engine/tiles"
	"github.com/bradhannah/berad-engine/engine/worldstate"
)

// Drawing, in tile pixels: a character without a sprite is a disc this much
// of a cell across; a small or medium pickup without one fills the middle of
// its cell, leaving these eighths around it, and other things on top one. A
// wall or a door without one has a core at least minCore across, and a door
// its outline once a tile is minOutline across, as the editor's Map draws
// them.
const (
	minCore      = 2
	minOutline   = 12
	outlineWidth = 1
	discShare    = 0.36
	ringWidth    = 1.5
	eighths      = 8
	smallPickup  = 3
	mediumPickup = 2
	otherTop     = 1
	half         = 2
	hexToken     = 0x1d2433
	hexPlayer    = 0xffffff
	hexRing      = 0x1f5fbf
	hexDark      = 0x000000
)

// Screen draws a game: its screen at one pixel per tile pixel, placed as
// large as its room allows.
type Screen struct {
	art *Art
	// npcSprites is the sprite that shows each NPC as its details name it,
	// to tell it from one a workflow switched the NPC to.
	npcSprites map[ids.ULID]ids.ULID
	tile       int
	// canvas is the game's screen at one pixel per tile pixel; scale is how
	// many of the room's pixels each of its pixels takes; sharp is the canvas
	// enlarged by a whole number, for a scale that is not a whole number.
	canvas *ebiten.Image
	sharp  *ebiten.Image
	scale  float64
	// origin is where the canvas's top-left corner is drawn in the room.
	origin image.Point
	// clock is the tick of the game being drawn, which a sprite's frames
	// turn by; began is, for each character drawn, the sprite it shows and
	// the tick it began to: its frames turn from the first (increment 90).
	clock uint64
	began map[string]beginning
}

// beginning is the sprite a character shows and the tick it began to.
type beginning struct {
	sprite string
	tick   uint64
}

// NewScreen returns a screen with no game to draw yet.
func NewScreen() *Screen {
	return &Screen{
		art: NewArt(), npcSprites: map[ids.ULID]ids.ULID{}, tile: 0, canvas: nil, sharp: nil, scale: 1,
		origin: image.Pt(0, 0), clock: 0, began: map[string]beginning{},
	}
}

// Start readies the screen for a game that is starting: its tile size, and
// its art, drawn now from the project's documents.
func (s *Screen) Start(loaded gameload.Loaded, source gameload.Source) {
	s.tile, s.npcSprites = loaded.TileSize, loaded.NPCSprites
	clear(s.began)
	s.art.Draw(source, loaded.Sprites, loaded.Figures, loaded.TileSize)
}

// Art is the art the game shows.
func (s *Screen) Art() *Art { return s.art }

// Scale is how many of the room's pixels each of the game's pixels took
// when it was last drawn.
func (s *Screen) Scale() float64 { return s.scale }

// Origin is where the game's top-left corner was last drawn in its room.
func (s *Screen) Origin() image.Point { return s.origin }

// Tile is the game's tile size, in its own pixels.
func (s *Screen) Tile() int { return s.tile }

// Draw draws a game into its room as large as the room allows, keeping its
// shape and centring it; the room around it is left as it was.
func (s *Screen) Draw(room *ebiten.Image, played *game.Game) {
	s.Watch(played)
	view := played.View()
	width, height := view.Columns*s.tile, view.Rows*s.tile
	if s.canvas == nil || s.canvas.Bounds().Dx() != width || s.canvas.Bounds().Dy() != height {
		if s.canvas != nil {
			s.canvas.Deallocate()
		}
		s.canvas = ebiten.NewImage(width, height)
	}
	s.canvas.Fill(hex(hexDark))
	shaken := view
	shakeX, shakeY := played.Stage().Offset()
	shaken.Left -= shakeX / float64(s.tile)
	shaken.Top -= shakeY / float64(s.tile)
	s.drawCells(played, shaken)
	s.drawCharacters(played, shaken)
	s.present(room, width, height)
}

// present draws the canvas as large as the room allows, in the room's own
// pixels, keeping its shape and centring it. A whole-number scale is
// enlarged with hard edges and nothing of it is smoothed; any other is
// first enlarged by the next whole number with hard edges, then shrunk to
// fit smoothly, so every pixel stays the same size and only their edges
// soften.
func (s *Screen) present(room *ebiten.Image, width, height int) {
	bounds := room.Bounds()
	s.scale = min(float64(bounds.Dx())/float64(width), float64(bounds.Dy())/float64(height))
	whole, shrink := fitting(s.scale)
	source, grow := s.canvas, s.scale
	var place ebiten.DrawImageOptions
	if shrink != 1 {
		size := image.Pt(width*whole, height*whole)
		if s.sharp == nil || s.sharp.Bounds().Size() != size {
			if s.sharp != nil {
				s.sharp.Deallocate()
			}
			s.sharp = ebiten.NewImage(size.X, size.Y)
		}
		var enlarge ebiten.DrawImageOptions
		enlarge.GeoM.Scale(float64(whole), float64(whole))
		s.sharp.DrawImage(s.canvas, &enlarge)
		// Only this shrinking is smooth: the canvas itself is never enlarged
		// smoothly, which blurred every pixel of it (increment 84).
		source, grow = s.sharp, shrink
		place.Filter = ebiten.FilterLinear
	}
	place.GeoM.Scale(grow, grow)
	s.origin = image.Pt(int(math.Round((float64(bounds.Dx())-float64(width)*s.scale)/half)),
		int(math.Round((float64(bounds.Dy())-float64(height)*s.scale)/half)))
	place.GeoM.Translate(float64(s.origin.X), float64(s.origin.Y))
	room.DrawImage(source, &place)
}

// fitting is how a canvas reaches a scale: the whole number it is enlarged
// by with hard edges, and what that is then shrunk by to fit. A whole-number
// scale is enlarged by itself and shrunk by nothing, which is 1, so no part
// of it is smoothed; any other is enlarged by the next whole number and
// shrunk by less than 1.
func fitting(scale float64) (int, float64) {
	whole := math.Ceil(scale)
	if whole == scale {
		return int(whole), 1
	}

	return int(whole), scale / whole
}

// CellAt is where a cell's top-left corner falls on the game's screen, in
// its own pixels.
func (s *Screen) CellAt(view game.View, x, y float64) image.Point {
	return image.Pt(int(math.Round((x-view.Left)*float64(s.tile))), int(math.Round((y-view.Top)*float64(s.tile))))
}

// drawCells draws each cell the view covers, and a cell either side for
// a view between cells.
func (s *Screen) drawCells(played *game.Game, view game.View) {
	left, top := int(math.Floor(view.Left)), int(math.Floor(view.Top))
	played.Floor(view.Floor, func(shown *tilefloor.Floor) {
		layers := shown.GroundLayers()
		for row := top; row <= top+view.Rows; row++ {
			for col := left; col <= left+view.Columns; col++ {
				if !shown.In(col, row) {
					continue
				}
				corner := s.CellAt(view, float64(col), float64(row))
				s.drawCell(shown, layers, col, row, image.Rectangle{Min: corner, Max: corner.Add(image.Pt(s.tile, s.tile))})
			}
		}
	})
}

// drawCell draws one cell: its ground on each ground layer, the lowest
// first, then what stands on it, then its pickup (increment 78).
func (s *Screen) drawCell(shown *tilefloor.Floor, layers []string, col, row int, rect image.Rectangle) {
	for _, layer := range layers {
		s.drawGround(shown, layer, col, row, rect)
	}
	if top, _ := shown.Top(col, row); top != "" { //nolint:errcheck // The cell is on the floor.
		s.drawTop(shown, col, row, rect, top)
	}
	if pickup, _ := shown.Pickup(col, row); pickup != "" { //nolint:errcheck // The cell is on the floor.
		s.drawTop(shown, col, row, rect, pickup)
	}
}

// drawGround draws the ground of one ground layer a cell shows: its own,
// or behind a wall or a door the ground of the cells beside it, a quarter
// each (increment 68). A layer with no ground there draws nothing, so what
// the layers below hold shows.
func (s *Screen) drawGround(level *tilefloor.Floor, layer string, col, row int, rect image.Rectangle) {
	if s.drawEdged(level, layer, col, row, rect) {
		return
	}
	for _, part := range level.GroundParts(layer, col, row, rect, s.tile) {
		s.drawGroundPart(level.Kinds(), part, col, row)
	}
}

// drawEdged draws a cell's ground on one ground layer where that ground is
// drawn as pieces, and reports whether it is (increment 77): the piece each
// quarter shows. Nothing is drawn under it: where a piece is clear, the
// layers below show, and where they hold nothing, nothing does (increment
// 78). A cell with a wall or a door on it shows no edge: see drawGround.
func (s *Screen) drawEdged(level *tilefloor.Floor, layer string, col, row int, rect image.Rectangle) bool {
	if !level.Open(col, row) {
		return false
	}
	ground, _ := level.GroundOn(layer, col, row) //nolint:errcheck // The cell is on the floor.
	parts, pieced := s.art.GroundPieces(ground, level.GroundJoins(layer, col, row), s.tile, s.moment(col, row))
	if !pieced {
		return false
	}
	s.drawParts(parts, rect)

	return true
}

// moment is a cell at the tick being drawn.
func (s *Screen) moment(col, row int) Moment { return Moment{Col: col, Row: row, Clock: s.clock} }

// since is when a character began to show a sprite and how many ticks ago
// that was, noting that it begins now when it showed another, or nothing,
// when last drawn.
func (s *Screen) since(who, sprite string) art.Since {
	if held, known := s.began[who]; known && held.sprite == sprite && held.tick <= s.clock {
		return art.Since{Began: held.tick, Ticks: s.clock - held.tick}
	}
	s.began[who] = beginning{sprite: sprite, tick: s.clock}

	return art.Since{Began: s.clock, Ticks: 0}
}

// drawParts draws the parts of a cell's pieces, each in its own place.
func (s *Screen) drawParts(parts []Part, rect image.Rectangle) {
	for _, part := range parts {
		source := image.Rectangle{Min: part.From, Max: part.From.Add(part.Rect.Size())}
		if piece, ok := part.Picture.SubImage(source).(*ebiten.Image); ok {
			drawArt(s.canvas, piece, rect.Min.Add(part.Rect.Min))
		}
	}
}

// drawGroundPart draws part of a cell with a ground: that part of the tile
// of the ground's sprite the cell chooses, or its stand-in's colour.
// Unassigned ground stays dark. A ground drawn as pieces shows there what
// it does with more of the same all round, with nothing under it, so the
// layers below show where it is clear (increment 78).
func (s *Screen) drawGroundPart(kinds *tiles.Set, part tilefloor.GroundPart, col, row int) {
	if parts, pieced := s.art.GroundPlain(part.Ground, part.Source, s.tile, s.moment(col, row)); pieced {
		s.drawParts(parts, part.Rect.Sub(part.Source.Min))

		return
	}
	if picture, shown := s.art.ImageAt(part.Ground, s.moment(col, row)); shown {
		if piece, ok := picture.SubImage(part.Source).(*ebiten.Image); ok {
			drawArt(s.canvas, piece, part.Rect.Min)
		}

		return
	}
	if part.Ground != "" {
		fillRect(s.canvas, part.Rect, hex(kinds.ColorOf(part.Ground)))
	}
}

// drawTop draws what stands on a cell: its sprite, or its stand-in's colour,
// a wall or a door as a core with an arm towards each neighbour it joins,
// and pickups smaller.
func (s *Screen) drawTop(level *tilefloor.Floor, col, row int, rect image.Rectangle, top string) {
	if parts, pieced := s.art.Pieces(top, level.Joins(col, row), s.tile, s.moment(col, row)); pieced {
		// A wall drawn as pieces shows the one for what it joins here.
		s.drawParts(parts, rect)

		return
	}
	if picture, shown := s.art.ImageAt(top, s.moment(col, row)); shown {
		drawArt(s.canvas, picture, rect.Min)

		return
	}
	definition, _ := level.Kinds().Lookup(top)
	fill := hex(level.Kinds().ColorOf(top))
	if definition.Joins() {
		s.drawStandInWall(rect, level.Joins(col, row), fill, definition.Category == tiles.CategoryDoor)

		return
	}
	inset := 0
	switch definition.Category {
	case tiles.CategoryPickupSmall:
		inset = smallPickup
	case tiles.CategoryPickupMedium:
		inset = mediumPickup
	case tiles.CategoryStairsUp, tiles.CategoryStairsDown:
		inset = otherTop
	case tiles.CategoryGround, tiles.CategoryWall, tiles.CategoryDoor:
	}
	fillRect(s.canvas, rect.Inset(rect.Dx()*inset/eighths), fill)
}

// drawStandInWall draws a wall or a door that has no sprite, as the editor's
// Map does: the ground shows beside it, and a door has an outline.
func (s *Screen) drawStandInWall(rect image.Rectangle, mask tiles.Mask, fill color.RGBA, door bool) {
	parts := tiles.StandInWall(rect, mask, minCore)
	for _, part := range parts {
		fillRect(s.canvas, part, fill)
	}
	if core := parts[0]; door && s.tile >= minOutline {
		vector.StrokeRect(s.canvas, float32(core.Min.X), float32(core.Min.Y), float32(core.Dx()), float32(core.Dy()),
			outlineWidth, hex(hexDark), false)
	}
}

// body is a character or the player, drawn in order of the row it stands
// on, so whoever is lower on the screen is drawn in front. faces is which
// of the four ways it faces, a step of one cell, and action what it is
// doing, standing or walking, which a figure shows apart (increment 86).
type body struct {
	// who names the character, apart from every other drawn.
	who    string
	key    string
	x, y   float64
	faces  image.Point
	action art.Action
	player bool
}

// actionOf is what a character is doing as a figure tells it apart:
// walking while it takes a step, and standing otherwise.
func actionOf(stepping bool) art.Action {
	if stepping {
		return art.ActionWalk
	}

	return art.ActionStand
}

// spriteOf is the key of the art an NPC shows now: the sprite in its
// details, or the one its workflows set its sprite to; "" for none.
func (s *Screen) spriteOf(played *game.Game, npcID ids.ULID) string {
	values := played.Values()
	if values == nil {
		return gameload.NPCKey(npcID)
	}
	declared, known := values.Catalog().Lookup(worldstate.ScopeNPC, npcID, worldstate.SpriteID())
	if !known {
		return gameload.NPCKey(npcID)
	}
	switch now := values.Get(declared, npcID).Ref; {
	case now == s.npcSprites[npcID]:
		return gameload.NPCKey(npcID)
	case now.IsZero():
		return ""
	default:
		return gameload.SpriteKey(now)
	}
}

// Watch notes, at the tick a game is at, what the player and each NPC on
// the player's floor shows, so that a character's frames turn from when it
// began to show its sprite (increment 90). Draw does so itself; a game
// stepped without being drawn is watched each tick.
func (s *Screen) Watch(played *game.Game) {
	s.clock = played.Ticks()
	for _, each := range s.bodies(played, played.View().Floor) {
		if pose, shown := s.art.Pose(each.key, each.action, each.faces); shown {
			s.since(each.who, pose.Sprite)
		}
	}
}

// bodies lists the player and the NPCs on a floor.
func (s *Screen) bodies(played *game.Game, floor ids.ULID) []body {
	player := played.Player()
	playerX, playerY := player.At()
	bodies := []body{{
		who: art.Player, key: art.Player, x: playerX, y: playerY, faces: player.Faces,
		action: actionOf(player.Moving()), player: true,
	}}
	for _, character := range played.Characters() {
		if character.Floor == floor {
			bodies = append(bodies, body{
				who: character.NPC.String(), key: s.spriteOf(played, character.NPC), x: character.X, y: character.Y,
				faces: character.Faces, action: actionOf(character.Walking), player: false,
			})
		}
	}

	return bodies
}

// drawCharacters draws the NPCs on the player's floor and the player.
func (s *Screen) drawCharacters(played *game.Game, view game.View) {
	bodies := s.bodies(played, view.Floor)
	slices.SortStableFunc(bodies, func(a, b body) int {
		switch {
		case a.y < b.y:
			return -1
		case a.y > b.y:
			return 1
		}

		return 0
	})
	for _, each := range bodies {
		corner := s.CellAt(view, each.x, each.y)
		if pose, shown := s.art.Pose(each.key, each.action, each.faces); shown {
			// A character's frames turn from the first when it begins to
			// show a sprite: as it starts to walk, stops or turns.
			drawPose(s.canvas, s.art.Turned(pose, s.since(each.who, pose.Sprite)), corner)

			continue
		}
		centreX, centreY := float32(corner.X)+float32(s.tile)/half, float32(corner.Y)+float32(s.tile)/half
		radius := float32(s.tile) * discShare
		if each.player {
			vector.FillCircle(s.canvas, centreX, centreY, radius, hex(hexPlayer), true)
			vector.StrokeCircle(s.canvas, centreX, centreY, radius, ringWidth, hex(hexRing), true)

			continue
		}
		vector.FillCircle(s.canvas, centreX, centreY, radius, hex(hexToken), true)
	}
}

// drawArt draws a tile's art at a canvas point, one pixel for one.
func drawArt(canvas, picture *ebiten.Image, at image.Point) {
	var place ebiten.DrawImageOptions
	place.GeoM.Translate(float64(at.X), float64(at.Y))
	canvas.DrawImage(picture, &place)
}

// drawPose draws what a character shows at a canvas point, one pixel for
// one, turned over left to right when the pose is.
func drawPose(canvas *ebiten.Image, pose Pose, corner image.Point) {
	if !pose.Flipped {
		drawArt(canvas, pose.Picture, corner)

		return
	}
	var place ebiten.DrawImageOptions
	place.GeoM.Scale(-1, 1)
	place.GeoM.Translate(float64(corner.X+pose.Picture.Bounds().Dx()), float64(corner.Y))
	canvas.DrawImage(pose.Picture, &place)
}

// fillRect fills a rectangle of whole pixels.
func fillRect(canvas *ebiten.Image, rect image.Rectangle, fill color.Color) {
	vector.FillRect(canvas, float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy()), fill, false)
}

// hex is an opaque colour from a 0xRRGGBB value.
func hex(rgb uint32) color.RGBA {
	const (
		red, green = 16, 8
		mask       = 0xff
	)

	return color.RGBA{
		R: uint8(rgb >> red & mask), G: uint8(rgb >> green & mask), B: uint8(rgb & mask), A: mask,
	}
}
