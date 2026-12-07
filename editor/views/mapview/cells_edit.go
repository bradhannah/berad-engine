package mapview

import (
	"encoding/json"
	"image"
	"slices"
	"strconv"
	"strings"

	"github.com/bradhannah/berad-engine/editor/client"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/editor/views/kinds"
	"github.com/bradhannah/berad-engine/engine/ids"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
)

// What the buttons of a card do (increment 82). Each acts at once on its
// layer in the cells selected, and on nothing else. What changes the floor
// is sent as ordinary paint commands that share one gesture, so a press is
// one step of undo however many cells it changes, and is said in one
// sentence. A press that would change nothing, or that cannot be carried
// out, says why. The cells stay selected after it.
const (
	layerGone     = "That layer is no longer in the project"
	stillCarrying = "Still carrying out the last change"
	// floorAway is said where a press finds the window without the floor
	// it shows.
	floorAway = "The floor has not loaded yet. Try again in a moment"
	// What a hidden layer is to be shown for, as the end of the sentence
	// that says it is hidden.
	toChange      = "change it"
	toSelectBy    = "select by it"
	toSelectWalls = "select its walls"
)

// cardPress is one press of a card's button while it is carried out: how
// many commands it was sent as, how many are answered and how many of those
// were refused, with the first refusal.
type cardPress struct {
	sent, answered, refused int
	result                  protocol.Result
	err                     error
}

// viewFloor reads the floor shown, and reports whether the window holds it
// to be read.
func (s *State) viewFloor(docs frame.Docs, visit func(*floor.Floor)) bool {
	held := false
	docs.View(s.floor, func(document client.Document) {
		if floorDoc, ok := document.Model.(*tilefloor.Document); ok {
			held = true
			visit(floorDoc.Floor)
		}
	})

	return held
}

// onShown carries out a press of a card's button on the floor shown. Where
// the window does not hold the floor it says so: no press is lost without
// a word. A choice from a menu that was left open may find it so. A card's
// own buttons are laid out only while the window holds the floor, so a
// press on one finds it gone only where the window's copy was dropped, to
// be read again, between the two in one frame.
func (s *State) onShown(ctx *frame.Context, act func(*floor.Floor)) {
	if !s.viewFloor(ctx.Docs, act) {
		ctx.Frame.Refuse(floorAway)
	}
}

// updateCards takes a press on a card: on one of its buttons, or on its
// layer's name, which takes the layer in hand as its row in the list does.
func (s *State) updateCards(input *ui.Input, ctx *frame.Context) {
	parts := &s.cards
	parts.over = ""
	pressed := ""
	for _, card := range parts.shown {
		for _, button := range card.buttons {
			if button.Update(input) {
				pressed = button.ID
			}
		}
		if !input.Cursor.In(card.name) {
			continue
		}
		parts.over = card.layer.ID
		if input.Pressed {
			input.ClearPointer()
			s.takeLayer(card.layer.ID)
			s.saysLayer(ctx)
		}
	}
	if verb, layer, found := strings.Cut(pressed, ":"); found {
		s.pressCard(ctx, verb, layer)
	}
}

// pressCard carries out a press of a card's button. Fill… and Move to… ask
// with a menu under the button; Clear acts at once, and so does Select
// those where there is one thing to narrow to.
func (s *State) pressCard(ctx *frame.Context, verb, layerID string) {
	layer, ready := s.cardReady(ctx, verb, layerID)
	if !ready {
		return
	}
	switch verb {
	case cardFill:
		s.openCardMenu(verb, layer, s.fillItems(layer))
	case cardMove:
		s.openCardMenu(verb, layer, s.moveItems(layer))
	case cardClear:
		s.onShown(ctx, func(floorData *floor.Floor) { s.clearCells(ctx, floorData, layer) })
	case cardThose:
		s.pressThose(ctx, layer)
	}
}

// cardReady reports whether a card's button can act on its layer now, and
// says why when it cannot: no cells are selected, the layer has left the
// project, the last press is still being carried out, or the layer is not
// drawn, since what is hidden is not there to act on (increment 80).
func (s *State) cardReady(ctx *frame.Context, verb, layerID string) (floor.Layer, bool) {
	layer, _, listed := s.layers.Find(layerID)
	switch {
	case s.cells == nil:
		ctx.Frame.Refuse("No cells are selected")
	case !listed:
		ctx.Frame.Refuse(layerGone)
	case s.cards.pending > 0:
		ctx.Frame.Refuse(stillCarrying)
	case !s.drawn(layer.ID):
		ctx.Frame.Refuse(s.hiddenWhy(layer.ID, shownFor(verb, layer)))
	default:
		return layer, true
	}

	return layer, false
}

// shownFor says what a card's button needs its layer shown for.
func shownFor(verb string, layer floor.Layer) string {
	switch {
	case verb != cardThose:
		return toChange
	case layer.Holds == floor.HoldsWalls:
		return toSelectWalls
	}

	return toSelectBy
}

// hiddenWhy says why a layer is not drawn and how to show it: its own eye
// is shut, or the switch for the other layers hides all but the one in
// hand.
func (s *State) hiddenWhy(layer, shownTo string) string {
	if s.unseen[layer] {
		return s.layerName(layer) + " is hidden. Open its eye in the list of layers to " + shownTo
	}

	return s.layerName(layer) + " is hidden while Other layers is Hidden. Take it in hand, or set Other layers to " +
		"Full or Subdued, to " + shownTo
}

// openCardMenu opens a menu under a card's button. The menu remembers the
// card and the button, which every one of its items starts with.
func (s *State) openCardMenu(verb string, layer floor.Layer, items []ui.MenuItem) {
	card := verb + ":" + layer.ID
	button, shown := s.cards.buttons[card]
	if !shown {
		return
	}
	s.menu = s.newMenu(items, image.Pt(0, 0), "", card)
	s.menu.Open(button.Rect, image.Rectangle{Min: image.Pt(0, 0), Max: s.size})
}

// fillItems lists what Fill… offers: the layer's paints, in the order its
// list has them. No ground at all is left out, since Clear is that; and the
// layer of things offers its pickups, since an NPC and an anchor are placed
// one at a time.
func (s *State) fillItems(layer floor.Layer) []ui.MenuItem {
	offered := s.offeredOn(layer.ID)
	items := make([]ui.MenuItem, 0, len(offered))
	for _, each := range offered {
		if each.Definition.ID != "" {
			items = append(items, menuItem(cardFill+":"+layer.ID+":"+each.Definition.ID, each.Definition.Name, false))
		}
	}
	if len(items) == 0 {
		items = append(items, menuItem(cardFill+":"+layer.ID+":", "Nothing to fill "+layer.Name+" with yet", true))
	}

	return items
}

// moveItems lists where Move to… can put a ground layer's cells: the other
// ground layers, top first.
func (s *State) moveItems(layer floor.Layer) []ui.MenuItem {
	items := make([]ui.MenuItem, 0, len(s.layers.Listed))
	for _, each := range s.layers.Listed {
		if each.Holds == floor.HoldsGrounds && each.ID != layer.ID {
			items = append(items, menuItem(cardMove+":"+layer.ID+":"+each.ID, each.Name, false))
		}
	}
	if len(items) == 0 {
		items = append(items, menuItem(cardMove+":"+layer.ID+":", "No other ground layer", true))
	}

	return items
}

// thoseItems lists what Select those… can narrow the cells to: each kind
// with how many of the cells hold it, as its card counts them, and
// anything at all under a rule.
func (s *State) thoseItems(layer floor.Layer, held layerHolds, choices []string) []ui.MenuItem {
	items := make([]ui.MenuItem, 0, len(choices))
	for _, kind := range choices {
		item := menuItem(cardThose+":"+layer.ID+":"+kind, s.kindName(kind)+" in "+strconv.Itoa(held.kinds[kind]), false)
		if kind == "" {
			item.Label, item.Rule = "Anything in "+strconv.Itoa(held.cells), true
		}
		items = append(items, item)
	}

	return items
}

// chooseCard carries out a choice from the menu of a card's button, and
// reports whether the menu was one. Everything is asked again as it is
// carried out, since the floor and the project's layers may have changed
// while the menu was open.
func (s *State) chooseCard(ctx *frame.Context, chosen, card string) bool {
	value, mine := strings.CutPrefix(chosen, card+":")
	if card == "" || !mine {
		return card != ""
	}
	verb, layerID, _ := strings.Cut(card, ":")
	layer, ready := s.cardReady(ctx, verb, layerID)
	if !ready {
		return true
	}
	s.onShown(ctx, func(floorData *floor.Floor) {
		switch verb {
		case cardFill:
			s.fillCells(ctx, floorData, layer, value)
		case cardMove:
			s.moveCells(ctx, floorData, layer, value)
		case cardThose:
			s.narrowCells(ctx, floorData, layer, value)
		}
	})

	return true
}

// floorSaid names the floor shown in a sentence.
func (s *State) floorSaid() string { return s.names.Name(s.floor, "this floor") }

// fillCells paints a layer with one of its paints in every cell selected
// that does not hold it already, as one step of undo. The paint in hand is
// left as it is. No paint at all is not one of them, though a ground layer's
// list offers it: a fill with nothing would be Clear under another name.
func (s *State) fillCells(ctx *frame.Context, floorData *floor.Floor, layer floor.Layer, tile string) {
	offered := tile != "" &&
		slices.ContainsFunc(s.offeredOn(layer.ID), func(each kinds.Held) bool { return each.Definition.ID == tile })
	if !offered {
		ctx.Frame.Refuse("That is no longer one of the paints of " + layer.Name)

		return
	}
	var cells []tilefloor.Cell
	under := 0
	for cell := range s.cells.all() {
		if current, err := floorData.On(layer.ID, cell.X, cell.Y); err != nil || current == tile {
			continue
		}
		cells = append(cells, tilefloor.Cell{Col: cell.X, Row: cell.Y, Layer: layer.ID, Tile: tile})
		// A ground filled in under a wall shows nowhere (increment 68).
		if layer.Holds == floor.HoldsGrounds && !floorData.ShowsOwnGround(cell.X, cell.Y) {
			under++
		}
	}
	if len(cells) == 0 {
		ctx.Frame.Refuse(layer.Name + " already holds " + s.tileName(tile) + " in " + allCells(s.cells.count()))

		return
	}
	s.paintCells(ctx, cells, s.paintSentence(layer.ID, tile, len(cells), s.floorSaid())+underWall(len(cells), under))
}

// clearCells rubs a layer out in every cell selected that holds something
// on it, as one step of undo. On the layer of things that is its pickups:
// an NPC and an anchor are not kept by cell, and are removed by selecting
// one.
func (s *State) clearCells(ctx *frame.Context, floorData *floor.Floor, layer floor.Layer) {
	var cells []tilefloor.Cell
	for cell := range s.cells.all() {
		if current, err := floorData.On(layer.ID, cell.X, cell.Y); err == nil && current != "" {
			cells = append(cells, tilefloor.Cell{Col: cell.X, Row: cell.Y, Layer: layer.ID, Tile: ""})
		}
	}
	those := thoseCells(s.cells.count())
	switch {
	case len(cells) > 0:
		s.paintCells(ctx, cells, s.paintSentence(layer.ID, "", len(cells), s.floorSaid()))
	case layer.Holds == floor.HoldsThings && s.cards.holds[layer.ID].cells > 0:
		ctx.Frame.Refuse(layer.Name + " holds no pickups in " + those +
			". NPCs and anchors are not kept by cell: select one to remove it")
	default:
		ctx.Frame.Refuse(layer.Name + " holds nothing in " + those + ", so there is nothing to clear")
	}
}

// moveCells lifts what a ground layer holds in the cells selected onto
// another ground layer, as one step of undo: each cell is painted on the
// other layer and cleared on its own, the two together. Nothing is moved
// while the other layer holds something in any of the cells to be moved,
// those the layer itself holds something in, since that would be lost. What
// the other layer holds in the rest of the cells selected is in no one's
// way.
func (s *State) moveCells(ctx *frame.Context, floorData *floor.Floor, from floor.Layer, toID string) {
	onto, _, listed := s.layers.Find(toID)
	switch {
	case !listed || onto.Holds != floor.HoldsGrounds || from.Holds != floor.HoldsGrounds || onto.ID == from.ID:
		ctx.Frame.Refuse(layerGone)

		return
	case !s.drawn(onto.ID):
		ctx.Frame.Refuse(s.hiddenWhy(onto.ID, toChange))

		return
	}
	var cells []tilefloor.Cell
	moved, taken := 0, 0
	for cell := range s.cells.all() {
		held, err := floorData.On(from.ID, cell.X, cell.Y)
		if err != nil || held == "" {
			continue
		}
		if there, err := floorData.On(onto.ID, cell.X, cell.Y); err != nil || there != "" {
			taken++

			continue
		}
		moved++
		cells = append(cells, tilefloor.Cell{Col: cell.X, Row: cell.Y, Layer: onto.ID, Tile: held},
			tilefloor.Cell{Col: cell.X, Row: cell.Y, Layer: from.ID, Tile: ""})
	}
	total := s.cells.count()
	switch {
	case taken > 0:
		ctx.Frame.Refuse(from.Name + " cannot move to " + onto.Name + ": " + onto.Name + " already holds something in " +
			takenSaid(total, moved+taken, taken))
	case moved == 0:
		ctx.Frame.Refuse(from.Name + " holds nothing in " + thoseCells(total) + ", so there is nothing to move")
	default:
		s.paintCells(ctx, cells, "Moved "+cellsCounted(moved)+" from "+from.Name+" to "+onto.Name+" on "+s.floorSaid())
	}
}

// takenSaid says in how many of the cells a move would lift the layer to
// move onto already holds something: taken, of the wanted cells that the
// layer to be moved holds something in, among the total selected. The
// count is of the cells to be moved, since those are the ones in the way.
func takenSaid(total, wanted, taken int) string {
	switch {
	case total == 1:
		return "that cell"
	case wanted == 1:
		return "the cell to be moved"
	case taken == wanted:
		return "all " + strconv.Itoa(wanted) + " cells to be moved"
	}

	return strconv.Itoa(taken) + " of the " + strconv.Itoa(wanted) + " cells to be moved"
}

// pressThose carries out a press of Select those: where there is one thing
// to narrow the cells to it narrows them at once, and where there are
// several a menu under the button asks which. On the layer of walls the
// button is Select walls.
func (s *State) pressThose(ctx *frame.Context, layer floor.Layer) {
	held, total := s.cards.holds[layer.ID], s.cells.count()
	if layer.Holds == floor.HoldsWalls {
		s.onShown(ctx, func(floorData *floor.Floor) { s.selectWalls(ctx, floorData, layer) })

		return
	}
	switch choices := s.narrowChoices(held, total); len(choices) {
	case 0:
		ctx.Frame.Refuse(layer.Name + " holds nothing in " + thoseCells(total) + " to narrow them by")
	case 1:
		s.onShown(ctx, func(floorData *floor.Floor) { s.narrowCells(ctx, floorData, layer, choices[0]) })
	default:
		s.openCardMenu(cardThose, layer, s.thoseItems(layer, held, choices))
	}
}

// holdsKind reports whether a layer holds a kind in a cell: a definition
// by its ID, an NPC or an anchor on the layer of things, or anything at all
// for "".
func holdsKind(floorData *floor.Floor, layer floor.Layer, kind string, cell Cell) bool {
	held, err := floorData.On(layer.ID, cell.X, cell.Y)
	if err != nil {
		return false
	}
	placed, anchored := false, false
	if layer.Holds == floor.HoldsThings {
		_, placed = floorData.PlacementAt(cell.X, cell.Y)
		_, anchored = floorData.AnchorAt(cell.X, cell.Y)
	}
	switch kind {
	case "":
		return held != "" || placed || anchored
	case thingNPC:
		return placed
	case thingAnchor:
		return anchored
	}

	return held == kind
}

// narrowCells narrows the selection to the cells a layer holds a kind in,
// or anything in for "", and says how many are left. It changes nothing on
// the floor.
func (s *State) narrowCells(ctx *frame.Context, floorData *floor.Floor, layer floor.Layer, kind string) {
	sel := s.cells
	kept := []Cell{}
	for cell := range sel.all() {
		if holdsKind(floorData, layer, kind, cell) {
			kept = append(kept, cell)
		}
	}
	holds := layer.Name + " holds " + s.kindSaid(kind)
	switch {
	case len(kept) == 0 && kind == "":
		ctx.Frame.Refuse(layer.Name + " holds nothing in " + thoseCells(sel.count()) + ", so there is nothing to select")
	case len(kept) == 0:
		ctx.Frame.Refuse(layer.Name + " holds nothing of that kind in " + thoseCells(sel.count()) +
			", so there is nothing to select")
	case len(kept) == sel.count():
		ctx.Frame.Refuse(holds + " in " + allCells(sel.count()) + ", so there is nothing to narrow")
	default:
		within := make(map[Cell]bool, len(kept))
		for _, cell := range kept {
			within[cell] = true
		}
		s.cells = &cellSel{
			box: sel.box, only: kept, in: within, serial: sel.serial, edges: nil,
			narrowed: append(slices.Clone(sel.narrowed), narrowing{
				by: layer.ID, name: layer.Name, kind: kind, held: s.kindSaid(kind), left: false,
			}),
		}
		ctx.Frame.Status("Narrowed to the " + cellsCounted(len(kept)) + " where " + holds)
	}
}

// selectWalls selects the walls among the cells selected, as a box dragged
// with Select did before cells were selected (increment 82): their family
// is then changed by a click on one on the left. Doors and stairs are not
// walls and are left out, which it says. Select comes in hand, since it is
// with Select that a family is changed.
func (s *State) selectWalls(ctx *frame.Context, floorData *floor.Floor, layer floor.Layer) {
	sel := s.cells
	walls := WallsIn(floorData, sel.box.Min, sel.box.Max.Sub(image.Pt(1, 1)))
	if sel.only != nil {
		walls = slices.DeleteFunc(walls, func(cell Cell) bool { return !sel.in[cell] })
	}
	if len(walls) == 0 {
		ctx.Frame.Refuse(layer.Name + " holds no walls in " + thoseCells(sel.count()) + ", so there is nothing to select")

		return
	}
	others := s.cards.holds[layer.ID].cells - len(walls)
	if s.tool != ToolSelect {
		s.setTool(ToolSelect)
	}
	s.clearSelection()
	s.selected = walls
	says := "Selected " + wallsCounted(len(walls))
	if others > 0 {
		says += ". " + plural(others, "1 cell that holds a door or stairs is",
			strconv.Itoa(others)+" cells that hold doors or stairs are") + " left out"
	}
	ctx.Frame.Status(says)
}

// paintCells sends the cells one press changes: in as many paint commands
// as they need, none holding more than a paint command may, all sharing a
// gesture of the press's own, so the press is one step of undo and two
// presses are two. Every command carries the press's sentence, which the
// window says once it is carried out. A cell moved is two cells side by
// side in the list and a command holds an even number, so no command ends
// between the two.
func (s *State) paintCells(ctx *frame.Context, cells []tilefloor.Cell, says string) {
	s.stroke.count++
	gesture := s.window.String() + "-cells-" + strconv.Itoa(s.stroke.count)
	press := &cardPress{
		sent: 0, answered: 0, refused: 0,
		result: protocol.Result{
			OK: false, Reason: "", Revision: 0, Created: ids.ULID{}, Item: "", Said: "", Touched: protocol.Untouched(),
		},
		err: nil,
	}
	for part := range slices.Chunk(cells, tilefloor.MaxCells) {
		data, err := json.Marshal(tilefloor.PaintArgs{Cells: part})
		if err != nil {
			ctx.Frame.Status(err.Error())

			return
		}
		press.sent++
		s.cards.pending++
		command := protocol.Command{Document: s.floor, Edit: tilefloor.PaintEdit, Gesture: gesture, Args: data, Says: says}
		ctx.Requests.Command(command, func(result protocol.Result, err error) { s.answered(ctx, press, result, err) })
	}
}

// answered takes the answer to one command of a press. Once every command
// is answered: a press refused whole says why, as any refused edit does;
// and one carried out in part says so in place of its sentence, since the
// sentence is not what happened. Undo takes back the part that was carried
// out, as one step.
func (s *State) answered(ctx *frame.Context, press *cardPress, result protocol.Result, err error) {
	s.cards.pending--
	press.answered++
	if err != nil {
		if press.refused == 0 {
			press.result, press.err = result, err
		}
		press.refused++
	}
	switch {
	case press.answered < press.sent || press.refused == 0:
	case press.refused == press.sent:
		ctx.Frame.Report("")(press.result, press.err)
	default:
		why := press.result.Reason
		if why == "" {
			why = press.err.Error()
		}
		ctx.Frame.Refuse("Only part of that was carried out; the rest was refused: " + why +
			". Undo takes back the part that was carried out")
	}
}
