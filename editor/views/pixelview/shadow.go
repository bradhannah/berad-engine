package pixelview

import (
	"image"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// A piece's shadow (increment 75). The pale shape behind a wall's piece
// says about where its wall goes: a middle half the tile across, with an
// arm to each side the piece joins, as a wall with no art is drawn on a
// map. It stays behind the piece once it is painted on, showing wherever
// no pixel is. A pixel painted outside it is past the shadow: outlined on
// the canvas, with the shadow's edge drawn, marked on the piece's card and
// counted under the canvas. Nothing is refused: the shadow is a guide, and
// never part of the art. Shadow, in the toolbar, puts the shadow and all
// its marks away, for a wall drawn to fill its cell.
const (
	// pastState is the kind of state input scripts ask of the pixels
	// painted past a piece's shadow.
	pastState = "past"
	// pastEdge is how thick the shadow's edge is drawn while pixels are
	// past it, and pastDot the mark on the card of such a piece.
	pastEdge = 2
	pastDot  = 6
)

// shadowParts returns a piece's shadow on a tile of a size, in the tile's
// own pixels: the parts do not overlap.
func shadowParts(joins tiles.Mask, size int) []image.Rectangle {
	return shadowIn(image.Rect(0, 0, size, size), joins, 1)
}

// shadowIn returns a piece's shadow in a rectangle, its middle at least so
// wide: a middle with an arm to each side the piece joins, and for a
// ground's Middle, which has no edge, the whole of it (increment 77).
func shadowIn(rect image.Rectangle, joins tiles.Mask, core int) []image.Rectangle {
	if joins == art.PieceMiddle {
		return []image.Rectangle{rect}
	}

	return tiles.StandInWall(rect, joins, core)
}

// within reports whether a point is in any of some rectangles.
func within(parts []image.Rectangle, point image.Point) bool {
	for _, part := range parts {
		if point.In(part) {
			return true
		}
	}

	return false
}

// pastShadow returns the pixels painted on a piece's tile outside its
// shadow.
func pastShadow(tile *art.Tile, joins tiles.Mask) []image.Point {
	size := tile.Size()
	parts := shadowParts(joins, size)
	var past []image.Point
	for row := range size {
		for col := range size {
			pixel := image.Pt(col, row)
			if ref, err := tile.At(col, row); err != nil || ref.IsClear() || within(parts, pixel) {
				continue
			}
			past = append(past, pixel)
		}
	}

	return past
}

// notePast notes, as the strip is laid out, the pixels painted past the
// shadow of each piece that has a tile of its own.
func (s *State) notePast(docs frame.Docs, sprite art.Sprite) {
	s.strip.past = map[tiles.Mask][]image.Point{}
	if !sprite.Pieced() {
		return
	}
	for joins := art.PieceAlone; joins < art.PieceCount; joins++ {
		tileID, held := sprite.PieceTile(joins)
		if !held {
			continue
		}
		// What is painted past the shadow is marked on the frame in hand.
		if tile := s.tileOf(docs, s.handOf(sprite, tileID)); tile != nil {
			if past := pastShadow(tile, joins); len(past) > 0 {
				s.strip.past[joins] = past
			}
		}
	}
}

// pastInHand returns the pixels of the piece in hand painted past its
// shadow, as last laid out: none while the shadow is put away.
func (s *State) pastInHand() []image.Point { return s.pastOf(s.strip.piece) }

// pastOf returns the pixels of a piece painted past its shadow, as last
// laid out: none while the shadow is put away.
func (s *State) pastOf(joins tiles.Mask) []image.Point {
	if !s.shadowBox.On {
		return nil
	}

	return s.strip.past[joins]
}

// drawShadow draws the shadow of the piece in hand on the canvas, pixel for
// pixel. It is drawn under the piece's own pixels, so it shows only where
// nothing is painted.
func (s *State) drawShadow(area *ebiten.Image, joins tiles.Mask, size int) {
	if !s.shadowBox.On {
		return
	}
	ink := ui.ColorInk()
	ink.A = guideAlpha
	for _, part := range shadowParts(joins, size) {
		ui.FillRect(area, s.onCanvas(part, size), ink)
	}
}

// onCanvas is where a rectangle of the tile's pixels is on the canvas.
func (s *State) onCanvas(pixels image.Rectangle, size int) image.Rectangle {
	return image.Rectangle{Min: s.pixelRect(pixels.Min, size).Min, Max: s.pixelRect(pixels.Max, size).Min}
}

// drawPastShadow marks what is painted past the shadow of the piece in
// hand: each such pixel outlined, light inside the warning colour so it
// shows on any art, and the shadow's edge drawn, so where it was crossed is
// plain.
func (s *State) drawPastShadow(area *ebiten.Image, size int) {
	past := s.pastInHand()
	if len(past) == 0 {
		return
	}
	s.drawShadowEdge(area, size)
	for _, pixel := range past {
		marked := s.pixelRect(pixel, size)
		ui.StrokeRect(area, marked, hoverWidth, ui.ColorWarn())
		ui.StrokeRect(area, marked.Inset(hoverWidth), ui.Hairline, ui.ColorField())
	}
}

// drawShadowEdge draws the edge of the shadow of the piece in hand, inside
// the tile: every side of a pixel of the shadow that faces a pixel outside
// it.
func (s *State) drawShadowEdge(area *ebiten.Image, size int) {
	parts := shadowParts(s.strip.piece, size)
	tile := image.Rect(0, 0, size, size)
	for row := range size {
		for col := range size {
			pixel := image.Pt(col, row)
			if !within(parts, pixel) {
				continue
			}
			for side, edge := range joinEdges(s.pixelRect(pixel, size), pastEdge/ui.Half) {
				beside := pixel.Add(stepTo(side))
				if beside.In(tile) && !within(parts, beside) {
					ui.FillRect(area, edge, ui.ColorWarn())
				}
			}
		}
	}
}

// stepTo is the step from a pixel to the one on a side of it.
func stepTo(side tiles.Mask) image.Point {
	steps := map[tiles.Mask]image.Point{
		tiles.North: image.Pt(0, -1), tiles.East: image.Pt(1, 0), tiles.South: image.Pt(0, 1), tiles.West: image.Pt(-1, 0),
	}

	return steps[side]
}

// pastNote says how much of the piece in hand is painted past its shadow.
func (s *State) pastNote() string {
	count := len(s.pastInHand())
	if count == 0 {
		return ""
	}

	said := pixels(count) + " " + isAre(count) + " past the shadow, outlined in red. "
	if s.strip.shown.Arrange == art.ArrangeGroundPieces {
		return said + "The shadow is a guide to the ground's edge."
	}

	return said + "A wall keeps to its shadow."
}

// shadowUnder says of the pixel under the cursor that it is outside the
// shadow of the piece in hand, when it is.
func (s *State) shadowUnder(docs frame.Docs, pixel image.Point, size int) string {
	sprite, pieced := s.pieces(docs)
	if !pieced || !s.shadowBox.On {
		return ""
	}
	if _, held := sprite.PieceTile(s.strip.piece); !held || within(shadowParts(s.strip.piece, size), pixel) {
		return ""
	}

	return " · outside the shadow"
}

// hasPast answers input scripts about the pixels painted past a piece's
// shadow: "past:<what it joins>=<how many>", counted whether or not the
// shadow shows.
func (s *State) hasPast(value string) bool {
	joins, count, _ := strings.Cut(value, "=")
	mask, err := strconv.Atoi(joins)
	for piece, past := range s.strip.past {
		if int(piece) == mask {
			return err == nil && strconv.Itoa(len(past)) == count
		}
	}

	return err == nil && count == "0"
}
