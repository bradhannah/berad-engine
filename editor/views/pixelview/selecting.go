package pixelview

import (
	"fmt"
	"image"
	"image/color"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
)

// Select (increment 92) is one tool, as the Map's is: a click selects a
// thing, every painted pixel that touches the one pressed, whatever its
// colour, side by side or corner to corner; a drag selects what is painted
// in a box. A press on what is selected drags it, and the arrow keys move
// it a pixel at a time. A click on a clear pixel, Escape or another tool
// lets it go.

// What the pointer is doing with Select in hand.
type pointing int

const (
	pointingNothing pointing = iota
	// pointingBox drags a box out, or is a click until it leaves the pixel
	// it was pressed on.
	pointingBox
	// pointingMove drags what is selected.
	pointingMove
)

// pointer is a press with Select that is not let go yet: the pixel pressed
// and the one it reaches now. moved is how far what is selected has been
// dragged, stepped whether the drag has taken a step, and painted whether
// that has painted anything. losing says what was lost by letting go at the
// press.
type pointer struct {
	doing            pointing
	from, to         image.Point
	moved            image.Point
	stepped, painted bool
	losing           string
}

func noPointer() pointer { return pressed(pointingNothing, image.Pt(0, 0), "") }

// pressed is a press on a pixel.
func pressed(doing pointing, pixel image.Point, losing string) pointer {
	return pointer{
		doing: doing, from: pixel, to: pixel, moved: image.Pt(0, 0), stepped: false, painted: false, losing: losing,
	}
}

// outlineSelected and outlineEdge are how thick the blue round what is
// selected is to each side, and the white beyond it.
const (
	outlineSelected = 1
	outlineEdge     = 2
)

// updateSelect presses, drags and lets go with Select. A press on what is
// selected drags it, past the sheet's edge too; one anywhere else lets go
// of it and begins a box, or a click.
func (s *State) updateSelect(input *ui.Input, ctx *frame.Context, pixel image.Point) {
	if input.Pressed && s.pointer.doing == pointingNothing && input.Cursor.In(s.canvas()) {
		s.press(ctx, pixel)
	}
	if s.pointer.doing == pointingNothing {
		return
	}
	s.pointer.to = pixel
	if s.pointer.doing == pointingMove {
		s.dragSelected(ctx)
	}
	if input.Down {
		return
	}
	done := s.pointer
	s.pointer = noPointer()
	switch {
	case done.doing != pointingBox:
	case done.from == done.to:
		s.selectThing(ctx, done.from, done.losing)
	default:
		s.selectBox(ctx, box(done.from, done.to), done.losing)
	}
}

// press begins a drag of what is selected, or a box.
func (s *State) press(ctx *frame.Context, pixel image.Point) {
	if s.selected != nil && !s.selected.unsettled() && s.selected.step().holds(pixel, s.selected.boxed) {
		s.pointer = pressed(pointingMove, pixel, "")

		return
	}
	losing, _ := s.losing(ctx.Docs)
	s.letGo(ctx)
	if _, _, ok := s.wholeTile(ctx); ok {
		s.pointer = pressed(pointingBox, pixel, losing)
	}
}

// dragSelected moves what is selected to where the pointer is, as one step
// of undo however far the drag goes.
func (s *State) dragSelected(ctx *frame.Context) {
	moved := s.pointer.to.Sub(s.pointer.from)
	if moved == s.pointer.moved || s.selected.unsettled() {
		return
	}
	next := s.selected.step().moved(moved.Sub(s.pointer.moved))
	painted := s.take(ctx, next, s.pointer.stepped, s.moveSaid(ctx.Docs, moved))
	s.pointer.moved, s.pointer.stepped, s.pointer.painted = moved, true, s.pointer.painted || painted
}

// selectKeys handles the arrow keys, which move what is selected a pixel
// at a time, and Escape, which puts back what is being dragged, drops the
// box being dragged out or lets go of what is selected. While the frames
// play an arrow key stops them, as a press on the canvas does, and moves
// nothing: the frame that would move is not the one showing.
func (s *State) selectKeys(input *ui.Input, ctx *frame.Context) {
	if s.tool != ToolSelect {
		return
	}
	held := s.selected != nil || s.pointer.doing != pointingNothing
	if held && input.Consume(ui.KeyEscape, ui.Plain()) {
		s.escapeSelect(ctx)
	}
	if s.selected == nil || s.pointer.doing != pointingNothing {
		return
	}
	if !input.IsDown(s.selected.holding) {
		s.selected.holding = ""
	}
	for _, arrow := range arrows() {
		for input.Consume(arrow.key, ui.Plain()) {
			if s.play.on {
				s.play.on = false

				return
			}
			if !s.selected.unsettled() {
				s.nudge(input, ctx, arrow.key, arrow.by)
			}
		}
	}
}

// arrow is an arrow key and the way it moves.
type arrow struct {
	key ui.Key
	by  image.Point
}

func arrows() []arrow {
	return []arrow{
		{ui.KeyUp, image.Pt(0, -1)}, {ui.KeyDown, image.Pt(0, 1)},
		{ui.KeyLeft, image.Pt(-1, 0)}, {ui.KeyRight, image.Pt(1, 0)},
	}
}

// nudge moves what is selected a pixel. The repeats of a key held down go
// on with the step it began.
func (s *State) nudge(input *ui.Input, ctx *frame.Context, key ui.Key, by image.Point) {
	held := s.selected
	goesOn := held.holding == key && held.now > 0
	next := held.step().moved(by)
	since := by
	if goesOn {
		since = next.by.Sub(held.steps[held.now-1].by)
	}
	s.take(ctx, next, goesOn, s.moveSaid(ctx.Docs, since))
	held.holding = ""
	if input.IsDown(key) {
		held.holding = key
	}
}

// escapeSelect puts back what is being dragged, by undoing the drag if it
// painted anything, drops a box being dragged out, or lets go of what is
// selected.
func (s *State) escapeSelect(ctx *frame.Context) {
	dragged := s.pointer
	s.pointer = noPointer()
	switch dragged.doing {
	case pointingBox:
	case pointingMove:
		if dragged.painted {
			ctx.Requests.Undo(ctx.Frame.ReportStep("Undid"))
		} else if dragged.stepped {
			s.selected.now--
		}
	case pointingNothing:
		s.letGo(ctx)
	}
}

// selectThing selects every painted pixel that touches the one clicked,
// and those that touch them, across the tiles of a pattern. A clear pixel,
// or one off the sheet, selects nothing.
func (s *State) selectThing(ctx *frame.Context, clicked image.Point, losing string) {
	sheet, read := s.readSheet(ctx.Docs)
	if !read || sheet.at(clicked).IsClear() {
		return
	}
	seen := map[image.Point]bool{clicked: true}
	queue := []image.Point{clicked}
	for at := 0; at < len(queue); at++ {
		for _, away := range touching() {
			next := queue[at].Add(away)
			if !seen[next] && !sheet.at(next).IsClear() {
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}
	pixels := make([]heldPixel, 0, len(queue))
	area := box(clicked, clicked)
	for _, at := range queue {
		pixels = append(pixels, heldPixel{at: at, color: sheet.at(at)})
		area = area.Union(box(at, at))
	}
	s.lift(ctx.Docs, sheet, pixels, area, false)
	ctx.Frame.Status("Selected " + s.selected.selectedSaid() + " of " + s.drawingSaid(ctx.Docs) + after(losing))
}

// touching lists the ways from a pixel to the eight round it.
func touching() []image.Point {
	return []image.Point{
		{X: -1, Y: -1}, {X: 0, Y: -1}, {X: 1, Y: -1}, {X: -1, Y: 0}, {X: 1, Y: 0}, {X: -1, Y: 1}, {X: 0, Y: 1}, {X: 1, Y: 1},
	}
}

// selectBox selects the painted pixels in a box. One with none in it
// selects nothing, and says so.
func (s *State) selectBox(ctx *frame.Context, area image.Rectangle, losing string) {
	sheet, read := s.readSheet(ctx.Docs)
	area = area.Intersect(sheet.bounds)
	if !read || area.Empty() {
		return
	}
	var pixels []heldPixel
	for row := area.Min.Y; row < area.Max.Y; row++ {
		for col := area.Min.X; col < area.Max.X; col++ {
			at := image.Pt(col, row)
			if held := sheet.at(at); !held.IsClear() {
				pixels = append(pixels, heldPixel{at: at, color: held})
			}
		}
	}
	if len(pixels) == 0 {
		ctx.Frame.Status("Nothing is painted in that box, so nothing is selected" + after(losing))

		return
	}
	s.lift(ctx.Docs, sheet, pixels, area, true)
	ctx.Frame.Status("Selected " + s.selected.selectedSaid() + " of " + s.drawingSaid(ctx.Docs) + after(losing))
}

// selectReadout is the line under the canvas while a box is dragged out.
func (s *State) selectReadout() string {
	area := box(s.pointer.from, s.pointer.to)

	return fmt.Sprintf("Select a box from %d, %d to %d, %d · %d × %d", s.pointer.from.X, s.pointer.from.Y,
		s.pointer.to.X, s.pointer.to.Y, area.Dx(), area.Dy())
}

// selectedHelp is what the line under the canvas says while something is
// selected and the pointer is off the drawing.
const selectedHelp = "The arrow keys move what is selected a pixel at a time, and dragging it moves it freely. " +
	"Escape lets go."

// boxing reports whether a box is being dragged out.
func (s *State) boxing() bool {
	return s.pointer.doing == pointingBox && s.pointer.from != s.pointer.to
}

// selectedInHand is what the status bar adds while something is selected:
// how many pixels, and how many of them are painted nowhere where they are.
func (s *State) selectedInHand(docs frame.Docs) []string {
	if s.selected == nil {
		return nil
	}
	_, gone := s.nowhere(docs, s.selected, s.selected.step())
	if gone.all() == 0 {
		return []string{s.selected.selectedSaid() + " selected"}
	}
	said := strconv.Itoa(len(s.selected.step().pixels)) + " selected"
	if gone.past > 0 {
		said += ", " + strconv.Itoa(gone.past) + " past the edge"
	}
	if gone.blocked > 0 {
		said += ", " + strconv.Itoa(gone.blocked) + " not allowed"
	}

	return []string{said}
}

// selectedNote says under the canvas what becomes of the selected pixels
// that are painted nowhere where they are, while there are any.
func (s *State) selectedNote(docs frame.Docs) string {
	if s.selected == nil {
		return ""
	}
	_, gone := s.nowhere(docs, s.selected, s.selected.step())
	if gone.all() == 0 {
		return ""
	}

	return s.lostSaid(docs, gone) + ", lost when you let go unless you move " + itOrThem(gone.all()) + " back."
}

// boxEdges is the outline of a box, as lines of no thickness along the
// edges of its pixels.
func boxEdges(area image.Rectangle) []image.Rectangle {
	return []image.Rectangle{
		{Min: area.Min, Max: image.Pt(area.Max.X, area.Min.Y)},
		{Min: image.Pt(area.Min.X, area.Max.Y), Max: area.Max},
		{Min: area.Min, Max: image.Pt(area.Min.X, area.Max.Y)},
		{Min: image.Pt(area.Max.X, area.Min.Y), Max: area.Max},
	}
}

// pixelEdges is the outline of a thing: each side of its pixels that has
// none of them beyond it.
func pixelEdges(pixels []heldPixel) []image.Rectangle {
	within := make(map[image.Point]bool, len(pixels))
	for _, held := range pixels {
		within[held.at] = true
	}
	var edges []image.Rectangle
	for _, held := range pixels {
		for side, edge := range boxEdges(box(held.at, held.at)) {
			beyond := []image.Point{{X: 0, Y: -1}, {X: 0, Y: 1}, {X: -1, Y: 0}, {X: 1, Y: 0}}[side]
			if !within[held.at.Add(beyond)] {
				edges = append(edges, edge)
			}
		}
	}

	return edges
}

// drawSelected draws the outline round what is selected, or round the box
// being dragged out, and faintly the pixels painted nowhere. Nothing shows
// while the frames play, since the frame it is on is not the one showing.
func (s *State) drawSelected(area *ebiten.Image, docs frame.Docs, size int) {
	if s.boxing() {
		sheet := image.Rectangle{Min: image.Pt(0, 0), Max: s.sheetSize.Mul(size)}
		if over := box(s.pointer.from, s.pointer.to).Intersect(sheet); !over.Empty() {
			s.drawOutline(area, boxEdges(over), image.Pt(0, 0), size)
		}
	}
	if s.selected == nil || s.play.on {
		return
	}
	step := s.selected.step()
	if unpainted, gone := s.nowhere(docs, s.selected, step); gone.all() > 0 {
		colors := s.colors(docs)
		for _, held := range unpainted {
			if ink, shown := colors.Color(held.color); shown {
				ui.FillRect(area, s.pixelRect(held.at, size), faint(ink))
			}
		}
	}
	s.drawOutline(area, step.outline, step.by, size)
}

// faint is a colour as what is painted nowhere is drawn in it.
func faint(ink color.NRGBA) color.NRGBA {
	ink.A = uint8(float32(ink.A) * faintShown)

	return ink
}

// drawOutline draws lines along the edges of the sheet's pixels, blue with
// white to each side, so that they show on any colour.
func (s *State) drawOutline(area *ebiten.Image, edges []image.Rectangle, moved image.Point, size int) {
	for _, pass := range []struct {
		thick int
		ink   color.RGBA
	}{{outlineEdge, ui.ColorField()}, {outlineSelected, ui.ColorSelect()}} {
		for _, edge := range edges {
			from, to := s.pixelRect(edge.Min.Add(moved), size).Min, s.pixelRect(edge.Max.Add(moved), size).Min
			ui.FillRect(area, image.Rectangle{Min: from, Max: to}.Inset(-pass.thick), pass.ink)
		}
	}
}

// What input scripts ask about what is selected.
const (
	selectedState     = "selected"
	selectedAtState   = "selected-at"
	selectedLostState = "selected-lost"
)

// hasSelected answers input scripts about what is selected: "selected:165"
// for how many pixels, none being "selected:0"; "selected-at:4,5" for the
// top-left corner of the box round it; and "selected-lost:12" for how many
// of them are painted nowhere where they are.
func (s *State) hasSelected(kind, value string, docs frame.Docs) bool {
	if s.selected == nil {
		return kind == selectedState && value == "0"
	}
	step := s.selected.step()
	switch kind {
	case selectedState:
		return value == strconv.Itoa(len(step.pixels))
	case selectedAtState:
		corner := step.area.Min.Add(step.by)

		return value == fmt.Sprintf("%d,%d", corner.X, corner.Y)
	}
	_, gone := s.nowhere(docs, s.selected, step)

	return value == strconv.Itoa(gone.all())
}
