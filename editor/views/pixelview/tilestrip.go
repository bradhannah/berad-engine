package pixelview

import (
	"encoding/json"
	"fmt"
	"image"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/client"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/ui/pen"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// Under the canvas, a strip says what the sprite is, by how a cell of a
// map chooses among its tiles (increment 70): one tile, a repeating
// pattern, one picked at random, or a wall's or a ground's pieces. That is
// chosen when the sprite is made and then stays (increment 89): the strip's
// first line says which, and only a sprite of one tile has Make it…, which
// makes it one of the others, once. A pattern is sized here and painted on
// the canvas as one picture; tiles picked at random are listed as cards,
// each with how often it is picked, and the card in hand is the one on the
// canvas. A small field shows how the tiles fall on a map.

// Strip sizes, in screen pixels.
const (
	stripPad   = 8
	makeItW    = 96
	takeAwayW  = 168
	toGroundW  = 196
	stepWidth  = 24
	countWidth = 72
	// sizeWidth is a pattern's count between its two buttons.
	sizeWidth   = ui.Half*stepWidth + countWidth + ui.Half*ui.Gap
	shuffleW    = 76
	numberWidth = 124
	cardThumb   = 32
	cardWidth   = 46
	cardGap     = 6
	weightRow   = 18
	weightStep  = 14
	tileButtonW = 74
	fieldCell   = 24
	fieldRows   = 2
	fieldMost   = 16
	ringWidth   = 2
	// MaxRandom is how many tiles a sprite can pick among at random: as many
	// as the strip lists.
	MaxRandom = 12
)

// tileCard is one tile in the strip: its picture, and for a tile picked at
// random the buttons that change how often.
type tileCard struct {
	rect       image.Rectangle
	less, more *ui.Button
}

// stripLabel is a line of the strip's own words.
type stripLabel struct {
	text string
	at   image.Point
}

// tileStrip is the strip's controls, as last laid out.
type tileStrip struct {
	height      int
	area, field image.Rectangle
	// what says what the sprite is, at heading, and quiet holds the
	// quieter words of the strip: those after it, and what a sprite of one
	// tile carries that no cell shows.
	what  string
	quiet []stripLabel
	// makeIt opens menu, which makes a sprite of one tile one of the other
	// four; takeAway deletes the tiles such a sprite carries beside the
	// one it shows.
	makeIt, takeAway *ui.Button
	menu             ui.Menu
	// toGround makes a wall's pieces that a ground shows a ground's
	// pieces, the one other change of arrangement.
	toGround                                   *ui.Button
	acrossLess, acrossMore, downLess, downMore *ui.Button
	add, remove, shuffle                       *ui.Button
	cards                                      []tileCard
	labels                                     []stripLabel
	heading, fieldHeading                      image.Point
	// piece is the piece in hand of a sprite arranged as a wall's pieces,
	// by what it joins, with the strip's cards and headings for the
	// sixteen and the buttons that draw one by hand and put it together
	// again (increment 73).
	piece                tiles.Mask
	pieceCards           []pieceCard
	pieceHeadings        []stripLabel
	drawPiece, dropPiece *ui.Button
	// shown is the sprite the strip was last laid out for, and laid whether
	// it was laid out at all. The strip is drawn, and takes input, for that
	// sprite: the window's copy can change between laying it out and
	// drawing it, when an edit arrives, and cards laid out for tiles picked
	// at random would then be drawn for a sprite with no weights.
	shown art.Sprite
	laid  bool
	// blank says which of the sprite's tiles had nothing painted on them
	// when the strip was laid out: a wall's piece still empty.
	blank map[ids.ULID]bool
	// past holds, for each piece with a tile of its own, the pixels
	// painted past its shadow when the strip was laid out.
	past map[tiles.Mask][]image.Point
}

func newTileStrip() tileStrip {
	makeIt := ui.NewQuietButton("make-it", "Make it…")
	makeIt.Caret = true

	return tileStrip{
		height: 0, area: ui.Zero(), field: ui.Zero(), what: "", quiet: nil,
		makeIt: makeIt, takeAway: ui.NewQuietButton("tiles-take-away", "Take the others away"),
		menu:       ui.Menu{Items: nil, Width: 0},
		toGround:   ui.NewQuietButton("make-ground", "Make it a ground's pieces"),
		acrossLess: ui.NewButton("across-less", "−"), acrossMore: ui.NewButton("across-more", "+"),
		downLess: ui.NewButton("down-less", "−"), downMore: ui.NewButton("down-more", "+"),
		add: ui.NewButton("tile-add", "+ Tile"), remove: ui.NewQuietButton("tile-remove", "Remove"),
		shuffle: ui.NewQuietButton("tiles-shuffle", "Shuffle"),
		cards:   nil, labels: nil, heading: image.Pt(0, 0), fieldHeading: image.Pt(0, 0),
		piece: art.PieceAlone, pieceCards: nil, pieceHeadings: nil,
		drawPiece: ui.NewButton("piece-draw", "Draw it by hand"), dropPiece: ui.NewButton("piece-drop", "Put together again"),
		shown: art.OneTile(ids.ULID{}, ids.ULID{}), laid: false, blank: map[ids.ULID]bool{},
		past: map[tiles.Mask][]image.Point{},
	}
}

// whatItIs says what a sprite is, by how a cell of a map chooses among its
// tiles: the strip's first words, and the quieter ones after them.
func whatItIs(sprite art.Sprite) (string, string) {
	switch sprite.Arrange {
	case art.ArrangePattern:
		return "A pattern", ""
	case art.ArrangeRandom:
		return "Picked at random", tilesCounted(1 + len(sprite.More))
	case art.ArrangePieces:
		return "A wall's pieces", "four you draw, twelve put together"
	case art.ArrangeGroundPieces:
		return "A ground's pieces", "five you draw"
	case art.ArrangeOne:
	}

	return "One tile", "the same tile in every cell"
}

// The other four a sprite of one tile can be made, as Make it… lists them:
// an item is makePrefix and the arrangement.
const makePrefix = "make-"

func makeItems() []ui.MenuItem {
	named := []struct {
		arrange art.Arrangement
		label   string
	}{
		{art.ArrangePattern, "A pattern"}, {art.ArrangeRandom, "Picked at random"},
		{art.ArrangePieces, "A wall's pieces"}, {art.ArrangeGroundPieces, "A ground's pieces"},
	}
	items := make([]ui.MenuItem, 0, len(named))
	for _, each := range named {
		items = append(items, ui.MenuItem{
			ID: makePrefix + string(each.arrange), Label: each.label, Icon: ui.IconNone, Disabled: false, Danger: false,
			Rule: false,
		})
	}

	return items
}

// buttons lists the strip's buttons, for input scripts.
func (t *tileStrip) buttons() []*ui.Button {
	listed := []*ui.Button{
		t.makeIt, t.takeAway, t.toGround, t.acrossLess, t.acrossMore, t.downLess, t.downMore, t.add, t.remove, t.shuffle,
		t.drawPiece, t.dropPiece,
	}
	for _, card := range t.cards {
		if card.less != nil {
			listed = append(listed, card.less, card.more)
		}
	}

	return listed
}

// locateCard finds a tile's card, "card:<number>", counted from one.
func (t *tileStrip) locateCard(value string) (image.Point, bool) {
	number, err := strconv.Atoi(value)
	if err != nil || number < 1 || number > len(t.cards) {
		return image.Pt(0, 0), false
	}

	return ui.Center(t.cards[number-1].rect), true
}

// clear takes every control off the strip, before it is laid out again.
func (t *tileStrip) clear() {
	for _, button := range t.buttons() {
		button.Rect = ui.Zero()
	}
	t.height, t.area, t.field, t.cards, t.labels, t.quiet, t.what = 0, ui.Zero(), ui.Zero(), nil, nil, nil, ""
	t.pieceCards, t.pieceHeadings, t.laid = nil, nil, false
}

// flow places controls side by side from the left, starting a new line
// when the next would pass the right edge.
type flow struct {
	left, right, x, y, tall int
}

// next returns the place of a control that wide and high.
func (f *flow) next(width, height int) image.Rectangle {
	if f.x > f.left && f.x+width > f.right {
		f.newline()
	}
	rect := image.Rect(f.x, f.y, f.x+width, f.y+height)
	f.x += width + ui.Gap
	f.tall = max(f.tall, height)

	return rect
}

// keep starts a new line when controls that wide together would pass the
// right edge, so that they stay side by side.
func (f *flow) keep(width int) {
	if f.x > f.left && f.x+width > f.right {
		f.newline()
	}
}

// newline starts a new line under the tallest control of this one.
func (f *flow) newline() {
	if f.tall == 0 {
		return
	}
	f.x, f.y, f.tall = f.left, f.y+f.tall+ui.Gap, 0
}

// layoutStrip places the strip's controls for the sprite as it is, along
// the foot of the canvas's column, with the board of the figure the sprite
// sits in, and works out how high the strip is.
func (s *State) layoutStrip(docs frame.Docs) {
	strip := &s.strip
	strip.clear()
	s.sits.clear()
	s.readFigure(docs)
	sprite, ok := s.spriteNow(docs)
	content := frame.Content(s.size)
	if !ok {
		return
	}
	strip.shown, strip.laid = sprite, true
	s.noteBlank(docs, sprite)
	s.notePast(docs, sprite)
	lines := flow{left: s.panelWidth() + ui.Inset, right: content.Max.X - ui.Inset, x: 0, y: stripPad, tall: 0}
	lines.x = lines.left
	edge := lines.right
	beside := s.figureBeside(lines.right - lines.left)
	if beside {
		lines.right -= s.sits.size().X + ui.Inset
	}
	s.layoutTop(&lines, sprite, docs)
	switch sprite.Arrange {
	case art.ArrangeGroundPieces:
		s.layoutGroundPieces(&lines, sprite)
	case art.ArrangePieces:
		s.layoutPieces(&lines, sprite)
	case art.ArrangeOne, art.ArrangePattern, art.ArrangeRandom:
		s.layoutCards(&lines, sprite, docs)
		s.layoutField(&lines, sprite)
	}
	s.layoutFrames(&lines, sprite)
	need := s.layoutFigure(&lines, beside, edge) + stripPad
	strip.height = min(need, s.stripMost())
	top := content.Max.Y - readoutSpace - strip.height
	strip.area = image.Rect(s.panelWidth(), top, content.Max.X, top+strip.height)
	// A strip that needs more than it may take scrolls, as a panel's
	// body does (increment 90).
	s.under.Body = strip.area
	s.under.Fit(top - s.under.Offset + need)
	top -= s.under.Offset
	strip.shift(top)
	s.frames.shift(top)
	s.sits.shift(image.Pt(0, top))
}

// canvasLeast is the height the strip leaves the canvas over it, or half
// of what the two share where that is less.
const canvasLeast = 220

// stripMost is the most height the strip takes of what it shares with the
// canvas, between the toolbar and the readout: a strip of many lines in a
// small window would leave no canvas to draw on.
func (s *State) stripMost() int {
	canvas := s.canvasOver(0)

	return max(canvas.Dy()-min(canvasLeast, canvas.Dy()/ui.Half), 0)
}

// updateUnder handles the strip and the figure's board in it, with the
// wheel over the strip scrolling it. What is scrolled out of the strip
// lies under the canvas or the readout, and takes no press there.
func (s *State) updateUnder(input *ui.Input, ctx *frame.Context) {
	if s.under.Wheel(input, s.strip.area) {
		s.layout(ctx.Docs)
	}
	if s.under.Most == 0 || input.Cursor.In(s.strip.area) {
		s.updateStrip(input, ctx)
		s.updateFigure(input, ctx)

		return
	}
	cursor, pressed := input.Cursor, input.Pressed
	input.Cursor, input.Pressed = image.Pt(-1, -1), false
	s.updateStrip(input, ctx)
	s.updateFigure(input, ctx)
	input.Cursor, input.Pressed = cursor, pressed
}

// drawUnder draws the strip, its frames row and the figure's board,
// clipped to the strip, with a thumb at its edge while it scrolls.
func (s *State) drawUnder(screen *ebiten.Image, docs frame.Docs) {
	shown, ok := s.under.Clip(screen)
	if !ok || s.strip.area.Empty() {
		return
	}
	s.drawStrip(shown, docs)
	s.drawFrames(shown)
	s.drawFigure(shown)
	s.under.DrawThumb(screen)
	if area := s.strip.area; s.under.Offset < s.under.Most {
		// More of the strip lies under its foot: a rule there keeps what
		// is cut off apart from the readout.
		ui.Divider(screen, image.Pt(area.Min.X, area.Max.Y), area.Max)
	}
}

// revealed scrolls the strip to a point of it that is scrolled out of
// sight, as an author would, and finds it again with find.
func (s *State) revealed(docs frame.Docs, find func() (image.Point, bool)) (image.Point, bool) {
	point, found := find()
	if !found || !s.under.Reveal(point) {
		return point, found
	}
	s.layout(docs)

	return find()
}

// layoutTop places the strip's first line: what the sprite is, and the
// controls of its arrangement. A sprite of one tile has Make it…; a
// pattern its size; tiles picked at random + Tile and Remove. A wall's and
// a ground's pieces have none, so their line is no higher than a heading,
// but for a wall's pieces that a ground shows, which can be made a
// ground's.
func (s *State) layoutTop(lines *flow, sprite art.Sprite, docs frame.Docs) {
	strip := &s.strip
	what, said := whatItIs(sprite)
	tall, grounded := ui.ButtonH, sprite.Arrange == art.ArrangePieces && s.edgeNote(docs) != ""
	if sprite.Pieced() && !grounded {
		tall = ui.LineHeight
	}
	drop := image.Pt(0, (tall-ui.TextSize)/ui.Half-1)
	strip.what = what
	strip.heading = lines.next(s.theme.SectionWidth(what), tall).Min.Add(drop)
	if said != "" {
		lines.x += ui.Gap
		strip.quiet = append(strip.quiet, stripLabel{text: said, at: lines.next(s.theme.TextWidth(said), tall).Min.Add(drop)})
	}
	lines.x += ui.Inset
	switch sprite.Arrange {
	case art.ArrangeOne:
		strip.makeIt.Rect = lines.next(makeItW, ui.ButtonH)
	case art.ArrangePattern:
		s.layoutPatternSize(lines, sprite)
	case art.ArrangeRandom:
		lines.keep(ui.Half*tileButtonW + ui.Gap)
		strip.add.Rect = lines.next(tileButtonW, ui.ButtonH)
		strip.remove.Rect = lines.next(tileButtonW, ui.ButtonH)
		strip.add.Disabled, strip.remove.Disabled = 1+len(sprite.More) >= MaxRandom, len(sprite.More) == 0
	case art.ArrangePieces:
		if grounded {
			strip.toGround.Rect = lines.next(toGroundW, ui.ButtonH)
		}
	case art.ArrangeGroundPieces:
	}
	lines.newline()
}

// topWidth is how wide the strip's first line is for a sprite, when
// nothing makes it break.
func (s *State) topWidth(sprite art.Sprite) int {
	what, said := whatItIs(sprite)
	width := s.theme.SectionWidth(what) + ui.Gap + s.theme.TextWidth(said) + ui.Gap + ui.Inset
	switch sprite.Arrange {
	case art.ArrangeOne:
		width += makeItW
	case art.ArrangePattern:
		width += ui.Half*sizeWidth + ui.Half*ui.Gap
	case art.ArrangeRandom:
		width += ui.Half*tileButtonW + ui.Gap
	case art.ArrangePieces, art.ArrangeGroundPieces:
	}

	return width
}

// label adds a line of words, centred down a control's height.
func (t *tileStrip) label(text string, rect image.Rectangle) {
	at := image.Pt(rect.Min.X, rect.Min.Y+(rect.Dy()-ui.TextSize)/ui.Half-1)
	t.labels = append(t.labels, stripLabel{text: text, at: at})
}

// shift moves everything laid out from the top of nothing down to the
// strip's own top.
func (t *tileStrip) shift(top int) {
	down := image.Pt(0, top)
	for _, button := range t.buttons() {
		if !button.Rect.Empty() {
			button.Rect = button.Rect.Add(down)
		}
	}
	for index := range t.cards {
		t.cards[index].rect = t.cards[index].rect.Add(down)
	}
	for index := range t.labels {
		t.labels[index].at = t.labels[index].at.Add(down)
	}
	for index := range t.quiet {
		t.quiet[index].at = t.quiet[index].at.Add(down)
	}
	for index := range t.pieceCards {
		t.pieceCards[index].rect = t.pieceCards[index].rect.Add(down)
	}
	for index := range t.pieceHeadings {
		t.pieceHeadings[index].at = t.pieceHeadings[index].at.Add(down)
	}
	if !t.field.Empty() {
		t.field = t.field.Add(down)
	}
	t.heading, t.fieldHeading = t.heading.Add(down), t.fieldHeading.Add(down)
}

// layoutPatternSize places the buttons that make a pattern wider, narrower,
// taller and shorter, and says its size between them.
func (s *State) layoutPatternSize(lines *flow, sprite art.Sprite) {
	strip := &s.strip
	// Each count stays between its own two buttons where the line breaks.
	lines.keep(sizeWidth)
	strip.acrossLess.Rect = lines.next(stepWidth, ui.ButtonH)
	strip.label(strconv.Itoa(sprite.Across)+" across", lines.next(countWidth, ui.ButtonH))
	strip.acrossMore.Rect = lines.next(stepWidth, ui.ButtonH)
	lines.x += ui.Gap
	lines.keep(sizeWidth)
	strip.downLess.Rect = lines.next(stepWidth, ui.ButtonH)
	strip.label(strconv.Itoa(sprite.Down())+" down", lines.next(countWidth, ui.ButtonH))
	strip.downMore.Rect = lines.next(stepWidth, ui.ButtonH)
	strip.acrossLess.Disabled, strip.acrossMore.Disabled = sprite.Across <= 1, sprite.Across >= art.MaxPattern
	strip.downLess.Disabled, strip.downMore.Disabled = sprite.Down() <= 1, sprite.Down() >= art.MaxPattern
}

// layoutCards places a card for each tile of a sprite that is not a
// pattern, whose tiles are on the canvas already: for tiles picked at
// random, with how often each is picked. A sprite of one tile has cards
// only when it carries others, as one made before its arrangement stayed
// can: it is then offered Take the others away, and told which they are.
func (s *State) layoutCards(lines *flow, sprite art.Sprite, docs frame.Docs) {
	strip := &s.strip
	random := sprite.Arrange == art.ArrangeRandom
	if sprite.Arrange == art.ArrangePattern || (!random && len(sprite.More) == 0) {
		return
	}
	height := cardThumb
	if random {
		height += ui.Half + weightRow
	}
	for index := range sprite.Tiles() {
		card := tileCard{rect: lines.next(cardWidth, height), less: nil, more: nil}
		if random {
			number := strconv.Itoa(index + 1)
			row := image.Rect(card.rect.Min.X, card.rect.Max.Y-weightRow, card.rect.Max.X, card.rect.Max.Y)
			card.less, card.more = ui.NewQuietButton("weight-less-"+number, "−"), ui.NewQuietButton("weight-more-"+number, "+")
			card.less.Rect = image.Rect(row.Min.X, row.Min.Y, row.Min.X+weightStep, row.Max.Y)
			card.more.Rect = image.Rect(row.Max.X-weightStep, row.Min.Y, row.Max.X, row.Max.Y)
			card.less.Disabled, card.more.Disabled = sprite.Weights[index] <= 1, sprite.Weights[index] >= art.MaxWeight
		}
		strip.cards = append(strip.cards, card)
	}
	if !random {
		strip.takeAway.Rect = lines.next(takeAwayW, ui.ButtonH)
		lines.newline()
		words := lines.next(lines.right-lines.left, ui.LineHeight)
		strip.quiet = append(strip.quiet, stripLabel{text: s.carried(docs, sprite), at: words.Min})
	}
	lines.newline()
}

// carried says which tiles a sprite of one tile carries beside the one it
// shows.
func (s *State) carried(docs frame.Docs, sprite art.Sprite) string {
	return "It also carries " + strings.Join(s.tileNames(docs, sprite.More), ", ") + ", which no cell of a map shows."
}

// layoutField places the small field that shows how a pattern's tiles, or
// tiles picked at random, fall on a map. Beside the field of tiles picked
// at random are the number of their arrangement and Shuffle, which gives
// them the next.
func (s *State) layoutField(lines *flow, sprite art.Sprite) {
	if sprite.Arrange == art.ArrangeOne {
		return
	}
	strip := &s.strip
	strip.fieldHeading = image.Pt(lines.left, lines.y)
	lines.y += ui.LineHeight
	room := lines.right - lines.left
	if sprite.Arrange == art.ArrangeRandom {
		room -= ui.Inset + numberWidth
	}
	cells := min(fieldMost, max(room/fieldCell, 1))
	strip.field = image.Rect(lines.left, lines.y, lines.left+cells*fieldCell, lines.y+fieldRows*fieldCell)
	if sprite.Arrange == art.ArrangeRandom {
		beside := image.Pt(strip.field.Max.X+ui.Inset, lines.y)
		strip.label("Arrangement "+strconv.Itoa(sprite.Shuffle),
			image.Rectangle{Min: beside, Max: beside.Add(image.Pt(numberWidth, ui.LineHeight))})
		under := beside.Add(image.Pt(0, ui.LineHeight))
		strip.shuffle.Rect = image.Rectangle{Min: under, Max: under.Add(image.Pt(shuffleW, ui.ButtonH))}
	}
	lines.tall = fieldRows * fieldCell
}

// updateStrip handles the strip: Make it… on a sprite of one tile, a
// pattern's size, a card pressed to take its tile in hand, and the buttons
// of tiles picked at random.
func (s *State) updateStrip(input *ui.Input, ctx *frame.Context) {
	strip := &s.strip
	sprite, ok := s.spriteNow(ctx.Docs)
	if !ok || !strip.laid || !sprite.Equal(strip.shown) {
		// The sprite changed since the strip was laid out: its controls
		// are for the sprite as it was, and wait for the next frame.
		return
	}
	if strip.toGround.Update(input) {
		s.groundFromWall(ctx, sprite)

		return
	}
	if sprite.Pieced() {
		s.updatePieces(input, ctx, sprite)
		s.updateFrames(input, ctx, sprite)

		return
	}
	s.updatePatternSize(input, ctx, sprite)
	switch {
	case strip.makeIt.Update(input):
		s.openMakeIt()
	case strip.takeAway.Update(input):
		s.takeOthersAway(ctx, sprite)
	case strip.add.Update(input):
		s.addTile(ctx, sprite)
	case strip.remove.Update(input):
		s.removeTile(ctx, sprite)
	case strip.shuffle.Update(input):
		s.reshuffle(ctx, sprite)
	}
	s.updateCards(input, ctx, sprite)
	s.updateFrames(input, ctx, sprite)
}

// openMakeIt lists the other four under Make it…, or over it where the
// window ends too soon under it.
func (s *State) openMakeIt() {
	strip := &s.strip
	window := frame.AboveStatus(s.size)
	strip.menu.Items = makeItems()
	strip.menu.Width = min(ui.MenuWidth(strip.menu.Items, s.theme), window.Dx()-ui.Half*ui.Inset)
	strip.menu.Open(strip.makeIt.Rect, window)
}

// updateMakeIt handles the open Make it… menu, which takes all input.
func (s *State) updateMakeIt(input *ui.Input, ctx *frame.Context) {
	chosen := s.strip.menu.Update(input)
	input.ClearAll()
	arrange, made := strings.CutPrefix(chosen, makePrefix)
	sprite, held := s.spriteNow(ctx.Docs)
	if !made || !held {
		return
	}
	s.grow(ctx, sprite, art.Arrangement(arrange))
}

// updatePatternSize handles the buttons that size a pattern.
func (s *State) updatePatternSize(input *ui.Input, ctx *frame.Context, sprite art.Sprite) {
	strip := &s.strip
	switch {
	case strip.acrossLess.Update(input):
		s.resizePattern(ctx, sprite, -1, 0)
	case strip.acrossMore.Update(input):
		s.resizePattern(ctx, sprite, 1, 0)
	case strip.downLess.Update(input):
		s.resizePattern(ctx, sprite, 0, -1)
	case strip.downMore.Update(input):
		s.resizePattern(ctx, sprite, 0, 1)
	}
}

// updateCards handles the tiles' cards: how often a tile is picked, and a
// press that takes a tile in hand.
func (s *State) updateCards(input *ui.Input, ctx *frame.Context, sprite art.Sprite) {
	for index, card := range s.strip.cards {
		switch {
		case card.less != nil && card.less.Update(input):
			s.weigh(ctx, sprite, index, -1)
		case card.more != nil && card.more.Update(input):
			s.weigh(ctx, sprite, index, 1)
		case input.Pressed && input.Cursor.In(card.rect):
			s.current = index
		}
	}
}

// plan is a sprite's tiles as they are to be, and what it takes to get
// there: tiles to make first, whose places in tiles are zero until they are
// made, with the data each starts with, and tiles to delete once the sprite
// no longer holds them.
type plan struct {
	tiles []ids.ULID
	// moves is how each tile moves, one for each of tiles, and apart
	// whether cells keep their own time (increment 90). A frame to be made
	// has no drawing until it is: its data comes after the new tiles' in
	// fresh, in the tiles' order.
	moves   []art.Motion
	apart   bool
	fresh   []json.RawMessage
	gone    []ids.ULID
	arrange art.Arrangement
	across  int
	weights []int
	shuffle int
	// pieces says what each tile after the first joins, for a wall's
	// pieces.
	pieces []int
	// says is the step's sentence, and inHand, when not negative, the tile
	// to take in hand once it is done; frames, when given, is the frame of
	// each tile to take in hand then, and sequences the sequence of each.
	says      string
	inHand    int
	frames    []int
	sequences []int
}

// planFrom is a plan that keeps the sprite as it is, to change from.
func planFrom(sprite art.Sprite) plan {
	tiles := sprite.Tiles()
	moves := make([]art.Motion, len(tiles))
	for index, motion := range art.CloneMoves(sprite.Moves) {
		if index < len(moves) {
			moves[index] = motion
		}
	}

	return plan{
		tiles: tiles, moves: moves, apart: sprite.Apart, fresh: nil, gone: nil, arrange: sprite.Arrange,
		across: sprite.Across, weights: slices.Clone(sprite.Weights), shuffle: sprite.Shuffle,
		pieces: slices.Clone(sprite.Pieces), says: "", inHand: -1, frames: nil, sequences: nil,
	}
}

// add adds a tile to be made, from its data: one that does not move.
func (p *plan) add(data json.RawMessage) {
	p.tiles, p.fresh = append(p.tiles, ids.ULID{}), append(p.fresh, data)
	p.moves = append(p.moves, art.Motion{Ticks: 0, Next: nil, Then: nil, More: nil})
}

// drop takes a tile away, with the frames after it, all to be deleted.
func (p *plan) drop(index int) {
	p.gone = append(p.gone, p.tiles[index])
	for _, frame := range p.moves[index].After() {
		p.gone = append(p.gone, frame.Tile)
	}
	p.tiles, p.moves = slices.Delete(p.tiles, index, index+1), slices.Delete(p.moves, index, index+1)
}

// sent is how the tiles move as the sprite saves it: nothing when none
// does.
func (p *plan) sent() []art.Motion {
	if !slices.ContainsFunc(p.moves, art.Motion.Moves) {
		return nil
	}

	return p.moves
}

// unmade is the next drawing still to be made, a tile or a frame after
// one, and whether it is a frame; nil when all are made.
func (p *plan) unmade() (*ids.ULID, bool) {
	if slot := slices.IndexFunc(p.tiles, ids.ULID.IsZero); slot >= 0 {
		return &p.tiles[slot], false
	}
	for _, motion := range p.moves {
		for index := range motion.Next {
			if motion.Next[index].Tile.IsZero() {
				return &motion.Next[index].Tile, true
			}
		}
		for _, sequence := range motion.More {
			for index := range sequence.Frames {
				if sequence.Frames[index].Tile.IsZero() {
					return &sequence.Frames[index].Tile, true
				}
			}
		}
	}

	return nil, false
}

// grow makes a sprite of one tile one of the other four, the one way a
// sprite's arrangement changes, and only once (increment 89): nothing is
// lost by it, since its tile becomes the first of a pattern, the first of
// those picked at random, or the piece Alone, and undo takes it back. A
// wall's pieces are for walls and a ground's for grounds, so either is
// refused while something of another kind shows the sprite.
func (s *State) grow(ctx *frame.Context, sprite art.Sprite, chosen art.Arrangement) {
	if sprite.Arrange != art.ArrangeOne || chosen == art.ArrangeOne {
		return
	}
	refusal := s.misfit(ctx.Docs, chosen)
	next := planFrom(sprite)
	if refusal == "" {
		next, refusal = s.arranged(ctx.Docs, sprite, chosen)
	}
	if refusal != "" {
		ctx.Frame.Refuse(refusal)

		return
	}
	s.rearrange(ctx, next)
}

// arranged plans a sprite of one tile arranged as chosen, or says why it
// cannot be. The tiles it carries beside the one it shows, if it was made
// before its arrangement stayed, join a pattern as its one row or are
// picked at random with it; pieces start from one tile alone.
func (s *State) arranged(docs frame.Docs, sprite art.Sprite, chosen art.Arrangement) (plan, string) {
	next := planFrom(sprite)
	next.arrange, next.across, next.weights, next.pieces = chosen, 0, nil, nil
	count, name := len(next.tiles), s.spriteName(docs)
	switch chosen {
	case art.ArrangePieces:
		return s.asWallPieces(docs, sprite, next)
	case art.ArrangeGroundPieces:
		return s.asGroundPieces(docs, sprite, next)
	case art.ArrangePattern:
		if count > art.MaxPattern {
			return next, fmt.Sprintf("A pattern is at most %d tiles across: take the others away first", art.MaxPattern)
		}
		next.across = count
		next.says = fmt.Sprintf("Made %s a pattern of %d × 1 tiles", name, count)
	case art.ArrangeRandom:
		if count > MaxRandom {
			return next, fmt.Sprintf("At most %d tiles can be picked at random: take the others away first", MaxRandom)
		}
		next.weights = slices.Repeat([]int{1}, count)
		next.says = "Made " + name + " pick one of its " + tilesCounted(count) + " at random for each cell"
	case art.ArrangeOne:
	}

	return next, ""
}

// asWallPieces plans a sprite of one tile becoming a wall's pieces: its
// tile becomes the piece that joins nothing.
func (s *State) asWallPieces(docs frame.Docs, sprite art.Sprite, next plan) (plan, string) {
	if len(next.tiles) > 1 {
		return next, "A wall's pieces start from one tile, the piece that joins nothing: take the others away first"
	}
	pieced, ok := s.asPieces(docs, sprite, next)
	if !ok {
		return next, "The sprite's tile has not arrived yet"
	}
	pieced.says = "Made " + s.spriteName(docs) +
		" a wall's pieces: its tile is Alone, with the other three of the four to draw"

	return pieced, ""
}

// takeOthersAway deletes the tiles a sprite of one tile carries beside the
// one it shows; undo brings them back.
func (s *State) takeOthersAway(ctx *frame.Context, sprite art.Sprite) {
	if sprite.Arrange != art.ArrangeOne || len(sprite.More) == 0 {
		return
	}
	next := planFrom(sprite)
	for len(next.tiles) > 1 {
		next.drop(1)
	}
	next.inHand = 0
	next.says = "Took " + strings.Join(s.tileNames(ctx.Docs, sprite.More), ", ") + " away from " +
		s.spriteName(ctx.Docs) + ", which no cell showed"
	s.rearrange(ctx, next)
}

// tilesCounted counts tiles in words.
func tilesCounted(count int) string {
	if count == 1 {
		return "1 tile"
	}

	return strconv.Itoa(count) + " tiles"
}

// resizePattern makes a pattern a column or a row larger or smaller. New
// tiles start as copies of the first; tiles taken away are deleted, which
// undo brings back.
func (s *State) resizePattern(ctx *frame.Context, sprite art.Sprite, wider, taller int) {
	across, down := sprite.Across+wider, sprite.Down()+taller
	if sprite.Arrange != art.ArrangePattern || across < 1 || down < 1 || across > art.MaxPattern ||
		down > art.MaxPattern {
		return
	}
	first, ok := s.tileData(ctx.Docs, sprite.Tile)
	if !ok {
		return
	}
	next := resized(sprite, across, down, first)
	next.says = fmt.Sprintf("Made %s a pattern of %d × %d tiles", s.spriteName(ctx.Docs), across, down)
	switch {
	case len(next.fresh) == 1:
		next.says += ". The new tile starts as a copy of the first."
	case len(next.fresh) > 1:
		next.says += fmt.Sprintf(". The %d new tiles start as copies of the first.", len(next.fresh))
	case len(next.gone) > 0:
		next.says += ", taking away " + strings.Join(s.tileNames(ctx.Docs, next.gone), ", ")
	}
	s.rearrange(ctx, next)
}

// resized is the plan for a pattern of another size: the tiles that stay
// in their places, a new tile, started from the first tile's data, wherever
// the grid has grown, and the tiles left outside it to delete.
func resized(sprite art.Sprite, across, down int, first json.RawMessage) plan {
	before, next := planFrom(sprite), planFrom(sprite)
	next.across, next.tiles, next.moves = across, make([]ids.ULID, 0, across*down), make([]art.Motion, 0, across*down)
	kept := map[ids.ULID]bool{}
	for row := range down {
		for col := range across {
			if col < sprite.Across && row < sprite.Down() {
				// A tile that stays keeps its frames.
				place := row*sprite.Across + col
				next.tiles, kept[before.tiles[place]] = append(next.tiles, before.tiles[place]), true
				next.moves = append(next.moves, before.moves[place])

				continue
			}
			next.add(first)
		}
	}
	for place, tile := range before.tiles {
		if kept[tile] {
			continue
		}
		next.gone = append(next.gone, tile)
		for _, frame := range before.moves[place].After() {
			next.gone = append(next.gone, frame.Tile)
		}
	}

	return next
}

// addTile adds a tile to those picked at random, a copy of the tile in
// hand with its frames. It is as likely as a tile picked once, and is
// taken in hand.
func (s *State) addTile(ctx *frame.Context, sprite art.Sprite) {
	if sprite.Arrange != art.ArrangeRandom || 1+len(sprite.More) >= MaxRandom {
		return
	}
	index := min(s.current, len(sprite.More))
	frames := sprite.Frames(index)
	if len(sprite.Held())+len(frames) > art.MaxTiles {
		ctx.Frame.Refuse(tooManyDrawings())

		return
	}
	next := planFrom(sprite)
	// The copy moves as the tile does, through the same sequences, each
	// frame a drawing of its own still to be made.
	copied := next.moves[index].Clone()
	for _, each := range frames {
		data, found := s.tileData(ctx.Docs, each.Tile)
		if !found {
			return
		}
		next.fresh = append(next.fresh, data)
	}
	for place := range copied.Next {
		copied.Next[place].Tile = ids.ULID{}
	}
	for _, sequence := range copied.More {
		for place := range sequence.Frames {
			sequence.Frames[place].Tile = ids.ULID{}
		}
	}
	next.tiles, next.moves = append(next.tiles, ids.ULID{}), append(next.moves, copied)
	next.weights, next.inHand = append(next.weights, 1), len(next.tiles)-1
	next.says = "Added a copy of " + s.tileNames(ctx.Docs, []ids.ULID{sprite.Tiles()[index]})[0] + " to " +
		s.spriteName(ctx.Docs)
	if len(frames) > 1 {
		next.says += ", with its " + strconv.Itoa(len(frames)) + " frames"
	}
	s.rearrange(ctx, next)
}

// tooManyDrawings says why a sprite cannot be given another drawing.
func tooManyDrawings() string {
	return fmt.Sprintf("A sprite holds at most %d drawings, counting every frame of every tile", art.MaxTiles)
}

// removeTile takes the tile in hand away from those picked at random, and
// deletes it with its frames; undo brings it back. The last tile stays.
func (s *State) removeTile(ctx *frame.Context, sprite art.Sprite) {
	if sprite.Arrange != art.ArrangeRandom || len(sprite.More) == 0 {
		return
	}
	next := planFrom(sprite)
	index := min(s.current, len(next.tiles)-1)
	next.says = "Took " + s.tileNames(ctx.Docs, next.tiles[index:index+1])[0] + " away from " + s.spriteName(ctx.Docs)
	next.drop(index)
	next.weights = slices.Delete(next.weights, index, index+1)
	next.inHand = min(index, len(next.tiles)-1)
	s.rearrange(ctx, next)
}

// weigh makes a tile picked at random more or less likely.
func (s *State) weigh(ctx *frame.Context, sprite art.Sprite, index, change int) {
	if sprite.Arrange != art.ArrangeRandom || index >= len(sprite.Weights) {
		return
	}
	weight := sprite.Weights[index] + change
	if weight < 1 || weight > art.MaxWeight {
		return
	}
	next := planFrom(sprite)
	next.weights[index] = weight
	total := 0
	for _, each := range next.weights {
		total += each
	}
	next.says = fmt.Sprintf("%s of %s is now picked %d times in %d",
		s.tileNames(ctx.Docs, []ids.ULID{next.tiles[index]})[0], s.spriteName(ctx.Docs), weight, total)
	s.rearrange(ctx, next)
}

// reshuffle gives tiles picked at random their next arrangement: every
// cell of every map that uses the sprite picks afresh, all together.
func (s *State) reshuffle(ctx *frame.Context, sprite art.Sprite) {
	if sprite.Arrange != art.ArrangeRandom {
		return
	}
	next := planFrom(sprite)
	next.shuffle++
	next.says = fmt.Sprintf("Shuffled %s: arrangement %d. Every map that uses it changes together.",
		s.spriteName(ctx.Docs), next.shuffle)
	s.rearrange(ctx, next)
}

// tileData returns a tile's saved data, to copy it.
func (s *State) tileData(docs frame.Docs, tileID ids.ULID) (json.RawMessage, bool) {
	var data json.RawMessage
	docs.View(tileID, func(document client.Document) {
		if tileDoc, isTile := document.Model.(*artplugin.TileDocument); isTile {
			if encoded, err := tileDoc.Tile.Encode(); err == nil {
				data = encoded
			}
		}
	})

	return data, data != nil
}

// tileNames names tiles as the project knows them, "Tile 2", or by their
// place among those given when it does not.
func (s *State) tileNames(docs frame.Docs, tiles []ids.ULID) []string {
	names := make([]string, 0, len(tiles))
	docs.View(project.IndexID(), func(document client.Document) {
		if index, ok := document.Model.(*project.Index); ok {
			for place, tile := range tiles {
				names = append(names, index.Name(tile, "tile "+strconv.Itoa(place+1)))
			}
		}
	})

	return names
}

// freshName is the first of "Tile 1", "Tile 2" and so on that none of the
// sprite's drawings has, or for a frame after a tile's first the first of
// "Frame 2", "Frame 3" and so on; a drawing's name need only be unique
// within its sprite.
func freshName(taken []string, isFrame bool) string {
	word, first := "Tile ", 1
	if isFrame {
		word, first = "Frame ", ui.Half
	}
	for number := first; ; number++ {
		if name := word + strconv.Itoa(number); !slices.Contains(taken, name) {
			return name
		}
	}
}

// rearrange carries out a plan as one step of undo: it makes the tiles to
// be made, sets the sprite's tiles and how they are arranged, and deletes
// the tiles taken away.
func (s *State) rearrange(ctx *frame.Context, next plan) {
	s.stroke.count++
	s.play.on = false
	sprite, _ := s.spriteNow(ctx.Docs)
	s.makeNext(ctx, next, s.gesture(), s.tileNames(ctx.Docs, sprite.Held()), nil)
}

// makeNext makes the next drawing still to be made, a tile or a frame, and
// then the rest; with none left, it sets the sprite's tiles. taken is the
// names in use, and made the drawings made so far, deleted again should
// the sprite refuse them.
func (s *State) makeNext(ctx *frame.Context, next plan, gesture string, taken []string, made []ids.ULID) {
	slot, isFrame := next.unmade()
	if slot == nil {
		s.arrangeNow(ctx, next, gesture, made)

		return
	}
	name := freshName(taken, isFrame)
	args := project.DocumentArgs{
		ID: ids.ULID{}, Format: art.TileFormatName, Name: name, Version: 0, Revision: 0, Scope: s.sprite, Folder: "",
		Tags: nil, Kind: "", Data: next.fresh[len(made)], Layout: nil, Changed: time.Time{},
	}
	create := sent{document: project.IndexID(), edit: project.CreateEdit, gesture: gesture, says: next.says}
	s.commandAsking(ctx, create, args, func(result protocol.Result) {
		*slot = result.Created
		s.makeNext(ctx, next, gesture, append(taken, name), append(made, result.Created))
	}, func() { s.deleteTiles(ctx, made, gesture) })
}

// arrangeNow sets the sprite's tiles and how they are arranged, then
// deletes the tiles taken away; refused, it deletes the tiles just made.
func (s *State) arrangeNow(ctx *frame.Context, next plan, gesture string, made []ids.ULID) {
	args := artplugin.ArrangeArgs{
		Tiles: next.tiles, Arrange: next.arrange, Across: next.across, Weights: next.weights, Shuffle: next.shuffle,
		Pieces: next.pieces, Moves: next.sent(), Apart: next.apart,
	}
	arrange := sent{document: s.sprite, edit: artplugin.ArrangeEdit, gesture: gesture, says: next.says}
	s.commandAsking(ctx, arrange, args, func(protocol.Result) {
		if next.inHand >= 0 {
			s.current = next.inHand
		}
		for index, inHand := range next.sequences {
			if index < len(next.tiles) {
				s.inSeq[next.tiles[index]] = inHand
			}
		}
		for index, inHand := range next.frames {
			if index < len(next.tiles) {
				s.inFrame[next.tiles[index]] = inHand
			}
		}
		s.deleteTiles(ctx, next.gone, gesture)
	}, func() { s.deleteTiles(ctx, made, gesture) })
}

// deleteTiles deletes tiles the sprite no longer holds, in a gesture.
func (s *State) deleteTiles(ctx *frame.Context, tiles []ids.ULID, gesture string) {
	for _, tile := range tiles {
		args := project.DocumentArgs{
			ID: tile, Format: "", Name: "", Version: 0, Revision: 0, Scope: ids.ULID{}, Folder: "", Tags: nil,
			Kind: "", Data: nil, Layout: nil, Changed: time.Time{},
		}
		s.command(ctx, project.IndexID(), project.DeleteEdit, gesture, args, nil)
	}
}

// drawStrip draws the strip: what the sprite is, the controls of its
// arrangement, a pattern's size or the cards of the tiles, and the field.
func (s *State) drawStrip(screen *ebiten.Image, _ frame.Docs) {
	strip := &s.strip
	// The strip is drawn for the sprite it was laid out for, not the
	// window's copy read again, which an edit may have changed since.
	sprite := strip.shown
	if strip.area.Empty() || !strip.laid {
		return
	}
	ui.FillRect(screen, strip.area, ui.ColorPage())
	ui.Divider(screen, strip.area.Min, image.Pt(strip.area.Max.X, strip.area.Min.Y))
	s.theme.DrawSection(screen, strip.what, strip.heading.X, strip.heading.Y)
	for _, words := range strip.quiet {
		s.theme.DrawText(screen, words.text, words.at.X, words.at.Y, ui.ColorMuted())
	}
	for _, button := range []*ui.Button{
		strip.makeIt, strip.takeAway, strip.toGround, strip.acrossLess, strip.acrossMore, strip.downLess,
		strip.downMore, strip.add, strip.remove, strip.shuffle,
	} {
		if !button.Rect.Empty() {
			button.Draw(screen, s.theme)
		}
	}
	for _, label := range strip.labels {
		s.theme.DrawText(screen, label.text, label.at.X, label.at.Y, ui.ColorInk())
	}
	if sprite.Pieced() {
		s.drawPieceCards(screen, sprite)

		return
	}
	s.drawCards(screen, sprite)
	if strip.field.Empty() {
		return
	}
	s.theme.Heading(screen, "AS A FIELD", strip.fieldHeading.X, strip.fieldHeading.Y)
	for row := range fieldRows {
		for col := range strip.field.Dx() / fieldCell {
			corner := strip.field.Min.Add(image.Pt(col*fieldCell, row*fieldCell))
			s.drawThumb(screen, s.showsIn(sprite, sprite.TileAt(col, row), image.Pt(col, row)), image.Rectangle{
				Min: corner, Max: corner.Add(image.Pt(fieldCell, fieldCell)),
			})
		}
	}
	ui.StrokeRect(screen, strip.field, ui.Hairline, ui.ColorRule())
}

// drawCards draws each tile's card: its picture, ringed when it is the
// tile in hand, and for a tile picked at random how often it is picked.
func (s *State) drawCards(screen *ebiten.Image, sprite art.Sprite) {
	tiles := sprite.Tiles()
	for index, card := range s.strip.cards {
		if index >= len(tiles) {
			break
		}
		left := card.rect.Min.X + (card.rect.Dx()-cardThumb)/ui.Half
		thumb := image.Rect(left, card.rect.Min.Y, left+cardThumb, card.rect.Min.Y+cardThumb)
		s.drawThumb(screen, s.showing(sprite, tiles[index]), thumb)
		if index == s.current {
			ui.StrokeRect(screen, thumb.Inset(-ringWidth), ringWidth, ui.ColorSelect())
		} else {
			ui.StrokeRect(screen, thumb, ui.Hairline, ui.ColorRule())
		}
		if card.less == nil || index >= len(sprite.Weights) {
			continue
		}
		card.less.Draw(screen, s.theme)
		card.more.Draw(screen, s.theme)
		weight := strconv.Itoa(sprite.Weights[index])
		s.theme.DrawText(screen, weight, card.rect.Min.X+(card.rect.Dx()-s.theme.TextWidth(weight))/ui.Half,
			card.less.Rect.Min.Y+(card.less.Rect.Dy()-ui.TextSize)/ui.Half-1, ui.ColorInk())
	}
}

// drawThumb draws a tile's picture small, to fill a rectangle, over the
// field's white.
func (s *State) drawThumb(screen *ebiten.Image, tileID ids.ULID, rect image.Rectangle) {
	ui.FillRect(screen, rect, ui.ColorField())
	shown, made := s.shots[tileID]
	if !made || shown.Image() == nil || shown.Size() == 0 {
		return
	}
	var place ebiten.DrawImageOptions
	scale := float64(rect.Dx()) / float64(shown.Size())
	place.GeoM.Scale(scale, scale)
	place.GeoM.Translate(float64(rect.Min.X), float64(rect.Min.Y))
	if scale*pen.Scale() < 1 {
		place.Filter = ebiten.FilterLinear
	}
	pen.DrawImage(screen, shown.Image(), &place)
}
