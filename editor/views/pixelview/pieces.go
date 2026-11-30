package pixelview

import (
	"fmt"
	"image"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/client"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/ui/pen"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// A wall's pieces (increment 73). A sprite arranged as pieces is drawn a
// piece at a time: the four its author draws, and the other twelve, which
// are put together from quarters of the four unless one is drawn by hand.
// The strip lists all sixteen as each will look; the canvas shows the piece
// in hand with its cuts, itself faintly on the sides it joins, and marks
// where it joins.
const (
	// piecesState and pieceState are the kinds of state input scripts ask
	// of a wall's pieces; a piece's card is found by pieceState too.
	piecesState  = "pieces"
	pieceState   = "piece"
	pieceButtonW = 132
	// notDrawn is how strongly a piece is shown while it is only put
	// together: on the strip's cards for the four, and on the canvas.
	notDrawn = 0.55
	// handDot is the mark on the card of a piece drawn by hand.
	handDot  = 6
	cutDash  = 4
	joinMark = 3
)

// pieceCard is a piece in the strip.
type pieceCard struct {
	joins tiles.Mask
	rect  image.Rectangle
}

// theTwelve are the pieces put together from the four, in the order the
// strip lists them: the ends, the corners, then the tees.
func theTwelve() []tiles.Mask {
	north, east, south, west := tiles.North, tiles.East, tiles.South, tiles.West

	return []tiles.Mask{
		north, east, south, west, north | east, east | south, south | west, west | north,
		north | east | west, north | east | south, east | south | west, north | south | west,
	}
}

// pieceName names a piece by what it joins.
func pieceName(joins tiles.Mask) string {
	four := map[tiles.Mask]string{
		art.PieceAlone: "Alone", art.PieceAcross: "Straight across", art.PieceDown: "Straight down",
		art.PieceCross: "Cross",
	}
	if name, ofTheFour := four[joins]; ofTheFour {
		return name
	}
	var sides []string
	for _, side := range []struct {
		bit  tiles.Mask
		name string
	}{{tiles.North, "north"}, {tiles.East, "east"}, {tiles.South, "south"}, {tiles.West, "west"}} {
		if joins.Has(side.bit) {
			sides = append(sides, side.name)
		}
	}
	shape := "Tee"
	switch len(sides) {
	case 1:
		return "End, joins " + sides[0]
	case ui.Half:
		shape = "Corner"
	}

	return shape + ", joins " + strings.Join(sides[:len(sides)-1], ", ") + " and " + sides[len(sides)-1]
}

// pieces reports whether the sprite is arranged as a wall's pieces.
func (s *State) pieces(docs frame.Docs) (art.Sprite, bool) {
	sprite, ok := s.spriteNow(docs)

	return sprite, ok && sprite.Arrange == art.ArrangePieces
}

// putTogether reports whether the piece in hand has no tile of its own, so
// the canvas shows it put together and there is nothing to paint on.
func (s *State) putTogether(docs frame.Docs) bool {
	sprite, pieced := s.pieces(docs)
	if !pieced {
		return false
	}
	_, drawn := sprite.PieceTile(s.strip.piece)

	return !drawn
}

// syncPiece keeps the tile in hand the one drawn for the piece in hand, or
// the first while that piece is only put together; a sprite arranged
// another way has no piece in hand.
func (s *State) syncPiece(sprite art.Sprite) {
	if sprite.Arrange != art.ArrangePieces {
		s.strip.piece = art.PieceAlone

		return
	}
	s.current = 0
	if tile, drawn := sprite.PieceTile(s.strip.piece); drawn {
		s.current = max(slices.Index(sprite.Tiles(), tile), 0)
	}
}

// layoutPieces places the strip for a wall's pieces: the four, the twelve,
// what the piece in hand is, and the button that draws it by hand or puts
// it together again.
func (s *State) layoutPieces(lines *flow, sprite art.Sprite) {
	strip := &s.strip
	group := func(title string, pieces []tiles.Mask) {
		strip.pieceHeadings = append(strip.pieceHeadings, stripLabel{text: title, at: image.Pt(lines.left, lines.y)})
		lines.y += ui.LineHeight
		for _, joins := range pieces {
			strip.pieceCards = append(strip.pieceCards, pieceCard{joins: joins, rect: lines.next(cardWidth, cardThumb)})
		}
		lines.newline()
	}
	group("YOU DRAW THESE FOUR", art.TheFour())
	group("PUT TOGETHER FROM THEIR QUARTERS", theTwelve())
	_, drawn := sprite.PieceTile(strip.piece)
	four := art.IsOfTheFour(strip.piece)
	switch {
	case !drawn && four:
		strip.drawPiece.Label = "Draw it"
		strip.drawPiece.Rect = lines.next(pieceButtonW, ui.ButtonH)
	case !drawn:
		strip.drawPiece.Label = "Draw it by hand"
		strip.drawPiece.Rect = lines.next(pieceButtonW, ui.ButtonH)
	case strip.piece != art.PieceAlone && four:
		strip.dropPiece.Label = "Take it away"
		strip.dropPiece.Rect = lines.next(pieceButtonW, ui.ButtonH)
	case strip.piece != art.PieceAlone:
		strip.dropPiece.Label = "Put together again"
		strip.dropPiece.Rect = lines.next(pieceButtonW, ui.ButtonH)
	}
	strip.label(pieceName(strip.piece)+" · "+howDrawn(sprite, strip.piece), lines.next(lines.right-lines.x, ui.ButtonH))
	lines.tall = ui.ButtonH
}

// howDrawn says how a piece comes to look as it does.
func howDrawn(sprite art.Sprite, joins tiles.Mask) string {
	_, drawn := sprite.PieceTile(joins)
	switch {
	case drawn && art.IsOfTheFour(joins):
		return "one of the four you draw"
	case drawn:
		return "drawn by hand, so used as drawn"
	case art.IsOfTheFour(joins):
		return "not drawn yet: it looks as Alone does"
	}

	return "put together from the four"
}

// updatePieces handles the strip for a wall's pieces: a card pressed takes
// its piece in hand, and the button draws it by hand or puts it together
// again.
func (s *State) updatePieces(input *ui.Input, ctx *frame.Context, sprite art.Sprite) {
	strip := &s.strip
	switch {
	case strip.drawPiece.Update(input):
		s.drawByHand(ctx, sprite)

		return
	case strip.dropPiece.Update(input):
		s.putBack(ctx, sprite)

		return
	}
	for _, card := range strip.pieceCards {
		if input.Pressed && input.Cursor.In(card.rect) {
			strip.piece = card.joins
			s.syncPiece(sprite)
		}
	}
}

// tileOf reads one of the sprite's tiles from the window's copy.
func (s *State) tileOf(docs frame.Docs, tileID ids.ULID) *art.Tile {
	var held *art.Tile
	docs.View(tileID, func(document client.Document) {
		if tileDoc, isTile := document.Model.(*artplugin.TileDocument); isTile {
			held = tileDoc.Tile
		}
	})

	return held
}

// drawByHand gives the piece in hand a tile of its own, which starts as
// the piece looks put together, so nothing on any map changes until it is
// painted on.
func (s *State) drawByHand(ctx *frame.Context, sprite art.Sprite) {
	joins := s.strip.piece
	if _, drawn := sprite.PieceTile(joins); drawn {
		return
	}
	started, err := sprite.PutTogether(joins, func(tileID ids.ULID) *art.Tile { return s.tileOf(ctx.Docs, tileID) })
	if err != nil {
		ctx.Frame.Refuse("The sprite's tiles have not all arrived yet")

		return
	}
	data, err := started.Encode()
	if err != nil {
		ctx.Frame.Status(err.Error())

		return
	}
	next := planFrom(sprite)
	next.tiles, next.fresh = append(next.tiles, ids.ULID{}), append(next.fresh, data)
	next.pieces = append(next.pieces, int(joins))
	next.inHand = len(next.tiles) - 1
	name := s.spriteName(ctx.Docs)
	next.says = fmt.Sprintf("Drew %s of %s by hand, starting as it was put together", pieceName(joins), name)
	if art.IsOfTheFour(joins) {
		next.says = fmt.Sprintf("Started %s of %s, as Alone looks", pieceName(joins), name)
	}
	s.rearrange(ctx, next)
}

// putBack takes away the tile drawn for the piece in hand, so the piece is
// put together again. Undo brings the drawing back.
func (s *State) putBack(ctx *frame.Context, sprite art.Sprite) {
	joins := s.strip.piece
	tile, drawn := sprite.PieceTile(joins)
	place := slices.Index(sprite.More, tile)
	if !drawn || joins == art.PieceAlone || place < 0 {
		return
	}
	next := planFrom(sprite)
	next.tiles = slices.Delete(next.tiles, place+1, place+ui.Half)
	next.pieces = slices.Delete(next.pieces, place, place+1)
	next.gone, next.inHand = []ids.ULID{tile}, 0
	name := s.spriteName(ctx.Docs)
	next.says = fmt.Sprintf("Put %s of %s together again", pieceName(joins), name)
	if art.IsOfTheFour(joins) {
		next.says = fmt.Sprintf("Took %s away from %s", pieceName(joins), name)
	}
	s.rearrange(ctx, next)
}

// drawPiece draws a piece of the sprite as a map shows it, to fill a
// rectangle: the tile drawn for it, or the quarters it is put together
// from, each from its own tile.
func (s *State) drawPiece(
	area *ebiten.Image, sprite art.Sprite, joins tiles.Mask, rect image.Rectangle, strength float32,
) {
	first, made := s.shots[sprite.Tile]
	if !made || first.Size() == 0 {
		return
	}
	size := first.Size()
	for _, part := range sprite.PieceParts(joins, size) {
		shown, held := s.shots[part.Tile]
		if !held || shown.Image() == nil {
			continue
		}
		source, ok := shown.Image().SubImage(part.Rect).(*ebiten.Image)
		if !ok {
			continue
		}
		var place ebiten.DrawImageOptions
		across, down := float64(rect.Dx())/float64(size), float64(rect.Dy())/float64(size)
		place.GeoM.Scale(across, down)
		place.GeoM.Translate(float64(rect.Min.X)+float64(part.Rect.Min.X)*across,
			float64(rect.Min.Y)+float64(part.Rect.Min.Y)*down)
		if min(across, down)*pen.Scale() < 1 {
			place.Filter = ebiten.FilterLinear
		}
		place.ColorScale.ScaleAlpha(strength)
		pen.DrawImage(area, source, &place)
	}
}

// drawPieceSheet draws the canvas for a wall's piece: itself faintly on
// each side it joins, as a run of the wall would show it, then the piece
// over its checkerboard, fainter while it is only put together.
func (s *State) drawPieceSheet(area *ebiten.Image, sprite art.Sprite, size int) {
	joins := s.strip.piece
	beside := map[tiles.Mask]image.Point{
		tiles.North: image.Pt(0, -1), tiles.East: image.Pt(1, 0), tiles.South: image.Pt(0, 1), tiles.West: image.Pt(-1, 0),
	}
	for side, place := range beside {
		if joins.Has(side) {
			s.drawPiece(area, sprite, joins, s.placeRect(place, size), faintShown)
		}
	}
	rect := s.placeRect(image.Pt(0, 0), size)
	var place ebiten.DrawImageOptions
	place.GeoM.Translate(float64(rect.Min.X), float64(rect.Min.Y))
	pen.DrawImage(area, s.checkerboard(rect.Size()), &place)
	strength := float32(fullShown)
	if _, drawn := sprite.PieceTile(joins); !drawn {
		strength = notDrawn
	}
	s.drawPiece(area, sprite, joins, rect, strength)
}

// drawPieceMarks draws over the piece where it is cut into quarters, in
// dashes, and where it joins a neighbour, in blue along that edge.
func (s *State) drawPieceMarks(area *ebiten.Image, size int) {
	rect := s.placeRect(image.Pt(0, 0), size)
	cut := size / ui.Half * max(s.zoom, 1)
	for at := 0; at < rect.Dx(); at += ui.Half * cutDash {
		ui.FillRect(area, image.Rect(rect.Min.X+at, rect.Min.Y+cut, rect.Min.X+min(at+cutDash, rect.Dx()), rect.Min.Y+cut+1),
			ui.ColorInk())
		ui.FillRect(area, image.Rect(rect.Min.X+cut, rect.Min.Y+at, rect.Min.X+cut+1, rect.Min.Y+min(at+cutDash, rect.Dy())),
			ui.ColorInk())
	}
	edges := map[tiles.Mask]image.Rectangle{
		tiles.North: image.Rect(rect.Min.X, rect.Min.Y, rect.Max.X, rect.Min.Y+joinMark),
		tiles.South: image.Rect(rect.Min.X, rect.Max.Y-joinMark, rect.Max.X, rect.Max.Y),
		tiles.West:  image.Rect(rect.Min.X, rect.Min.Y, rect.Min.X+joinMark, rect.Max.Y),
		tiles.East:  image.Rect(rect.Max.X-joinMark, rect.Min.Y, rect.Max.X, rect.Max.Y),
	}
	for side, edge := range edges {
		if s.strip.piece.Has(side) {
			ui.FillRect(area, edge, ui.ColorSelect())
		}
	}
}

// drawPieceCards draws the strip's sixteen cards: each piece as it will
// look, ringed when it is the one in hand, fainter while one of the four
// is not drawn yet, and with a dot when one of the twelve is drawn by
// hand.
func (s *State) drawPieceCards(screen *ebiten.Image, sprite art.Sprite) {
	for _, heading := range s.strip.pieceHeadings {
		s.theme.Heading(screen, heading.text, heading.at.X, heading.at.Y)
	}
	for _, card := range s.strip.pieceCards {
		left := card.rect.Min.X + (card.rect.Dx()-cardThumb)/ui.Half
		thumb := image.Rect(left, card.rect.Min.Y, left+cardThumb, card.rect.Min.Y+cardThumb)
		ui.FillRect(screen, thumb, ui.ColorField())
		_, drawn := sprite.PieceTile(card.joins)
		four := art.IsOfTheFour(card.joins)
		strength := float32(fullShown)
		if four && !drawn {
			strength = notDrawn
		}
		s.drawPiece(screen, sprite, card.joins, thumb, strength)
		if card.joins == s.strip.piece {
			ui.StrokeRect(screen, thumb.Inset(-ringWidth), ringWidth, ui.ColorSelect())
		} else {
			ui.StrokeRect(screen, thumb, ui.Hairline, ui.ColorRule())
		}
		if drawn && !four {
			dot := image.Rect(thumb.Max.X-handDot, thumb.Min.Y, thumb.Max.X, thumb.Min.Y+handDot)
			ui.FillRect(screen, dot, ui.ColorInk())
		}
	}
	if !s.strip.drawPiece.Rect.Empty() {
		s.strip.drawPiece.Draw(screen, s.theme)
	}
	if !s.strip.dropPiece.Rect.Empty() {
		s.strip.dropPiece.Draw(screen, s.theme)
	}
}

// locatePiece finds a piece's card, "piece:<what it joins>", a number from
// 0 for Alone to 15 for Cross.
func (t *tileStrip) locatePiece(value string) (image.Point, bool) {
	joins, err := strconv.Atoi(value)
	for _, card := range t.pieceCards {
		if err == nil && int(card.joins) == joins {
			return ui.Center(card.rect), true
		}
	}

	return image.Pt(0, 0), false
}

// hasPieces answers input scripts about a wall's pieces:
// "pieces:<four>+<by hand>", how many of the four are drawn and how many
// more by hand; and "piece:<what it joins>=<state>", the piece in hand and
// whether it is "drawn" or put "together".
func (s *State) hasPieces(kind, value string, docs frame.Docs) bool {
	sprite, pieced := s.pieces(docs)
	if !pieced {
		return false
	}
	if kind == piecesState {
		four, byHand := sprite.PiecesDrawn()

		return value == strconv.Itoa(four)+"+"+strconv.Itoa(byHand)
	}
	state := "together"
	if _, drawn := sprite.PieceTile(s.strip.piece); drawn {
		state = "drawn"
	}

	return value == strconv.Itoa(int(s.strip.piece))+"="+state
}
