package mapview

import (
	"cmp"
	"image"
	"iter"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/client"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/ids"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
)

// Cells are selected with Select (increment 82). A click on a cell with
// nothing to select, or a box dragged from one, selects cells, and the
// inspector then says, top first, what each of the project's layers holds
// in them, on a card for each layer. A card's buttons act on that layer in
// those cells alone (cells_edit.go): Fill… paints it with one of its
// paints, Clear rubs it out, Move to… lifts a ground layer's cells onto
// another ground layer, and Select those narrows the selection to the cells
// the layer holds something in. Cells are never selected together with a
// thing or with walls.
const (
	// maxCellsSelected is the most cells that are selected at once, which
	// bounds what one press of a card's button counts and changes.
	maxCellsSelected = 65536
	// thingNPC is an NPC placed on a cell, as a kind of what the layer of
	// things holds there, beside its pickup and thingAnchor. No definition
	// has it as its ID.
	thingNPC = "+npc"
	// kindsNamed is how many kinds a card names before it counts the rest
	// together.
	kindsNamed = 3
	// npcWord and anchorWord are what a card and a layer's row call an NPC
	// and an anchor among what the layer of things holds.
	npcWord    = "NPC"
	anchorWord = "Anchor"
	// hiddenTag follows the name of a layer that is not drawn.
	hiddenTag = " (hidden)"

	// The first part of the ID of a card's button, as "fill:ground"; and
	// cardPart, which names a card's layer name for an input script, as
	// "card:ground", and starts the states of the cards.
	cardFill  = "fill"
	cardClear = "clear"
	cardMove  = "move"
	cardThose = "those"
	cardPart  = "card"
	// cellsState starts the states of the cells selected for input
	// scripts, and names them among what is selected. stateNone is what a
	// state says where there is none: nothing selected, no layer that
	// narrowed the cells, an NPC that shows no sprite.
	cellsState = "cells"
	stateNone  = "none"

	// A card is a white box with a hairline round it: its corners, the
	// room inside its edge, the room between two cards, and how far the
	// part a click on its layer's name takes reaches past the name.
	cardRadius  = 5
	cardPadX    = 7
	cardPadY    = 5
	cardGap     = 6
	cardNamePad = 3

	// What the inspector says under the cards.
	cardsNote = "Fill… offers that layer's paints. Each button acts at once, as one step of undo."
	namesNote = "A click on a layer's name takes it in hand."
	// selectHintText is what the list says under Edit layers… while Select
	// is in hand.
	selectHintText = "Click a cell, or drag a box round several."
)

// narrowing is one narrowing of the cells selected: the layer they were
// narrowed by and what it held in the cells kept, "" for anything, each
// with what it was last called, and whether the layer has since left the
// project.
type narrowing struct {
	by, name   string
	kind, held string
	left       bool
}

// cellEdge is a straight part of the outline of the cells selected, from
// the top-left corner of one cell to that of another along a row or down a
// column.
type cellEdge struct{ from, to Cell }

// cellSel is the cells selected: every cell of a box, or those of them a
// layer narrowed the selection to.
type cellSel struct {
	// box is the box dragged, as a floor's bounds are: Max is one past its
	// last cell.
	box image.Rectangle
	// only is the cells of the box that are selected once Select those has
	// narrowed it, in reading order, and in the same cells as a set. Both
	// are nil while every cell of the box is selected. It is the cells as
	// they were narrowed: they stay selected whatever is done to them
	// after, so a layer emptied in them by Move to can then be filled.
	only []Cell
	in   map[Cell]bool
	// narrowed is every narrowing that made the selection what it is, the
	// first first: each cell kept held, when it was kept, what every one
	// of them names.
	narrowed []narrowing
	// serial numbers the selection.
	serial int
	// edges is the outline of a narrowed selection, kept from the first
	// time it is drawn until a cell leaves the selection (outline).
	edges []cellEdge
}

// last is the narrowing that made the selection what it is, and whether it
// was narrowed at all.
func (c *cellSel) last() (narrowing, bool) {
	if len(c.narrowed) == 0 {
		return narrowing{by: "", name: "", kind: "", held: "", left: false}, false
	}

	return c.narrowed[len(c.narrowed)-1], true
}

// outline is the outline of a narrowed selection: every side of a cell
// selected that no cell selected lies beyond, with the sides that follow
// one another along a line joined into one. It is worked out once and kept,
// since the map draws it every frame and it changes only when a cell leaves
// the selection.
func (c *cellSel) outline() []cellEdge {
	if c.edges != nil {
		return c.edges
	}
	// Each side is one cell long and is known by the corner it starts at.
	// No two that run the same way start at one corner: a side lies
	// between a cell that is selected and one that is not.
	var across, down []Cell
	for _, cell := range c.only {
		below, right := cell.Add(image.Pt(0, 1)), cell.Add(image.Pt(1, 0))
		if !c.in[cell.Add(image.Pt(0, -1))] {
			across = append(across, cell)
		}
		if !c.in[below] {
			across = append(across, below)
		}
		if !c.in[cell.Add(image.Pt(-1, 0))] {
			down = append(down, cell)
		}
		if !c.in[right] {
			down = append(down, right)
		}
	}
	c.edges = append(joinSides(across, image.Pt(1, 0)), joinSides(down, image.Pt(0, 1))...)

	return c.edges
}

// joinSides makes edges of sides one cell long that all run the way step
// does, each given by the corner it starts at, and joins those that follow
// one another along a line.
func joinSides(starts []Cell, step image.Point) []cellEdge {
	// A side across lies on the line of its row and one down on that of
	// its column; along is how far down the line it starts.
	line := func(at Cell) int { return at.X*step.Y + at.Y*step.X }
	along := func(at Cell) int { return at.X*step.X + at.Y*step.Y }
	slices.SortFunc(starts, func(one, other Cell) int {
		return cmp.Or(cmp.Compare(line(one), line(other)), cmp.Compare(along(one), along(other)))
	})
	edges := make([]cellEdge, 0, len(starts))
	for _, start := range starts {
		if last := len(edges) - 1; last >= 0 && edges[last].to == start {
			edges[last].to = start.Add(step)

			continue
		}
		edges = append(edges, cellEdge{from: start, to: start.Add(step)})
	}

	return edges
}

// count is how many cells are selected.
func (c *cellSel) count() int {
	if c.only != nil {
		return len(c.only)
	}

	return c.box.Dx() * c.box.Dy()
}

// has reports whether a cell is one of those selected.
func (c *cellSel) has(cell Cell) bool {
	if c.only != nil {
		return c.in[cell]
	}

	return cell.In(c.box)
}

// first is the first of the cells selected, in reading order.
func (c *cellSel) first() Cell {
	if len(c.only) > 0 {
		return c.only[0]
	}

	return c.box.Min
}

// all visits the cells selected in reading order: along each row, the top
// row first.
func (c *cellSel) all() iter.Seq[Cell] {
	return func(yield func(Cell) bool) {
		if c.only != nil {
			for _, cell := range c.only {
				if !yield(cell) {
					return
				}
			}

			return
		}
		for row := c.box.Min.Y; row < c.box.Max.Y; row++ {
			for col := c.box.Min.X; col < c.box.Max.X; col++ {
				if !yield(Cell{X: col, Y: row}) {
					return
				}
			}
		}
	}
}

// cellsCounted says a number of cells, as "1 cell" and "16 cells".
func cellsCounted(count int) string { return plural(count, "1 cell", strconv.Itoa(count)+" cells") }

// wallsCounted says a number of walls, as "1 wall" and "17 walls".
func wallsCounted(count int) string { return plural(count, "1 wall", strconv.Itoa(count)+" walls") }

// thoseCells speaks of the cells selected, of which there are count.
func thoseCells(count int) string { return plural(count, "that cell", "those cells") }

// allCells speaks of every one of the cells selected.
func allCells(count int) string { return plural(count, "that cell", "all of those cells") }

// syncCells keeps the cells selected on the floor: those a resize or an
// undo took away go from the selection, and with none left nothing is
// selected.
func (s *State) syncCells(floorData *floor.Floor) {
	sel, bounds := s.cells, floorData.Bounds()
	if sel == nil || sel.box.In(bounds) {
		return
	}
	sel.box = sel.box.Intersect(bounds)
	if sel.only != nil {
		sel.only = slices.DeleteFunc(sel.only, func(cell Cell) bool { return !cell.In(bounds) })
		maps.DeleteFunc(sel.in, func(cell Cell, _ bool) bool { return !cell.In(bounds) })
		// The outline is of the cells that are left.
		sel.edges = nil
	}
	if sel.count() == 0 {
		s.cells = nil
	}
}

// layerHolds is what one layer holds in the cells selected: how many of
// them hold each kind, by a definition's ID and, on the layer of things,
// by thingNPC and thingAnchor too; and in how many it holds anything.
type layerHolds struct {
	kinds map[string]int
	cells int
}

// counted is what the cells were counted from: the floor as it then was,
// the selection, and the project's layers.
type counted struct {
	floor              ids.ULID
	revision           uint64
	serial, narrowings int
	box                image.Rectangle
	layers             string
}

// cellCard is the inspector's card for one layer, as laid out: what the
// layer holds in the cells selected, and the buttons that act on it there.
type cellCard struct {
	layer  floor.Layer
	hidden bool
	// text is what the layer holds in the cells, lines the lines it is
	// drawn on and texts where each of them is: beside the layer's name
	// where it fits there, and otherwise under it. tag is where a hidden
	// layer's card says so, after the name.
	text  string
	lines []string
	texts []image.Rectangle
	tag   image.Rectangle
	rect  image.Rectangle
	// name is the part a click on the layer's name takes.
	name    image.Rectangle
	buttons []*ui.Button
}

// cellCards is the inspector's part for the cells selected: a card for
// each layer, top first, under how many cells are selected.
type cellCards struct {
	// tally is what holds was counted from, so the cells are counted again
	// only when one of those changes.
	tally counted
	holds map[string]layerHolds
	// title, narrowed, heading and notes are the lines over and under the
	// cards; top is where the title is drawn and bottom where the last
	// note ends.
	title, heading  string
	narrowed, notes []string
	top, bottom     int
	shown           []cellCard
	// buttons are every card's buttons by their IDs, kept from frame to
	// frame so that each knows the pointer is over it.
	buttons map[string]*ui.Button
	// over is the layer whose name the pointer is over.
	over string
	// pending counts the commands of a press that are not yet answered:
	// until they are, the floor this window holds is not the floor as the
	// press changed it, and another press would act on what is gone.
	pending int
}

func newCellCards() cellCards {
	return cellCards{
		tally: counted{floor: ids.ULID{}, revision: 0, serial: 0, narrowings: 0, box: ui.Zero(), layers: ""},
		holds: map[string]layerHolds{}, title: "", heading: "", narrowed: nil, notes: nil, top: 0, bottom: 0, shown: nil,
		buttons: map[string]*ui.Button{}, over: "", pending: 0,
	}
}

// layoutCards lays out the inspector's part for the cells selected, under
// the zone, the floor and its revision: how many cells, then a card for
// each of the project's layers, top first, then what the buttons do. It
// first drops the cells that have left the floor.
func (s *State) layoutCards(docs frame.Docs) {
	parts := &s.cards
	parts.shown = parts.shown[:0]
	for _, button := range parts.buttons {
		button.Rect = ui.Zero()
	}
	if s.cells == nil {
		return
	}
	docs.View(s.floor, func(document client.Document) {
		floorDoc, ok := document.Model.(*tilefloor.Document)
		if !ok {
			return
		}
		s.syncCells(floorDoc.Floor)
		if s.cells == nil || s.pick != nil {
			return
		}
		s.countCells(floorDoc.Floor, document.Revision)
		s.placeCards(floorDoc.Floor)
	})
}

// countCells counts what each layer holds in the cells selected, unless the
// floor, the selection and the layers are those it was last counted for. A
// layer nothing on the floor is on is not looked through.
func (s *State) countCells(floorData *floor.Floor, revision uint64) {
	sel, parts := s.cells, &s.cards
	listed := make([]string, 0, len(s.layers.Listed))
	for _, each := range s.layers.Listed {
		listed = append(listed, each.ID)
	}
	tally := counted{
		floor: s.floor, revision: revision, serial: sel.serial, narrowings: len(sel.narrowed), box: sel.box,
		layers: strings.Join(listed, "\n"),
	}
	if tally == parts.tally {
		return
	}
	parts.tally = tally
	clear(parts.holds)
	onFloor := floorData.CellsOn()
	for _, each := range s.layers.Listed {
		held := layerHolds{kinds: map[string]int{}, cells: 0}
		if onFloor[each.ID] > 0 {
			for cell := range sel.all() {
				if tile, err := floorData.On(each.ID, cell.X, cell.Y); err == nil && tile != "" {
					held.kinds[tile]++
					held.cells++
				}
			}
		}
		if each.Holds == floor.HoldsThings {
			held = countMarks(floorData, sel, held)
		}
		parts.holds[each.ID] = held
	}
}

// countMarks adds to what the layer of things holds in the cells selected
// the NPCs placed on them and their anchors, which a floor keeps in lists
// of their own: each list is gone through once.
func countMarks(floorData *floor.Floor, sel *cellSel, held layerHolds) layerHolds {
	marked := map[Cell]bool{}
	for _, placement := range floorData.Placements() {
		if cell := (Cell{X: placement.Col, Y: placement.Row}); sel.has(cell) {
			held.kinds[thingNPC]++
			marked[cell] = true
		}
	}
	for _, anchor := range floorData.Anchors() {
		if cell := (Cell{X: anchor.Col, Y: anchor.Row}); sel.has(cell) {
			held.kinds[thingAnchor]++
			marked[cell] = true
		}
	}
	for cell := range marked {
		if pickup, err := floorData.Pickup(cell.X, cell.Y); err == nil && pickup == "" {
			held.cells++
		}
	}

	return held
}

// placeCards lays out the title, the cards and the notes from the top of
// the inspector's section.
func (s *State) placeCards(floorData *floor.Floor) {
	parts, sel := &s.cards, s.cells
	inspector := frame.Inspector(s.size)
	left, width := inspector.Min.X+ui.Inset, inspector.Dx()-ui.Half*ui.Inset
	total := sel.count()
	parts.top = s.down(sectionTop)
	parts.title = cellsCounted(total) + " selected"
	parts.heading = plural(total, "IN IT, TOP FIRST", "IN THEM, TOP FIRST")
	parts.narrowed = nil
	if sel.only != nil {
		for _, line := range s.theme.Wrap(s.narrowedSaid(sel), width) {
			// A line is cut where one word is wider than the inspector.
			parts.narrowed = append(parts.narrowed, s.theme.FitText(line, width))
		}
	}
	top := parts.top + (1+len(parts.narrowed))*ui.LineHeight + ui.LineHeight/ui.Half + ui.LineHeight
	for _, layer := range s.layers.Listed {
		card := s.placeCard(floorData, layer, image.Rect(left, top, left+width, top))
		parts.shown = append(parts.shown, card)
		top = card.rect.Max.Y + cardGap
	}
	parts.notes = append(s.theme.Wrap(cardsNote, width), s.theme.Wrap(namesNote, width)...)
	parts.bottom = top + ui.Gap + len(parts.notes)*ui.LineHeight
}

// narrowedSaid says how the cells selected were narrowed: by each layer in
// turn and what it held in the cells kept, as "Narrowed to the cells where
// Ground 2 held Water and Things held an NPC." A layer, and the ground,
// wall or pickup it held, are named as the project now calls them, and
// one that has left the project as it was last called. A layer made since
// may have been given the ID of one that left, and is not taken for it
// (useLayers).
func (s *State) narrowedSaid(sel *cellSel) string {
	held := make([]string, 0, len(sel.narrowed))
	for place := range sel.narrowed {
		each := &sel.narrowed[place]
		if listed, _, found := s.layers.Find(each.by); found && !each.left {
			each.name = listed.Name
		}
		if _, known := s.kinds.Lookup(each.kind); known {
			each.held = s.kindSaid(each.kind)
		}
		held = append(held, each.name+" held "+each.held)
	}

	return "Narrowed to the cells where " + listSaid(held) + "."
}

// listSaid says a list in a sentence, as "one", "one and two" and "one, two
// and three".
func listSaid(listed []string) string {
	if len(listed) <= 1 {
		return strings.Join(listed, "")
	}
	last := len(listed) - 1

	return strings.Join(listed[:last], ", ") + " and " + listed[last]
}

// placeCard lays out one layer's card from where it starts: the layer's
// name, with what it holds in the cells beside it where that fits and
// under it where it does not, then its buttons, on as many lines as they
// need.
func (s *State) placeCard(floorData *floor.Floor, layer floor.Layer, from image.Rectangle) cellCard {
	held := s.cards.holds[layer.ID]
	left, right, top := from.Min.X+cardPadX, from.Max.X-cardPadX, from.Min.Y+cardPadY
	card := cellCard{
		layer: layer, hidden: !s.drawn(layer.ID), text: s.holdsText(floorData, layer, held), lines: nil, texts: nil,
		tag: ui.Zero(), rect: from, name: ui.Zero(), buttons: s.cardButtons(layer, held, s.cells.count()),
	}
	named := s.theme.StrongWidth(s.cardName(card, right-left))
	card.name = image.Rect(left-cardNamePad, top, left+named+cardNamePad, top+ui.LineHeight)
	if card.hidden {
		card.tag = image.Rect(left+named, top, left+named+s.theme.TextWidth(hiddenTag), top+ui.LineHeight)
		named += card.tag.Dx()
	}
	top = s.placeText(&card, image.Rect(left, top, right, top+ui.LineHeight), named)
	widths := make([]int, 0, len(card.buttons))
	for _, button := range card.buttons {
		widths = append(widths, s.theme.TextWidth(button.Label)+ui.Half*ui.Inset)
	}
	rects, _, bottom := ui.WrapRow(image.Rect(left, top, right, top), widths, nil, ui.Gap)
	for place, button := range card.buttons {
		button.Rect = rects[place]
	}
	card.rect.Max.Y = bottom + cardPadY

	return card
}

// placeText lays out what a card's layer holds, from the line of the
// layer's name, of which named is taken: beside the name, against the
// card's right edge, where it fits there, and otherwise under the name, on
// as many lines as it needs, a line cut where one word is wider than the
// card. It returns where the card's next part starts.
func (s *State) placeText(card *cellCard, line image.Rectangle, named int) int {
	width, top := s.theme.TextWidth(card.text), line.Max.Y
	if named+ui.Inset+width <= line.Dx() {
		card.lines = []string{card.text}
		card.texts = []image.Rectangle{image.Rect(line.Max.X-width, line.Min.Y, line.Max.X, top)}

		return top
	}
	for _, wrapped := range s.theme.Wrap(card.text, line.Dx()) {
		fitted := s.theme.FitText(wrapped, line.Dx())
		card.lines = append(card.lines, fitted)
		card.texts = append(card.texts,
			image.Rect(line.Min.X, top, line.Min.X+s.theme.TextWidth(fitted), top+ui.LineHeight))
		top += ui.LineHeight
	}

	return top
}

// cardName is a card's layer's name as it is drawn: cut where it would
// leave no room for the tag that says the layer is hidden.
func (s *State) cardName(card cellCard, room int) string {
	if card.hidden {
		room -= s.theme.TextWidth(hiddenTag)
	}

	return s.theme.FitStrong(card.layer.Name, room)
}

// cardButtons are the buttons a card shows. Fill… is on every card, since
// a layer that holds nothing in the cells is the one to fill. Clear, and
// Move to… on a ground layer, are there where the layer holds something in
// the cells, and Select those where it would narrow them. The layer of
// walls has Select walls instead, where the cells hold a wall.
func (s *State) cardButtons(layer floor.Layer, held layerHolds, total int) []*ui.Button {
	shown := []*ui.Button{s.cardButton(cardFill, layer.ID, "Fill…")}
	if held.cells == 0 {
		return shown
	}
	shown = append(shown, s.cardButton(cardClear, layer.ID, "Clear"))
	switch layer.Holds {
	case floor.HoldsGrounds:
		shown = append(shown, s.cardButton(cardMove, layer.ID, "Move to…"))
	case floor.HoldsWalls:
		if s.wallsHeld(held) > 0 {
			shown = append(shown, s.cardButton(cardThose, layer.ID, "Select walls"))
		}

		return shown
	case floor.HoldsThings:
	}
	switch len(s.narrowChoices(held, total)) {
	case 0:
	case 1:
		shown = append(shown, s.cardButton(cardThose, layer.ID, "Select those"))
	default:
		shown = append(shown, s.cardButton(cardThose, layer.ID, "Select those…"))
	}

	return shown
}

// cardButton is one of a card's buttons, made the first time it is shown.
// Fill… is the plain one and the rest are quiet.
func (s *State) cardButton(verb, layer, label string) *ui.Button {
	id := verb + ":" + layer
	button, made := s.cards.buttons[id]
	if !made {
		button = ui.NewButton(id, label)
		button.Quiet = verb != cardFill
		s.cards.buttons[id] = button
	}
	button.Label = label

	return button
}

// wallsHeld is how many of the cells selected hold a wall, of what the
// layer of walls holds in them.
func (s *State) wallsHeld(held layerHolds) int {
	walls := 0
	for kind, cells := range held.kinds {
		if s.kinds.IsWall(kind) {
			walls += cells
		}
	}

	return walls
}

// kindsHeld lists the kinds a layer holds in the cells selected, the most
// first, and those held in as many cells by name.
func (s *State) kindsHeld(held layerHolds) []string {
	listed := slices.Collect(maps.Keys(held.kinds))
	slices.SortFunc(listed, func(one, other string) int {
		return cmp.Or(cmp.Compare(held.kinds[other], held.kinds[one]),
			strings.Compare(s.kindName(one), s.kindName(other)), strings.Compare(one, other))
	})

	return listed
}

// narrowChoices lists what Select those can narrow the cells to on a
// layer: each kind it holds in some of them and not in all, the most
// first, and then "", anything at all, where it holds several kinds and
// holds something in some of the cells and not in all.
func (s *State) narrowChoices(held layerHolds, total int) []string {
	var choices []string
	for _, kind := range s.kindsHeld(held) {
		if held.kinds[kind] < total {
			choices = append(choices, kind)
		}
	}
	if len(held.kinds) > 1 && held.cells < total {
		choices = append(choices, "")
	}

	return choices
}

// kindName names a kind of what a layer holds, as a card counts it.
func (s *State) kindName(kind string) string {
	switch kind {
	case thingNPC:
		return npcWord
	case thingAnchor:
		return anchorWord
	}

	return s.tileName(kind)
}

// kindSaid names a kind of what a layer holds in the middle of a sentence,
// as "where Ground 1 holds Water": anything at all is something.
func (s *State) kindSaid(kind string) string {
	switch kind {
	case "":
		return "something"
	case thingNPC:
		return "an NPC"
	case thingAnchor:
		return "an anchor"
	}

	return s.tileName(kind)
}

// holdsText says what a layer holds in the cells selected. One cell names
// what it holds, as the lines under the pointer do. Several say each kind
// and in how many of them it is, as "Water in 12", the most first, and
// count the kinds past the first three together.
func (s *State) holdsText(floorData *floor.Floor, layer floor.Layer, held layerHolds) string {
	if s.cells.count() == 1 {
		return strings.Join(s.heldNames(floorData, layer, s.cells.first()), ", ")
	}
	listed := s.kindsHeld(held)
	if len(listed) == 0 {
		return s.tileName("")
	}
	named := make([]string, 0, kindsNamed)
	for _, kind := range listed[:min(len(listed), kindsNamed)] {
		named = append(named, s.kindName(kind)+" in "+strconv.Itoa(held.kinds[kind]))
	}
	text := strings.Join(named, ", ")
	if more := len(listed) - kindsNamed; more > 0 {
		text += " and " + strconv.Itoa(more) + " more " + plural(more, "kind", "kinds")
	}

	return text
}

// drawCellCards draws the inspector's part for the cells selected, as
// laid out, and moves textY to where it ends.
func (s *State) drawCellCards(screen *ebiten.Image, textX int, textY *int) {
	parts := &s.cards
	top := parts.top
	s.theme.DrawStrong(screen, parts.title, textX, top, ui.ColorInk())
	top += ui.LineHeight
	for _, line := range parts.narrowed {
		s.theme.DrawText(screen, line, textX, top, ui.ColorMuted())
		top += ui.LineHeight
	}
	s.theme.Heading(screen, parts.heading, textX, top+ui.LineHeight/ui.Half)
	for _, card := range parts.shown {
		s.drawCard(screen, card)
	}
	top = parts.bottom - len(parts.notes)*ui.LineHeight
	for _, line := range parts.notes {
		s.theme.DrawText(screen, line, textX, top, ui.ColorMuted())
		top += ui.LineHeight
	}
	*textY = parts.bottom
}

// drawCard draws one layer's card: its name, with the pointer's wash
// under it while it is over the name, that it is hidden, what it holds in
// the cells, and its buttons.
func (s *State) drawCard(screen *ebiten.Image, card cellCard) {
	ui.FillRound(screen, card.rect, cardRadius, ui.ColorField())
	ui.StrokeRound(screen, card.rect, cardRadius, ui.Hairline, ui.ColorRule())
	left, right, top := card.rect.Min.X+cardPadX, card.rect.Max.X-cardPadX, card.rect.Min.Y+cardPadY
	if card.layer.ID == s.cards.over {
		ui.FillRound(screen, card.name, cardRadius, ui.ColorHover())
	}
	s.theme.DrawStrong(screen, s.cardName(card, right-left), left, top, ui.ColorInk())
	if card.hidden {
		s.theme.DrawText(screen, hiddenTag, card.tag.Min.X, card.tag.Min.Y, ui.ColorSubdued())
	}
	for place, line := range card.lines {
		s.theme.DrawText(screen, line, card.texts[place].Min.X, card.texts[place].Min.Y, ui.ColorMuted())
	}
	for _, button := range card.buttons {
		button.Draw(screen, s.theme)
	}
}

// drawCellsSelected outlines the cells selected on the map: a box by its
// edge, and a narrowed selection by the edge of its shape, wherever a cell
// selected has a neighbour that is not. Each edge of the shape is drawn a
// little past its ends, so that two meet at a corner.
func (s *State) drawCellsSelected(area *ebiten.Image, grid image.Rectangle) {
	sel := s.cells
	if sel == nil {
		return
	}
	if sel.only == nil {
		first := s.camera.cellRect(sel.box.Min, grid)
		last := s.camera.cellRect(sel.box.Max.Sub(image.Pt(1, 1)), grid)
		ui.StrokeRect(area, first.Union(last), ui.Outline, ui.ColorSelect())

		return
	}
	reach := ui.Outline / ui.Half
	for _, edge := range sel.outline() {
		begin, end := s.camera.cellRect(edge.from, grid).Min, s.camera.cellRect(edge.to, grid).Min
		past := image.Pt(reach, 0)
		if edge.from.X == edge.to.X {
			past = image.Pt(0, reach)
		}
		begin, end = begin.Sub(past), end.Add(past)
		if (image.Rectangle{Min: begin, Max: end}).Inset(-ui.Outline).Overlaps(grid) {
			ui.Line(area, begin, end, ui.Outline, ui.ColorSelect())
		}
	}
}

// cardOf finds the card laid out for a layer, by the layer's ID or its
// name.
func (s *State) cardOf(layer string) (cellCard, bool) {
	for _, card := range s.cards.shown {
		if card.layer.ID == layer || card.layer.Name == layer {
			return card, true
		}
	}

	return cellCard{
		layer: floor.Layer{ID: "", Name: "", Holds: floor.HoldsGrounds}, hidden: false, text: "", lines: nil, texts: nil,
		tag: ui.Zero(), rect: ui.Zero(), name: ui.Zero(), buttons: nil,
	}, false
}

// locateCard finds a card's button for an input script, as "fill:ground"
// or "fill:Ground 1", and the name of a card's layer, as "card:ground".
func (s *State) locateCard(widget string) (image.Point, bool) {
	verb, layer, _ := strings.Cut(widget, ":")
	card, found := s.cardOf(layer)
	if !found {
		return image.Pt(0, 0), false
	}
	if verb == cardPart {
		return ui.Center(card.name), true
	}
	for _, button := range card.buttons {
		if button.ID == verb+":"+card.layer.ID {
			return ui.Center(button.Rect), true
		}
	}

	return image.Pt(0, 0), false
}

// cardVerbs lists the buttons a card shows, as "fill,clear,move,those".
func cardVerbs(card cellCard) string {
	verbs := make([]string, 0, len(card.buttons))
	for _, button := range card.buttons {
		verb, _, _ := strings.Cut(button.ID, ":")
		verbs = append(verbs, verb)
	}

	return strings.Join(verbs, ",")
}

// cellsSay answers the states of the cells selected and of their cards for
// input scripts, and reports whether the state was one of them:
// "cells=<n>", how many are selected, 0 for none; "cells-box=C,R:C,R", the
// first and the last cell of the box; "cells-narrowed=<layer>", the layer
// that narrowed them last, or "none"; "cells-hold=<layer>:<text>", what a
// layer's card says it holds in them; "card=<layer>:fill,clear", the
// buttons the card shows; and "card-hidden=<layer>", a card that says its
// layer is hidden. A layer is named by its ID or its name.
func (s *State) cellsSay(state string) (bool, bool) {
	key, want, _ := strings.Cut(state, "=")
	sel := s.cells
	switch key {
	case cellsState:
		count := 0
		if sel != nil {
			count = sel.count()
		}

		return strconv.Itoa(count) == want, true
	case "cells-box":
		return sel != nil && boxSaid(sel.box) == want, true
	case "cells-narrowed":
		if sel == nil {
			return want == stateNone, true
		}
		last, narrowed := sel.last()
		if !narrowed {
			return want == stateNone, true
		}

		return last.by == want || last.name == want, true
	}

	return s.cardSays(key, want)
}

// cardSays answers the states of one layer's card.
func (s *State) cardSays(key, want string) (bool, bool) {
	layer, rest, _ := strings.Cut(want, ":")
	card, found := s.cardOf(layer)
	switch key {
	case "cells-hold":
		return found && card.text == rest, true
	case cardPart:
		return found && cardVerbs(card) == rest, true
	case "card-hidden":
		return found && card.hidden, true
	}

	return false, false
}

// boxSaid names a box of cells by its first and its last cell, as
// "2,2:5,6".
func boxSaid(box image.Rectangle) string {
	return strconv.Itoa(box.Min.X) + "," + strconv.Itoa(box.Min.Y) + ":" +
		strconv.Itoa(box.Max.X-1) + "," + strconv.Itoa(box.Max.Y-1)
}
