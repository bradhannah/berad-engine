package figureview

import (
	"image"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"

	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/ui/pen"
	"github.com/bradhannah/berad-engine/editor/views/figureart"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
)

// Inspector geometry, in screen pixels.
const (
	// panelPicture is the side of the small picture of what the slot in
	// hand shows, and numberWidth the room a rule's number takes.
	panelPicture = 48
	numberWidth  = 28
	sectionGap   = 12
)

// style is how one of the inspector's lines is written.
type style int

const (
	styleHeading style = iota
	styleTitle
	styleBody
	styleMuted
	// styleNumber is a rule's number, on a small chip.
	styleNumber
)

// said is one line of the inspector: its words, where they start and how
// they are written.
type said struct {
	text  string
	at    image.Point
	style style
}

// panel is what the inspector says about the slot in hand, as last laid
// out: its lines, and where the small picture of what the slot shows is.
type panel struct {
	lines   []said
	picture image.Rectangle
}

func newPanel() panel { return panel{lines: nil, picture: ui.Zero()} }

// writer lays the inspector out from the top down, a line at a time.
type writer struct {
	theme       *ui.Theme
	lines       []said
	left, width int
	top         int
}

// line adds one line and moves down past it.
func (w *writer) line(text string, written style) {
	w.lines = append(w.lines, said{text: text, at: image.Pt(w.left, w.top), style: written})
	w.top += ui.LineHeight
}

// wrapped adds text broken to the panel's width, from an indent.
func (w *writer) wrapped(text string, written style, indent int) {
	for _, line := range w.theme.Wrap(text, w.width-indent) {
		w.lines = append(w.lines, said{text: line, at: image.Pt(w.left+indent, w.top), style: written})
		w.top += ui.LineHeight
	}
}

// numbered adds a rule: its number, then its words beside it.
func (w *writer) numbered(number int, text string) {
	w.lines = append(w.lines, said{text: strconv.Itoa(number), at: image.Pt(w.left, w.top), style: styleNumber})
	w.wrapped(text, styleBody, numberWidth)
}

// pictured adds text beside the small picture, and returns the picture's
// place.
func (w *writer) pictured(text string) image.Rectangle {
	box := image.Rect(w.left, w.top, w.left+panelPicture, w.top+panelPicture)
	bottom := box.Max.Y + ui.Gap
	w.wrapped(text, styleBody, panelPicture+ui.Inset)
	w.top = max(w.top, bottom)

	return box
}

// buttons places a row of buttons, each as wide as its label needs, and
// moves down past them.
func (w *writer) buttons(row ...*ui.Button) {
	across := w.left
	for _, button := range row {
		wide := w.theme.TextWidth(button.Label) + ui.Half*ui.Inset
		button.Rect = image.Rect(across, w.top, across+wide, w.top+ui.ButtonH)
		across += wide + ui.Gap
	}
	w.top += ui.ButtonH + ui.Gap
}

// emptyRules is what an empty slot shows, in the order the engine tries.
func emptyRules() []string {
	return []string{
		"West or east: its opposite, flipped left to right, if that one is drawn.",
		"Walk: what Stand shows for the same facing.",
		"Otherwise: Stand · Facing south.",
	}
}

// layoutInspector lays out what the inspector says about the slot in
// hand: what it holds or shows, the buttons that change it, and the rule
// for what an empty slot shows.
func (s *State) layoutInspector(docs frame.Docs, figure art.Figure) {
	area := frame.Inspector(s.size)
	write := writer{
		theme: s.theme, lines: s.panel.lines[:0], left: area.Min.X + ui.Inset, width: area.Dx() - ui.Half*ui.Inset,
		top: ui.Inset,
	}
	held := s.art.HoldingOf(figure, s.slot)
	write.line("SLOT IN HAND", styleHeading)
	write.line(artplugin.SlotLabel(s.slot), styleTitle)
	write.top += sectionGap
	s.newHere.Rect, s.open.Rect = ui.Zero(), ui.Zero()
	if held.Sprite.IsZero() {
		s.layoutEmpty(&write, docs, held)
	} else {
		s.layoutHolding(&write, docs, held)
	}
	write.top += sectionGap
	write.line("WHAT AN EMPTY SLOT SHOWS", styleHeading)
	for index, rule := range emptyRules() {
		write.numbered(index+1, rule)
	}
	write.top += ui.Gap
	write.wrapped("A sprite with nothing drawn on it yet counts as empty.", styleMuted, 0)
	s.panel.lines = write.lines
}

// layoutEmpty lays out an empty slot: what it shows, New sprite here and
// Choose…, and what they do.
func (s *State) layoutEmpty(write *writer, docs frame.Docs, held figureart.Holding) {
	write.line("THIS SLOT IS EMPTY", styleHeading)
	shows, takes := "It shows nothing yet: nothing in this figure is drawn.", ""
	if held.Shows {
		shows = "It shows " + figureart.BorrowedWhole(held.Shown) + "."
		takes = ", which takes the place of what it shows now"
		if held.Shown.Flipped {
			shows = "It shows " + artplugin.SlotLabel(held.Shown.From) + ", flipped left to right."
		}
	}
	s.panel.picture = write.pictured(shows)
	write.buttons(s.newHere, s.choose)
	write.wrapped("Either gives the slot a sprite of its own"+takes+". New sprite here makes “"+
		figureart.NewSpriteName(docs, s.figure, held.Slot)+"”, empty, and opens it.", styleMuted, 0)
}

// layoutHolding lays out a slot that holds a sprite: the sprite, Open and
// Choose…, and what they do.
func (s *State) layoutHolding(write *writer, docs frame.Docs, held figureart.Holding) {
	write.line("ITS SPRITE", styleHeading)
	named := "“" + figureart.Name(docs, held.Sprite, "a deleted sprite") + "”"
	switch {
	case !held.Drawn && held.Shows:
		named += " has nothing drawn on it yet, so the slot shows " + figureart.BorrowedWhole(held.Shown) + "."
	case !held.Drawn:
		named += " has nothing drawn on it yet, and nothing else in this figure is drawn."
	case held.Tiles > 1:
		named += " has " + strconv.Itoa(held.Tiles) + " tiles. A figure shows the first."
	}
	s.panel.picture = write.pictured(named)
	write.buttons(s.open, s.choose)
	write.wrapped("Open draws it in the Pixel editor, as double-clicking the slot does. The first row of Choose… is "+
		"No sprite: the slot is empty again and follows the rule below.", styleMuted, 0)
}

// drawInspector draws the inspector: its lines, the small picture of what
// the slot in hand shows, and its buttons.
func (s *State) drawInspector(screen *ebiten.Image, figure art.Figure) {
	frame.DrawInspector(screen)
	area, ok := pen.Clip(screen, frame.Inspector(s.size))
	if !ok {
		return
	}
	for _, line := range s.panel.lines {
		switch line.style {
		case styleHeading:
			s.theme.Heading(area, line.text, line.at.X, line.at.Y)
		case styleTitle:
			s.theme.DrawStrong(area, line.text, line.at.X, line.at.Y, ui.ColorInk())
		case styleBody:
			s.theme.DrawText(area, line.text, line.at.X, line.at.Y, ui.ColorInk())
		case styleMuted:
			s.theme.DrawText(area, line.text, line.at.X, line.at.Y, ui.ColorMuted())
		case styleNumber:
			ui.DrawCap(area, s.theme, line.text, line.at.X+ui.CapWidth(s.theme, line.text),
				line.at.Y+ui.TextSize/ui.Half+ui.Half, false)
		}
	}
	held := s.art.HoldingOf(figure, s.slot)
	box := s.panel.picture
	if held.Drawn {
		ui.FillRect(area, box, ui.ColorField())
		ui.StrokeRect(area, box, ui.Hairline, ui.ColorEdge())
	} else {
		ui.FillRect(area, box, ui.ColorDesk())
		figureart.DrawDashed(area, box, ui.ColorMuted())
	}
	s.drawShown(area, held, box.Inset(ui.Gap))
	for _, button := range []*ui.Button{s.newHere, s.choose, s.open} {
		if !button.Rect.Empty() {
			button.Draw(area, s.theme)
		}
	}
}
