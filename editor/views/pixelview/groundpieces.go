package pixelview

import (
	"image"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// A ground's pieces (increment 77). A ground with an edge, such as water,
// is drawn as five pieces: the four a wall has, named by which of its
// sides have more of the same ground, and Middle, with the same ground all
// round. Each has a tile of its own from the start, empty until painted
// on, and none is made from another or drawn by hand besides. A map shows
// each quarter of a cell from one of the five, and the strip shows a small
// patch of the ground put together as a map would.

// fiveCardW is how wide a card of one of a ground's five is: narrower than
// a wall's, so the five stand in one row beside the patch in a window of
// the usual size.
const fiveCardW = 90

// ownPiece reports whether a piece is one its author draws: one of the
// four for a wall, one of the five for a ground.
func ownPiece(sprite art.Sprite, joins tiles.Mask) bool {
	if sprite.Arrange == art.ArrangeGroundPieces {
		return slices.Contains(art.TheFive(), joins)
	}

	return art.IsOfTheFour(joins)
}

// offered reports whether a sprite's strip has a card for a piece: a
// ground's has its five, and a wall's every piece but Middle.
func offered(sprite art.Sprite, joins tiles.Mask) bool {
	if sprite.Arrange == art.ArrangeGroundPieces {
		return ownPiece(sprite, joins)
	}

	return joins < art.PieceCount
}

// groundToDraw says what goes in each of a ground's five.
func groundToDraw(joins tiles.Mask) string {
	words := map[tiles.Mask]string{
		art.PieceAcross: "More of it left and right. Draw it from the left edge to the right edge, with its edge " +
			"above and below.",
		art.PieceDown: "More of it up and down. Draw it from the top edge to the bottom edge, with its edge left " +
			"and right.",
		art.PieceCross: "More of it on all four sides but not at the corners. Draw it to every edge, with its edge " +
			"in each corner.",
		art.PieceMiddle: "More of it all round. Fill the whole tile: it has no edge. Until it is drawn, a map shows " +
			"the middle of Cross there.",
	}
	if said, known := words[joins]; known {
		return said
	}

	return "None of the same ground beside it: a patch of one cell. Draw its edge all round, as wide as the straights'."
}

// layoutGroundPieces places the strip for a ground's pieces: the five with
// their names, the patch that shows them as a map would at the right, and
// what to draw in the piece in hand.
func (s *State) layoutGroundPieces(lines *flow, sprite art.Sprite) {
	strip := &s.strip
	full := lines.right
	top := lines.y + ui.LineHeight
	strip.field = image.Rect(full-roomCols*roomCell, top, full, top+roomRows*roomCell)
	strip.fieldHeading = image.Pt(strip.field.Min.X, lines.y)
	lines.right = strip.field.Min.X - ui.Inset
	strip.pieceHeadings = append(strip.pieceHeadings, stripLabel{
		text: "YOU DRAW THESE FIVE", at: image.Pt(lines.left, lines.y),
	})
	lines.y += ui.LineHeight
	for _, joins := range art.TheFive() {
		strip.pieceCards = append(strip.pieceCards, pieceCard{
			joins: joins, rect: lines.next(fiveCardW, cardThumb+nameRow), name: pieceName(joins),
		})
	}
	lines.newline()
	lines.y, lines.right = max(lines.y, strip.field.Max.Y+ui.Gap), full
	strip.label(s.pieceLine(sprite), lines.next(lines.right-lines.x, ui.ButtonH))
	lines.tall = ui.ButtonH
}

// patchCells are the cells of the small patch the strip shows a ground's
// pieces in: a lake with a middle, a corner of land in it and its banks; a
// stream one cell wide that leaves it, bends and ends; and a pool of one
// cell by itself.
func patchCells() map[image.Point]bool {
	const lake, streamRow, bend, pool = 3, 1, 6, 8
	cells := map[image.Point]bool{image.Pt(0, lake): true, image.Pt(1, lake): true, image.Pt(pool, lake): true}
	for down := range lake {
		for across := range lake {
			cells[image.Pt(across, down)] = true
		}
	}
	for across := lake; across <= bend; across++ {
		cells[image.Pt(across, streamRow)] = true
	}
	for down := streamRow; down < roomRows; down++ {
		cells[image.Pt(bend, down)] = true
	}

	return cells
}

// aroundOf returns which of a cell's eight neighbours are among some cells.
func aroundOf(cells map[image.Point]bool, cell image.Point) tiles.Mask {
	steps := map[tiles.Mask]image.Point{
		tiles.North: image.Pt(0, -1), tiles.East: image.Pt(1, 0), tiles.South: image.Pt(0, 1),
		tiles.West: image.Pt(-1, 0), tiles.NorthEast: image.Pt(1, -1), tiles.SouthEast: image.Pt(1, 1),
		tiles.SouthWest: image.Pt(-1, 1), tiles.NorthWest: image.Pt(-1, -1),
	}
	var around tiles.Mask
	for side, step := range steps {
		if cells[cell.Add(step)] {
			around |= side
		}
	}

	return around
}

// drawPatch draws the small patch of the ground as a map would show it,
// each quarter of each cell from the one of the five that fits what is
// beside it: where an edge does not meet, it shows here as it is drawn.
func (s *State) drawPatch(screen *ebiten.Image, sprite art.Sprite) {
	patch := s.strip.field
	size := s.shotSize(sprite)
	if patch.Empty() || size == 0 {
		return
	}
	s.theme.Heading(screen, "ON A MAP", s.strip.fieldHeading.X, s.strip.fieldHeading.Y)
	ui.FillRect(screen, patch, ui.ColorField())
	cells := patchCells()
	for cell := range cells {
		corner := patch.Min.Add(cell.Mul(roomCell))
		s.drawParts(screen, sprite.GroundPieceParts(aroundOf(cells, cell), size, s.isBlank), size,
			image.Rectangle{Min: corner, Max: corner.Add(image.Pt(roomCell, roomCell))}, fullShown)
	}
	ui.StrokeRect(screen, patch, ui.Hairline, ui.ColorRule())
}

// asGroundPieces plans a sprite becoming a ground's pieces, or says why it
// cannot: from one tile, which becomes Alone, with the other four made
// empty beside it; or from a wall's pieces, keeping its four and adding
// Middle. A piece drawn by hand has no place among a ground's five.
func (s *State) asGroundPieces(docs frame.Docs, sprite art.Sprite, next plan) (plan, string) {
	name := s.spriteName(docs)
	next.says = "Made " + name + " a ground's pieces: its tile is Alone, with the other four of the five to draw"
	switch {
	case sprite.Arrange == art.ArrangePieces:
		for _, piece := range sprite.Pieces {
			if !slices.Contains(art.TheFive(), tiles.Mask(max(piece, 0))) { //nolint:gosec // Compared, never trusted.
				return next, "A ground has five pieces and none drawn by hand: put those drawn by hand together again first"
			}
		}
		next.pieces = slices.Clone(sprite.Pieces)
		next.says = "Made " + name + " a ground's pieces: its four are kept, with Middle to draw"
	case len(next.tiles) > 1:
		return next, "A ground's pieces start from one tile, the piece with none of the same ground beside it: " +
			"take the others away first"
	}
	data, ok := s.emptyTile(docs, sprite)
	if !ok {
		return next, tileNotArrived
	}
	for _, joins := range art.TheFive()[1:] {
		if slices.Contains(next.pieces, int(joins)) {
			continue
		}
		next.tiles, next.fresh = append(next.tiles, ids.ULID{}), append(next.fresh, data)
		next.pieces = append(next.pieces, int(joins))
	}

	return next, ""
}

// withoutMiddle plans a ground's pieces becoming a wall's: its four are
// kept and Middle, which a wall has no use for, is taken away. Undo brings
// it back.
func withoutMiddle(sprite art.Sprite, next plan, name string) plan {
	next.pieces = slices.Clone(sprite.Pieces)
	next.says = "Made " + name + " a wall's pieces, keeping its four"
	place := slices.Index(next.pieces, int(art.PieceMiddle))
	if place < 0 || place+1 >= len(next.tiles) {
		return next
	}
	tile := place + 1
	next.gone, next.inHand = []ids.ULID{next.tiles[tile]}, 0
	next.tiles = slices.Delete(next.tiles, tile, tile+1)
	next.pieces = slices.Delete(next.pieces, place, place+1)
	next.says += ": Middle was taken away, and undo brings it back"

	return next
}

// note is the quiet line under the canvas: what the template in use says,
// or how a map reads a wall's pieces that a ground shows.
func (s *State) note(docs frame.Docs) string {
	if note := s.templateNote(docs); note != "" {
		return note
	}

	return s.edgeNote(docs)
}

// edgeNote says, of a wall's pieces that a ground shows, how a map reads
// them and what Ground pieces would add, or "" of any other sprite. A
// project made before grounds had pieces may hold one: a map gives the
// ground its edge from the four, and nothing is changed until its author
// chooses Ground pieces.
func (s *State) edgeNote(docs frame.Docs) string {
	sprite, pieced := s.pieces(docs)
	if !pieced || sprite.Arrange != art.ArrangePieces {
		return ""
	}
	for _, user := range s.usedBy(docs) {
		if user.kind != tiles.KindGround {
			continue
		}
		name, _, _ := strings.Cut(user.named, " · ")

		return "“" + name + "” is a ground: a map takes its edge from these four. " +
			"Ground pieces shows them so, with a Middle to draw."
	}

	return ""
}

// misfit says why a sprite cannot be arranged as chosen for what it shows,
// or "" when it can: a wall's pieces are for walls, a ground's for grounds
// and facings for characters, so for no definition at all (increment 85).
// The Project window asks the same when a sprite is chosen for a
// definition; this asks it when the sprite of one already chosen is
// changed. The player shows a sprite's first tile, or its facing's,
// whatever it is.
func (s *State) misfit(docs frame.Docs, chosen art.Arrangement) string {
	wants := map[art.Arrangement]tiles.Kind{
		art.ArrangePieces: tiles.KindWall, art.ArrangeGroundPieces: tiles.KindGround, art.ArrangeFacings: "",
	}
	kind, particular := wants[chosen]
	if !particular {
		return ""
	}
	for _, user := range s.usedBy(docs) {
		if user.kind == "" || user.kind == kind {
			continue
		}
		name, _, _ := strings.Cut(user.named, " · ")
		said := "“" + name + "” is " + articled(user.kind) + " and shows this sprite: "
		switch {
		case chosen == art.ArrangeFacings:
			return said + "Facings are for characters, an NPC or the player."
		case kind == tiles.KindGround:
			return said + "Ground pieces are for grounds."
		case user.kind == tiles.KindGround:
			return said + "Wall pieces are for walls. Ground pieces give a ground its edge."
		}

		return said + "Wall pieces are for walls."
	}

	return ""
}
