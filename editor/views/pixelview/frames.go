package pixelview

import (
	"encoding/json"
	"fmt"
	"image"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// A sprite's tiles can move (increment 90). Each tile has frames of its
// own, and under the strip's first row, which says what the sprite is and
// holds its tiles, a second row holds the frames of the tile in hand: a
// card for each, with how long it shows under it, and the one in hand is
// the one on the canvas. A tile of one frame, as every tile starts, has
// only the row's first line, with + Frame. Play turns the frames on the
// canvas and on the strip's small maps at their real lengths; Frame before,
// by Grid, shows the frame before the one in hand faintly over it.
//
// A tile's frames are in sequences (increment 91). + Sequence gives the
// tile in hand another, a copy of the frame in hand; each is named by a
// letter, and the row holds the frames of the one in hand. Under the cards
// a number for each of the tile's sequences says how often it comes next
// when the one in hand ends.

// frameState names a frame to input scripts: "frame:<number>" is its card,
// and "state:frame:<number>" the frame in hand.
const frameState = "frame"

// Sizes of the frames row, in screen pixels.
const (
	frameCardW   = 78
	lengthRow    = weightRow
	lengthStep   = weightStep
	playW        = 60
	frameAddW    = 80
	frameRemoveW = 74
	everyTileW   = 164
	everyPieceW  = 174
	togetherW    = 84
	ownTimeW     = 124
	// A sequence's letter at the row's head, + Sequence, and Remove when it
	// takes a sequence away; nextNumberW is the room for a number between
	// the buttons that change it.
	sequenceW       = 30
	sequenceAddW    = 96
	removeSequenceW = 128
	nextNumberW     = 16
	nextNameGap     = 5
	beforeWidth     = 124
	// pickMost is how far across and down a pattern's small copy runs at
	// most, and pickCell how large each of its tiles is at most.
	pickMost = 96
	pickCell = 24
	pickGap  = 2
	// onionShown is how strongly the frame before is drawn over the one in
	// hand.
	onionShown = 0.35
)

// frameCard is one frame in the row: its picture, and the buttons that
// make it show for less and for longer.
type frameCard struct {
	rect       image.Rectangle
	less, more *ui.Button
}

// framesRow is the frames row's controls, as last laid out.
type framesRow struct {
	// rule is where the hairline between the two rows is drawn from, and
	// width how far it runs.
	rule  image.Point
	width int
	// heading is the row's first words, at headingAt, and said the quieter
	// ones after them: how many frames, and how long a turn of them lasts.
	heading   string
	headingAt image.Point
	said      stripLabel
	// play turns the frames; add adds a copy of the frame in hand and
	// remove takes it away; every adds a frame to every tile.
	play, add, remove, every *ui.Button
	cards                    []frameCard
	lengths                  []stripLabel
	// ends is the heading and the words that say what comes after the last
	// frame; keeps heads the two buttons that say how the cells of a map
	// keep time.
	ends, keeps     []stripLabel
	together, apart *ui.Button
	// picks is a pattern's small copy, a square for each of its tiles,
	// where a press takes that tile in hand without painting on it.
	picks []image.Rectangle
	// index is the tile whose frames the row shows, and frames those
	// frames, as last laid out: the frames of the tile's sequence in hand,
	// which is sequence of count.
	index  int
	frames []art.Frame
	// sequences is a button for each of the tile's sequences, when it has
	// more than one; another adds one; nexts is how often each comes next
	// when the one in hand ends.
	sequence, count int
	sequences       []*ui.Button
	another         *ui.Button
	nexts           []nextStep
}

func newFramesRow() framesRow {
	return framesRow{
		rule: image.Pt(0, 0), width: 0, heading: "", headingAt: image.Pt(0, 0),
		said: stripLabel{text: "", at: image.Pt(0, 0)},
		play: ui.NewButton("frames-play", "Play"), add: ui.NewButton("frame-add", "+ Frame"),
		remove: ui.NewQuietButton("frame-remove", "Remove"),
		every:  ui.NewQuietButton("frame-every", "+ Frame in every tile"),
		cards:  nil, lengths: nil, ends: nil, keeps: nil,
		together: ui.NewButton("time-together", "Together"), apart: ui.NewButton("time-apart", "Each on its own"),
		picks: nil, index: 0, frames: nil, sequence: 0, count: 1, sequences: nil,
		another: ui.NewQuietButton("sequence-add", "+ Sequence"), nexts: nil,
	}
}

// buttons lists the row's buttons, for input scripts.
func (r *framesRow) buttons() []*ui.Button {
	listed := make([]*ui.Button, 0, len(r.cards)*ui.Half+ui.Half*ui.Half+ui.Half)
	listed = append(listed, r.play, r.add, r.remove, r.every, r.together, r.apart, r.another)
	listed = append(listed, r.sequences...)
	for _, card := range r.cards {
		listed = append(listed, card.less, card.more)
	}
	for _, next := range r.nexts {
		listed = append(listed, next.less, next.more)
	}

	return listed
}

// clear takes every control off the row, before it is laid out again.
func (r *framesRow) clear() {
	for _, button := range r.buttons() {
		button.Rect = ui.Zero()
	}
	r.cards, r.lengths, r.ends, r.keeps, r.heading, r.width, r.frames = nil, nil, nil, nil, "", 0, nil
	r.said.text, r.picks, r.sequences, r.nexts, r.sequence, r.count = "", nil, nil, nil, 0, 1
}

// shift moves everything laid out from the top of nothing down to the
// strip's own top.
func (r *framesRow) shift(top int) {
	down := image.Pt(0, top)
	for _, button := range r.buttons() {
		if !button.Rect.Empty() {
			button.Rect = button.Rect.Add(down)
		}
	}
	for index := range r.cards {
		r.cards[index].rect = r.cards[index].rect.Add(down)
	}
	for index := range r.picks {
		r.picks[index] = r.picks[index].Add(down)
	}
	for _, labels := range [][]stripLabel{r.lengths, r.ends, r.keeps} {
		for index := range labels {
			labels[index].at = labels[index].at.Add(down)
		}
	}
	for index := range r.nexts {
		r.nexts[index].name.at, r.nexts[index].often.at = r.nexts[index].name.at.Add(down), r.nexts[index].often.at.Add(down)
	}
	r.rule, r.headingAt, r.said.at = r.rule.Add(down), r.headingAt.Add(down), r.said.at.Add(down)
}

// locate finds a frame's card, "frame:<number>", or a tile of a pattern's
// small copy, "pick:<number>", each counted from one.
func (r *framesRow) locate(kind, value string) (image.Point, bool) {
	number, err := strconv.Atoi(value)
	switch {
	case err != nil || number < 1:
	case kind == frameState && number <= len(r.cards):
		card := r.cards[number-1].rect

		return image.Pt(card.Min.X+card.Dx()/ui.Half, card.Min.Y+cardThumb/ui.Half), true
	case kind == pickState && number <= len(r.picks):
		return ui.Center(r.picks[number-1]), true
	}

	return image.Pt(0, 0), false
}

// pickState names a tile of a pattern's small copy to input scripts.
const pickState = "pick"

// playing is whether the frames are being played, and the tick they are
// at, counted from when Play was pressed.
type playing struct {
	on    bool
	clock uint64
}

// stopPlay stops the frames at a press on the canvas, and takes the press:
// it paints nothing, since what is painted on is the frame in hand, which
// is not the one that was showing.
func (s *State) stopPlay(input *ui.Input) {
	if s.play.on && input.Pressed && input.Cursor.In(s.canvas()) {
		s.play.on, input.Pressed, input.Down = false, false, false
	}
}

// framesOf is the frames of the sequence in hand of one of the sprite's
// tiles: those the frames row shows.
func (s *State) framesOf(sprite art.Sprite, index int) []art.Frame {
	sequences := sprite.Sequences(index)
	if len(sequences) == 0 {
		return nil
	}

	return sequences[s.sequenceOf(sprite, index)].Frames
}

// frameOf is which frame of one of the sprite's tiles is in hand, counted
// from zero in its sequence in hand: the first, until another is taken.
func (s *State) frameOf(sprite art.Sprite, index int) int {
	tiles := sprite.Tiles()
	if index < 0 || index >= len(tiles) {
		return 0
	}

	return max(min(s.inFrame[tiles[index]], len(s.framesOf(sprite, index))-1), 0)
}

// drawingOf is the drawing of the frame in hand of one of the sprite's
// tiles: what the canvas shows of that tile, and what is painted on.
func (s *State) drawingOf(sprite art.Sprite, index int) ids.ULID {
	frames := s.framesOf(sprite, index)
	if len(frames) == 0 {
		return sprite.Tile
	}

	return frames[s.frameOf(sprite, index)].Tile
}

// frameSaid says which frame of one of the sprite's tiles is in hand, to
// follow the tile's name: nothing for a tile that does not move, and the
// sequence too for a tile of more than one.
func (s *State) frameSaid(sprite art.Sprite, index int) string {
	motion := sprite.MotionOf(index)
	if !motion.Moves() {
		return ""
	}
	said := ", frame " + strconv.Itoa(s.frameOf(sprite, index)+1)
	if motion.Several() {
		said = ", sequence " + sequenceName(s.sequenceOf(sprite, index)) + said
	}

	return said
}

// handOf is the drawing of the frame in hand of one of the sprite's tiles,
// named by the tile itself.
func (s *State) handOf(sprite art.Sprite, tile ids.ULID) ids.ULID {
	index := slices.Index(sprite.Tiles(), tile)
	if index < 0 {
		return tile
	}

	return s.drawingOf(sprite, index)
}

// showing is the drawing that shows now for one of the sprite's tiles, named
// by the tile itself: its frame in hand, or while the frames play the one
// the clock gives.
func (s *State) showing(sprite art.Sprite, tile ids.ULID) ids.ULID {
	if s.play.on {
		return s.turns.Moved(sprite, tile, s.play.clock)
	}

	return s.handOf(sprite, tile)
}

// showsIn is showing for a cell of one of the strip's small maps: while the
// frames play, the cell keeps its own time when the sprite's cells do.
func (s *State) showsIn(sprite art.Sprite, tile ids.ULID, cell image.Point) ids.ULID {
	if s.play.on {
		return s.turns.Moved(sprite, tile, sprite.CellClock(s.play.clock, cell.X, cell.Y))
	}

	return s.handOf(sprite, tile)
}

// sheetClock is the tick the frames play at for a place on the canvas's
// sheet: a pattern's tiles each keep their own time there when the cells
// of a map do, and a tile shown alone keeps the clock's.
func (s *State) sheetClock(sprite art.Sprite, place image.Point) uint64 {
	if !s.several() {
		return s.play.clock
	}

	return sprite.CellClock(s.play.clock, place.X, place.Y)
}

// partsShown is a cell's pieces as they show now: each from the drawing
// its tile shows, in a cell of a small map when one is given.
func (s *State) partsShown(sprite art.Sprite, parts []art.PiecePart, cell *image.Point) []art.PiecePart {
	if !sprite.Moving() {
		return parts
	}
	shown := slices.Clone(parts)
	for index := range shown {
		if cell != nil {
			shown[index].Tile = s.showsIn(sprite, shown[index].Tile, *cell)

			continue
		}
		shown[index].Tile = s.showing(sprite, shown[index].Tile)
	}

	return shown
}

// before is the drawing of the frame before the one in hand of one of the
// sprite's tiles, which Frame before shows faintly over it, so that it
// shows on a tile painted all over too: the last frame of its sequence
// before the first. A sequence of one frame has none.
func (s *State) before(sprite art.Sprite, index int) (ids.ULID, bool) {
	frames := s.framesOf(sprite, index)
	if !s.onion.On || s.play.on || len(frames) < ui.Half {
		return ids.ULID{}, false
	}
	inHand := s.frameOf(sprite, index)

	return frames[(inHand+len(frames)-1)%len(frames)].Tile, true
}

// seconds says a length in ticks as seconds, "0.25 s".
func seconds(ticks int) string {
	return strconv.FormatFloat(float64(ticks)/art.TicksASecond, 'f', ui.Half, 64) + " s"
}

// stepped is the next length a frame can be given from one, longer or
// shorter: by a twentieth of a second up to a second, and by a quarter of
// a second beyond it, up to the longest a frame shows.
func stepped(ticks, change int) int {
	const fine, coarse = art.TicksASecond / 20, art.TicksASecond / 4
	switch {
	case change > 0 && ticks < art.TicksASecond:
		return (ticks/fine + 1) * fine
	case change > 0:
		return min((ticks/coarse+1)*coarse, art.MaxFrameTicks)
	case ticks > art.TicksASecond:
		return max((ticks-1)/coarse*coarse, art.TicksASecond)
	}

	return max((ticks-1)/fine*fine, fine)
}

// tileSaid names one of the sprite's tiles in a sentence: the sprite
// itself for a sprite of one tile, a piece by its name, and any other by
// its place, as "tile 2 of Grass".
func (s *State) tileSaid(docs frame.Docs, sprite art.Sprite, index int) string {
	name := s.spriteName(docs)
	switch {
	case sprite.Pieced():
		return pieceName(s.strip.piece) + " of " + name
	case len(sprite.More) == 0:
		return name
	}

	return "tile " + strconv.Itoa(index+1) + " of " + name
}

// framesHeading is the frames row's first words: whose frames they are,
// for a sprite of several tiles.
func (s *State) framesHeading(sprite art.Sprite, index int) string {
	switch {
	case sprite.Pieced():
		return "Frames of " + pieceName(s.strip.piece)
	case len(sprite.More) == 0:
		return "Frames"
	}

	return "Frames of tile " + strconv.Itoa(index+1)
}

// turnSaid says how many frames a tile's sequence has and how long a turn
// of them lasts; a tile of one frame does not move.
func turnSaid(frames []art.Frame, moves bool) string {
	if !moves {
		return "1, so it does not move"
	}
	turn := 0
	for _, each := range frames {
		turn += each.Ticks
	}

	return strconv.Itoa(len(frames)) + ", a turn of " + seconds(turn)
}

// layoutFrames places the frames row under the strip's first: the frames
// of the tile in hand, and how the cells of a map keep time once any tile
// moves. A piece put together from others has no frames of its own. The
// row is as high whichever tile is in hand, so the canvas over it does not
// change size from one tile to the next: one line until a tile of the
// sprite moves, and then a line of cards and a line under them as well.
func (s *State) layoutFrames(lines *flow, sprite art.Sprite) {
	row := &s.frames
	row.clear()
	lines.newline()
	row.rule, row.width = image.Pt(lines.left, lines.y), lines.right-lines.left
	lines.y += ui.Gap
	s.layoutFrameCards(lines, sprite)
	if sprite.Moving() {
		s.layoutKeepTime(lines, sprite)
	}
	lines.newline()
}

// layoutFrameCards places the row's first line and, once a tile of the
// sprite moves, a card for each frame of the tile in hand, with its length
// when the tile has more than one, and what comes after the last.
func (s *State) layoutFrameCards(lines *flow, sprite art.Sprite) {
	row := &s.frames
	s.layoutFramesLine(lines, sprite)
	if sprite.Arrange == art.ArrangePattern && len(sprite.More) > 0 {
		s.layoutPicker(lines, sprite)
	}
	if !sprite.Moving() {
		return
	}
	// A frame has a length once its tile moves: a sequence of one frame
	// among others shows for its length too.
	timed := len(row.frames) > 0 && sprite.MotionOf(row.index).Moves()
	for index, each := range row.frames {
		s.layoutFrameCard(lines, index, each, timed)
	}
	// The line of cards is as high for a tile of one frame, and for a
	// piece with none of its own.
	lines.tall = max(lines.tall, cardThumb+ui.Half+lengthRow)
	lines.newline()
	switch {
	case row.count > 1:
		s.layoutNexts(lines, sprite)
	case len(row.frames) > 1:
		heading := lines.next(s.theme.LabelWidth("WHEN IT ENDS"), ui.ButtonH)
		words := lines.next(s.theme.TextWidth("it starts again"), ui.ButtonH)
		row.ends = []stripLabel{
			{text: "WHEN IT ENDS", at: heading.Min.Add(image.Pt(0, (ui.ButtonH-ui.TextSize)/ui.Half))},
			{text: "it starts again", at: words.Min.Add(image.Pt(0, (ui.ButtonH-ui.TextSize)/ui.Half-1))},
		}
		lines.x += ui.Inset
	}
}

// layoutFramesLine places the row's first line: whose frames they are, how
// many, and the buttons. Play is there once any tile of the sprite moves,
// since it turns them all; + Frame for a tile with a drawing of its own;
// Remove for a sequence of more than one frame. A tile that moves is
// offered + Sequence, and one of more than one sequence a button for each,
// by its letter, to take it in hand; Remove takes a sequence's last frame
// away with the sequence, and says so.
func (s *State) layoutFramesLine(lines *flow, sprite art.Sprite) {
	row := &s.frames
	row.index = min(s.current, len(sprite.More))
	_, own := sprite.PieceTile(s.strip.piece)
	own = own || !sprite.Pieced()
	said, motion := "none of its own: it shows those of its pieces", sprite.MotionOf(row.index)
	if own {
		row.sequence, row.count = s.sequenceOf(sprite, row.index), 1+len(motion.More)
		row.frames = s.framesOf(sprite, row.index)
		said = turnSaid(row.frames, motion.Moves())
	}
	drop := image.Pt(0, (ui.ButtonH-ui.TextSize)/ui.Half-1)
	row.heading = s.framesHeading(sprite, row.index)
	row.headingAt = lines.next(s.theme.SectionWidth(row.heading), ui.ButtonH).Min.Add(drop)
	lines.x += ui.Gap
	s.layoutSequences(lines, own && motion.Moves())
	row.said = stripLabel{text: said, at: lines.next(s.theme.TextWidth(said), ui.ButtonH).Min.Add(drop)}
	lines.x += ui.Inset
	if sprite.Moving() {
		row.play.Rect = lines.next(playW, ui.ButtonH)
	}
	if own {
		row.add.Rect = lines.next(frameAddW, ui.ButtonH)
	}
	row.remove.Label = "Remove"
	switch {
	case len(row.frames) > 1:
		row.remove.Rect = lines.next(frameRemoveW, ui.ButtonH)
	case own && row.count > 1:
		row.remove.Label, row.remove.Rect = "Remove sequence", lines.next(removeSequenceW, ui.ButtonH)
	}
	if len(sprite.More) > 0 {
		row.every.Label, row.every.Rect = "+ Frame in every tile", lines.next(everyTileW, ui.ButtonH)
		if sprite.Pieced() {
			row.every.Label, row.every.Rect = "+ Frame in every piece", image.Rectangle{
				Min: row.every.Rect.Min, Max: row.every.Rect.Min.Add(image.Pt(everyPieceW, ui.ButtonH)),
			}
		}
	}
	held := len(sprite.Held())
	row.add.Disabled, row.every.Disabled = held >= art.MaxTiles, held+1+len(sprite.More) > art.MaxTiles
	row.another.Disabled = held >= art.MaxTiles || row.count >= art.MaxSequences
	row.play.Label, row.play.On = "Play", s.play.on
	if s.play.on {
		row.play.Label = "Stop"
	}
	lines.newline()
}

// layoutFrameCard places one frame's card: its picture over the buttons
// that change how long it shows, with the length between them. A tile's
// one frame has no length.
func (s *State) layoutFrameCard(lines *flow, index int, each art.Frame, timed bool) {
	row := &s.frames
	number := strconv.Itoa(index + 1)
	card := frameCard{
		rect: lines.next(frameCardW, cardThumb+ui.Half+lengthRow),
		less: ui.NewQuietButton("frame-less-"+number, "−"), more: ui.NewQuietButton("frame-more-"+number, "+"),
	}
	card.less.Rect, card.more.Rect = ui.Zero(), ui.Zero()
	if !timed {
		row.cards = append(row.cards, card)

		return
	}
	under := image.Rect(card.rect.Min.X, card.rect.Max.Y-lengthRow, card.rect.Max.X, card.rect.Max.Y)
	card.less.Rect = image.Rect(under.Min.X, under.Min.Y, under.Min.X+lengthStep, under.Max.Y)
	card.more.Rect = image.Rect(under.Max.X-lengthStep, under.Min.Y, under.Max.X, under.Max.Y)
	card.less.Disabled = stepped(each.Ticks, -1) == each.Ticks
	card.more.Disabled = stepped(each.Ticks, 1) == each.Ticks
	length := seconds(each.Ticks)
	row.lengths = append(row.lengths, stripLabel{text: length, at: image.Pt(
		under.Min.X+(under.Dx()-s.theme.TextWidth(length))/ui.Half, under.Min.Y+(under.Dy()-ui.TextSize)/ui.Half-1,
	)})
	row.cards = append(row.cards, card)
}

// layoutKeepTime places the two buttons that say how the cells of a map
// that show the sprite keep time: together, or each on its own.
func (s *State) layoutKeepTime(lines *flow, sprite art.Sprite) {
	row := &s.frames
	headed := s.theme.LabelWidth("CELLS KEEP TIME")
	lines.keep(headed + ui.Gap + togetherW + ownTimeW)
	heading := lines.next(headed, ui.ButtonH)
	row.keeps = []stripLabel{{text: "CELLS KEEP TIME", at: heading.Min.Add(image.Pt(0, (ui.ButtonH-ui.TextSize)/ui.Half))}}
	// In a strip too narrow for the words and the two, the two go under
	// the words, side by side still.
	lines.keep(togetherW + ownTimeW)
	row.together.Rect = lines.next(togetherW, ui.ButtonH)
	lines.x -= ui.Gap
	row.apart.Rect = lines.next(ownTimeW, ui.ButtonH)
	row.together.On, row.apart.On = !sprite.Apart, sprite.Apart
}

// layoutPicker places a pattern's small copy before the frames' cards, a
// square for each tile, where a press takes that tile in hand as one on
// the canvas does, without painting on it.
func (s *State) layoutPicker(lines *flow, sprite art.Sprite) {
	across, down := max(sprite.Across, 1), sprite.Down()
	cell := max(min(pickCell, (pickMost-pickGap*(max(across, down)-1))/max(across, down)), ui.Half*ui.Half)
	whole := lines.next(across*(cell+pickGap)-pickGap, down*(cell+pickGap)-pickGap)
	for index := range sprite.Tiles() {
		at := whole.Min.Add(image.Pt(index%across*(cell+pickGap), index/across*(cell+pickGap)))
		s.frames.picks = append(s.frames.picks, image.Rectangle{Min: at, Max: at.Add(image.Pt(cell, cell))})
	}
	lines.x += ui.Inset - ui.Gap
}

// updateFrames handles the frames row: Play, + Frame, Remove, a frame
// added to every tile, how cells keep time, a frame's length, and a card
// pressed to take its frame in hand; a sequence taken in hand by its
// letter, + Sequence, and how often each comes next.
func (s *State) updateFrames(input *ui.Input, ctx *frame.Context, sprite art.Sprite) {
	row := &s.frames
	switch {
	case row.play.Update(input):
		s.play.on, s.play.clock = !s.play.on, 0
	case row.add.Update(input):
		s.addFrame(ctx, sprite)
	case row.remove.Update(input):
		s.removeFrame(ctx, sprite)
	case row.every.Update(input):
		s.addFrameEverywhere(ctx, sprite)
	case row.together.Update(input):
		s.keepTime(ctx, sprite, false)
	case row.apart.Update(input):
		s.keepTime(ctx, sprite, true)
	}
	s.updateSequences(input, ctx, sprite)
	for index, card := range row.cards {
		switch {
		case card.less.Update(input):
			s.lengthen(ctx, sprite, index, -1)
		case card.more.Update(input):
			s.lengthen(ctx, sprite, index, 1)
		case input.Pressed && input.Cursor.In(card.rect):
			s.inFrame[sprite.Tiles()[row.index]], s.play.on = index, false
		}
	}
	for index, pick := range row.picks {
		if input.Pressed && input.Cursor.In(pick) {
			s.current = index
		}
	}
}

// inHandFrames is the frame in hand of each of the sprite's tiles.
func (s *State) inHandFrames(sprite art.Sprite) []int {
	frames := make([]int, 1+len(sprite.More))
	for index := range frames {
		frames[index] = s.frameOf(sprite, index)
	}

	return frames
}

// withFrame is a tile's sequences with a frame to be made put into one,
// after one of its frames, each counted from zero, to show as long as that
// one does. A tile that did not move begins to: its first frame shows for
// the length a frame starts with.
func withFrame(sequences []art.Sequence, sequence, after int) []art.Sequence {
	frames := sequences[sequence].Frames
	sequences[sequence].Frames = slices.Insert(frames, after+1, art.Frame{Tile: ids.ULID{}, Ticks: frames[after].Ticks})

	return sequences
}

// addFrame gives the tile in hand another frame: a copy of the frame in
// hand, put after it in its sequence and taken in hand, so that only what
// moves need be drawn again.
func (s *State) addFrame(ctx *frame.Context, sprite art.Sprite) {
	if len(sprite.Held()) >= art.MaxTiles {
		ctx.Frame.Refuse(tooManyDrawings())

		return
	}
	index := min(s.current, len(sprite.More))
	sequence, inHand, sequences := s.sequenceOf(sprite, index), s.frameOf(sprite, index), sprite.Sequences(index)
	data, found := s.tileData(ctx.Docs, sequences[sequence].Frames[inHand].Tile)
	if !found {
		return
	}
	next := planFrom(sprite)
	next.resequence(index, withFrame(sequences, sequence, inHand))
	next.fresh, next.frames = []json.RawMessage{data}, s.inHandFrames(sprite)
	next.frames[index] = inHand + 1
	next.says = fmt.Sprintf("Added frame %d to %s, a copy of frame %d", inHand+ui.Half,
		s.whose(ctx.Docs, sprite, index), inHand+1)
	s.rearrange(ctx, next)
}

// addFrameEverywhere gives every tile another frame, each a copy of the
// frame it has in hand, put after it and taken in hand: tiles with the
// same number of frames keep the same number.
func (s *State) addFrameEverywhere(ctx *frame.Context, sprite art.Sprite) {
	tiles := sprite.Tiles()
	if len(sprite.Held())+len(tiles) > art.MaxTiles {
		ctx.Frame.Refuse(tooManyDrawings())

		return
	}
	next := planFrom(sprite)
	next.frames = s.inHandFrames(sprite)
	for index := range tiles {
		sequence, inHand, sequences := s.sequenceOf(sprite, index), next.frames[index], sprite.Sequences(index)
		data, found := s.tileData(ctx.Docs, sequences[sequence].Frames[inHand].Tile)
		if !found {
			return
		}
		next.resequence(index, withFrame(sequences, sequence, inHand))
		next.fresh = append(next.fresh, data)
		next.frames[index] = inHand + 1
	}
	each := "tiles"
	if sprite.Pieced() {
		each = "pieces"
	}
	next.says = fmt.Sprintf("Added a frame to each of the %d %s of %s, a copy of the frame each had in hand",
		len(tiles), each, s.spriteName(ctx.Docs))
	s.rearrange(ctx, next)
}

// removeFrame takes the frame in hand away from the tile in hand, and
// deletes its drawing; undo brings it back. A tile's last frame stays.
// With its first frame gone, a tile's next frame is the tile itself. A
// sequence's last frame goes with the sequence, when the tile has another.
func (s *State) removeFrame(ctx *frame.Context, sprite art.Sprite) {
	index := min(s.current, len(sprite.More))
	sequence, inHand, sequences := s.sequenceOf(sprite, index), s.frameOf(sprite, index), sprite.Sequences(index)
	frames := sequences[sequence].Frames
	if len(frames) < ui.Half {
		s.removeSequence(ctx, sprite)

		return
	}
	next := planFrom(sprite)
	next.gone = []ids.ULID{frames[inHand].Tile}
	sequences[sequence].Frames = slices.Delete(frames, inHand, inHand+1)
	next.resequence(index, sequences)
	next.frames = s.inHandFrames(sprite)
	next.frames[index] = min(inHand, len(frames)-ui.Half)
	next.says = fmt.Sprintf("Took frame %d away from %s", inHand+1, s.whose(ctx.Docs, sprite, index))
	s.rearrange(ctx, next)
}

// lengthen makes one of the frames of the sequence in hand of the tile in
// hand show for longer or for less.
func (s *State) lengthen(ctx *frame.Context, sprite art.Sprite, which, change int) {
	index := min(s.current, len(sprite.More))
	sequence, sequences := s.sequenceOf(sprite, index), sprite.Sequences(index)
	frames := sequences[sequence].Frames
	if which < 0 || which >= len(frames) || !sprite.MotionOf(index).Moves() {
		return
	}
	ticks := stepped(frames[which].Ticks, change)
	if ticks == frames[which].Ticks {
		return
	}
	frames[which].Ticks = ticks
	next := planFrom(sprite)
	next.resequence(index, sequences)
	next.says = fmt.Sprintf("Frame %d of %s now shows for %s: %s", which+1, s.whose(ctx.Docs, sprite, index),
		seconds(ticks), strings.TrimPrefix(turnSaid(frames, true), strconv.Itoa(len(frames))+", "))
	s.rearrange(ctx, next)
	s.play.on = s.frames.play.On
}

// keepTime sets how the cells of a map that show the sprite keep time:
// all together, showing the same frame, or each on its own, starting at
// its own point in the turn.
func (s *State) keepTime(ctx *frame.Context, sprite art.Sprite, apart bool) {
	if sprite.Apart == apart {
		return
	}
	next := planFrom(sprite)
	next.apart = apart
	next.says = "The cells of a map that show " + s.spriteName(ctx.Docs) + " now keep time together"
	if apart {
		next.says = "The cells of a map that show " + s.spriteName(ctx.Docs) + " now each keep their own time"
	}
	s.rearrange(ctx, next)
	s.play.on = s.frames.play.On
}

// drawFrames draws the frames row: the hairline over it, whose frames they
// are, each frame's card with its length, the frame in hand ringed, and
// how cells keep time.
func (s *State) drawFrames(screen *ebiten.Image) {
	row := &s.frames
	if row.width == 0 {
		return
	}
	ui.Divider(screen, row.rule, row.rule.Add(image.Pt(row.width, 0)))
	if row.heading != "" {
		s.theme.DrawSection(screen, row.heading, row.headingAt.X, row.headingAt.Y)
		s.theme.DrawText(screen, row.said.text, row.said.at.X, row.said.at.Y, ui.ColorMuted())
	}
	for _, button := range []*ui.Button{row.play, row.add, row.remove, row.every} {
		button.Draw(screen, s.theme)
	}
	inHand := s.drawSequences(screen)
	for index, card := range row.cards {
		if index >= len(row.frames) {
			break
		}
		left := card.rect.Min.X + (card.rect.Dx()-cardThumb)/ui.Half
		thumb := image.Rect(left, card.rect.Min.Y, left+cardThumb, card.rect.Min.Y+cardThumb)
		s.drawThumb(screen, row.frames[index].Tile, thumb)
		if index == inHand {
			ui.StrokeRect(screen, thumb.Inset(-ringWidth), ringWidth, ui.ColorSelect())
		} else {
			ui.StrokeRect(screen, thumb, ui.Hairline, ui.ColorRule())
		}
		if !card.less.Rect.Empty() {
			card.less.Draw(screen, s.theme)
			card.more.Draw(screen, s.theme)
		}
	}
	for _, length := range row.lengths {
		s.theme.DrawText(screen, length.text, length.at.X, length.at.Y, ui.ColorInk())
	}
	s.drawEnds(screen)
	if len(row.keeps) > 0 {
		s.theme.Heading(screen, row.keeps[0].text, row.keeps[0].at.X, row.keeps[0].at.Y)
		ui.DrawJoined(screen, s.theme, []*ui.Button{row.together, row.apart})
	}
	s.drawPicker(screen, s.strip.shown)
}

// drawPicker draws a pattern's small copy: each tile as it shows now, and
// the one in hand ringed.
func (s *State) drawPicker(screen *ebiten.Image, sprite art.Sprite) {
	tiles := sprite.Tiles()
	for index, pick := range s.frames.picks {
		if index >= len(tiles) {
			break
		}
		across := max(sprite.Across, 1)
		s.drawThumb(screen, s.showsIn(sprite, tiles[index], image.Pt(index%across, index/across)), pick)
		if index == s.current {
			ui.StrokeRect(screen, pick.Inset(-1), ringWidth, ui.ColorSelect())
		} else {
			ui.StrokeRect(screen, pick, ui.Hairline, ui.ColorRule())
		}
	}
}

// hasFrames answers input scripts about the sprite's frames:
// "frames:<count>" for the sequence in hand of the tile in hand and
// "frame:<number>" for its frame in hand, counted from one;
// "lengths:<ticks>,<ticks>,…" for how long each of its frames shows;
// "drawings:<count>" for every drawing the sprite holds; "keeps:together"
// or "keeps:apart"; and "playing" or "still". About the strip itself it
// answers "strip:whole" while all of it shows, "strip:scrolls" while it is
// higher than the room it may take, and "strip:scrolled:<points>" for how
// far it is scrolled. What it is asked about sequences, and about what the
// canvas shows, hasSequences answers.
func (s *State) hasFrames(kind, value string, sprite art.Sprite) bool {
	index := min(s.current, len(sprite.More))
	if answer, about := s.hasSequences(kind, value, sprite, index); about {
		return answer
	}
	frames := s.framesOf(sprite, index)
	switch kind {
	case "strip":
		if far, scrolled := strings.CutPrefix(value, "scrolled:"); scrolled {
			return far == strconv.Itoa(s.under.Offset)
		}

		return (value == "scrolls") == (s.under.Most > 0) && (value == "scrolls" || value == "whole")
	case "frames":
		return strconv.Itoa(len(frames)) == value
	case frameState:
		return strconv.Itoa(s.frameOf(sprite, index)+1) == value
	case "lengths":
		lengths := make([]string, 0, len(frames))
		for _, each := range frames {
			lengths = append(lengths, strconv.Itoa(each.Ticks))
		}

		return strings.Join(lengths, ",") == value
	case "drawings":
		return strconv.Itoa(len(sprite.Held())) == value
	case "keeps":
		return (value == "apart") == sprite.Apart && (value == "apart" || value == "together")
	}

	return (kind == "playing") == s.play.on
}
