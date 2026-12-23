package pixelview

import (
	"image"
	"slices"
	"strconv"
	"strings"

	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// What Select has selected (increment 92): painted pixels lifted off the
// sheet and held over it. They move as one, by the arrow keys or by
// dragging them, and turn over, and what they pass over comes back when
// they move on, since what is under them is kept apart until they are let
// go. Pixels moved past the sheet's edge, or onto one the sprite's template
// does not allow, are painted nowhere and kept all the same: they come back
// when they are moved back, and are lost on letting go.
//
// Each step is painted as it is taken, so the sprite always holds what the
// canvas shows, and is one step of undo. The selection remembers the steps
// it took, and after an undo or a redo finds the one the sprite now shows.
// When it shows none of them, something else changed the drawing, and the
// selection is let go.

// heldPixel is one painted pixel that is selected: its place on the sheet
// before its step moves it, and its colour.
type heldPixel struct {
	at    image.Point
	color art.ColorRef
}

// carried is what is selected at one step: its pixels, the box round them,
// the outline round what is selected, and how far all of it has moved.
type carried struct {
	pixels  []heldPixel
	area    image.Rectangle
	outline []image.Rectangle
	by      image.Point
}

// newCarried is a step that has not moved. The outline of a box is the box,
// and that of a thing runs round its pixels.
func newCarried(pixels []heldPixel, area image.Rectangle, boxed bool) carried {
	made := carried{pixels: pixels, area: area, outline: nil, by: image.Pt(0, 0)}
	if boxed {
		made.outline = boxEdges(area)

		return made
	}
	made.outline = pixelEdges(pixels)

	return made
}

// moved is the step moved further.
func (c carried) moved(by image.Point) carried {
	c.by = c.by.Add(by)

	return c
}

// turned is the step turned over within the box round it, left to right or
// top to bottom.
func (c carried) turned(across, boxed bool) carried {
	area := c.area.Add(c.by)
	pixels := make([]heldPixel, 0, len(c.pixels))
	for _, held := range c.pixels {
		place := held.at.Add(c.by)
		if across {
			place.X = area.Min.X + area.Max.X - 1 - place.X
		} else {
			place.Y = area.Min.Y + area.Max.Y - 1 - place.Y
		}
		pixels = append(pixels, heldPixel{at: place, color: held.color})
	}

	return newCarried(pixels, area, boxed)
}

// holds reports whether a pixel is on what is selected: anywhere in a box,
// or on one of a thing's own pixels.
func (c carried) holds(pixel image.Point, boxed bool) bool {
	from := pixel.Sub(c.by)
	if boxed {
		return from.In(c.area)
	}

	return slices.ContainsFunc(c.pixels, func(held heldPixel) bool { return held.at == from })
}

// selection is what is selected, over what lies under it.
type selection struct {
	// boxed is whether it was dragged round as a box, not clicked as a
	// thing; drawings is the sheet's drawings it was picked up from.
	// size is how many pixels each of them is across.
	boxed    bool
	drawings []ids.ULID
	size     int
	// first is the sheet as it was, and under the same without what is
	// selected.
	first, under sheetArt
	// steps is what was selected after each step, and now the one shown.
	steps []carried
	now   int
	// sending counts the paints on their way; stale is set when a document
	// changed since the sheet was last compared with the step shown.
	sending int
	stale   bool
	// waited counts the frames the sheet has shown none of the steps, since
	// a document last changed.
	waited int
	// holding is the arrow key held down since the last step, whose repeats
	// go on with that step.
	holding ui.Key
}

// settleFrames is how many frames the sheet may show none of the steps
// before what is selected is let go: an undo of a step of several paints,
// as a drag's or one across a pattern's tiles is, reaches the window a
// paint at a time, and a frame can fall between two of them.
const settleFrames = 10

// unsettled reports whether the sheet shows none of the steps, for now:
// nothing is moved, turned over or cut meanwhile.
func (h *selection) unsettled() bool { return h.waited > 0 }

// changed has the sheet compared with the steps again, and the wait for
// the rest of an undo begun afresh.
func (h *selection) changed() { h.stale, h.waited = true, min(h.waited, 1) }

// step is what is selected now.
func (h *selection) step() carried { return h.steps[h.now] }

// lost counts a step's pixels that are painted nowhere: those past the
// sheet's edge, and those where the template allows none.
type lost struct{ past, blocked int }

func (l lost) all() int { return l.past + l.blocked }

// landing is what becomes of a selected pixel at a place.
type landing int

const (
	lands landing = iota
	landsPast
	landsBlocked
)

// landings says what becomes of a selected pixel at a place on the sheet.
// One the template does not allow is painted nowhere, but for one that was
// painted there when it was picked up, which may go back.
func (s *State) landings(docs frame.Docs, held *selection) func(place image.Point, color art.ColorRef) landing {
	limits := s.barrier(docs, held.size)
	limits.erasing = false

	return func(place image.Point, color art.ColorRef) landing {
		switch {
		case !place.In(held.under.bounds):
			return landsPast
		case limits.blocks(image.Pt(place.X%held.size, place.Y%held.size)) && held.first.at(place) != color:
			return landsBlocked
		}

		return lands
	}
}

// laid is the sheet with a step's pixels laid over what is under them,
// where they are painted.
func (s *State) laid(docs frame.Docs, held *selection, step carried) sheetArt {
	becomes := s.landings(docs, held)
	sheet := held.under.clone()
	for _, pixel := range step.pixels {
		if place := pixel.at.Add(step.by); becomes(place, pixel.color) == lands {
			sheet.set(place, pixel.color)
		}
	}

	return sheet
}

// nowhere lists a step's pixels that are painted nowhere, each where it
// would be, and counts them. It is asked several times a frame, so a step
// all on the sheet of a sprite drawn to no template is not counted through.
func (s *State) nowhere(docs frame.Docs, held *selection, step carried) ([]heldPixel, lost) {
	var pixels []heldPixel
	counted := lost{past: 0, blocked: 0}
	if _, templated := s.templateID(docs); !templated && step.area.Add(step.by).In(held.under.bounds) {
		return pixels, counted
	}
	becomes := s.landings(docs, held)
	for _, pixel := range step.pixels {
		place := pixel.at.Add(step.by)
		switch becomes(place, pixel.color) {
		case lands:
			continue
		case landsPast:
			counted.past++
		case landsBlocked:
			counted.blocked++
		}
		pixels = append(pixels, heldPixel{at: place, color: pixel.color})
	}

	return pixels, counted
}

// lift selects painted pixels of a sheet, with the box round them. Nothing
// is painted: the sheet looks the same with them lifted.
func (s *State) lift(docs frame.Docs, sheet sheetArt, pixels []heldPixel, area image.Rectangle, boxed bool) {
	under := sheet.clone()
	for _, held := range pixels {
		under.set(held.at, clearColor())
	}
	s.hold(docs, sheet, under, newCarried(pixels, area, boxed), boxed)
}

// lay selects pixels that were on the clipboard and paints them over the
// sheet, as one step of undo. losing is what is said of the pixels lost by
// letting go of what was selected before.
func (s *State) lay(
	ctx *frame.Context, sheet sheetArt, pixels []heldPixel, area image.Rectangle, boxed bool, losing string,
) {
	s.hold(ctx.Docs, sheet, sheet, newCarried(pixels, area, boxed), boxed)
	held := s.selected
	says := "Pasted " + held.selectedSaid() + " on " + s.drawingSaid(ctx.Docs)
	s.newStep()
	s.paintSelected(ctx, held, s.sheetChanges(ctx.Docs, sheet, s.laid(ctx.Docs, held, held.step())), says)
	if _, gone := s.nowhere(ctx.Docs, held, held.step()); gone.all() > 0 {
		says += ", " + s.lostSaid(ctx.Docs, gone)
	}
	ctx.Frame.Status(says + losing)
}

// hold selects a first step over a sheet as it was and what lies under it.
func (s *State) hold(docs frame.Docs, first, under sheetArt, step carried, boxed bool) {
	size, _ := s.tileSize(docs)
	s.selected = &selection{
		boxed: boxed, drawings: s.sheetDrawings(docs), size: size, first: first, under: under,
		steps: []carried{step}, now: 0, sending: 0, stale: false, waited: 0, holding: "",
	}
}

// sheetNow is the sheet as it is with every paint on its way made: the step
// shown while something is selected, and otherwise what the tiles hold.
func (s *State) sheetNow(docs frame.Docs) (sheetArt, bool) {
	if s.selected == nil {
		return s.readSheet(docs)
	}

	return s.laid(docs, s.selected, s.selected.step()), true
}

// take takes a step: it paints what the step changes, and says it. A step
// that goes on with the one before it, as a drag's do, shares its place
// among the steps and its undo. It reports whether anything was painted: a
// step that moves only what is past the edge paints nothing, and is none to
// undo.
func (s *State) take(ctx *frame.Context, next carried, goesOn bool, says string) bool {
	held := s.selected
	from := s.laid(ctx.Docs, held, held.step())
	_, before := s.nowhere(ctx.Docs, held, held.step())
	if !goesOn {
		s.newStep()
		held.steps = append(slices.Clip(held.steps[:held.now+1]), next)
		held.now++
	}
	held.steps[held.now] = next
	changed := s.sheetChanges(ctx.Docs, from, s.laid(ctx.Docs, held, next))
	s.paintSelected(ctx, held, changed, says)
	if _, after := s.nowhere(ctx.Docs, held, next); after.blocked > 0 && after.blocked != before.blocked {
		ctx.Frame.Status(pixels(after.blocked) + " skipped: " + s.templateName(ctx.Docs) + " does not allow painting there")
	}

	return len(changed) > 0
}

// newStep begins another step of undo.
func (s *State) newStep() {
	s.stroke = stroke{active: false, count: s.stroke.count + 1, last: image.Pt(0, 0), skipped: 0, pixels: 0}
}

// paintSelected sends a step's paints, one for each tile it changes, and
// counts them until each is answered.
func (s *State) paintSelected(ctx *frame.Context, held *selection, changed []tileChange, says string) {
	for _, each := range changed {
		held.sending++
		answered := func() { held.sending-- }
		s.commandAsking(ctx, sent{document: each.tile, edit: artplugin.PaintEdit, gesture: s.gesture(), says: says},
			artplugin.PaintArgs{Pixels: each.pixels}, func(protocol.Result) { answered() }, func() {
				answered()
				held.stale = true
			})
	}
}

// checkSelected lets go of what is selected once the canvas shows other
// drawings, and after a change finds the step the sheet now shows, as an
// undo or a redo leaves it. While it shows none of them, more of the undo
// may be on its way; past settleFrames, or once the sheet is as it was
// before anything was selected or pasted, it is let go.
func (s *State) checkSelected(ctx *frame.Context) {
	held := s.selected
	if held == nil {
		return
	}
	if !slices.Equal(held.drawings, s.sheetDrawings(ctx.Docs)) {
		s.letGo(ctx)

		return
	}
	if !held.stale || held.sending > 0 {
		return
	}
	sheet, read := s.readSheet(ctx.Docs)
	if !read {
		s.forget()

		return
	}
	for _, step := range nearest(held.now, len(held.steps)) {
		if s.laid(ctx.Docs, held, held.steps[step]).equal(sheet) {
			if step != held.now {
				held.now, held.holding, s.pointer = step, "", noPointer()
			}
			held.stale, held.waited = false, 0

			return
		}
	}
	held.waited++
	if held.waited > settleFrames || sheet.equal(held.first) {
		s.forget()
	}
}

// nearest lists the places of a list, the nearest to one of them first, and
// of two as near the earlier.
func nearest(now, count int) []int {
	places := []int{now}
	for away := 1; away < count; away++ {
		for _, place := range []int{now - away, now + away} {
			if place >= 0 && place < count {
				places = append(places, place)
			}
		}
	}

	return places
}

// forget drops what is selected, saying nothing.
func (s *State) forget() { s.selected, s.pointer = nil, noPointer() }

// letGo lets go of what is selected, where it is, and says how many of its
// pixels are lost by it.
func (s *State) letGo(ctx *frame.Context) {
	if losing, gone := s.losing(ctx.Docs); gone.all() > 0 {
		ctx.Frame.Status("Let go: " + losing + " Undo brings " + itOrThem(gone.all()) + " back.")
	}
	s.forget()
}

// losing says which pixels letting go of what is selected now would lose,
// and counts them: nothing, when none would be.
func (s *State) losing(docs frame.Docs) (string, lost) {
	if s.selected == nil {
		return "", lost{past: 0, blocked: 0}
	}
	_, gone := s.nowhere(docs, s.selected, s.selected.step())
	if gone.all() == 0 {
		return "", gone
	}

	return s.lostSaid(docs, gone) + " " + isAre(gone.all()) + " lost.", gone
}

// after joins what is lost to what is said of the thing it was let go for.
func after(losing string) string {
	if losing == "" {
		return ""
	}

	return ". " + losing
}

// lostSaid counts the pixels painted nowhere, and says where they are.
func (s *State) lostSaid(docs frame.Docs, gone lost) string {
	var said []string
	if gone.past > 0 {
		said = append(said, pixels(gone.past)+" past the "+s.sheetSaid()+"'s edge")
	}
	if gone.blocked > 0 {
		said = append(said, pixels(gone.blocked)+" where "+s.templateName(docs)+" does not allow painting")
	}

	return strings.Join(said, " and ")
}

// sheetSaid is what the canvas shows, in a word.
func (s *State) sheetSaid() string {
	if s.several() {
		return "pattern"
	}

	return "tile"
}

func itOrThem(count int) string {
	if count == 1 {
		return "it"
	}

	return "them"
}

// drawingSaid names what Select picks up from: a pattern by its sprite, and
// otherwise the tile in hand, with its frame when it moves, as "frame 2 of
// Lantern".
func (s *State) drawingSaid(docs frame.Docs) string {
	sprite, ok := s.spriteNow(docs)
	if !ok || s.several() {
		return s.spriteName(docs)
	}
	index := min(s.current, len(sprite.More))
	name := s.tileSaid(docs, sprite, index)
	if framed, moves := strings.CutPrefix(s.frameSaid(sprite, index), ", "); moves {
		name = framed + " of " + name
	}

	return name
}

// selectedSaid counts what is selected, with the size of a box.
func (h *selection) selectedSaid() string {
	step := h.step()
	said := pixels(len(step.pixels))
	if h.boxed {
		said += " in a box of " + strconv.Itoa(step.area.Dx()) + " × " + strconv.Itoa(step.area.Dy())
	}

	return said
}

// wayMoved says how far something moved, as "up by 1" or "down by 3 and
// left by 2", and nothing for no way at all.
func wayMoved(moved image.Point) string {
	var ways []string
	switch {
	case moved.Y < 0:
		ways = append(ways, "up by "+strconv.Itoa(-moved.Y))
	case moved.Y > 0:
		ways = append(ways, "down by "+strconv.Itoa(moved.Y))
	}
	switch {
	case moved.X < 0:
		ways = append(ways, "left by "+strconv.Itoa(-moved.X))
	case moved.X > 0:
		ways = append(ways, "right by "+strconv.Itoa(moved.X))
	}

	return strings.Join(ways, " and ")
}

// moveSaid says a move as History lists it: how many pixels, how far since
// the step before it, and on what.
func (s *State) moveSaid(docs frame.Docs, by image.Point) string {
	said := "Moved " + pixels(len(s.selected.step().pixels))
	if way := wayMoved(by); way != "" {
		said += " " + way
	}

	return said + " on " + s.drawingSaid(docs)
}

// flipSelected turns what is selected over within the box round it, as one
// step of undo.
func (s *State) flipSelected(ctx *frame.Context, across bool) {
	held, way := s.selected, "top to bottom"
	if across {
		way = "left to right"
	}
	next := held.step().turned(across, held.boxed)
	said := "Flipped " + pixels(len(next.pixels)) + " " + way + " on " + s.drawingSaid(ctx.Docs)
	if s.laid(ctx.Docs, held, held.step()).equal(s.laid(ctx.Docs, held, next)) {
		said = "What is selected is the same flipped " + way
	}
	ctx.Frame.Status(said)
	s.take(ctx, next, false, said)
}
