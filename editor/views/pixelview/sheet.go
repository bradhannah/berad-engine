package pixelview

import (
	"image"
	"image/color"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/ui/pen"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// A sprite can hold several tiles (increment 70). The canvas shows a sheet
// of them: a pattern's whole grid, painted as one picture, or the one tile
// in hand. A pixel of the canvas is counted from the sheet's top-left
// corner, and split says which tile it is on and where on that tile, which
// is how the tile's own document counts it.

// How strongly a tile is drawn: the sheet's own in full, and those beside
// it, which cannot be painted on, faintly.
const (
	fullShown  = 1
	faintShown = 0.35
)

// placedTile is the drawing a tile shows and its place on the sheet, in
// tiles, with which of the sprite's tiles it is.
type placedTile struct {
	tile  ids.ULID
	place image.Point
	index int
}

// layoutSheet works out which tiles the canvas shows: a pattern's grid, or
// the tile in hand alone. A sheet of another size is fitted to the canvas
// again, and so is one whose tiles are arranged another way: the strip
// under the canvas is then of another height, and a tile fitted before
// would run off the canvas or sit small in it (increment 77).
func (s *State) layoutSheet(docs frame.Docs) {
	before := s.sheetSize
	s.sheetSize, s.spot = image.Pt(1, 1), image.Pt(0, 0)
	sprite, ok := s.spriteNow(docs)
	if !ok {
		return
	}
	s.current = min(s.current, len(sprite.More))
	s.syncPiece(sprite)
	if sprite.Arrange == art.ArrangePattern && sprite.Across > 0 {
		s.sheetSize = image.Pt(sprite.Across, sprite.Down())
		s.spot = image.Pt(s.current%sprite.Across, s.current/sprite.Across)
	}
	// A sprite whose tiles begin to move, or all stop, has a strip of
	// another height too (increment 90).
	if s.sheetSize != before || sprite.Arrange != s.sheetArrange || sprite.Moving() != s.sheetMoving {
		s.zoom = 0
	}
	s.sheetArrange, s.sheetMoving = sprite.Arrange, sprite.Moving()
}

// span is how many tiles the sheet is along its longer side.
func (s *State) span() int { return max(s.sheetSize.X, s.sheetSize.Y, 1) }

// several reports whether the canvas shows more than the tile in hand.
func (s *State) several() bool { return s.sheetSize != image.Pt(1, 1) }

// split returns the tile a pixel of the sheet is on and the pixel within
// that tile, or false for a pixel off the sheet.
func (s *State) split(docs frame.Docs, pixel image.Point) (ids.ULID, image.Point, bool) {
	sprite, ok := s.spriteNow(docs)
	size, sized := s.tileSize(docs)
	if !ok || !sized {
		return ids.ULID{}, pixel, false
	}
	place := image.Pt(floorDiv(pixel.X, size), floorDiv(pixel.Y, size))
	if !place.In(image.Rectangle{Min: image.Pt(0, 0), Max: s.sheetSize}) {
		return ids.ULID{}, pixel, false
	}
	index := s.current
	if s.several() {
		index = place.Y*s.sheetSize.X + place.X
	}

	return s.drawingOf(sprite, min(index, len(sprite.More))), pixel.Sub(place.Mul(size)), true
}

// onSheet is where a pixel of the tile in hand is on the sheet.
func (s *State) onSheet(local image.Point, size int) image.Point { return local.Add(s.spot.Mul(size)) }

// takeInHand takes the tile of a pattern that a pixel of the sheet is on.
func (s *State) takeInHand(pixel image.Point, size int) {
	place := image.Pt(floorDiv(pixel.X, size), floorDiv(pixel.Y, size))
	if !s.several() || !place.In(image.Rectangle{Min: image.Pt(0, 0), Max: s.sheetSize}) {
		return
	}
	s.current, s.spot = place.Y*s.sheetSize.X+place.X, place
}

// sheetTiles lists the tiles the sheet shows, each at its place and as it
// shows now: its frame in hand, or the one the clock gives while the
// frames play.
func (s *State) sheetTiles(sprite art.Sprite) []placedTile {
	tiles := sprite.Tiles()
	if !s.several() {
		index := min(s.current, len(tiles)-1)

		return []placedTile{{tile: s.showing(sprite, tiles[index]), place: image.Pt(0, 0), index: index}}
	}
	placed := make([]placedTile, 0, len(tiles))
	for index, tile := range tiles {
		place := image.Pt(index%s.sheetSize.X, index/s.sheetSize.X)
		placed = append(placed, placedTile{tile: s.showsIn(sprite, tile, place), place: place, index: index})
	}

	return placed
}

// drawSheet draws the sheet's own tiles in full, each over its
// checkerboard and, with Frame before set, under the frame before the one
// in hand, faintly.
func (s *State) drawSheet(area *ebiten.Image, sprite art.Sprite, size int) {
	for _, shown := range s.sheetTiles(sprite) {
		rect := s.placeRect(shown.place, size)
		s.drawOne(area, shown.tile, rect, fullShown)
		if before, onion := s.before(sprite, shown.index); onion {
			s.drawArt(area, before, rect, onionShown)
		}
	}
}

// drawOne draws a tile over its checkerboard, magnified, at a rectangle.
func (s *State) drawOne(area *ebiten.Image, tileID ids.ULID, rect image.Rectangle, strength float32) {
	if shown, made := s.shots[tileID]; !made || shown.Image() == nil {
		return
	}
	s.drawBoard(area, rect, strength)
	s.drawArt(area, tileID, rect, strength)
}

// drawBoard draws the checkerboard a tile is shown over, at a rectangle.
func (s *State) drawBoard(area *ebiten.Image, rect image.Rectangle, strength float32) {
	var place ebiten.DrawImageOptions
	place.GeoM.Translate(float64(rect.Min.X), float64(rect.Min.Y))
	place.ColorScale.ScaleAlpha(strength)
	pen.DrawImage(area, s.checkerboard(rect.Size()), &place)
}

// drawArt draws a tile's own pixels, magnified, at a rectangle, over
// whatever is there.
func (s *State) drawArt(area *ebiten.Image, tileID ids.ULID, rect image.Rectangle, strength float32) {
	shown, made := s.shots[tileID]
	if !made || shown.Image() == nil {
		return
	}
	var magnify ebiten.DrawImageOptions
	zoom := float64(max(s.zoom, 1))
	magnify.GeoM.Scale(zoom, zoom)
	magnify.GeoM.Translate(float64(rect.Min.X), float64(rect.Min.Y))
	magnify.ColorScale.ScaleAlpha(strength)
	pen.DrawImage(area, shown.Image(), &magnify)
}

// drawRepeats draws, faintly, what a map shows beside the sheet: a pattern
// again on every side, as it repeats, or for a tile picked at random the
// tiles its eight neighbours pick. None of it can be painted on.
func (s *State) drawRepeats(area *ebiten.Image, sprite art.Sprite, size int) {
	if sprite.Arrange == art.ArrangeOne || sprite.Pieced() {
		return
	}
	for down := -1; down <= 1; down++ {
		for across := -1; across <= 1; across++ {
			if across == 0 && down == 0 {
				continue
			}
			if sprite.Arrange == art.ArrangeRandom {
				beside := image.Pt(across, down)
				s.drawOne(area, s.showsIn(sprite, sprite.TileAt(across, down), beside), s.placeRect(beside, size),
					faintShown)

				continue
			}
			shift := image.Pt(across*s.sheetSize.X, down*s.sheetSize.Y)
			for index, tile := range sprite.Tiles() {
				place := image.Pt(index%s.sheetSize.X, index/s.sheetSize.X).Add(shift)
				s.drawOne(area, s.showsIn(sprite, tile, place), s.placeRect(place, size), faintShown)
			}
		}
	}
}

// drawGrid draws the pixel grid over the sheet, with a firmer line where
// one tile ends and the next begins.
func (s *State) drawGrid(area *ebiten.Image, rect image.Rectangle, size int) {
	for line := 1; line < size*s.sheetSize.X; line++ {
		across := rect.Min.X + line*s.zoom
		ui.Line(area, image.Pt(across, rect.Min.Y), image.Pt(across, rect.Max.Y), ui.Hairline, gridInk(line, size))
	}
	for line := 1; line < size*s.sheetSize.Y; line++ {
		down := rect.Min.Y + line*s.zoom
		ui.Line(area, image.Pt(rect.Min.X, down), image.Pt(rect.Max.X, down), ui.Hairline, gridInk(line, size))
	}
}

// gridInk is a grid line's colour: firmer on a tile's edge.
func gridInk(line, size int) color.RGBA {
	if line%size == 0 {
		return ui.ColorInk()
	}

	return ui.HexAlpha(0, gridAlpha)
}

// tileUnder says which tile a pixel of the sheet is on, " · tile 2", for a
// sprite of several tiles, and which of its frames when it has several.
func (s *State) tileUnder(docs frame.Docs, pixel image.Point, size int) string {
	sprite, ok := s.spriteNow(docs)
	if !ok || len(sprite.More) == 0 {
		return ""
	}
	index := s.current
	if s.several() {
		index = floorDiv(pixel.Y, size)*s.sheetSize.X + floorDiv(pixel.X, size)
	}
	under := " · tile " + strconv.Itoa(index+1)
	if index >= 0 && index <= len(sprite.More) && len(sprite.Frames(index)) > 1 {
		under += ", frame " + strconv.Itoa(s.frameOf(sprite, index)+1)
	}

	return under
}

// hasTiles answers input scripts about the sprite's tiles:
// "arranged:one", "arranged:pattern:<across>x<down>" or
// "arranged:random:<tiles>"; "weights:<a>,<b>,…"; and "in-hand:<number>"
// for the tile in hand, counted from one.
func (s *State) hasTiles(kind, value string, docs frame.Docs) bool {
	sprite, ok := s.spriteNow(docs)
	if !ok {
		return false
	}
	switch kind {
	case "weights":
		weights := make([]string, 0, len(sprite.Weights))
		for _, weight := range sprite.Weights {
			weights = append(weights, strconv.Itoa(weight))
		}

		return strings.Join(weights, ",") == value
	case "in-hand":
		return strconv.Itoa(s.current+1) == value
	case piecesState, pieceState, pastState:
		return s.hasPieces(kind, value, docs)
	case "arranged":
	default:
		return s.hasFrames(kind, value, sprite)
	}
	count := strconv.Itoa(1 + len(sprite.More))
	switch sprite.Arrange {
	case art.ArrangePattern:
		return value == "pattern:"+strconv.Itoa(sprite.Across)+"x"+strconv.Itoa(sprite.Down())
	case art.ArrangeRandom:
		return value == "random:"+count
	case art.ArrangePieces:
		return value == "pieces:"+count
	case art.ArrangeGroundPieces:
		return value == "ground-pieces:"+count
	case art.ArrangeOne:
	}

	return value == "one" || value == "one:"+count
}
