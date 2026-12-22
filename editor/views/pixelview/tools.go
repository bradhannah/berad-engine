package pixelview

import (
	"image"
	"slices"
	"strconv"

	"github.com/bradhannah/berad-engine/editor/client"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// Tool is what pressing on the tile does.
type Tool string

// Tools.
const (
	ToolPencil     Tool = "pencil"
	ToolEraser     Tool = "eraser"
	ToolLine       Tool = "line"
	ToolRectangle  Tool = "rectangle"
	ToolEllipse    Tool = "ellipse"
	ToolFill       Tool = "fill"
	ToolEyedropper Tool = "eyedropper"
	ToolSelect     Tool = "select"
)

// The tools' groups, by job, as the left panel heads them (increment 69).
const (
	groupSelect = "SELECT"
	groupDraw   = "DRAW"
	groupShapes = "SHAPES"
	groupFill   = "FILL AND PICK"
)

type toolInfo struct {
	tool  Tool
	label string
	key   ui.Key
	help  string
	group string
}

// tools lists the tools in the left panel's order, each with the letter
// that chooses it and the group it is listed under.
func tools() []toolInfo {
	return []toolInfo{
		{
			ToolSelect, "Select", "S",
			"Click a drawing to select all of it, or drag a box round part of it. Drag what is selected to move it.",
			groupSelect,
		},
		{ToolPencil, "Pencil", "B", "Drag to paint pixels in the chosen colour.", groupDraw},
		{ToolEraser, "Eraser", "E", "Drag to clear pixels. F switches between a pixel and a box.", groupDraw},
		{ToolLine, "Line", "L", "Drag to draw a line. Shift keeps it flat, upright or at 45 degrees.", groupShapes},
		{
			ToolRectangle, "Rectangle", "R",
			"Drag to draw a rectangle. Shift keeps it square. F switches between outline and filled.", groupShapes,
		},
		{
			ToolEllipse, "Ellipse", "O",
			"Drag to draw an ellipse. Shift keeps it a circle. F switches between outline and filled.", groupShapes,
		},
		{ToolFill, "Fill", "G", "Click to fill the pixels of one colour that touch, side by side.", groupFill},
		{ToolEyedropper, "Eyedropper", "I", "Click a pixel to paint with its colour.", groupFill},
	}
}

// isShape reports whether a tool draws a shape by dragging it out, and
// hasFill whether its shape can be filled.
func isShape(tool Tool) bool { return tool == ToolLine || hasFill(tool) }

func hasFill(tool Tool) bool { return tool == ToolRectangle || tool == ToolEllipse }

// hasChoice reports whether a tool has a choice of two under the tools: a
// rectangle or an ellipse in outline or filled, and the Eraser taking a
// pixel or a box.
func hasChoice(tool Tool) bool { return hasFill(tool) || tool == ToolEraser }

// choiceKey switches the tool in hand to the other of its two
// (increment 75): a rectangle or an ellipse between outline and filled, the
// Eraser between a pixel and a box.
const choiceKey = ui.KeyF

// switchChoice sets the tool in hand to the other of its two and says
// which, since the panel that shows the choice may be folded.
func (s *State) switchChoice(ctx *frame.Context) {
	s.filled[s.tool] = !s.filled[s.tool]
	filled := s.filled[s.tool]
	said := "The " + toolLabel(s.tool) + " is in outline"
	switch {
	case s.tool == ToolEraser && filled:
		said = "The Eraser takes a box"
	case s.tool == ToolEraser:
		said = "The Eraser takes a pixel"
	case filled:
		said = "The " + toolLabel(s.tool) + " is filled"
	}
	ctx.Frame.Status(said)
}

// erasesBox reports whether the Eraser is in hand and set to take a box:
// dragged out from corner to corner, every pixel inside is cleared on
// letting go, as one step.
func (s *State) erasesBox() bool { return s.tool == ToolEraser && s.filled[ToolEraser] }

// shapeTool is the shape being dragged out: the tool in hand, or for the
// Eraser taking a box, a rectangle.
func (s *State) shapeTool() Tool {
	if s.erasesBox() {
		return ToolRectangle
	}

	return s.tool
}

// paints reports whether a tool paints with the chosen colour.
func paints(tool Tool) bool { return tool == ToolPencil || tool == ToolFill || isShape(tool) }

// toolHelp says what a tool does.
func toolHelp(tool Tool) string {
	for _, info := range tools() {
		if info.tool == tool {
			return info.help
		}
	}

	return ""
}

// paintColor is the colour the current tool paints: clear for the eraser.
func (s *State) paintColor() art.ColorRef {
	if s.tool == ToolEraser {
		return clearColor()
	}

	return s.color
}

// paintable reports whether the current tool can paint: not with a ramp
// chosen without one of its shades.
func (s *State) paintable(ctx *frame.Context) bool {
	if s.putTogether(ctx.Docs) {
		ctx.Frame.Refuse("This piece is put together from the others. Draw it by hand to paint on it.")

		return false
	}
	if s.refuseNoColour(ctx) {
		return false
	}
	if color := s.paintColor(); color.IsClear() || !color.Shade.IsZero() {
		return true
	}
	ctx.Frame.Refuse("Choose a shade to paint with")

	return false
}

// updateStroke paints with the pencil or the eraser: a press paints a pixel,
// and dragging paints the pixels on a line to each new one. Every command of
// a stroke shares its gesture, so the stroke undoes as one step.
func (s *State) updateStroke(input *ui.Input, ctx *frame.Context, pixel image.Point, onTile bool) {
	switch {
	case input.Pressed && onTile && !s.stroke.active:
		if !s.paintable(ctx) {
			return
		}
		s.stroke = stroke{active: true, count: s.stroke.count + 1, last: pixel, skipped: 0, pixels: 0}
		s.paint(ctx, []image.Point{pixel})
	case s.stroke.active && input.Down && pixel != s.stroke.last:
		s.paint(ctx, linePixels(s.stroke.last, pixel)[1:])
		s.stroke.last = pixel
	}
}

// paint sends one command for the pixels on the tile whose colour would
// change, skipping those the sprite's template does not allow.
func (s *State) paint(ctx *frame.Context, pixels []image.Point) {
	changed := s.changes(ctx, pixels)
	if count(changed) == 0 {
		return
	}
	s.stroke.pixels += count(changed)
	s.send(ctx, changed, s.paintSentence(ctx.Docs, "Painted", s.stroke.pixels))
}

// tileChange is the pixels of one tile a stroke, a fill or a shape changes,
// counted from the tile's own corner.
type tileChange struct {
	tile   ids.ULID
	pixels []artplugin.Pixel
}

// count is how many pixels changes change in all.
func count(changed []tileChange) int {
	total := 0
	for _, each := range changed {
		total += len(each.pixels)
	}

	return total
}

// send sends one paint command for each tile changed, all in the current
// gesture, so a stroke across a pattern's tiles is still one undo step.
func (s *State) send(ctx *frame.Context, changed []tileChange, says string) {
	for _, each := range changed {
		s.commandSaying(ctx, each.tile, artplugin.PaintEdit, s.gesture(), says, artplugin.PaintArgs{Pixels: each.pixels},
			nil)
	}
}

// changes returns those of the sheet's pixels whose colour the current
// tool would change, tile by tile, leaving out, and telling the author of,
// those the sprite's template does not allow. Pixels off the sheet are
// passed over.
func (s *State) changes(ctx *frame.Context, pixels []image.Point) []tileChange {
	size, sized := s.tileSize(ctx.Docs)
	if !sized {
		return nil
	}
	color := s.paintColor()
	limits := s.barrier(ctx.Docs, size)
	var changed []tileChange
	skipped := 0
	for _, pixel := range pixels {
		tileID, local, onSheet := s.split(ctx.Docs, pixel)
		current, read := tileColor(ctx.Docs, tileID, local)
		switch {
		case !onSheet || !read || current == color:
		case limits.blocks(local):
			skipped++
		default:
			painted := artplugin.Pixel{Col: local.X, Row: local.Y, Color: color}
			index := slices.IndexFunc(changed, func(each tileChange) bool { return each.tile == tileID })
			if index < 0 {
				changed = append(changed, tileChange{tile: tileID, pixels: nil})
				index = len(changed) - 1
			}
			changed[index].pixels = append(changed[index].pixels, painted)
		}
	}
	s.skipped(ctx, skipped)

	return changed
}

// tileColor returns the colour of one of a tile's pixels.
func tileColor(docs frame.Docs, tileID ids.ULID, pixel image.Point) (art.ColorRef, bool) {
	ref, found := clearColor(), false
	docs.View(tileID, func(document client.Document) {
		if tileDoc, isTile := document.Model.(*artplugin.TileDocument); isTile {
			at, err := tileDoc.Tile.At(pixel.X, pixel.Y)
			ref, found = at, err == nil
		}
	})

	return ref, found
}

// paintSentence says a stroke or a fill: how many pixels, in which colour,
// on which sprite, or that they were erased (increment 51).
func (s *State) paintSentence(docs frame.Docs, did string, pixels int) string {
	counted := strconv.Itoa(pixels) + " pixels"
	if pixels == 1 {
		counted = "1 pixel"
	}
	color := s.paintColor()
	if color.IsClear() {
		return "Erased " + counted + " on " + s.spriteName(docs)
	}
	name, _ := s.colorName(docs, color)

	return did + " " + counted + " of " + name + " on " + s.spriteName(docs)
}

// fill paints a pixel and every pixel joined to it, side by side, in its
// colour, as one command and one undo step. It never enters a pixel the
// sprite's template does not allow, and stays on the tile pressed: a fill
// does not run from one tile of a pattern into the next.
func (s *State) fill(ctx *frame.Context, pressed image.Point) {
	tileID, start, ok := s.split(ctx.Docs, pressed)
	size, sized := s.tileSize(ctx.Docs)
	if !ok || !sized || !s.paintable(ctx) {
		return
	}
	color := s.paintColor()
	limits := s.barrier(ctx.Docs, size)
	if limits.blocks(start) {
		ctx.Frame.Refuse(s.templateName(ctx.Docs) + " does not allow painting there")

		return
	}
	var region []image.Point
	ctx.Docs.View(tileID, func(document client.Document) {
		if tileDoc, isTile := document.Model.(*artplugin.TileDocument); isTile {
			region = fillRegion(tileDoc.Tile, start, color, limits.blocks)
		}
	})
	if len(region) == 0 {
		return
	}
	pixels := make([]artplugin.Pixel, 0, len(region))
	for _, pixel := range region {
		pixels = append(pixels, artplugin.Pixel{Col: pixel.X, Row: pixel.Y, Color: color})
	}
	s.stroke.count++
	says := s.paintSentence(ctx.Docs, "Filled", len(pixels))
	s.commandSaying(ctx, tileID, artplugin.PaintEdit, s.gesture(), says, artplugin.PaintArgs{Pixels: pixels}, nil)
}

// fillRegion returns the pixels a fill from start paints: start, and every
// pixel of its colour joined to it side by side, within the tile and not
// blocked. It returns none when start is already the fill's colour.
func fillRegion(tile *art.Tile, start image.Point, color art.ColorRef, blocked func(image.Point) bool) []image.Point {
	target, err := tile.At(start.X, start.Y)
	if err != nil || target == color {
		return nil
	}
	size := tile.Size()
	seen := make([]bool, size*size)
	seen[start.Y*size+start.X] = true
	queue := []image.Point{start}
	var region []image.Point
	for len(queue) > 0 {
		pixel := queue[0]
		queue = queue[1:]
		region = append(region, pixel)
		for _, side := range []image.Point{image.Pt(1, 0), image.Pt(-1, 0), image.Pt(0, 1), image.Pt(0, -1)} {
			next := pixel.Add(side)
			if next.X < 0 || next.Y < 0 || next.X >= size || next.Y >= size || seen[next.Y*size+next.X] ||
				blocked(next) {
				continue
			}
			if ref, atErr := tile.At(next.X, next.Y); atErr == nil && ref == target {
				seen[next.Y*size+next.X] = true
				queue = append(queue, next)
			}
		}
	}

	return region
}

// pick chooses the colour of a pixel to paint with: a colour that has moved
// at its new place. A colour that cannot be found is not chosen, and nor is a
// loose colour, which names no palette and is not painted with.
func (s *State) pick(ctx *frame.Context, pixel image.Point) {
	ref, ok := s.pixelColor(ctx.Docs, pixel)
	if !ok {
		return
	}
	if ref.IsLoose() {
		ctx.Frame.Refuse("A loose colour, " + ref.Value.String() + ", names no palette: repaint it with a palette colour")

		return
	}
	name, named := s.colorName(ctx.Docs, ref)
	if !named {
		ctx.Frame.Refuse("That pixel's colour cannot be found in its palette")

		return
	}
	if found, has := palette(ctx.Docs, ref.Palette); has && !ref.IsClear() {
		if ramp, placed := found.Place(ref.Shade); placed {
			ref = art.Named(ref.Palette, ramp, ref.Shade)
		}
	}
	s.choose(ref)
	ctx.Frame.Status("Painting with " + name)
}

// linePixels returns the pixels on a line from one pixel to another, both
// included, so a fast drag leaves no gaps.
func linePixels(from, to image.Point) []image.Point {
	deltaX, deltaY := abs(to.X-from.X), -abs(to.Y-from.Y)
	stepX, stepY := sign(to.X-from.X), sign(to.Y-from.Y)
	balance := deltaX + deltaY
	pixels := []image.Point{from}
	for point := from; point != to; {
		doubled := ui.Half * balance
		if doubled >= deltaY {
			balance += deltaY
			point.X += stepX
		}
		if doubled <= deltaX {
			balance += deltaX
			point.Y += stepY
		}
		pixels = append(pixels, point)
	}

	return pixels
}

func abs(value int) int {
	if value < 0 {
		return -value
	}

	return value
}

func sign(value int) int {
	switch {
	case value > 0:
		return 1
	case value < 0:
		return -1
	}

	return 0
}
