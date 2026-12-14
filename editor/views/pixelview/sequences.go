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

// A tile's frames are in sequences (increment 91). A tile starts with one,
// which shows again when it ends. + Sequence gives the tile in hand
// another, of one frame, a copy of the frame in hand; each is named by a
// letter, and the frames row holds the frames of the one in hand. Under
// the cards a number for each of the tile's sequences says how often it
// comes next when the one in hand ends, as tiles picked at random have.

// nextStep is one of a tile's sequences in the line that says what comes
// next: its letter, how often it comes, and the buttons that change that.
type nextStep struct {
	name, often stripLabel
	less, more  *ui.Button
}

// sequenceName names one of a tile's sequences, counted from zero, by a
// letter: A, B, C.
func sequenceName(sequence int) string {
	const letters = "ABCDEFGH"
	if sequence < 0 || sequence >= len(letters) {
		return "?"
	}

	return letters[sequence : sequence+1]
}

// sequenceOf is which sequence of one of the sprite's tiles is in hand,
// counted from zero: the first, until another is taken.
func (s *State) sequenceOf(sprite art.Sprite, index int) int {
	tiles := sprite.Tiles()
	if index < 0 || index >= len(tiles) {
		return 0
	}

	return max(min(s.inSeq[tiles[index]], len(sprite.MotionOf(index).More)), 0)
}

// layoutNexts places the line that says what comes next when the sequence
// in hand ends: each of the tile's sequences by its letter, with how often
// it comes between the buttons that change that. The last number above
// none cannot be taken to none, since something comes next.
func (s *State) layoutNexts(lines *flow, sprite art.Sprite) {
	row := &s.frames
	then := sprite.Sequences(row.index)[row.sequence].Then
	said := "WHEN " + sequenceName(row.sequence) + " ENDS, NEXT IS"
	heading := lines.next(s.theme.LabelWidth(said), ui.ButtonH)
	row.ends = []stripLabel{{text: said, at: heading.Min.Add(image.Pt(0, (ui.ButtonH-ui.TextSize)/ui.Half))}}
	above := 0
	for _, often := range then {
		if often > 0 {
			above++
		}
	}
	for sequence, often := range then {
		name, number := sequenceName(sequence), strconv.Itoa(often)
		named := s.theme.TextWidth(name) + nextNameGap
		whole := lines.next(named+lengthStep+nextNumberW+lengthStep, ui.ButtonH)
		top := whole.Min.Y + (ui.ButtonH-lengthRow)/ui.Half
		left := whole.Min.X + named
		step := nextStep{
			name: stripLabel{text: name, at: whole.Min.Add(image.Pt(0, (ui.ButtonH-ui.TextSize)/ui.Half-1))},
			often: stripLabel{text: number, at: image.Pt(
				left+lengthStep+(nextNumberW-s.theme.TextWidth(number))/ui.Half, top+(lengthRow-ui.TextSize)/ui.Half-1,
			)},
			less: ui.NewQuietButton("next-less-"+strconv.Itoa(sequence+1), "−"),
			more: ui.NewQuietButton("next-more-"+strconv.Itoa(sequence+1), "+"),
		}
		step.less.Rect = image.Rect(left, top, left+lengthStep, top+lengthRow)
		step.more.Rect = step.less.Rect.Add(image.Pt(lengthStep+nextNumberW, 0))
		step.less.Disabled = often == 0 || often == 1 && above == 1
		step.more.Disabled = often >= art.MaxWeight
		row.nexts = append(row.nexts, step)
		lines.x += nextNameGap
	}
	lines.x += ui.Inset
}

// layoutSequences places, after the row's heading, a button for each of the
// sequences of the tile in hand, joined, when it has more than one, and
// + Sequence when the tile moves.
func (s *State) layoutSequences(lines *flow, moves bool) {
	row := &s.frames
	if !moves {
		return
	}
	if row.count > 1 {
		lines.keep(row.count * sequenceW)
		for sequence := range row.count {
			button := ui.NewButton("sequence-"+strconv.Itoa(sequence+1), sequenceName(sequence))
			button.Rect, button.On = lines.next(sequenceW, ui.ButtonH), sequence == row.sequence
			lines.x -= ui.Gap
			row.sequences = append(row.sequences, button)
		}
		lines.x += ui.Gap
	}
	row.another.Rect = lines.next(sequenceAddW, ui.ButtonH)
	lines.x += ui.Gap
}

// updateSequences handles + Sequence, a sequence's letter pressed, which
// takes it in hand at its first frame, and the buttons that change how
// often a sequence comes next.
func (s *State) updateSequences(input *ui.Input, ctx *frame.Context, sprite art.Sprite) {
	row := &s.frames
	if row.another.Update(input) {
		s.addSequence(ctx, sprite)
	}
	for sequence, button := range row.sequences {
		if button.Update(input) && sequence != row.sequence {
			tile := sprite.Tiles()[row.index]
			s.inSeq[tile], s.inFrame[tile], s.play.on = sequence, 0, false
		}
	}
	for sequence, next := range row.nexts {
		switch {
		case next.less.Update(input):
			s.reweigh(ctx, sprite, sequence, -1)
		case next.more.Update(input):
			s.reweigh(ctx, sprite, sequence, 1)
		}
	}
}

// inHandSequences is the sequence in hand of each of the sprite's tiles.
func (s *State) inHandSequences(sprite art.Sprite) []int {
	sequences := make([]int, 1+len(sprite.More))
	for index := range sequences {
		sequences[index] = s.sequenceOf(sprite, index)
	}

	return sequences
}

// motionOf is a tile and how it moves, from its sequences: the tile itself
// is the first frame of the first. A tile left with one frame does not
// move, and one left with one sequence says nothing of what comes next.
func motionOf(sequences []art.Sequence) (ids.ULID, art.Motion) {
	first := sequences[0]
	motion := art.Motion{Ticks: first.Frames[0].Ticks, Next: slices.Clone(first.Frames[1:]), Then: nil, More: nil}
	if len(sequences) > 1 {
		motion.Then, motion.More = first.Then, sequences[1:]
	}
	if !motion.Moves() {
		motion.Ticks = 0
	}

	return first.Frames[0].Tile, motion
}

// resequence gives one of a plan's tiles its sequences.
func (p *plan) resequence(index int, sequences []art.Sequence) {
	p.tiles[index], p.moves[index] = motionOf(sequences)
}

// whose names the sequence in hand of one of the sprite's tiles in a
// sentence: the tile, and its sequence when it has more than one.
func (s *State) whose(docs frame.Docs, sprite art.Sprite, index int) string {
	said := s.tileSaid(docs, sprite, index)
	if sprite.MotionOf(index).Several() {
		said = "sequence " + sequenceName(s.sequenceOf(sprite, index)) + " of " + said
	}

	return said
}

// addSequence gives the tile in hand another sequence, of one frame, a
// copy of the frame in hand, and takes it in hand. It comes next after the
// sequence that was in hand, once, and that one comes next after it, so it
// shows at once when the frames play; the numbers say the rest.
func (s *State) addSequence(ctx *frame.Context, sprite art.Sprite) {
	index := min(s.current, len(sprite.More))
	sequence, inHand, sequences := s.sequenceOf(sprite, index), s.frameOf(sprite, index), sprite.Sequences(index)
	count := len(sequences)
	switch {
	case len(sprite.Held()) >= art.MaxTiles:
		ctx.Frame.Refuse(tooManyDrawings())

		return
	case count >= art.MaxSequences:
		ctx.Frame.Refuse(fmt.Sprintf("A tile has at most %d sequences", art.MaxSequences))

		return
	}
	copied := sequences[sequence].Frames[inHand]
	data, found := s.tileData(ctx.Docs, copied.Tile)
	if !found {
		return
	}
	if count == 1 {
		sequences[0].Then = []int{1}
	}
	for each := range sequences {
		sequences[each].Then = append(sequences[each].Then, 0)
	}
	sequences[sequence].Then[count] = 1
	then := make([]int, count+1)
	then[sequence] = 1
	sequences = append(sequences, art.Sequence{
		Frames: []art.Frame{{Tile: ids.ULID{}, Ticks: copied.Ticks}}, Then: then,
	})
	next := planFrom(sprite)
	next.resequence(index, sequences)
	next.fresh, next.frames, next.sequences = []json.RawMessage{data}, s.inHandFrames(sprite), s.inHandSequences(sprite)
	next.frames[index], next.sequences[index] = 0, count
	was := sequenceName(sequence)
	next.says = fmt.Sprintf("Added sequence %s to %s, a copy of frame %d of %s: it comes next after %s, and %s after it",
		sequenceName(count), s.tileSaid(ctx.Docs, sprite, index), inHand+1, was, was, was)
	s.rearrange(ctx, next)
}

// removeSequence takes the sequence in hand away from the tile in hand,
// with its frames, whose drawings are deleted; undo brings it back. Where
// nothing would come next when another sequence ends, the tile's first
// sequence does.
func (s *State) removeSequence(ctx *frame.Context, sprite art.Sprite) {
	index := min(s.current, len(sprite.More))
	sequence, sequences := s.sequenceOf(sprite, index), sprite.Sequences(index)
	if len(sequences) < ui.Half {
		return
	}
	next := planFrom(sprite)
	for _, each := range sequences[sequence].Frames {
		next.gone = append(next.gone, each.Tile)
	}
	sequences = slices.Delete(sequences, sequence, sequence+1)
	for each := range sequences {
		then := slices.Delete(sequences[each].Then, sequence, sequence+1)
		if !slices.ContainsFunc(then, func(often int) bool { return often > 0 }) {
			then[0] = 1
		}
		sequences[each].Then = then
	}
	next.says = fmt.Sprintf("Took %s away", s.whose(ctx.Docs, sprite, index))
	next.resequence(index, sequences)
	next.frames, next.sequences = s.inHandFrames(sprite), s.inHandSequences(sprite)
	next.frames[index], next.sequences[index] = 0, min(sequence, len(sequences)-1)
	s.rearrange(ctx, next)
}

// reweigh makes one of the tile's sequences come next more or less often
// when the sequence in hand ends: from none to the most a number goes to,
// and never none for all of them.
func (s *State) reweigh(ctx *frame.Context, sprite art.Sprite, which, change int) {
	index := min(s.current, len(sprite.More))
	sequence, sequences := s.sequenceOf(sprite, index), sprite.Sequences(index)
	if which < 0 || which >= len(sequences) || len(sequences) < ui.Half {
		return
	}
	then := sequences[sequence].Then
	often := then[which] + change
	if often < 0 || often > art.MaxWeight {
		return
	}
	then[which] = often
	if !slices.ContainsFunc(then, func(each int) bool { return each > 0 }) {
		ctx.Frame.Refuse("Something comes next when a sequence ends")

		return
	}
	said := make([]string, 0, len(then))
	for each, number := range then {
		said = append(said, sequenceName(each)+" "+strconv.Itoa(number))
	}
	next := planFrom(sprite)
	next.resequence(index, sequences)
	next.says = fmt.Sprintf("When %s ends, next is now %s", s.whose(ctx.Docs, sprite, index), strings.Join(said, ", "))
	s.rearrange(ctx, next)
	s.play.on = s.frames.play.On
}

// drawSequences draws a button for each of the sequences of the tile in
// hand, with + Sequence, and returns the card to ring: the frame in hand,
// or while the frames play the frame that shows, when it is of the
// sequence in hand, and none when it is of another. A mark under a
// sequence's letter says which is showing then.
func (s *State) drawSequences(screen *ebiten.Image) int {
	row := &s.frames
	row.another.Draw(screen, s.theme)
	ui.DrawJoined(screen, s.theme, row.sequences)
	if !s.play.on {
		return s.frameOf(s.strip.shown, row.index)
	}
	showing, shown := s.turns.At(s.strip.shown, row.index, s.sheetClock(s.strip.shown, s.spot))
	if showing < len(row.sequences) {
		under := row.sequences[showing].Rect
		ui.FillRect(screen, image.Rect(under.Min.X+ui.Half, under.Max.Y+1, under.Max.X-ui.Half, under.Max.Y+1+ringWidth),
			ui.ColorSelect())
	}
	if showing != row.sequence {
		return -1
	}

	return shown
}

// drawEnds draws what comes when the sequence in hand ends: that it starts
// again, or how often each of the tile's sequences comes next.
func (s *State) drawEnds(screen *ebiten.Image) {
	row := &s.frames
	if len(row.ends) > 0 {
		s.theme.Heading(screen, row.ends[0].text, row.ends[0].at.X, row.ends[0].at.Y)
	}
	if len(row.ends) > 1 {
		s.theme.DrawText(screen, row.ends[1].text, row.ends[1].at.X, row.ends[1].at.Y, ui.ColorInk())
	}
	for _, next := range row.nexts {
		s.theme.DrawText(screen, next.name.text, next.name.at.X, next.name.at.Y, ui.ColorInk())
		s.theme.DrawText(screen, next.often.text, next.often.at.X, next.often.at.Y, ui.ColorInk())
		next.less.Draw(screen, s.theme)
		next.more.Draw(screen, s.theme)
	}
}

// showingState asks input scripts' question about the frame the canvas
// shows.
const showingState = "showing"

// hasSequences answers input scripts about the sequences of one of the
// sprite's tiles, and whether the question was about them:
// "sequences:<count>", "sequence:<number>" for the one in hand,
// "next:<often>,<often>,…" for how often each comes next when that one
// ends, and "showing-sequence:<number>" for the one the canvas shows, each
// counted from one; and "showing:<number>" for the frame of it the canvas
// shows, which is the one in hand until the frames play.
func (s *State) hasSequences(kind, value string, sprite art.Sprite, index int) (bool, bool) {
	switch kind {
	case "sequences":
		return strconv.Itoa(1+len(sprite.MotionOf(index).More)) == value, true
	case "sequence":
		return strconv.Itoa(s.sequenceOf(sprite, index)+1) == value, true
	case "next":
		then := sprite.Sequences(index)[s.sequenceOf(sprite, index)].Then
		said := make([]string, 0, len(then))
		for _, often := range then {
			said = append(said, strconv.Itoa(often))
		}

		return strings.Join(said, ",") == value, true
	case showingState, "showing-sequence":
		sequence, shown := s.sequenceOf(sprite, index), s.frameOf(sprite, index)
		if s.play.on {
			sequence, shown = s.turns.At(sprite, index, s.sheetClock(sprite, s.spot))
		}
		if kind == showingState {
			sequence = shown
		}

		return strconv.Itoa(sequence+1) == value, true
	}

	return false, false
}
