package pixelview

import (
	"image"
	"slices"

	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// sheetArt is the colour of every pixel of the sheet, a pattern's whole
// grid or the one drawing in hand, row by row: what Select picks up from
// and puts down on (increment 92).
type sheetArt struct {
	bounds image.Rectangle
	colors []art.ColorRef
}

func newSheetArt(size image.Point) sheetArt {
	return sheetArt{bounds: image.Rectangle{Min: image.Pt(0, 0), Max: size}, colors: make([]art.ColorRef, size.X*size.Y)}
}

// at is a pixel's colour: clear, off the sheet.
func (a sheetArt) at(pixel image.Point) art.ColorRef {
	if !pixel.In(a.bounds) {
		return clearColor()
	}

	return a.colors[pixel.Y*a.bounds.Dx()+pixel.X]
}

// set colours a pixel, which has to be on the sheet.
func (a sheetArt) set(pixel image.Point, color art.ColorRef) {
	a.colors[pixel.Y*a.bounds.Dx()+pixel.X] = color
}

func (a sheetArt) clone() sheetArt { return sheetArt{bounds: a.bounds, colors: slices.Clone(a.colors)} }

func (a sheetArt) equal(other sheetArt) bool {
	return a.bounds == other.bounds && slices.Equal(a.colors, other.colors)
}

// each runs a function for every pixel of the sheet, row by row.
func (a sheetArt) each(run func(image.Point)) {
	for row := range a.bounds.Dy() {
		for col := range a.bounds.Dx() {
			run(image.Pt(col, row))
		}
	}
}

// sheetDrawings lists the drawing at each of the sheet's places, row by
// row: the frame in hand of each tile of a pattern, or the drawing in hand.
func (s *State) sheetDrawings(docs frame.Docs) []ids.ULID {
	sprite, ok := s.spriteNow(docs)
	if !ok {
		return nil
	}
	if !s.several() {
		return []ids.ULID{s.drawingOf(sprite, min(s.current, len(sprite.More)))}
	}
	drawings := make([]ids.ULID, 0, s.sheetSize.X*s.sheetSize.Y)
	for index := range s.sheetSize.X * s.sheetSize.Y {
		drawings = append(drawings, s.drawingOf(sprite, min(index, len(sprite.More))))
	}

	return drawings
}

// readSheet reads the sheet as its tiles hold it now, or false while one of
// them has not arrived.
func (s *State) readSheet(docs frame.Docs) (sheetArt, bool) {
	size, sized := s.tileSize(docs)
	if !sized {
		return newSheetArt(image.Pt(0, 0)), false
	}
	read := newSheetArt(s.sheetSize.Mul(size))
	for index, drawing := range s.sheetDrawings(docs) {
		held := s.tileOf(docs, drawing)
		if held == nil || held.Size() != size {
			return read, false
		}
		corner := image.Pt(index%s.sheetSize.X, index/s.sheetSize.X).Mul(size)
		for row := range size {
			for col := range size {
				if ref, err := held.At(col, row); err == nil {
					read.set(corner.Add(image.Pt(col, row)), ref)
				}
			}
		}
	}

	return read, true
}

// sheetChanges is what turns the sheet from one picture into another, tile
// by tile.
func (s *State) sheetChanges(docs frame.Docs, from, into sheetArt) []tileChange {
	size, sized := s.tileSize(docs)
	if !sized {
		return nil
	}
	drawings := s.sheetDrawings(docs)
	changed := make([]tileChange, len(drawings))
	for index, drawing := range drawings {
		changed[index].tile = drawing
	}
	into.each(func(pixel image.Point) {
		color := into.at(pixel)
		if from.at(pixel) == color {
			return
		}
		index := pixel.Y/size*s.sheetSize.X + pixel.X/size
		changed[index].pixels = append(changed[index].pixels,
			artplugin.Pixel{Col: pixel.X % size, Row: pixel.Y % size, Color: color})
	})

	return slices.DeleteFunc(changed, func(each tileChange) bool { return len(each.pixels) == 0 })
}
