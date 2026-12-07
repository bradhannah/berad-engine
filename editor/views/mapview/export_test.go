package mapview

import (
	"image"
	"strconv"
	"strings"

	"github.com/bradhannah/berad-engine/editor/client"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/editor/views/frame/frametest"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
)

// Initials exposes the NPC token's initials to tests.
var Initials = initials

// Outside reports the cell under the cursor when it is beyond the floor
// bounds, and the inspector's line for it.
func (s *State) Outside() (string, bool) { return outsideLine(s.hover), s.outside }

// MenuItems lists the open right-click menu's items, or nil.
func (s *State) MenuItems() []string {
	if s.menu == nil {
		return nil
	}
	items := make([]string, 0, len(s.menu.Items))
	for _, item := range s.menu.Items {
		label := item.ID
		if item.Disabled {
			label += " (disabled)"
		}
		items = append(items, label)
	}

	return items
}

// NPCHint returns where the hint for a project with no NPCs is drawn, and
// where the heading of the floor list below it starts, for tests.
func (s *State) NPCHint() (image.Rectangle, int) { return s.npcHint(), s.floorsHeadingTop() }

// DialogLines returns the open dialog's lines, for tests.
func (s *State) DialogLines() []string {
	if s.dialog == nil {
		return nil
	}

	return s.dialog.Lines
}

// InspectorParts returns where the inspector's parts scroll, how far and the
// furthest, and what stays at its foot: the preview's lines, Clock, Watch
// and Keys.
func (s *State) InspectorParts(docs frame.Docs) (image.Rectangle, int, int, []frametest.Part) {
	panel := frame.Inspector(s.size)
	preview := image.Rect(panel.Min.X, footTop(panel)-ui.ButtonH-ui.Inset-s.previewHeight(docs), panel.Max.X,
		footTop(panel)-ui.ButtonH-ui.Inset)

	return s.body.Body, s.body.Offset, s.body.Most, []frametest.Part{
		{Name: "preview", Rect: preview}, {Name: "Clock", Rect: s.clockBn.Rect}, {Name: "Watch", Rect: s.watchBn.Rect},
		{Name: "Keys", Rect: s.keysBn.Rect},
	}
}

// LeftParts returns where the left panel's lists scroll, the furthest they
// go, and what stays at its foot.
func (s *State) LeftParts() (image.Rectangle, int, []frametest.Part) {
	return s.lists.Body, s.lists.Most, []frametest.Part{
		{Name: "Show floor below", Rect: s.below.Rect}, {Name: "Preview", Rect: s.previewBn.Rect},
	}
}

// InspectorButton reports whether the inspector shows a button for the
// selected ambient sound or portal, and whether it is disabled, or the
// chosen one of its set.
func (s *State) InspectorButton(id string) (bool, bool, bool) {
	for _, button := range s.inspect.buttons() {
		if button.ID == id {
			return !button.Rect.Empty(), button.Disabled, button.On
		}
	}

	return false, false, false
}

// ToolRows lists the tool list's rows as "id=label [key]", a group's
// heading as "# label", and reports whether its selected row is drawn as
// the one in hand.
func (s *State) ToolRows() ([]string, bool) {
	rows := make([]string, 0, len(s.toolList.Rows))
	for _, row := range s.toolList.Rows {
		if row.Heading {
			rows = append(rows, "# "+row.Label)

			continue
		}
		rows = append(rows, row.ID+"="+row.Label+" ["+row.Key+"]")
	}

	return rows, s.toolList.InHand
}

// LayerRows lists the rows of the list of layers, top first, as
// "id=name: the paint it last had", and returns the layer in hand and
// whether it is the brush, so its row is the one filled.
func (s *State) LayerRows() ([]string, string, bool) {
	rows := make([]string, 0, len(s.layerRows))
	for _, row := range s.layerRows {
		rows = append(rows, row.id+"="+row.name+": "+s.paintName(row.id))
	}

	return rows, s.layer, s.tool == ToolPaint
}

// TilesHeading returns the heading over the list of what the layer in hand
// is painted with, its lines joined by " / ".
func (s *State) TilesHeading() string { return strings.Join(s.tilesHeading(), " / ") }

// HandLine returns what the status bar says is in hand.
func (s *State) HandLine(docs frame.Docs) string { return s.handLine(docs) }

// TileChips returns how many columns the list of what a tool paints with is
// laid out in, none for a plain list, and its rows' names.
func (s *State) TileChips() (int, []string) {
	names := make([]string, 0, len(s.tileList.Rows))
	for _, row := range s.tileList.Rows {
		names = append(names, row.Label)
	}

	return s.tileList.Grid, names
}

// PreviewButton returns the Preview button's label and key.
func (s *State) PreviewButton() (string, string) { return s.previewBn.Label, s.previewBn.Key }

// KindParts returns the left panel's parts for what a tool paints with, top
// to bottom, leaving out those not shown: Find, the list, + New or the
// fields that make a definition, and the floors.
func (s *State) KindParts() []frametest.Part {
	form := &s.defs.form
	all := []frametest.Part{
		{Name: "Find", Rect: s.defs.find.Rect}, {Name: "the list", Rect: s.tileList.Rect},
		{Name: "+ New", Rect: s.defs.add.Rect}, {Name: "Name", Rect: form.name.Rect},
		{Name: "Flat colour", Rect: form.colour.Rect}, {Name: "Can be walked on", Rect: form.walk.Rect},
		{Name: "Make", Rect: form.make.Rect}, {Name: "the floors", Rect: s.floorList.Rect},
	}
	shown := make([]frametest.Part, 0, len(all))
	for _, part := range all {
		if !part.Rect.Empty() {
			shown = append(shown, part)
		}
	}

	return shown
}

// HandParts returns where the inspector's part for what is in hand starts,
// and its button.
func (s *State) HandParts() (int, image.Rectangle) { return s.defs.handTop, s.defs.show.Rect }

// HeldLines returns the lines under the pointer for a cell: what it holds
// on each layer, top first.
func (s *State) HeldLines(docs frame.Docs, col, row int) []string {
	var lines []string
	docs.View(s.floor, func(document client.Document) {
		if held, ok := document.Model.(*tilefloor.Document); ok {
			lines = s.heldLines(held.Floor, image.Pt(col, row))
		}
	})

	return lines
}

// Strengths returns how each layer is drawn on the Map, top first, as
// "things=full top=subdued".
func (s *State) Strengths() string {
	drawn := make([]string, 0, len(s.layers.Listed))
	for _, each := range s.layers.Listed {
		drawn = append(drawn, each.ID+"="+s.drawnAs(each.ID))
	}

	return strings.Join(drawn, " ")
}

// LayerNames returns the names of the layers the Map lists, top first.
func (s *State) LayerNames() []string {
	names := make([]string, 0, len(s.layerRows))
	for _, row := range s.layerRows {
		names = append(names, row.name)
	}

	return names
}

// Cells returns how many cells are selected, none for 0, and what narrowed
// them last, as "ground:water", or "".
func (s *State) Cells() (int, string) {
	if s.cells == nil {
		return 0, ""
	}
	last, narrowed := s.cells.last()
	if !narrowed {
		return s.cells.count(), ""
	}

	return s.cells.count(), last.by + ":" + last.kind
}

// Narrowed returns what the inspector says the cells selected were narrowed
// by, its lines joined, or "" where it says nothing of it.
func (s *State) Narrowed() string { return strings.Join(s.cards.narrowed, " ") }

// Outline returns the outline of a narrowed selection, each straight part
// of it as "8,8-12,8", from corner to corner: those across first, row by
// row, and then those down, column by column.
func (s *State) Outline() []string {
	if s.cells == nil || s.cells.only == nil {
		return nil
	}
	edges := make([]string, 0, len(s.cells.outline()))
	for _, edge := range s.cells.outline() {
		edges = append(edges, strconv.Itoa(edge.from.X)+","+strconv.Itoa(edge.from.Y)+"-"+
			strconv.Itoa(edge.to.X)+","+strconv.Itoa(edge.to.Y))
	}

	return edges
}

// ChooseCard carries out a choice as the open menu of a card's button
// would hand it over: for a choice that no item of a menu makes.
func (s *State) ChooseCard(ctx *frame.Context, chosen, card string) bool {
	return s.chooseCard(ctx, chosen, card)
}

// CardLines returns the inspector's title for the cells selected and then
// its cards, top first, each as "Ground 2: Water in 12 [fill,clear]", a
// layer that is not drawn with "(hidden)" after its name.
func (s *State) CardLines() []string {
	if s.cells == nil {
		return nil
	}
	lines := []string{s.cards.title}
	for _, card := range s.cards.shown {
		name := card.layer.Name
		if card.hidden {
			name += hiddenTag
		}
		lines = append(lines, name+": "+card.text+" ["+cardVerbs(card)+"]")
	}

	return lines
}

// CardParts returns each card of the cells selected, top first, and for
// each the parts laid out inside it, where they are drawn: its layer's
// name, the tag that says the layer is hidden, each line of what the layer
// holds, and its buttons.
func (s *State) CardParts() ([]frametest.Part, [][]frametest.Part) {
	cards := make([]frametest.Part, 0, len(s.cards.shown))
	inside := make([][]frametest.Part, 0, len(s.cards.shown))
	for _, card := range s.cards.shown {
		cards = append(cards, frametest.Part{Name: card.layer.Name, Rect: card.rect})
		parts := []frametest.Part{
			{Name: "the name of " + card.layer.Name, Rect: card.name.Inset(cardNamePad)},
			{Name: "the tag of " + card.layer.Name, Rect: card.tag},
		}
		for place, line := range card.texts {
			parts = append(parts, frametest.Part{Name: "line " + strconv.Itoa(place+1) + " of what it holds", Rect: line})
		}
		for _, button := range card.buttons {
			parts = append(parts, frametest.Part{Name: button.ID, Rect: button.Rect})
		}
		inside = append(inside, parts)
	}

	return cards, inside
}

// CardText returns the lines a layer's card says what it holds on, as they
// are drawn.
func (s *State) CardText(layer string) []string {
	card, _ := s.cardOf(layer)

	return card.lines
}

// CardsEnd returns where the inspector's part for the cells selected ends,
// under its notes, and the notes' lines.
func (s *State) CardsEnd() (int, []string) { return s.cards.bottom, s.cards.notes }

// SelectHint returns where the left panel says how cells are selected, and
// its lines; an empty place while Select is not in hand.
func (s *State) SelectHint() (image.Rectangle, []string) {
	if s.selectHint.Empty() {
		return s.selectHint, nil
	}

	return s.selectHint, s.selectHintLines()
}

// SelectBox selects the cells of a box, as a box dragged with Select does
// once it is let go: for a box too large to drag across a test's window.
func (s *State) SelectBox(ctx *frame.Context, from, until Cell) {
	s.viewFloor(ctx.Docs, func(floorData *floor.Floor) { s.selectBox(ctx, floorData, from, until) })
}

// MenuLabels lists what the open menu's items say, one with a rule over it
// after "| ", or nil.
func (s *State) MenuLabels() []string {
	if s.menu == nil {
		return nil
	}
	labels := make([]string, 0, len(s.menu.Items))
	for _, item := range s.menu.Items {
		label := item.Label
		if item.Rule {
			label = "| " + label
		}
		labels = append(labels, label)
	}

	return labels
}
