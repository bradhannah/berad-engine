package pixelview

import (
	"image"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// A character's facings (increment 85). A character that turns, an NPC or
// the player, is drawn as four tiles, one for each way it faces: south,
// west, north and east. Each has a tile of its own from the start, empty
// until painted on and never made from another. The strip shows the four
// as cards, each named by the way it faces, and the card pressed is the
// tile on the canvas. Beside them the four stand round a middle as they
// turn, each as a game shows it: one not drawn yet shows Facing south.

const (
	// facingCardW is how wide a facing's card is, for its name under its
	// picture.
	facingCardW = 104
	// turnCells is how many cells across and down the four stand in, round
	// an empty middle.
	turnCells = 3
	// facingsState is the kind of state input scripts ask of a
	// character's facings.
	facingsState = "facings"
)

// facingName names a facing as its card does.
func facingName(facing art.Facing) string { return "Facing " + facing.String() }

// facingToDraw says what goes in each of the four.
func facingToDraw(facing art.Facing) string {
	const until = " Until drawn, it shows Facing south."
	switch facing {
	case art.FacingWest:
		return "Looking left." + until
	case art.FacingNorth:
		return "Looking up the screen, back turned." + until
	case art.FacingEast:
		return "Looking right." + until
	case art.FacingSouth:
	}

	return "Looking down the screen, towards whoever plays. A character starts this way."
}

// facingInHand is the facing whose tile is in hand.
func (s *State) facingInHand() art.Facing {
	return art.TheFacings()[min(max(s.current, 0), art.FacingCount-1)]
}

// layoutFacings places the strip for a character's facings: the four with
// their names, the four as they turn at the right, and what to draw in the
// one in hand.
func (s *State) layoutFacings(lines *flow) {
	strip := &s.strip
	full := lines.right
	top := lines.y + ui.LineHeight
	strip.field = image.Rect(full-turnCells*roomCell, top, full, top+turnCells*roomCell)
	strip.fieldHeading = image.Pt(strip.field.Min.X, lines.y)
	lines.right = strip.field.Min.X - ui.Inset
	strip.pieceHeadings = append(strip.pieceHeadings, stripLabel{
		text: "YOU DRAW THESE FOUR", at: image.Pt(lines.left, lines.y),
	})
	lines.y += ui.LineHeight
	for range art.TheFacings() {
		strip.cards = append(strip.cards, tileCard{
			rect: lines.next(facingCardW, cardThumb+nameRow), less: nil, more: nil,
		})
	}
	lines.newline()
	lines.y, lines.right = max(lines.y, strip.field.Max.Y+ui.Gap), full
	// The sentence wraps where the column is narrow, and the strip keeps
	// room for the longest of the four, so that pressing a card never
	// moves the canvas.
	width, rows := lines.right-lines.left, 1
	for _, facing := range art.TheFacings() {
		rows = max(rows, len(s.theme.Wrap(facingLine(facing), width)))
	}
	for index, line := range s.theme.Wrap(facingLine(s.facingInHand()), width) {
		top := lines.y + index*ui.LineHeight
		strip.label(line, image.Rect(lines.left, top, lines.right, top+ui.LineHeight))
	}
	lines.tall = max(ui.ButtonH, rows*ui.LineHeight)
}

// facingLine is the sentence under the four for one of them: its name and
// what goes in it.
func facingLine(facing art.Facing) string { return facingName(facing) + " · " + facingToDraw(facing) }

// asFacings plans a sprite becoming a character's facings, or says why it
// cannot: from one tile, which becomes Facing south, with the other three
// made empty beside it; or from four tiles that are not pieces, which are
// kept in their order.
func (s *State) asFacings(docs frame.Docs, sprite art.Sprite, next plan) (plan, string) {
	name := s.spriteName(docs)
	switch {
	case sprite.Pieced():
		return next, "Pieces are not a character's facings. Choose One tile first: its tiles are kept."
	case len(next.tiles) == art.FacingCount:
		next.says = "Made " + name + " a character's facings: its four tiles face south, west, north and east, " +
			"in their order"

		return next, ""
	case len(next.tiles) > 1:
		return next, "A character's facings are four tiles. Start from one tile, which becomes Facing south, " +
			"or from four."
	}
	data, ok := s.emptyTile(docs, sprite)
	if !ok {
		return next, tileNotArrived
	}
	for range art.FacingCount - 1 {
		next.tiles, next.fresh = append(next.tiles, ids.ULID{}), append(next.fresh, data)
	}
	next.says = "Made " + name + " a character's facings: its tile is Facing south, with the other three to draw"

	return next, ""
}

// thumbOf is where a card's picture is: at its top, in the middle.
func thumbOf(card image.Rectangle) image.Rectangle {
	left := card.Min.X + (card.Dx()-cardThumb)/ui.Half

	return image.Rect(left, card.Min.Y, left+cardThumb, card.Min.Y+cardThumb)
}

// arrowIn returns, in a rectangle, an arrowhead pointing the way a facing
// looks, as rows or columns one pixel thick: the guide on the card of a
// facing not drawn yet. It is never part of the art.
func arrowIn(rect image.Rectangle, facing art.Facing) []image.Rectangle {
	depth := min(rect.Dx(), rect.Dy()) / (ui.Half * ui.Half)
	centre, step := ui.Center(rect), facing.Step()
	parts := make([]image.Rectangle, 0, depth)
	for along := range depth {
		// The base is widest and furthest back; the tip is in front.
		reach := depth - along
		back := along - depth/ui.Half
		if step.X != 0 {
			across := centre.X + back*step.X
			parts = append(parts, image.Rect(across, centre.Y-reach, across+1, centre.Y+reach))

			continue
		}
		down := centre.Y + back*step.Y
		parts = append(parts, image.Rect(centre.X-reach, down, centre.X+reach, down+1))
	}

	return parts
}

// drawFacings draws the strip for a character's facings: the four cards,
// each with its drawing, or while it is empty an arrow the way it looks,
// and its name; and at the right the four as they turn.
func (s *State) drawFacings(screen *ebiten.Image, sprite art.Sprite) {
	for _, heading := range s.strip.pieceHeadings {
		s.theme.Heading(screen, heading.text, heading.at.X, heading.at.Y)
	}
	s.drawCards(screen, sprite)
	tiles := sprite.Tiles()
	for index, card := range s.strip.cards {
		if index >= len(tiles) || index >= art.FacingCount {
			break
		}
		facing, thumb := art.TheFacings()[index], thumbOf(card.rect)
		if s.isBlank(tiles[index]) {
			ink := ui.ColorInk()
			ink.A = guideAlpha
			for _, part := range arrowIn(thumb, facing) {
				ui.FillRect(screen, part, ink)
			}
		}
		ink := ui.ColorMuted()
		if index == s.current {
			ink = ui.ColorInk()
		}
		name := s.theme.FitText(facingName(facing), card.rect.Dx())
		s.theme.DrawText(screen, name, card.rect.Min.X+(card.rect.Dx()-s.theme.TextWidth(name))/ui.Half,
			thumb.Max.Y+ui.Half, ink)
	}
	s.drawTurn(screen, sprite)
}

// drawTurn draws the four round an empty middle, each on the side it
// looks towards and as a game shows it: where a facing is drawn into the
// wrong card, or not drawn yet, it shows here.
func (s *State) drawTurn(screen *ebiten.Image, sprite art.Sprite) {
	turn := s.strip.field
	if turn.Empty() {
		return
	}
	s.theme.Heading(screen, "AS IT TURNS", s.strip.fieldHeading.X, s.strip.fieldHeading.Y)
	ui.FillRect(screen, turn, ui.ColorField())
	for _, facing := range art.TheFacings() {
		corner := turn.Min.Add(image.Pt(1, 1).Add(facing.Step()).Mul(roomCell))
		s.drawThumb(screen, sprite.FacingTile(facing, s.isBlank), image.Rectangle{
			Min: corner, Max: corner.Add(image.Pt(roomCell, roomCell)),
		})
	}
	ui.StrokeRect(screen, turn, ui.Hairline, ui.ColorRule())
}

// hasFacings answers input scripts about a character's facings:
// "facings:<how many>", how many of the four have something painted on
// them.
func (s *State) hasFacings(value string, docs frame.Docs) bool {
	sprite, ok := s.spriteNow(docs)

	return ok && sprite.Faced() && value == strconv.Itoa(sprite.FacingsDrawn(s.isBlank))
}
