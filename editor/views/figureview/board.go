package figureview

import (
	"image"
	"image/color"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/client"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	gameplugin "github.com/bradhannah/berad-engine/editor/plugins/game"
	npcplugin "github.com/bradhannah/berad-engine/editor/plugins/npc"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/figureart"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/game"
	"github.com/bradhannah/berad-engine/engine/npc"
)

// Board geometry, in screen pixels.
const (
	// labelWidth is the room at the left for the actions' names.
	labelWidth = 108
	cardGap    = 10
	cardMost   = 172
	cardLeast  = 72
	cardPad    = 8
	// A card's picture is square, this big at most and at least.
	pictureMost  = 84
	pictureLeast = 28
	// headLines is a column's head, its facing and what that looks like,
	// which takes a line more where the cards are narrow; textLines a
	// card's words, the name and what the slot shows; and saidLines the
	// lines under the board about the slot in hand, which has every line
	// to the foot of the window where there is no stage.
	headLines = 2
	textLines = 3
	saidLines = 2
	// stageLeast is the least height the stage is shown in.
	stageLeast = 96
	// inHandOutline is the outline of the slot in hand.
	inHandOutline = 2
	// usedNames is how many of those who show the figure the heading
	// names before it counts the rest.
	usedNames = 3
)

// board is where the board's parts are, as last laid out.
type board struct {
	left, width int
	// heads is the top of the columns' heads, cards each slot's card by
	// its action and facing, and picture the side of a card's picture.
	heads   int
	cards   [art.ActionCount][art.FacingCount]image.Rectangle
	picture int
	// looks is how many lines what a facing looks like is written on.
	looks int
	// said is the top of the lines about the slot in hand, foot the
	// bottom of the board's room, and stage the stage's place, empty
	// when the window is too short for one.
	said, foot int
	stage      image.Rectangle
}

func newBoard() board {
	return board{
		left: 0, width: 0, heads: 0, cards: [art.ActionCount][art.FacingCount]image.Rectangle{}, picture: 0, looks: 1,
		said: 0, foot: 0, stage: ui.Zero(),
	}
}

// card returns a slot's card.
func (b *board) card(slot art.Slot) image.Rectangle {
	if !slot.Valid() {
		return ui.Zero()
	}

	return b.cards[slot.Action][slot.Facing]
}

// layoutBoard places the heading, the columns' heads, the eight cards, the
// lines about the slot in hand and the stage in the window's content, left
// of the inspector. A short window makes the cards' pictures smaller, and
// one shorter still leaves the stage out.
func (s *State) layoutBoard() {
	content := frame.Content(s.size)
	placed := &s.board
	placed.left, placed.width = content.Min.X+ui.Inset, content.Dx()-ui.Half*ui.Inset
	placed.heads = ui.Inset + ui.LineHeight + ui.Gap
	bottom := content.Max.Y - ui.Inset
	placed.foot = bottom
	cardWidth := (placed.width - labelWidth - (art.FacingCount-1)*cardGap) / art.FacingCount
	cardWidth = max(cardLeast, min(cardMost, cardWidth))
	placed.looks = 1
	for _, facing := range art.TheFacings() {
		if s.theme.TextWidth(looking(facing)) > cardWidth {
			placed.looks = headLines
		}
	}
	cardsTop := placed.heads + (headLines-1+placed.looks)*ui.LineHeight + ui.Gap
	words := textLines * ui.LineHeight
	room := bottom - cardsTop - cardGap - saidLines*ui.LineHeight - stageLeast - ui.Half*ui.Inset
	placed.picture = room/art.ActionCount - ui.Half*cardPad - ui.Gap - words
	placed.picture = max(pictureLeast, min(pictureMost, cardWidth-ui.Half*cardPad, placed.picture))
	cardHeight := ui.Half*cardPad + placed.picture + ui.Gap + words
	for _, slot := range art.TheSlots() {
		corner := image.Pt(
			placed.left+labelWidth+int(slot.Facing)*(cardWidth+cardGap),
			cardsTop+int(slot.Action)*(cardHeight+cardGap),
		)
		card := image.Rectangle{Min: corner, Max: corner.Add(image.Pt(cardWidth, cardHeight))}
		placed.cards[slot.Action][slot.Facing] = card
	}
	placed.said = cardsTop + art.ActionCount*cardHeight + cardGap + ui.Inset/ui.Half
	stageTop := placed.said + saidLines*ui.LineHeight + ui.Inset/ui.Half
	placed.stage = image.Rect(placed.left, stageTop, placed.left+placed.width, bottom)
	if placed.stage.Dy() < stageLeast {
		placed.stage = ui.Zero()
	}
}

// looking says what a facing looks like on the screen.
func looking(facing art.Facing) string {
	switch facing {
	case art.FacingWest:
		return "looking left"
	case art.FacingNorth:
		return "looking up, back turned"
	case art.FacingEast:
		return "looking right"
	case art.FacingSouth:
	}

	return "looking down the screen"
}

// during says when a character shows an action's slots.
func during(action art.Action) string {
	if action == art.ActionWalk {
		return "while it takes a step"
	}

	return "while it is still"
}

// usedBy says who shows the figure: the player, when the game's settings
// chose it, and each NPC whose details did, a few by name and the rest
// counted.
func (s *State) usedBy(docs frame.Docs) string {
	var users []string
	docs.View(game.SettingsID(), func(document client.Document) {
		if settings, ok := document.Model.(*gameplugin.SettingsDocument); ok && settings.Settings.Player == s.figure {
			users = append(users, "the player")
		}
	})
	if index, ok := figureart.IndexOf(docs); ok {
		for _, entry := range index.OfFormat(npc.FormatName) {
			docs.View(entry.ID, func(document client.Document) {
				if npcDoc, isNPC := document.Model.(*npcplugin.Document); isNPC && npcDoc.NPC.Sprite == s.figure {
					users = append(users, entry.Name)
				}
			})
		}
	}
	if len(users) == 0 {
		return "Nothing shows this figure yet."
	}
	more := ""
	if len(users) > usedNames+1 {
		more = " and " + strconv.Itoa(len(users)-usedNames) + " more"
		users = users[:usedNames]
	} else if count := len(users); count > 1 {
		more = " and " + users[count-1]
		users = users[:count-1]
	}

	return "Used by " + strings.Join(users, ", ") + more + "."
}

// drawBoard draws the heading, the columns' heads, the actions' names, the
// cards and the lines about the slot in hand.
func (s *State) drawBoard(screen *ebiten.Image, docs frame.Docs, figure art.Figure) {
	placed := s.board
	heading, users := "THE FIGURE “"+figureart.Name(docs, s.figure, "Figure")+"”", s.usedBy(docs)
	if whole := heading + " · A SLOT FOR EACH ACTION AND FACING"; s.theme.LabelWidth(whole)+ui.Inset+
		s.theme.TextWidth(users) <= placed.width {
		heading = whole
	}
	s.theme.Heading(screen, heading, placed.left, ui.Inset)
	used := placed.left + s.theme.LabelWidth(heading) + ui.Inset
	s.theme.DrawText(screen, s.theme.FitText(users, placed.left+placed.width-used), used, ui.Inset-ui.Half,
		ui.ColorMuted())
	for _, facing := range art.TheFacings() {
		column := s.board.card(art.Slot{Action: art.ActionStand, Facing: facing})
		s.drawCentred(screen, artplugin.FacingLabel(facing), column, placed.heads, true, ui.ColorInk())
		looks := s.theme.Wrap(looking(facing), column.Dx())
		for line, text := range looks[:min(len(looks), placed.looks)] {
			s.drawCentred(screen, text, column, placed.heads+(line+1)*ui.LineHeight, false, ui.ColorMuted())
		}
	}
	for _, action := range art.TheActions() {
		row := s.board.card(art.Slot{Action: action, Facing: art.FacingSouth})
		top := row.Min.Y + (row.Dy()-ui.Half*ui.LineHeight)/ui.Half
		s.theme.DrawStrong(screen, artplugin.ActionLabel(action), placed.left, top, ui.ColorInk())
		for line, text := range s.theme.Wrap(during(action), labelWidth-ui.Inset) {
			s.theme.DrawText(screen, text, placed.left, top+(line+1)*ui.LineHeight, ui.ColorMuted())
		}
	}
	for _, slot := range art.TheSlots() {
		s.drawCard(screen, docs, s.art.HoldingOf(figure, slot))
	}
	s.drawSaid(screen, docs, s.art.HoldingOf(figure, s.slot))
}

// drawCentred writes a line in the middle of a card's width, cut to fit.
func (s *State) drawCentred(
	screen *ebiten.Image, text string, across image.Rectangle, top int, strong bool, ink color.Color,
) {
	if strong {
		text = s.theme.FitStrong(text, across.Dx())
		s.theme.DrawStrong(screen, text, across.Min.X+(across.Dx()-s.theme.StrongWidth(text))/ui.Half, top, ink)

		return
	}
	text = s.theme.FitText(text, across.Dx())
	s.theme.DrawText(screen, text, across.Min.X+(across.Dx()-s.theme.TextWidth(text))/ui.Half, top, ink)
}

// drawCard draws one slot's card: the picture of its sprite and the
// sprite's name, or for a slot that is empty, or whose sprite has nothing
// drawn on it yet, a dashed outline, a pale picture of what it shows in
// its place and the words for that. The slot in hand has the selection's
// outline.
func (s *State) drawCard(screen *ebiten.Image, docs frame.Docs, held figureart.Holding) {
	rect := s.board.card(held.Slot)
	inHand := held.Slot == s.slot
	if held.Drawn {
		ui.FillRound(screen, rect, ui.Radius, ui.ColorField())
		ui.StrokeRound(screen, rect, ui.Radius, ui.Hairline, ui.ColorEdge())
	} else {
		ui.FillRound(screen, rect, ui.Radius, ui.ColorDesk())
		figureart.DrawDashed(screen, rect, ui.ColorMuted())
	}
	if inHand {
		ui.StrokeRound(screen, rect, ui.Radius, inHandOutline, ui.ColorSelect())
	}
	box := image.Rect(0, 0, s.board.picture, s.board.picture).
		Add(image.Pt(rect.Min.X+(rect.Dx()-s.board.picture)/ui.Half, rect.Min.Y+cardPad))
	s.drawShown(screen, held, box)
	inner := image.Rect(rect.Min.X+cardPad, box.Max.Y+ui.Gap, rect.Max.X-cardPad, rect.Max.Y-cardPad)
	title, lines := s.cardWords(docs, held, inner.Dx())
	s.drawCentred(screen, title, inner, inner.Min.Y, inHand, ui.ColorInk())
	for line, text := range lines {
		s.drawCentred(screen, text, inner, inner.Min.Y+(line+1)*ui.LineHeight, false, ui.ColorMuted())
	}
}

// drawShown draws what a slot shows in a box: its own sprite's picture, or
// pale the one it shows in its place, with the mark of a picture turned
// over when it is.
func (s *State) drawShown(screen *ebiten.Image, held figureart.Holding, box image.Rectangle) {
	if !held.Shows {
		return
	}
	picture, ok := s.art.Picture(held.Shown.Sprite)
	if !ok {
		return
	}
	figureart.DrawPicture(screen, picture, box, held.Shown.Flipped, !held.Drawn)
	if held.Shown.Flipped {
		figureart.DrawFlipMark(screen, image.Pt(box.Max.X-figureart.FlipMark, box.Min.Y+figureart.FlipHead), ui.ColorMuted())
	}
}

// cardWords is what a card says under its picture: the sprite's name, or
// Empty, and up to two lines of what the slot shows when that is not a
// drawn sprite of its own.
func (s *State) cardWords(docs frame.Docs, held figureart.Holding, width int) (string, []string) {
	shows := "shows nothing yet"
	if held.Shows {
		shows = "shows " + figureart.Borrowed(held.Slot, held.Shown)
	}
	title, detail := "Empty", shows
	switch {
	case held.Drawn && held.Tiles > 1:
		title, detail = figureart.Name(docs, held.Sprite, "a sprite"), "the first of its "+strconv.Itoa(held.Tiles)+" tiles"
	case held.Drawn:
		title, detail = figureart.Name(docs, held.Sprite, "a sprite"), ""
	case !held.Sprite.IsZero():
		title, detail = figureart.Name(docs, held.Sprite, "a deleted sprite"), "not drawn yet: "+shows
	}
	if detail == "" {
		return title, nil
	}
	lines := s.theme.Wrap(detail, width)
	if len(lines) > textLines-1 {
		lines = lines[:textLines-1]
		lines[textLines-2] = s.theme.FitText(lines[textLines-2]+"…", width)
	}

	return title, lines
}

// saidOf is the lines under the board about the slot in hand: its name,
// and what it holds and shows.
func (s *State) saidOf(docs frame.Docs, held figureart.Holding) (string, string) {
	lead := artplugin.SlotLabel(held.Slot)
	shows := "Nothing in this figure is drawn yet, so a character it shows looks as one with no sprite does."
	if held.Shows {
		shows = "It shows " + figureart.BorrowedWhole(held.Shown) + ", by itself."
	}
	switch {
	case held.Drawn:
		return lead, " · “" + figureart.Name(docs, held.Sprite, "a sprite") + "”. Double-click the slot to draw it."
	case !held.Sprite.IsZero():
		named := figureart.Name(docs, held.Sprite, "a deleted sprite")

		return lead, " · “" + named + "”, with nothing drawn on it yet. " + shows
	}

	return lead, " · empty. " + shows + " Double-click a slot that has a sprite to draw it."
}

// drawSaid writes the lines about the slot in hand: its name strongly,
// then the rest after it when that fits on the line, and under it, over as
// many lines as there is room for, when it does not.
func (s *State) drawSaid(screen *ebiten.Image, docs frame.Docs, held figureart.Holding) {
	lead, rest := s.saidOf(docs, held)
	left, top := s.board.left, s.board.said
	s.theme.DrawStrong(screen, lead, left, top, ui.ColorInk())
	after := left + s.theme.StrongWidth(lead)
	if s.theme.TextWidth(rest) <= s.board.left+s.board.width-after {
		s.theme.DrawText(screen, rest, after, top, ui.ColorInk())

		return
	}
	room := saidLines - 1
	if s.board.stage.Empty() {
		room = max(room, (s.board.foot-top)/ui.LineHeight-1)
	}
	lines := s.theme.Wrap(sentence(strings.TrimPrefix(rest, " · ")), s.board.width)
	if len(lines) > room {
		lines = lines[:room]
		lines[room-1] = s.theme.FitText(lines[room-1]+"…", s.board.width)
	}
	for line, text := range lines {
		s.theme.DrawText(screen, text, left, top+(line+1)*ui.LineHeight, ui.ColorInk())
	}
}

// sentence starts words with a capital, as words on a line of their own
// start.
func sentence(text string) string {
	first, size := utf8.DecodeRuneInString(text)

	return string(unicode.ToUpper(first)) + text[size:]
}
