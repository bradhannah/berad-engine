package tilefloor

import (
	"image"

	"github.com/bradhannah/berad-engine/engine/tiles"
)

// A ground's edge (increment 77). A ground drawn as pieces, such as water,
// shows an edge where it meets anything but more of itself on its own
// layer. The floor says, for each quarter of a cell, which of the three
// neighbours it looks at are more of its ground. Which piece a quarter
// shows is the art's to say: see art.GroundQuarterParts. What shows under
// an edge is not worked out (increment 78): a floor's ground layers are
// drawn lowest first, so where a piece is clear the layers below show, and
// where they hold nothing, nothing does.

// neighbour is a cell beside a quarter of another: the quarter of it that
// touches that quarter, and the side of the other cell it is on.
type neighbour struct {
	cell    image.Point
	quarter Quarter
	side    tiles.Mask
}

// facing returns the quarter that faces a way from the middle of its cell:
// a step across and a step down.
func facing(across, down int) Quarter {
	switch {
	case across < 0 && down < 0:
		return NorthWest
	case down < 0:
		return NorthEast
	case across < 0:
		return SouthWest
	}

	return SouthEast
}

// neighbours returns the three cells a quarter of a cell looks at, in the
// order they are asked: the one above or below it, the one beside it and
// the one at its corner, each with the quarter of it that touches this
// one.
func (q Quarter) neighbours(col, row int) [3]neighbour {
	across, down := q.toward()
	upOrDown, sideways := tiles.South, tiles.East
	if down < 0 {
		upOrDown = tiles.North
	}
	if across < 0 {
		sideways = tiles.West
	}
	corner := map[Quarter]tiles.Mask{
		NorthWest: tiles.NorthWest, NorthEast: tiles.NorthEast,
		SouthWest: tiles.SouthWest, SouthEast: tiles.SouthEast,
	}[q]

	return [3]neighbour{
		{cell: image.Pt(col, row+down), quarter: facing(across, -down), side: upOrDown},
		{cell: image.Pt(col+across, row), quarter: facing(-across, down), side: sideways},
		{cell: image.Pt(col+across, row+down), quarter: facing(-across, -down), side: corner},
	}
}

// shown returns the ground of one ground layer a cell shows in one of its
// quarters, and whether the cell is on the floor: its own, or behind a wall
// the ground of a cell beside it (see Behind).
func (f *Floor) shown(layer string, beside neighbour) (string, bool) {
	if !f.In(beside.cell.X, beside.cell.Y) {
		return "", false
	}

	return f.GroundBehind(layer, beside.cell.X, beside.cell.Y)[beside.quarter], true
}

// moreOfGround reports whether a neighbour counts as more of a ground,
// where it touches the quarter that asks: it shows the same ground there,
// on the same layer.
// A cell with a wall on it shows the ground behind the wall, which may be
// this ground on one side of it and another on the other, so a ground runs
// up to a wall only where it shows behind it. A cell off the floor counts
// too, so a ground runs off a map's edge.
func (f *Floor) moreOfGround(layer, ground string, beside neighbour) bool {
	shown, onFloor := f.shown(layer, beside)

	return !onFloor || shown == ground
}

// GroundJoins returns, for each quarter of a cell, which of the three
// neighbours it looks at count as more of the ground the cell holds on one
// ground layer: the side above or below, the side beside and the corner
// between them. A cell off the floor joins nothing.
func (f *Floor) GroundJoins(layer string, col, row int) [Quarters]tiles.Mask {
	var joins [Quarters]tiles.Mask
	cells := f.cells(layer)
	if !f.In(col, row) || cells == nil {
		return joins
	}
	ground := cells[f.offset(col, row)]
	for quarter := range Quarter(Quarters) {
		for _, beside := range quarter.neighbours(col, row) {
			if f.moreOfGround(layer, ground, beside) {
				joins[quarter] |= beside.side
			}
		}
	}

	return joins
}

// Open reports whether a cell is on the floor with neither a wall nor a
// door on it: a cell that shows its own grounds, edges and all.
func (f *Floor) Open(col, row int) bool { return f.open(image.Pt(col, row)) }
