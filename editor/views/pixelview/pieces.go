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
// piece at a time. Its author draws four: each has a tile of its own from
// the start, empty until painted on and never made from another, with its
// name and a guide to what goes in it. The other twelve are put together
// from quarters of the four, unless one is drawn by hand. The strip lists
// all sixteen; the canvas shows the piece in hand with its cuts, the edges
// it joins across, and itself faintly on those sides.
const (
	// piecesState and pieceState are the kinds of state input scripts ask
	// of a wall's pieces; a piece's card is found by pieceState too.
	piecesState  = "pieces"
	pieceState   = "piece"
	pieceButtonW = 132
	// fourCardW is how wide a card of one of the four is, for its name
	// under its picture.
	fourCardW = 104
	nameRow   = 18
	// The room the strip shows a wall's pieces in is so many cells across
	// and down, each a tile at its own size.
	roomCols = 9
	roomRows = 5
	roomCell = 24
	// notDrawn is how strongly a piece is shown while it is only put
	// together.
	notDrawn = 0.55
	// handDot is the mark on the card of a piece drawn by hand.
	handDot  = 6
	cutDash  = 4
	joinMark = 4
	// guideCore is the least a guide's middle is across, in points, and
	// guideAlpha how strongly the guide is drawn.
	guideCore  = 4
	guideAlpha = 0x38
)

// The states of a piece, as input scripts name them.
const (
	stateDrawn    = "drawn"
	stateEmpty    = "empty"
	stateTogether = "together"
)

// pieceCard is a piece in the strip: what it joins, where its card is, and
// for one of the four the name under it.
type pieceCard struct {
	joins tiles.Mask
	rect  image.Rectangle
	name  string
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

// sidesOf names the sides a piece joins, as an author sees them on the
// canvas.
func sidesOf(joins tiles.Mask) []string {
	var sides []string
	for _, side := range []struct {
		bit  tiles.Mask
		name string
	}{{tiles.North, "up"}, {tiles.East, "right"}, {tiles.South, "down"}, {tiles.West, "left"}} {
		if joins.Has(side.bit) {
			sides = append(sides, side.name)
		}
	}

	return sides
}

// pieceName names a piece: one of the four by its name, another by its
// shape and the sides it joins.
func pieceName(joins tiles.Mask) string {
	four := map[tiles.Mask]string{
		art.PieceAlone: "Alone", art.PieceAcross: "Straight across", art.PieceDown: "Straight down",
		art.PieceCross: "Cross", art.PieceMiddle: "Middle",
	}
	if name, ofTheFour := four[joins]; ofTheFour {
		return name
	}
	sides := sidesOf(joins)
	shape := "Tee"
	switch len(sides) {
	case 1:
		return "End, joins " + sides[0]
	case ui.Half:
		shape = "Corner"
	}

	return shape + ", joins " + strings.Join(sides[:len(sides)-1], ", ") + " and " + sides[len(sides)-1]
}

// whatToDraw says what goes in each of the four.
func whatToDraw(joins tiles.Mask) string {
	words := map[tiles.Mask]string{
		art.PieceAcross: "Joins left and right. Draw the wall from the left edge to the right edge.",
		art.PieceDown:   "Joins up and down. Draw the wall from the top edge to the bottom edge.",
		art.PieceCross:  "Joins all four. Draw where four walls meet, reaching every edge.",
	}
	if said, straightOrCross := words[joins]; straightOrCross {
		return said
	}

	return "Joins nothing: a wall of one cell. Its corners are the outside of every corner and the end of every wall, " +
		"so draw it as thick as the straights."
}

// roomWalls are the wall cells of the small room the strip shows a wall's
// pieces in: a building of four rooms, whose walls make every corner, a
// tee each way and a crossing; a stub that ends; and a post by itself.
func roomWalls() map[image.Point]bool {
	// The building is side cells each way; the stub leaves its middle on
	// the right, and the post stands two cells beyond it.
	const side, stub, post = 4, 5, 7
	walls := map[image.Point]bool{image.Pt(stub, ui.Half): true, image.Pt(post, 1): true}
	for along := 0; along <= side; along++ {
		for _, cell := range []image.Point{
			image.Pt(along, 0), image.Pt(along, ui.Half), image.Pt(along, side), image.Pt(0, along),
			image.Pt(ui.Half, along), image.Pt(side, along),
		} {
			walls[cell] = true
		}
	}

	return walls
}

// drawRoom draws the small room with the wall's pieces as a map would show
// them, each cell the piece for what it joins there: where a corner, an end
// or a tee is put together badly, it shows here as it is drawn.
func (s *State) drawRoom(screen *ebiten.Image, sprite art.Sprite) {
	room := s.strip.field
	if room.Empty() {
		return
	}
	s.theme.Heading(screen, "AS A ROOM", s.strip.fieldHeading.X, s.strip.fieldHeading.Y)
	ui.FillRect(screen, room, ui.ColorField())
	walls := roomWalls()
	for cell := range walls {
		joins := tiles.MaskOf(walls[cell.Add(image.Pt(0, -1))], walls[cell.Add(image.Pt(1, 0))],
			walls[cell.Add(image.Pt(0, 1))], walls[cell.Add(image.Pt(-1, 0))])
		corner := room.Min.Add(cell.Mul(roomCell))
		if size := s.shotSize(sprite); size > 0 {
			s.drawParts(screen, s.partsShown(sprite, sprite.PieceParts(joins, size, s.isBlank), &cell), size,
				image.Rectangle{Min: corner, Max: corner.Add(image.Pt(roomCell, roomCell))}, fullShown)
		}
	}
	ui.StrokeRect(screen, room, ui.Hairline, ui.ColorRule())
}

// pieces reports whether the sprite is arranged as pieces, a wall's or a
// ground's.
func (s *State) pieces(docs frame.Docs) (art.Sprite, bool) {
	sprite, ok := s.spriteNow(docs)

	return sprite, ok && sprite.Pieced()
}

// putTogether reports whether the piece in hand has no tile of its own, so
// the canvas shows it put together and there is nothing to paint on.
func (s *State) putTogether(docs frame.Docs) bool {
	sprite, pieced := s.pieces(docs)
	if !pieced {
		return false
	}
	_, held := sprite.PieceTile(s.strip.piece)

	return !held
}

// syncPiece keeps the tile in hand the one of the piece in hand, or the
// first while that piece is only put together; a sprite arranged another
// way has no piece in hand.
func (s *State) syncPiece(sprite art.Sprite) {
	if !sprite.Pieced() || !offered(sprite, s.strip.piece) {
		s.strip.piece = art.PieceAlone
	}
	if !sprite.Pieced() {
		return
	}
	s.current = 0
	if tile, held := sprite.PieceTile(s.strip.piece); held {
		s.current = max(slices.Index(sprite.Tiles(), tile), 0)
	}
}

// noteBlank notes which of the sprite's tiles have nothing painted on
// them, as the strip is laid out.
func (s *State) noteBlank(docs frame.Docs, sprite art.Sprite) {
	s.strip.blank = map[ids.ULID]bool{}
	for _, tileID := range sprite.Tiles() {
		if tile := s.tileOf(docs, tileID); tile != nil {
			s.strip.blank[tileID] = tile.Empty()
		}
	}
}

// isBlank reports whether a tile had nothing painted on it when the strip
// was laid out.
func (s *State) isBlank(tile ids.ULID) bool { return s.strip.blank[tile] }

// stateOf says how a piece stands: drawn, with something painted on its
// own tile; empty, its tile waiting to be painted; or put together, with
// no tile of its own.
func (s *State) stateOf(sprite art.Sprite, joins tiles.Mask) string {
	tile, held := sprite.PieceTile(joins)
	switch {
	case !held:
		return stateTogether
	case s.isBlank(tile):
		return stateEmpty
	}

	return stateDrawn
}

// layoutPieces places the strip for a wall's pieces: the four with their
// names, the twelve, what the piece in hand is, and for one with no tile
// the button that gives it one.
func (s *State) layoutPieces(lines *flow, sprite art.Sprite) {
	strip := &s.strip
	heading := func(title string) {
		strip.pieceHeadings = append(strip.pieceHeadings, stripLabel{text: title, at: image.Pt(lines.left, lines.y)})
		lines.y += ui.LineHeight
	}
	// The room stands at the strip's right, beside the four and the
	// twelve, which keep to its left.
	full := lines.right
	roomTop := lines.y + ui.LineHeight
	strip.field = image.Rect(full-roomCols*roomCell, roomTop, full, roomTop+roomRows*roomCell)
	strip.fieldHeading = image.Pt(strip.field.Min.X, lines.y)
	lines.right = strip.field.Min.X - ui.Inset
	heading("YOU DRAW THESE FOUR")
	for _, joins := range art.TheFour() {
		strip.pieceCards = append(strip.pieceCards, pieceCard{
			joins: joins, rect: lines.next(fourCardW, cardThumb+nameRow), name: pieceName(joins),
		})
	}
	lines.newline()
	heading("THE EDITOR MAKES THESE TWELVE FROM THEIR QUARTERS")
	for _, joins := range theTwelve() {
		strip.pieceCards = append(strip.pieceCards, pieceCard{joins: joins, rect: lines.next(cardWidth, cardThumb), name: ""})
	}
	lines.newline()
	lines.y, lines.right = max(lines.y, strip.field.Max.Y+ui.Gap), full
	// The buttons are for the twelve alone: one of the four is always its
	// author's to paint, with nothing to press first.
	switch state := s.stateOf(sprite, strip.piece); {
	case ownPiece(sprite, strip.piece):
	case state == stateTogether:
		strip.drawPiece.Label = "Draw it by hand"
		strip.drawPiece.Rect = lines.next(pieceButtonW, ui.ButtonH)
	default:
		strip.dropPiece.Label = "Put together again"
		strip.dropPiece.Rect = lines.next(pieceButtonW, ui.ButtonH)
	}
	strip.label(s.pieceLine(sprite), lines.next(lines.right-lines.x, ui.ButtonH))
	lines.tall = ui.ButtonH
}

// pieceLine says what the piece in hand is, and for one of the four what
// to draw in it.
func (s *State) pieceLine(sprite art.Sprite) string {
	joins := s.strip.piece
	state := s.stateOf(sprite, joins)
	if sprite.Arrange == art.ArrangeGroundPieces {
		return pieceName(joins) + " · " + groundToDraw(joins)
	}
	if art.IsOfTheFour(joins) {
		return pieceName(joins) + " · " + whatToDraw(joins)
	}
	if state == stateTogether {
		return pieceName(joins) + " · put together from the four. Nothing to draw."
	}

	return pieceName(joins) + " · drawn by hand, so used as drawn"
}

// updatePieces handles the strip for a wall's pieces: a card pressed takes
// its piece in hand, and the button gives a piece a tile or takes it away.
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
		if !input.Pressed || !input.Cursor.In(card.rect) {
			continue
		}
		strip.piece = card.joins
		s.syncPiece(sprite)
		if _, held := sprite.PieceTile(card.joins); !held && ownPiece(sprite, card.joins) {
			// A sprite made before each of the four had a tile from the
			// start is given the one it lacks, empty, as it is taken in
			// hand: one of the four is never waited for.
			s.drawByHand(ctx, sprite)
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

// emptyTile returns the saved data of a tile with nothing painted on it,
// the size of the sprite's first.
func (s *State) emptyTile(docs frame.Docs, sprite art.Sprite) ([]byte, bool) {
	first := s.tileOf(docs, sprite.Tile)
	if first == nil {
		return nil, false
	}
	blank, err := art.NewTile(first.Size())
	if err != nil {
		return nil, false
	}
	data, err := blank.Encode()

	return data, err == nil
}

// asPieces plans a sprite of one tile becoming a wall's pieces: its tile is
// the piece that joins nothing, and the other three of the four are made
// with it, each empty and its author's to draw. None is made from another.
func (s *State) asPieces(docs frame.Docs, sprite art.Sprite, next plan) (plan, bool) {
	data, ok := s.emptyTile(docs, sprite)
	if !ok {
		return next, false
	}
	for _, joins := range art.TheFour()[1:] {
		next.add(data)
		next.pieces = append(next.pieces, int(joins))
	}

	return next, true
}

// drawByHand gives the piece in hand a tile of its own. One of the twelve
// starts as it looks put together, so no map changes until it is painted
// on. One of the four starts empty: it is never made from another.
func (s *State) drawByHand(ctx *frame.Context, sprite art.Sprite) {
	joins := s.strip.piece
	if _, held := sprite.PieceTile(joins); held {
		return
	}
	name := s.spriteName(ctx.Docs)
	next := planFrom(sprite)
	next.says = fmt.Sprintf("Started %s of %s, empty", pieceName(joins), name)
	data, ready := s.emptyTile(ctx.Docs, sprite)
	if !ownPiece(sprite, joins) {
		started, err := sprite.PutTogether(joins, func(tileID ids.ULID) *art.Tile { return s.tileOf(ctx.Docs, tileID) })
		if err == nil {
			data, err = started.Encode()
		}
		ready = err == nil
		next.says = fmt.Sprintf("Drew %s of %s by hand, starting as it was put together", pieceName(joins), name)
	}
	if !ready {
		ctx.Frame.Refuse("The sprite's tiles have not all arrived yet")

		return
	}
	next.add(data)
	next.pieces = append(next.pieces, int(joins))
	next.inHand = len(next.tiles) - 1
	s.rearrange(ctx, next)
}

// putBack takes away the tile drawn by hand for one of the twelve, so the
// piece is put together again. Undo brings the drawing back.
func (s *State) putBack(ctx *frame.Context, sprite art.Sprite) {
	joins := s.strip.piece
	tile, held := sprite.PieceTile(joins)
	place := slices.Index(sprite.More, tile)
	if !held || art.IsOfTheFour(joins) || place < 0 {
		return
	}
	next := planFrom(sprite)
	next.drop(place + 1)
	next.pieces = slices.Delete(next.pieces, place, place+1)
	next.inHand = 0
	next.says = fmt.Sprintf("Put %s of %s together again", pieceName(joins), s.spriteName(ctx.Docs))
	s.rearrange(ctx, next)
}

// drawPiece draws a piece of the sprite as a map shows it, to fill a
// rectangle: the tile drawn for it, or the quarters it is put together
// from, each from its own tile.
func (s *State) drawPiece(
	area *ebiten.Image, sprite art.Sprite, joins tiles.Mask, rect image.Rectangle, strength float32,
) {
	if size := s.shotSize(sprite); size > 0 {
		s.drawParts(area, s.partsShown(sprite, sprite.PieceParts(joins, size, s.isBlank), nil), size, rect, strength)
	}
}

// shotSize is how many pixels across the sprite's tiles are, or 0 until
// the first is drawn.
func (s *State) shotSize(sprite art.Sprite) int {
	first, made := s.shots[sprite.Tile]
	if !made {
		return 0
	}

	return first.Size()
}

// drawParts draws the parts of a cell's pieces to fill a rectangle, each
// from its own tile, of a size, and in its own place.
func (s *State) drawParts(
	area *ebiten.Image, parts []art.PiecePart, size int, rect image.Rectangle, strength float32,
) {
	for _, part := range parts {
		shown, held := s.shots[part.Tile]
		if !held || shown.Image() == nil {
			continue
		}
		source, ok := shown.Image().SubImage(part.Source()).(*ebiten.Image)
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

// drawGuide draws, in a rectangle, about where a piece's wall goes: a
// middle with an arm to each side it joins, as a wall with no art is drawn
// on a map. It is a guide to an empty piece and never part of its art.
func drawGuide(area *ebiten.Image, joins tiles.Mask, rect image.Rectangle) {
	ink := ui.ColorInk()
	ink.A = guideAlpha
	for _, part := range shadowIn(rect, joins, guideCore) {
		ui.FillRect(area, part, ink)
	}
}

// drawPieceSheet draws the canvas for a wall's piece. A piece with a tile
// of its own shows that tile, over its shadow and its checkerboard, so the
// shadow shows wherever nothing is painted; once painted, with itself
// faintly on each side it joins, as a run of the wall would show it. A
// piece with no tile is shown put together, fainter, and cannot be painted
// on.
func (s *State) drawPieceSheet(area *ebiten.Image, sprite art.Sprite, size int) {
	joins := s.strip.piece
	rect := s.placeRect(image.Pt(0, 0), size)
	tile, held := sprite.PieceTile(joins)
	beside := map[tiles.Mask]image.Point{
		tiles.North: image.Pt(0, -1), tiles.East: image.Pt(1, 0), tiles.South: image.Pt(0, 1), tiles.West: image.Pt(-1, 0),
	}
	for side, place := range beside {
		switch {
		case !joins.Has(side):
		case held && !s.isBlank(tile):
			s.drawOne(area, s.showing(sprite, tile), s.placeRect(place, size), faintShown)
		case !held:
			s.drawPiece(area, sprite, joins, s.placeRect(place, size), faintShown)
		}
	}
	if held {
		// The shadow goes under the piece's own pixels, so it stays where
		// nothing is painted yet (increment 75).
		s.drawBoard(area, rect, fullShown)
		s.drawShadow(area, joins, size)
		s.drawArt(area, s.showing(sprite, tile), rect, fullShown)
		if before, onion := s.before(sprite, s.current); onion {
			s.drawArt(area, before, rect, onionShown)
		}

		return
	}
	var place ebiten.DrawImageOptions
	place.GeoM.Translate(float64(rect.Min.X), float64(rect.Min.Y))
	pen.DrawImage(area, s.checkerboard(rect.Size()), &place)
	s.drawPiece(area, sprite, joins, rect, notDrawn)
}

// drawPieceMarks draws over the piece where it is cut into quarters, in
// dashes, and the edges it joins across, in blue: the art runs up to
// those.
func (s *State) drawPieceMarks(area *ebiten.Image, size int) {
	rect := s.placeRect(image.Pt(0, 0), size)
	cut := size / ui.Half * max(s.zoom, 1)
	for at := 0; at < rect.Dx(); at += ui.Half * cutDash {
		ui.FillRect(area, image.Rect(rect.Min.X+at, rect.Min.Y+cut, rect.Min.X+min(at+cutDash, rect.Dx()), rect.Min.Y+cut+1),
			ui.ColorInk())
		ui.FillRect(area, image.Rect(rect.Min.X+cut, rect.Min.Y+at, rect.Min.X+cut+1, rect.Min.Y+min(at+cutDash, rect.Dy())),
			ui.ColorInk())
	}
	for side, edge := range joinEdges(rect, joinMark) {
		if s.strip.piece.Has(side) {
			ui.FillRect(area, edge, ui.ColorSelect())
		}
	}
}

// joinEdges returns the strip along each edge of a rectangle, by the side
// it is on, so thick.
func joinEdges(rect image.Rectangle, thick int) map[tiles.Mask]image.Rectangle {
	return map[tiles.Mask]image.Rectangle{
		tiles.North: image.Rect(rect.Min.X, rect.Min.Y, rect.Max.X, rect.Min.Y+thick),
		tiles.South: image.Rect(rect.Min.X, rect.Max.Y-thick, rect.Max.X, rect.Max.Y),
		tiles.West:  image.Rect(rect.Min.X, rect.Min.Y, rect.Min.X+thick, rect.Max.Y),
		tiles.East:  image.Rect(rect.Max.X-thick, rect.Min.Y, rect.Max.X, rect.Max.Y),
	}
}

// drawPieceCards draws the strip's sixteen cards. One of the four shows
// its own drawing, or while it is empty the guide to what goes in it, with
// the edges it joins in blue and its name under it. One of the twelve
// shows how it is put together, with a dot when it is drawn by hand. A
// piece painted past its shadow has a red mark at its other corner. The
// piece in hand is ringed.
func (s *State) drawPieceCards(screen *ebiten.Image, sprite art.Sprite) {
	for _, heading := range s.strip.pieceHeadings {
		s.theme.Heading(screen, heading.text, heading.at.X, heading.at.Y)
	}
	for _, card := range s.strip.pieceCards {
		left := card.rect.Min.X + (card.rect.Dx()-cardThumb)/ui.Half
		thumb := image.Rect(left, card.rect.Min.Y, left+cardThumb, card.rect.Min.Y+cardThumb)
		ui.FillRect(screen, thumb, ui.ColorField())
		state := s.stateOf(sprite, card.joins)
		four := ownPiece(sprite, card.joins)
		s.drawCardPicture(screen, sprite, card.joins, thumb)
		if card.joins == s.strip.piece {
			ui.StrokeRect(screen, thumb.Inset(-ringWidth), ringWidth, ui.ColorSelect())
		} else {
			ui.StrokeRect(screen, thumb, ui.Hairline, ui.ColorRule())
		}
		if state != stateTogether && !four {
			dot := image.Rect(thumb.Max.X-handDot, thumb.Min.Y, thumb.Max.X, thumb.Min.Y+handDot)
			ui.FillRect(screen, dot, ui.ColorInk())
		}
		if len(s.pastOf(card.joins)) > 0 {
			ui.FillRect(screen, image.Rect(thumb.Min.X, thumb.Min.Y, thumb.Min.X+pastDot, thumb.Min.Y+pastDot), ui.ColorWarn())
		}
		if card.name != "" {
			ink := ui.ColorMuted()
			if card.joins == s.strip.piece {
				ink = ui.ColorInk()
			}
			name := s.theme.FitText(card.name, card.rect.Dx())
			s.theme.DrawText(screen, name, card.rect.Min.X+(card.rect.Dx()-s.theme.TextWidth(name))/ui.Half,
				thumb.Max.Y+ui.Half, ink)
		}
	}
	if !s.strip.drawPiece.Rect.Empty() {
		s.strip.drawPiece.Draw(screen, s.theme)
	}
	if !s.strip.dropPiece.Rect.Empty() {
		s.strip.dropPiece.Draw(screen, s.theme)
	}
	if sprite.Arrange == art.ArrangeGroundPieces {
		s.drawPatch(screen, sprite)

		return
	}
	s.drawRoom(screen, sprite)
}

// drawCardPicture draws what a piece's card shows: for one of the four not
// yet painted, the guide to what goes in it with the edges it joins in
// blue; for a piece with no tile, how it is put together; otherwise its own
// drawing.
func (s *State) drawCardPicture(screen *ebiten.Image, sprite art.Sprite, joins tiles.Mask, thumb image.Rectangle) {
	state := s.stateOf(sprite, joins)
	switch {
	case ownPiece(sprite, joins) && state != stateDrawn:
		drawGuide(screen, joins, thumb)
		for side, edge := range joinEdges(thumb, ui.Half) {
			if joins.Has(side) {
				ui.FillRect(screen, edge, ui.ColorSelect())
			}
		}
	case state == stateTogether:
		s.drawPiece(screen, sprite, joins, thumb, fullShown)
	default:
		tile, _ := sprite.PieceTile(joins)
		s.drawThumb(screen, s.showing(sprite, tile), thumb)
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

// hasPieces answers input scripts about a wall's pieces, or a ground's:
// "pieces:<four>+<by hand>", how many of the four have something painted
// on them and how many more are drawn by hand, or for a ground how many of
// its five and 0;
// "piece:<what it joins>=<state>", the piece in hand and whether it is
// "drawn", "empty" or put "together"; and
// "past:<what it joins>=<how many>", the pixels of a piece painted past
// its shadow.
func (s *State) hasPieces(kind, value string, docs frame.Docs) bool {
	sprite, pieced := s.pieces(docs)
	if !pieced {
		return false
	}
	switch kind {
	case piecesState:
		four, byHand := sprite.PiecesDrawn(s.isBlank)
		if sprite.Arrange == art.ArrangeGroundPieces {
			four, byHand = sprite.GroundPiecesDrawn(s.isBlank), 0
		}

		return value == strconv.Itoa(four)+"+"+strconv.Itoa(byHand)
	case pastState:
		return s.hasPast(value)
	}

	return value == strconv.Itoa(int(s.strip.piece))+"="+s.stateOf(sprite, s.strip.piece)
}
