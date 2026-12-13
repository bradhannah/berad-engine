package pixelview

import (
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/figureart"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// While a sprite that sits in a figure is drawn, its figure is shown under
// the canvas (increment 87): a small board of the figure's slots, laid out
// as the Figure editor's is, where a click on a slot goes to its sprite in
// a tab of its own and an empty slot offers a new sprite. A sprite in no
// figure shows nothing new. The board is a way to move about and to fill
// empty slots; which sprite a slot holds is set in the Figure editor.

// The figure's board, in screen pixels.
const (
	// slotThumb is the side of a slot's picture, slotStep a column with
	// the gap after it, slotGap the gap between the rows, slotLabel the
	// room at the left for an action's name and slotHeads the line of
	// the facings' names.
	slotThumb = 32
	slotStep  = 40
	slotGap   = 6
	slotLabel = 42
	slotHeads = 18
	slotInset = 2
	slotRing  = 2
)

// figureView is the Figure editor's view name, which Show the figure
// opens.
const figureView = "figure"

// The menu's items: a new sprite for the empty slot pressed, and each
// figure the sprite sits in, when it sits in several.
const (
	newHereItem = "figure-new"
	figureItem  = "figure-of:"
)

// figureHeading starts the board's heading.
const figureHeading = "ITS FIGURE"

// Where the board was last placed on the strip: nowhere, for a sprite in
// no figure, beside the strip's first line, or under its controls.
const (
	boardAway = iota
	boardBeside
	boardBelow
)

// sitting is one slot of a figure that holds the sprite.
type sitting struct {
	figure ids.ULID
	named  string
	slot   art.Slot
}

// figureBoard is the board of the sprite's figure, as last laid out.
type figureBoard struct {
	// chosen is the figure the board shows of several the sprite sits
	// in, once one was chosen; until then it shows the first.
	chosen ids.ULID
	// sits is every slot that holds the sprite, shown the figure the
	// board shows, zero for a sprite in no figure, and figure its slots.
	sits   []sitting
	shown  ids.ULID
	figure art.Figure
	// art is the pictures of the sprites in the shown figure's slots.
	art *figureart.SlotArt
	// area is the board's place, heading where its heading starts and
	// cells each slot's picture, by its action and facing.
	area    image.Rectangle
	heading image.Point
	cells   [art.ActionCount][art.FacingCount]image.Rectangle
	// which lists the figures when the sprite sits in several, and show
	// opens the figure shown, from the palette panel's Used by.
	which, show *ui.Button
	// menu offers a new sprite for the empty slot pressed, offered, or
	// lists the figures.
	menu    ui.Menu
	offered art.Slot
	// watched is the documents subscribed to for the board: one deleted
	// is forgotten, so that it is subscribed to afresh when it is made
	// again, as undo does.
	watched map[ids.ULID]bool
	// placed is where the board was last placed on the strip, and how
	// high it was there.
	placed image.Point
}

func newFigureBoard() figureBoard {
	which := ui.NewQuietButton("which-figure", "")
	which.Caret = true

	return figureBoard{
		chosen: ids.ULID{}, sits: nil, shown: ids.ULID{}, figure: art.NewFigure(), art: figureart.New(),
		area: ui.Zero(), heading: image.Pt(0, 0), cells: [art.ActionCount][art.FacingCount]image.Rectangle{},
		which: which, show: ui.NewQuietButton("show-figure", "Show the figure"),
		menu:    ui.Menu{Items: nil, Width: 0},
		offered: art.Slot{Action: art.ActionStand, Facing: art.FacingSouth}, watched: map[ids.ULID]bool{},
		placed: image.Pt(boardAway, 0),
	}
}

// cell returns a slot's place on the board.
func (b *figureBoard) cell(slot art.Slot) image.Rectangle {
	if !slot.Valid() || b.area.Empty() {
		return ui.Zero()
	}

	return b.cells[slot.Action][slot.Facing]
}

// figures lists the figures the sprite sits in, each once, in the order of
// the Project window.
func (b *figureBoard) figures() []sitting {
	var each []sitting
	for _, sits := range b.sits {
		if len(each) == 0 || each[len(each)-1].figure != sits.figure {
			each = append(each, sits)
		}
	}

	return each
}

// named is the name of the figure the board shows.
func (b *figureBoard) named() string {
	for _, sits := range b.sits {
		if sits.figure == b.shown {
			return sits.named
		}
	}

	return ""
}

// size is how much room the board takes: its heading, the facings' names
// and a row of slots for each action.
func (b *figureBoard) size() image.Point {
	return image.Pt(
		slotLabel+art.FacingCount*slotStep-(slotStep-slotThumb),
		b.headHeight()+ui.Gap+slotHeads+art.ActionCount*(slotThumb+slotGap)-slotGap,
	)
}

// headHeight is the height of the board's heading: a line, or a button's
// height when the heading lists several figures.
func (b *figureBoard) headHeight() int {
	if len(b.figures()) > 1 {
		return ui.ButtonH
	}

	return ui.LineHeight
}

// clear takes the board off the strip, before it is laid out again.
func (b *figureBoard) clear() {
	b.area, b.which.Rect = ui.Zero(), ui.Zero()
}

// place lays the board out from its top left corner.
func (b *figureBoard) place(corner image.Point, theme *ui.Theme) {
	size, head := b.size(), b.headHeight()
	b.area = image.Rectangle{Min: corner, Max: corner.Add(size)}
	b.heading = corner
	if head > ui.LineHeight {
		left := corner.X + theme.LabelWidth(figureHeading) + ui.Gap
		b.which.Rect = image.Rect(left, corner.Y, b.area.Max.X, corner.Y+ui.ButtonH)
		b.which.Label = theme.FitText(b.named(), b.which.Rect.Dx()-ui.Half*ui.Inset-ui.Inset)
		b.heading.Y += (ui.ButtonH - ui.LineHeight) / ui.Half
	}
	top := corner.Y + head + ui.Gap + slotHeads
	for _, slot := range art.TheSlots() {
		at := image.Pt(corner.X+slotLabel+int(slot.Facing)*slotStep, top+int(slot.Action)*(slotThumb+slotGap))
		b.cells[slot.Action][slot.Facing] = image.Rectangle{Min: at, Max: at.Add(image.Pt(slotThumb, slotThumb))}
	}
}

// shift moves the board down to the strip's own top, with the rest of the
// strip.
func (b *figureBoard) shift(down image.Point) {
	if b.area.Empty() {
		return
	}
	b.area, b.heading = b.area.Add(down), b.heading.Add(down)
	if !b.which.Rect.Empty() {
		b.which.Rect = b.which.Rect.Add(down)
	}
	for _, slot := range art.TheSlots() {
		b.cells[slot.Action][slot.Facing] = b.cells[slot.Action][slot.Facing].Add(down)
	}
}

// readFigure finds the slots that hold the sprite and the figure the board
// shows, and redraws the pictures of that figure's slots. It runs before
// the strip is laid out.
func (s *State) readFigure(docs frame.Docs) {
	board := &s.sits
	board.sits = board.sits[:0]
	board.shown, board.figure = ids.ULID{}, art.NewFigure()
	if index, ok := figureart.IndexOf(docs); ok {
		for _, entry := range index.OfFormat(art.FigureFormatName) {
			figure, loaded := figureart.FigureOf(docs, entry.ID)
			if !loaded {
				continue
			}
			for _, slot := range art.TheSlots() {
				if figure.Sprite(slot) != s.sprite {
					continue
				}
				board.sits = append(board.sits, sitting{figure: entry.ID, named: entry.Name, slot: slot})
				if board.shown.IsZero() || entry.ID == board.chosen {
					board.shown, board.figure = entry.ID, figure
				}
			}
		}
	}
	board.art.Refresh(docs, board.figure, figureart.TileSize(docs))
}

// syncFigures subscribes to every figure of the project, any of which may
// hold the sprite, and to the sprites in the slots of the one the board
// shows, with their tiles.
func (s *State) syncFigures(ctx *frame.Context) {
	index, ok := figureart.IndexOf(ctx.Docs)
	if !ok {
		return
	}
	board := &s.sits
	for gone := range board.watched {
		if _, found := index.Entry(gone); !found {
			delete(board.watched, gone)
			delete(s.subs, gone)
		}
	}
	watch := func(document ids.ULID) {
		if _, found := index.Entry(document); found {
			board.watched[document] = true
			s.subscribe(document, ctx)
		}
	}
	for _, entry := range index.OfFormat(art.FigureFormatName) {
		watch(entry.ID)
	}
	s.readFigure(ctx.Docs)
	for _, spriteID := range board.figure.Sprites() {
		if spriteID == s.sprite {
			continue
		}
		watch(spriteID)
		if sprite, held := figureart.SpriteOf(ctx.Docs, spriteID); held {
			for _, tileID := range sprite.Tiles() {
				watch(tileID)
			}
		}
	}
}

// layoutFigure places the figure's board on the strip: at its right, beside
// the strip's first line, where there is room for both, and otherwise
// under the strip's own controls. It returns how far down the strip then
// reaches.
func (s *State) layoutFigure(lines *flow, beside bool, right int) int {
	board := &s.sits
	reach, placed, size := lines.y+lines.tall, image.Pt(boardAway, 0), board.size()
	switch {
	case board.shown.IsZero():
	case beside:
		board.place(image.Pt(right-size.X, stripPad), s.theme)
		reach, placed = max(reach, stripPad+size.Y), image.Pt(boardBeside, size.Y)
	default:
		board.place(image.Pt(lines.left, reach+ui.Inset), s.theme)
		reach, placed = reach+ui.Inset+size.Y, image.Pt(boardBelow, size.Y)
	}
	if placed != board.placed {
		// The strip is then of another height, as it is when the tiles
		// are arranged another way, so the tile is fitted again.
		board.placed, s.zoom = placed, 0
	}

	return reach
}

// figureBeside reports whether the figure's board fits at the right of the
// strip's first line, beside the buttons that say how a cell chooses among
// the tiles.
func (s *State) figureBeside(room int) bool {
	if s.sits.shown.IsZero() {
		return false
	}
	modes := 0
	for _, button := range s.strip.modes {
		modes += max(modeWidth, s.theme.TextWidth(button.Label)+modePad)
	}

	return room-s.sits.size().X-ui.Inset >= modes
}

// updateFigure handles the board: Show the figure, the list of figures,
// and a press on a slot, which goes to its sprite or, on an empty one,
// offers a new sprite.
func (s *State) updateFigure(input *ui.Input, ctx *frame.Context) {
	board := &s.sits
	if board.shown.IsZero() {
		return
	}
	switch {
	case !board.show.Rect.Empty() && board.show.Update(input):
		ctx.Requests.Open(figureView, board.shown, false)
	case !board.which.Rect.Empty() && board.which.Update(input):
		s.openFigures()
	case input.Pressed:
		for _, slot := range art.TheSlots() {
			if input.Cursor.In(board.cell(slot)) {
				s.pressSlot(ctx, slot)

				return
			}
		}
	}
}

// pressSlot goes to the sprite a slot holds, in a tab of its own, or for
// an empty slot offers a new sprite under it.
func (s *State) pressSlot(ctx *frame.Context, slot art.Slot) {
	board := &s.sits
	sprite := board.figure.Sprite(slot)
	switch {
	case sprite == s.sprite:
		ctx.Frame.Status(artplugin.SlotLabel(slot) + " of " + board.named() + " is the sprite drawn here")
	case sprite.IsZero():
		board.offered = slot
		s.openFigureMenu([]ui.MenuItem{{
			ID: newHereItem, Label: "New sprite here", Icon: ui.IconSprite, Disabled: false, Danger: false, Rule: false,
		}}, board.cell(slot))
	case !figureart.Listed(ctx.Docs, sprite):
		ctx.Frame.Status("The sprite in " + artplugin.SlotLabel(slot) + " was deleted. Show the figure to choose another.")
	default:
		ctx.Requests.Open(ViewName, sprite, false)
	}
}

// openFigures lists the figures the sprite sits in, to choose which the
// board shows.
func (s *State) openFigures() {
	figures := s.sits.figures()
	items := make([]ui.MenuItem, 0, len(figures))
	for _, each := range figures {
		items = append(items, ui.MenuItem{
			ID: figureItem + each.figure.String(), Label: each.named, Icon: ui.IconFigure, Disabled: false,
			Danger: false, Rule: false,
		})
	}
	s.openFigureMenu(items, s.sits.which.Rect)
}

// openFigureMenu opens the board's menu under one of its parts.
func (s *State) openFigureMenu(items []ui.MenuItem, under image.Rectangle) {
	window := frame.AboveStatus(s.size)
	s.sits.menu.Items = items
	s.sits.menu.Width = min(ui.MenuWidth(items, s.theme), window.Dx()-ui.Half*ui.Inset)
	s.sits.menu.OpenAt(image.Pt(under.Min.X, under.Max.Y+ui.Gap), window)
}

// updateFigureMenu handles the board's open menu, which takes all input:
// New sprite here makes a sprite named for the empty slot pressed, puts it
// in the slot and opens it, as one undo step; a figure is shown on the
// board.
func (s *State) updateFigureMenu(input *ui.Input, ctx *frame.Context) {
	chosen := s.sits.menu.Update(input)
	input.ClearAll()
	switch {
	case chosen == newHereItem:
		s.stroke.count++
		figureart.MakeSprite(ctx, s.sits.shown, s.sits.offered, s.gesture())
	case strings.HasPrefix(chosen, figureItem):
		if figure, err := ids.Parse(strings.TrimPrefix(chosen, figureItem)); err == nil {
			s.sits.chosen = figure
		}
	}
}

// drawFigure draws the board: its heading, the facings' names, the
// actions' names and each slot's picture. A slot that holds the sprite
// drawn here has the selection's outline; an empty one, or one whose
// sprite has nothing drawn on it yet, has a dashed outline and, pale, what
// it shows in its place.
func (s *State) drawFigure(screen *ebiten.Image) {
	board := &s.sits
	if board.area.Empty() {
		return
	}
	if board.which.Rect.Empty() {
		s.theme.Heading(screen, s.figureHeading(board.named(), board.area.Dx()), board.heading.X, board.heading.Y)
	} else {
		s.theme.Heading(screen, figureHeading, board.heading.X, board.heading.Y)
		board.which.Draw(screen, s.theme)
	}
	for _, facing := range art.TheFacings() {
		column := board.cell(art.Slot{Action: art.ActionStand, Facing: facing})
		text := facing.String()
		s.theme.DrawText(screen, text, column.Min.X+(column.Dx()-s.theme.TextWidth(text))/ui.Half,
			column.Min.Y-slotHeads-ui.Half, ui.ColorMuted())
	}
	for _, action := range art.TheActions() {
		row := board.cell(art.Slot{Action: action, Facing: art.FacingSouth})
		s.theme.DrawText(screen, artplugin.ActionLabel(action), board.area.Min.X,
			row.Min.Y+(row.Dy()-ui.TextSize)/ui.Half-1, ui.ColorInk())
	}
	for _, slot := range art.TheSlots() {
		s.drawSlot(screen, board.art.HoldingOf(board.figure, slot))
	}
}

// figureHeading is the board's heading with its figure's name, the name
// cut short where the board is too narrow for it.
func (s *State) figureHeading(named string, width int) string {
	runes := []rune(named)
	for cut := len(runes); cut > 0; cut-- {
		heading := figureHeading + " “" + string(runes[:cut]) + "”"
		if cut < len(runes) {
			heading = figureHeading + " “" + strings.TrimRight(string(runes[:cut]), " ") + "…”"
		}
		if s.theme.LabelWidth(heading) <= width {
			return heading
		}
	}

	return figureHeading
}

// drawSlot draws one slot of the board.
func (s *State) drawSlot(screen *ebiten.Image, held figureart.Holding) {
	cell := s.sits.cell(held.Slot)
	if held.Drawn {
		ui.FillRect(screen, cell, ui.ColorField())
		ui.StrokeRect(screen, cell, ui.Hairline, ui.ColorEdge())
	} else {
		ui.FillRect(screen, cell, ui.ColorDesk())
		figureart.DrawDashed(screen, cell, ui.ColorMuted())
	}
	if picture, ok := s.sits.art.Picture(held.Shown.Sprite); held.Shows && ok {
		figureart.DrawPicture(screen, picture, cell.Inset(slotInset), held.Shown.Flipped, !held.Drawn)
		if held.Shown.Flipped {
			figureart.DrawFlipMark(screen,
				image.Pt(cell.Max.X-figureart.FlipMark-slotInset-1, cell.Min.Y+figureart.FlipHead+slotInset+1), ui.ColorMuted())
		}
	}
	if held.Sprite == s.sprite {
		ui.StrokeRect(screen, cell, slotRing, ui.ColorSelect())
	}
}

// slotTip says what the slot under the cursor holds and what a click on
// it does.
func (s *State) slotTip(docs frame.Docs, cursor image.Point) (string, bool) {
	board := &s.sits
	if board.menu.IsOpen() {
		return "", false
	}
	for _, slot := range art.TheSlots() {
		if cursor.In(board.cell(slot)) {
			return s.slotSaid(docs, board.art.HoldingOf(board.figure, slot)), true
		}
	}

	return "", false
}

// slotSaid is a slot's tip.
func (s *State) slotSaid(docs frame.Docs, held figureart.Holding) string {
	label := artplugin.SlotLabel(held.Slot)
	switch {
	case held.Sprite == s.sprite:
		return label + ": the sprite drawn here"
	case held.Sprite.IsZero() && held.Shows:
		return label + " is empty and shows " + figureart.BorrowedWhole(held.Shown) + ". Click for a new sprite."
	case held.Sprite.IsZero():
		return label + " is empty. Click for a new sprite."
	case !figureart.Listed(docs, held.Sprite):
		return label + ": its sprite was deleted. Show the figure to choose another."
	case !held.Drawn:
		return label + ": “" + figureart.Name(docs, held.Sprite, "a sprite") +
			"”, with nothing drawn on it yet. Click to go to it."
	}

	return label + ": “" + figureart.Name(docs, held.Sprite, "a sprite") + "”. Click to go to it."
}

// figureState answers input scripts about the board: "figure:<name>" once
// it shows that figure ("figure:" for a sprite in none), "sits:<slot>"
// while that slot of it holds the sprite drawn here, and
// "slot:<slot>=<sprite>" while the slot holds the sprite of that name
// ("slot:<slot>=" for an empty one).
func (s *State) figureState(kind, value string, docs frame.Docs) bool {
	board := &s.sits
	switch kind {
	case "figure":
		return board.named() == value && (value != "" || board.shown.IsZero())
	case "sits":
		slot, ok := art.SlotNamed(value)

		return ok && !board.shown.IsZero() && board.figure.Sprite(slot) == s.sprite
	}
	named, sprite, _ := strings.Cut(value, "=")
	slot, ok := art.SlotNamed(named)
	if !ok || board.shown.IsZero() {
		return false
	}
	held := board.figure.Sprite(slot)
	if held.IsZero() {
		return sprite == ""
	}

	return figureart.Name(docs, held, "") == sprite
}

// locateSlot finds a slot of the board for input scripts.
func (s *State) locateSlot(value string) (image.Point, bool) {
	slot, ok := art.SlotNamed(value)
	cell := s.sits.cell(slot)
	if !ok || cell.Empty() {
		return image.Pt(0, 0), false
	}

	return ui.Center(cell), true
}
