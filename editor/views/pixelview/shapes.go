package pixelview

import (
	"fmt"
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
)

// The shape tools (increment 69) draw pixel art, never vectors: a line, a
// rectangle or an ellipse is the pixels between where the pointer was
// pressed and where it is, one pixel thick, or filled for the last two.

// shapePixels returns the pixels a shape tool paints for a drag from one
// pixel to another, both included; filled is for the rectangle and the
// ellipse. Any other tool paints none.
func shapePixels(tool Tool, from, end image.Point, filled bool) []image.Point {
	switch tool {
	case ToolLine:
		return linePixels(from, end)
	case ToolRectangle:
		return rectanglePixels(from, end, filled)
	case ToolEllipse:
		return ellipsePixels(from, end, filled)
	case ToolSelect, ToolPencil, ToolEraser, ToolFill, ToolEyedropper:
	}

	return nil
}

// regular returns where a drag ends while Shift keeps its shape regular: a
// line flat, upright or at 45 degrees, and a rectangle or an ellipse as
// wide as it is tall.
func regular(tool Tool, from, end image.Point) image.Point {
	across, down := end.X-from.X, end.Y-from.Y
	longest := max(abs(across), abs(down))
	towards := image.Pt(from.X+side(across)*longest, from.Y+side(down)*longest)
	if tool != ToolLine {
		return towards
	}
	// A line twice as far one way as the other is flat or upright; nearer
	// the diagonal than that, it is at 45 degrees.
	switch {
	case abs(across) >= ui.Half*abs(down):
		return image.Pt(end.X, from.Y)
	case abs(down) >= ui.Half*abs(across):
		return image.Pt(from.X, end.Y)
	}

	return towards
}

// side is the way a drag goes along one axis, taking no movement as
// forwards so a shape kept regular never collapses.
func side(distance int) int {
	if distance < 0 {
		return -1
	}

	return 1
}

// box returns the rectangle of pixels a drag covers, both ends included.
func box(from, to image.Point) image.Rectangle {
	return image.Rect(min(from.X, to.X), min(from.Y, to.Y), max(from.X, to.X)+1, max(from.Y, to.Y)+1)
}

// rectanglePixels returns the pixels of a rectangle between two corners:
// its outline, or all of it.
func rectanglePixels(from, to image.Point, filled bool) []image.Point {
	bounds := box(from, to)
	pixels := make([]image.Point, 0, bounds.Dx()*bounds.Dy())
	for row := bounds.Min.Y; row < bounds.Max.Y; row++ {
		for col := bounds.Min.X; col < bounds.Max.X; col++ {
			edge := row == bounds.Min.Y || row == bounds.Max.Y-1 || col == bounds.Min.X || col == bounds.Max.X-1
			if filled || edge {
				pixels = append(pixels, image.Pt(col, row))
			}
		}
	}

	return pixels
}

// ellipsePixels returns the pixels of the ellipse that fits the box between
// two corners: every pixel whose middle is inside it, or for an outline
// those of them with a pixel outside it above, below or beside them, which
// is one pixel thick and joined at its corners.
func ellipsePixels(from, to image.Point, filled bool) []image.Point {
	bounds := box(from, to)
	inside := func(col, row int) bool {
		if !image.Pt(col, row).In(bounds) {
			return false
		}
		// Twice the distance of the pixel's middle from the box's middle,
		// so the sum stays in whole numbers.
		across := ui.Half*col + 1 - bounds.Min.X - bounds.Max.X
		down := ui.Half*row + 1 - bounds.Min.Y - bounds.Max.Y
		wide, tall := bounds.Dx(), bounds.Dy()

		return across*across*tall*tall+down*down*wide*wide <= wide*wide*tall*tall
	}
	var pixels []image.Point
	for row := bounds.Min.Y; row < bounds.Max.Y; row++ {
		for col := bounds.Min.X; col < bounds.Max.X; col++ {
			if !inside(col, row) {
				continue
			}
			edge := !inside(col-1, row) || !inside(col+1, row) || !inside(col, row-1) || !inside(col, row+1)
			if filled || edge {
				pixels = append(pixels, image.Pt(col, row))
			}
		}
	}

	return pixels
}

// shape is a line, a rectangle or an ellipse being dragged out: the pixel
// it was pressed on and the pixel it reaches now. Nothing is painted until
// the button is let go, so Escape drops it with nothing to undo.
type shape struct {
	active   bool
	from, to image.Point
}

func noShape() shape { return shape{active: false, from: image.Pt(0, 0), to: image.Pt(0, 0)} }

// updateShape drags a shape out: a press on the tile starts it, dragging
// moves its far end, with Shift keeping it regular, and letting go paints
// it as one command, so one step of undo.
func (s *State) updateShape(input *ui.Input, ctx *frame.Context, pixel image.Point, onTile bool) {
	switch {
	case input.Pressed && onTile && !s.shape.active:
		if s.paintable(ctx) {
			s.shape = shape{active: true, from: pixel, to: pixel}
		}
	case s.shape.active && input.Down:
		s.shape.to = pixel
		if input.Held.Shift {
			s.shape.to = regular(s.shapeTool(), s.shape.from, pixel)
		}
	case s.shape.active:
		s.paintShape(ctx)
		s.shape = noShape()
	}
}

// pending returns the pixels of the shape being dragged out.
func (s *State) pending() []image.Point {
	return shapePixels(s.shapeTool(), s.shape.from, s.shape.to, s.filled[s.tool])
}

// paintShape paints the shape dragged out, in the chosen colour, leaving
// out the pixels the sprite's template does not allow and those off the
// tile.
func (s *State) paintShape(ctx *frame.Context) {
	s.stroke = stroke{active: false, count: s.stroke.count + 1, last: s.shape.to, skipped: 0, pixels: 0}
	changed := s.changes(ctx, s.pending())
	if count(changed) == 0 {
		return
	}
	s.send(ctx, changed, s.shapeSentence(ctx.Docs, count(changed)))
}

// shapeName is a shape tool's shape with its article: "a line", "an
// ellipse".
func shapeName(tool Tool) string {
	name := strings.ToLower(toolLabel(tool))
	if tool == ToolEllipse {
		return "an " + name
	}

	return "a " + name
}

// shapeSentence says a shape drawn: which, of how many pixels, in which
// colour, on which sprite; or, drawn in clear, that it was cut out.
func (s *State) shapeSentence(docs frame.Docs, count int) string {
	if s.erasesBox() {
		return "Erased a box of " + pixels(count) + " from " + s.spriteName(docs)
	}
	what := shapeName(s.tool) + " of " + pixels(count)
	if s.color.IsClear() {
		return "Cut " + what + " out of " + s.spriteName(docs)
	}
	name, _ := s.colorName(docs, s.color)

	return "Drew " + what + " in " + name + " on " + s.spriteName(docs)
}

// shapeReadout is the line under the canvas while a shape is dragged out:
// the pixels it runs between, its size and its colour.
func (s *State) shapeReadout(docs frame.Docs) string {
	bounds := box(s.shape.from, s.shape.to)
	label := toolLabel(s.tool)
	if s.erasesBox() {
		label = "Erase a box"
	}
	line := fmt.Sprintf("%s from %d, %d to %d, %d · %d × %d", label, s.shape.from.X, s.shape.from.Y,
		s.shape.to.X, s.shape.to.Y, bounds.Dx(), bounds.Dy())
	if name, named := s.colorName(docs, s.color); named && !s.erasesBox() {
		line += " · " + name
	}

	return line
}

// drawPending draws the shape being dragged out as it will be painted: its
// pixels on the tile in the chosen colour, without those the sprite's
// template does not allow. In clear, each pixel is outlined instead.
func (s *State) drawPending(area *ebiten.Image, docs frame.Docs, size int) {
	limits := s.barrier(docs, size)
	chosen := s.paintColor()
	ink, shown := s.colors(docs).Color(chosen)
	for _, pixel := range s.pending() {
		if _, local, onSheet := s.split(docs, pixel); !onSheet || limits.blocks(local) {
			continue
		}
		rect := s.pixelRect(pixel, size)
		if chosen.IsClear() || !shown {
			ui.FillRect(area, rect, ui.ColorField())
			ui.StrokeRect(area, rect, ui.Hairline, ui.ColorSelect())

			continue
		}
		ui.FillRect(area, rect, ink)
	}
}
