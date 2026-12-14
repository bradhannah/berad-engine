package mapview

import (
	"fmt"
	"image"
	"image/color"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/client"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/ui/pen"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/ids"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

const (
	belowAlpha  = 0x40
	gridAlpha   = 0x22
	minGridSize = 12
	minLabel    = 18
	minCore     = 2 // the least a wall's core is across, in screen pixels
	dotSize     = 2
	fullAlpha   = 0xff
	hexWhite    = 0xffffff
	// Insets, in eighths of a cell: pickups and anchors are drawn smaller
	// than a cell so the ground shows around them.
	eighths      = 8
	smallPickup  = 3
	mediumPickup = 2
	otherObject  = 1
	// An anchor is a ring a third of a cell across, at least a few pixels.
	anchorRadius    = 0.3
	minAnchorRadius = 3
	anchorRing      = 2.5
	// labelBacking is the opacity behind an anchor name, so it reads over
	// whatever lies under it.
	labelBacking = 0xd0
	// hexBlue is the selection blue, for marks drawn with partial alpha.
	hexBlue = 0x1f5fbf
	// A stairs chevron spans a third of the cell's width and a sixth of its
	// height either side of the centre.
	chevronWidth  = 3
	chevronHeight = 6
)

// Draw renders the window.
func (s *State) Draw(screen *ebiten.Image, docs frame.Docs) {
	s.size = pen.Bounds(screen).Size()
	s.layoutWidgets(docs)
	s.sprites.refresh(docs, s.camera.tile, s.shownSprites(docs))
	s.sprites.keepTime(s.previewClock())
	screen.Fill(ui.ColorPage())
	grid := s.Grid()
	area, ok := pen.Clip(screen, grid)
	if ok {
		area.Fill(ui.ColorStage())
		// The floor is drawn at the canvas's own zoom, which the author's
		// scale for text and controls does not change (increment 56).
		pen.OnCanvas(func() { s.drawFloors(area, docs, s.stage()) })
		s.drawStageMessages(area, docs, grid)
		if !s.floor.IsZero() {
			s.zoom.layout(grid, s.camera)
			s.zoom.draw(area, s.theme)
		}
	}
	s.drawPanel(screen, docs)
	s.drawInspector(screen, docs)
	if s.pick != nil {
		s.drawPickBanner(screen)
		s.drawPickPanel(screen)
	}
	if s.menu != nil {
		s.menu.Draw(screen, s.theme)
	}
	s.keySheet.Draw(screen, s.theme)
	s.zonePalettes.DrawMenu(screen)
	if s.dialog != nil {
		s.dialog.Draw(screen, s.theme)
	}
	s.guard.Draw(screen, s.theme)
}

// drawStageMessages says over the stage that the zone has no floors, that
// the floor is loading, or which way it lies when it is out of view.
func (s *State) drawStageMessages(area *ebiten.Image, docs frame.Docs, grid image.Rectangle) {
	if s.floor.IsZero() {
		s.theme.DrawText(area, "This zone has no floors yet. Add one in the project browser.",
			grid.Min.X+ui.Inset, grid.Min.Y+ui.Inset, ui.ColorStageInk())

		return
	}
	if !docs.View(s.floor, func(client.Document) {}) {
		s.theme.DrawText(area, "Loading the floor…", grid.Min.X+ui.Inset, grid.Min.Y+ui.Inset, ui.ColorStageInk())
	}
	s.drawOffView(area, grid, docs)
}

// drawFloors draws the floor, the floor below it and what stands on them,
// in the canvas's points.
func (s *State) drawFloors(area *ebiten.Image, docs frame.Docs, grid image.Rectangle) {
	if s.floor.IsZero() {
		return
	}
	docs.View(s.floor, func(document client.Document) {
		if floorDoc, isFloor := document.Model.(*tilefloor.Document); isFloor {
			s.drawOutside(area, floorDoc.Floor.Bounds(), grid)
		}
	})
	if below, ok := s.floorBelow(); ok && s.below.On {
		docs.View(below, func(document client.Document) {
			if floorDoc, isFloor := document.Model.(*tilefloor.Document); isFloor {
				s.drawCells(area, floorDoc.Floor, grid, true)
			}
		})
	}
	shown := s.shownState()
	shake := s.shakeBy(shown)
	s.camera.offset = s.camera.offset.Add(shake)
	docs.View(s.floor, func(document client.Document) {
		floorDoc, isFloor := document.Model.(*tilefloor.Document)
		if !isFloor {
			return
		}
		s.drawCells(area, floorDoc.Floor, grid, false)
		s.drawFloorEdges(area, floorDoc.Floor, grid)
		s.drawOrigin(area, grid)
		s.drawThings(area, floorDoc.Floor, grid)
		s.drawSelection(area, grid)
		s.drawPicked(area, floorDoc.Floor, grid)
		s.drawPlayer(area, grid)
		s.drawStartCell(area, floorDoc.Floor, grid)
		if s.pick != nil {
			s.drawPickWash(area, floorDoc.Floor, grid)
		}
	})
	s.camera.offset = s.camera.offset.Sub(shake)
	s.drawSpeech(area, grid)
	if shown != nil {
		s.drawBox(area, grid, shown.Box)
	}
}

// drawOutside fills the zone beyond the floor bounds with the stage, then
// clears the floor's own rectangle for the floors drawn over it. A fainter
// grid shows the cells beyond the floor only while Resize floor is the tool
// in hand, when they are where the floor can grow (increment 42).
func (s *State) drawOutside(area *ebiten.Image, bounds, grid image.Rectangle) {
	ui.FillRect(area, grid, ui.ColorStage())
	if s.camera.cellSize() >= minGridSize && s.tool == ToolResize {
		ink := ui.ColorStageGrid()
		cells := s.camera.inView(grid)
		for col := cells.Min.X; col <= cells.Max.X; col++ {
			left := s.camera.cellRect(Cell{X: col, Y: 0}, grid).Min.X
			ui.FillRect(area, image.Rect(left, grid.Min.Y, left+ui.Hairline, grid.Max.Y), ink)
		}
		for row := cells.Min.Y; row <= cells.Max.Y; row++ {
			top := s.camera.cellRect(Cell{X: 0, Y: row}, grid).Min.Y
			ui.FillRect(area, image.Rect(grid.Min.X, top, grid.Max.X, top+ui.Hairline), ink)
		}
	}
	ui.FillRect(area, s.camera.rectOf(bounds, grid), ui.ColorPage())
	if s.outside {
		ui.StrokeRect(area, s.camera.cellRect(s.hover, grid), ui.Hairline, ui.ColorStageMuted())
	}
}

// drawCells draws every visible cell. The floor below is drawn faintly, with
// nothing for unassigned ground, so the floor above can be traced over it.
func (s *State) drawCells(area *ebiten.Image, floorData *floor.Floor, grid image.Rectangle, faint bool) {
	shown := s.camera.visible(floorData.Bounds(), grid)
	layers := floorData.GroundLayers()
	for row := shown.Min.Y; row < shown.Max.Y; row++ {
		for col := shown.Min.X; col < shown.Max.X; col++ {
			cell := Cell{X: col, Y: row}
			rect := s.camera.cellRect(cell, grid)
			if faint {
				s.drawFaintCell(area, floorData, layers, cell, rect)
			} else {
				s.drawCell(area, floorData, layers, cell, rect)
			}
		}
	}
	if s.hovering && !faint {
		ui.StrokeRect(area, s.camera.cellRect(s.hover, grid), ui.Outline, ui.ColorSelect())
	}
}

// drawFaintCell draws a cell of the floor below: every layer faintly, but
// for those that are hidden, which are hidden there too (increment 80).
func (s *State) drawFaintCell(
	area *ebiten.Image, floorData *floor.Floor, layers []string, cell Cell, rect image.Rectangle,
) {
	s.drawGrounds(area, floorData, layers, cell, rect, s.belowAlphaOf)
	s.drawStanding(area, floorData, cell, rect, s.belowAlphaOf)
}

// strengths says how strongly a layer is drawn, and whether it is drawn at
// all (increment 80).
type strengths func(layer string) (uint8, bool)

// drawGrounds draws a cell's ground on each ground layer, the lowest first
// (increment 78), so where a higher layer's drawing is clear, as at a
// ground's edge, the layers below show, and where they hold nothing,
// nothing does. A sprite's white backing is laid once, under the lowest
// ground the cell holds.
func (s *State) drawGrounds(
	area *ebiten.Image, floorData *floor.Floor, layers []string, cell Cell, rect image.Rectangle, strength strengths,
) {
	backed := false
	for _, layer := range layers {
		alpha, drawn := strength(layer)
		if drawn && s.drawGroundOn(area, floorData, layer, cell, rect, alpha, !backed) {
			backed = true
		}
	}
}

// drawGroundOn draws what a cell shows of one ground layer, and reports
// whether that is anything: its own ground, or behind a wall or a door the
// ground of the cells beside it, a quarter each, as a game draws it
// (increment 68).
func (s *State) drawGroundOn(
	area *ebiten.Image, floorData *floor.Floor, layer string, cell Cell, rect image.Rectangle, alpha uint8, backing bool,
) bool {
	if s.drawEdged(area, floorData, layer, cell, rect, alpha) {
		return true
	}
	drew := false
	for _, part := range floorData.GroundParts(layer, cell.X, cell.Y, rect, s.camera.tile) {
		if part.Ground != "" {
			s.drawGround(area, part, cell, alpha, backing)
			drew = true
		}
	}

	return drew
}

// drawStanding draws what stands on a cell, then its pickup, which lies on
// the layer of things and so over a door or stairs.
func (s *State) drawStanding(
	area *ebiten.Image, floorData *floor.Floor, cell Cell, rect image.Rectangle, strength strengths,
) {
	top, _ := floorData.Top(cell.X, cell.Y) //nolint:errcheck // Inside the floor.
	if alpha, drawn := strength(floor.LayerTop); drawn && top != "" {
		s.drawTop(area, floorData, cell, rect, top, alpha)
	}
	pickup, _ := floorData.Pickup(cell.X, cell.Y) //nolint:errcheck // Inside the floor.
	if alpha, drawn := strength(floor.LayerThings); drawn && pickup != "" {
		s.drawTop(area, floorData, cell, rect, pickup, alpha)
	}
}

// drawEdged draws a cell's ground on one ground layer where that ground is
// drawn as pieces, and reports whether it is (increment 77): the piece each
// quarter shows, as a game draws it. Nothing is drawn under it (increment
// 78): where a piece is clear, the layers below show. A cell with a wall or
// a door on it shows no edge.
func (s *State) drawEdged(
	area *ebiten.Image, floorData *floor.Floor, layer string, cell Cell, rect image.Rectangle, alpha uint8,
) bool {
	tile := s.camera.tile
	if tile <= 0 || !floorData.Open(cell.X, cell.Y) {
		return false
	}
	ground, _ := floorData.GroundOn(layer, cell.X, cell.Y) //nolint:errcheck // Inside the floor.
	if ground == "" {
		return false
	}
	parts, pieced := s.sprites.groundPieces(ground, floorData.GroundJoins(layer, cell.X, cell.Y), tile, cell)
	if !pieced {
		return false
	}
	s.drawParts(area, parts, rect, alpha)

	return true
}

// drawParts draws the parts of a cell's pieces, each in its own place of
// the cell.
func (s *State) drawParts(area *ebiten.Image, parts []piecePart, rect image.Rectangle, alpha uint8) {
	drawPartsOver(area, parts, image.Rect(0, 0, s.camera.tile, s.camera.tile), rect, alpha)
}

// drawPartsOver draws the parts that lie in a rectangle of a cell, in the
// art's own pixels, over where that rectangle is in the window.
func drawPartsOver(area *ebiten.Image, parts []piecePart, within, onto image.Rectangle, alpha uint8) {
	if within.Empty() {
		return
	}
	across, down := within.Dx(), within.Dy()
	for _, part := range parts {
		from := part.rect.Sub(within.Min)
		placed := image.Rect(
			onto.Min.X+from.Min.X*onto.Dx()/across, onto.Min.Y+from.Min.Y*onto.Dy()/down,
			onto.Min.X+from.Max.X*onto.Dx()/across, onto.Min.Y+from.Max.Y*onto.Dy()/down,
		)
		drawSpritePart(area, part.picture, part.source(), placed, alpha)
	}
}

// drawGround draws a ground over part of a cell: that part of the sprite
// that shows it, or its flat colour. Under the lowest ground a cell holds,
// a sprite is drawn over white, so its clear pixels are white and not the
// floor below; a ground on a layer above has no backing, so the layers
// below show through it (increment 78). A ground drawn as pieces shows here
// what it does with more of the same all round (increment 77), with nothing
// under it.
func (s *State) drawGround(area *ebiten.Image, part floor.GroundPart, cell Cell, alpha uint8, backing bool) {
	if parts, pieced := s.sprites.groundPlain(part.Ground, part.Source, s.camera.tile, cell); pieced {
		drawPartsOver(area, parts, part.Source, part.Rect, alpha)

		return
	}
	picture, shown := s.sprites.imageAt(part.Ground, cell)
	if !shown {
		ui.FillRect(area, part.Rect, s.tint(part.Ground, alpha))

		return
	}
	if backing {
		ui.FillRect(area, part.Rect, ui.HexAlpha(hexWhite, alpha))
	}
	drawSpritePart(area, picture, part.Source, part.Rect, alpha)
}

// drawCell draws one cell of the current floor: its grounds, what stands on
// it and its pickup. A cell with no ground on any layer shows a dot and
// lets the floor below show through.
func (s *State) drawCell(area *ebiten.Image, floorData *floor.Floor, layers []string, cell Cell, rect image.Rectangle) {
	size := rect.Dx()
	s.drawGrounds(area, floorData, layers, cell, rect, s.layerAlpha)
	if floorData.GroundLayerOf(cell.X, cell.Y) == "" && size >= minGridSize {
		center := ui.Center(rect)
		ui.FillRect(area, image.Rect(center.X, center.Y, center.X+dotSize, center.Y+dotSize), ui.ColorSubdued())
	}
	s.drawStanding(area, floorData, cell, rect, s.layerAlpha)
	if size >= minGridSize {
		ui.StrokeRect(area, rect, ui.Hairline, ui.HexAlpha(0, gridAlpha))
	}
}

// drawOrigin marks the zone origin, cell 0,0, that every floor of the zone
// is positioned from: an ink outline round the cell, with a page-tone line
// inside it so it shows on the stage as on the floor, and a label. It draws
// no lines across the view, and no orange, which means running now
// (increment 42).
func (s *State) drawOrigin(area *ebiten.Image, grid image.Rectangle) {
	cell := s.camera.cellRect(image.Pt(0, 0), grid)
	ui.StrokeRect(area, cell, ui.Outline, ui.ColorInk())
	ui.StrokeRect(area, cell.Inset(ui.Outline), ui.Hairline, ui.ColorPage())
	if cell.Dx() < minLabel {
		return
	}
	label := "0,0"
	labelX, labelY := cell.Min.X+ui.Half, cell.Min.Y-ui.TextSize-ui.Gap-ui.Half
	backing := image.Rect(labelX-1, labelY, labelX+s.theme.TextWidth(label)+ui.Half, labelY+ui.TextSize+ui.Gap)
	ui.FillRect(area, backing, ui.HexAlpha(hexWhite, labelBacking))
	s.theme.DrawText(area, label, labelX, labelY, ui.ColorInk())
}

func (s *State) tint(id string, alpha uint8) color.RGBA {
	return ui.HexAlpha(s.kinds.ColorOf(id), alpha)
}

// drawTop draws what sits on a cell: the sprite that shows it, filling the
// cell, or its stand-in. Walls are a core with an arm towards each neighbour
// they join, the stand-in for the variant art a wall family supplies per
// neighbour mask; a game draws the same shape.
func (s *State) drawTop(
	area *ebiten.Image, floorData *floor.Floor, cell Cell, rect image.Rectangle, top string, alpha uint8,
) {
	tile := s.camera.tile
	if parts, pieced := s.sprites.pieces(top, floorData.Joins(cell.X, cell.Y), tile, cell); pieced && tile > 0 {
		// A wall drawn as pieces shows the one for what it joins here
		// (increment 73), each part in its own place of the cell.
		s.drawParts(area, parts, rect, alpha)

		return
	}
	if picture, shown := s.sprites.imageAt(top, cell); shown {
		drawSprite(area, picture, rect, alpha)

		return
	}
	definition, known := s.kinds.Lookup(top)
	fill := s.tint(top, alpha)
	size := rect.Dx()
	switch {
	case known && definition.Joins():
		parts := tiles.StandInWall(rect, floorData.Joins(cell.X, cell.Y), minCore)
		for _, part := range parts {
			ui.FillRect(area, part, fill)
		}
		if definition.Category == tiles.CategoryDoor && size >= minGridSize {
			ui.StrokeRect(area, parts[0], ui.Hairline, ui.HexAlpha(0, alpha))
		}
	case known && s.kinds.Climb(top) != 0:
		s.drawStairs(area, rect.Inset(size*otherObject/eighths), fill, s.kinds.Climb(top) > 0, alpha)
	default:
		ui.FillRect(area, rect.Inset(size*objectInset(definition.Category)/eighths), fill)
	}
}

// objectInset is how far, in eighths of a cell, a tile on top is drawn inside
// its cell: pickups smaller, so their size is recognisable.
func objectInset(category tiles.Category) int {
	switch category {
	case tiles.CategoryPickupSmall:
		return smallPickup
	case tiles.CategoryPickupMedium:
		return mediumPickup
	case tiles.CategoryGround, tiles.CategoryWall, tiles.CategoryDoor, tiles.CategoryStairsUp,
		tiles.CategoryStairsDown:
		return otherObject
	default:
		return otherObject
	}
}

// drawStairs draws stairs as a block with a chevron pointing up or down.
func (s *State) drawStairs(area *ebiten.Image, rect image.Rectangle, fill color.Color, upwards bool, alpha uint8) {
	ui.FillRect(area, rect, fill)
	if rect.Dx() < minGridSize {
		return
	}
	centre := ui.Center(rect)
	width, height := rect.Dx()/chevronWidth, rect.Dy()/chevronHeight
	tip, foot := centre.Y-height, centre.Y+height
	if !upwards {
		tip, foot = foot, tip
	}
	ink := ui.HexAlpha(hexWhite, alpha)
	ui.Line(area, image.Pt(centre.X-width, foot), image.Pt(centre.X, tip), ui.Outline, ink)
	ui.Line(area, image.Pt(centre.X, tip), image.Pt(centre.X+width, foot), ui.Outline, ink)
}

// drawAnchors marks each anchor with a blue ring and its name; the selected
// anchor's ring is filled, and while picking every anchor's cell is
// outlined.
func (s *State) drawAnchors(area *ebiten.Image, floorData *floor.Floor, grid image.Rectangle) {
	size := s.camera.cellSize()
	blue := ui.ColorSelect()
	for _, anchor := range floorData.Anchors() {
		rect := s.camera.cellRect(Cell{X: anchor.Col, Y: anchor.Row}, grid)
		if !rect.Overlaps(grid) {
			continue
		}
		centreX, centreY := float32(rect.Min.X)+float32(size)/ui.Half, float32(rect.Min.Y)+float32(size)/ui.Half
		radius := max(float32(size)*anchorRadius, minAnchorRadius)
		fill := ui.ColorField()
		if anchor.ID == s.anchor || s.isNow(anchor.ID) {
			fill = blue
		}
		if s.pick != nil {
			s.drawPickCell(area, rect, anchor.ID)
		}
		pen.FillCircle(area, centreX, centreY, radius, fill, true)
		pen.StrokeCircle(area, centreX, centreY, radius, anchorRing, blue, true)
		if size >= minLabel {
			s.drawAnchorName(area, rect, anchor)
		}
	}
}

// drawPickCell outlines an anchor's cell while picking, washed blue under
// the pointer.
func (s *State) drawPickCell(area *ebiten.Image, rect image.Rectangle, anchor ids.ULID) {
	if anchor == s.picking.hovered {
		ui.FillRect(area, rect, ui.ColorSelectWash())
	}
	ui.StrokeRect(area, rect, ui.Outline, ui.ColorSelect())
}

// drawAnchorName writes an anchor's name beside its cell, and, while
// picking, "now" after the place the pick would replace.
func (s *State) drawAnchorName(area *ebiten.Image, rect image.Rectangle, anchor floor.Anchor) {
	size := rect.Dx()
	blue := ui.ColorSelect()
	labelX, labelY := rect.Max.X+ui.Half, rect.Min.Y+(size-ui.LabelSize)/ui.Half-ui.Half
	width := s.theme.SmallWidth(anchor.Name)
	backing := image.Rect(labelX-1, labelY, labelX+width+ui.Half, labelY+ui.LabelSize+ui.Gap+ui.Half)
	ui.FillRect(area, backing, ui.HexAlpha(hexWhite, labelBacking))
	s.theme.DrawSmall(area, anchor.Name, labelX, labelY, blue)
	if !s.isNow(anchor.ID) {
		return
	}
	tagX := backing.Max.X + ui.Gap
	tag := image.Rect(tagX, backing.Min.Y, tagX+s.theme.SmallWidth(nowTag)+ui.Half*pickTagPad, backing.Max.Y)
	ui.FillRound(area, tag, float32(tag.Dy())/ui.Half, blue)
	s.theme.DrawSmall(area, nowTag, tag.Min.X+pickTagPad, labelY, ui.ColorReverse())
}

func (s *State) drawSelection(area *ebiten.Image, grid image.Rectangle) {
	for _, cell := range s.selected {
		ui.StrokeRect(area, s.camera.cellRect(cell, grid), ui.Outline, ui.ColorSelect())
	}
	s.drawCellsSelected(area, grid)
	if s.rect != nil {
		from := s.camera.cellRect(s.rect.from, grid)
		to := s.camera.cellRect(s.rect.to, grid)
		ui.StrokeRect(area, from.Union(to), ui.Outline, ui.ColorSelect())
	}
}

// npcHintLines is what the list says under the paints of the layer of
// things while the project has no NPCs: nothing once it has one, or with
// another layer in hand.
func (s *State) npcHintLines() []string {
	if !s.onThings() || s.thingCount() > 1 {
		return nil
	}

	return []string{"No NPCs yet. Use New NPC", "in the project browser."}
}

// npcHint is where the hint's lines are drawn, under the list and + New.
func (s *State) npcHint() image.Rectangle {
	top := s.defs.hintTop

	return image.Rect(ui.Inset, top, s.panelFull(), top+len(s.npcHintLines())*ui.LineHeight)
}

// floorsHeadingTop is where the heading of the floor list starts.
func (s *State) floorsHeadingTop() int { return s.floorList.Rect.Min.Y - headingSpace + ui.Gap }

// tilesHeading is the heading over the list of what the layer in hand is
// painted with, or "" for a tool that paints with nothing.
func (s *State) tilesHeading() []string {
	switch s.tool {
	case ToolPaint:
		return s.paintingHeading()
	case ToolSelect:
		// The wall families are offered only while walls are selected.
		if len(s.selected) > 0 {
			return []string{"CHANGE SELECTED WALLS TO"}
		}
	case ToolErase, ToolResize:
	}

	return nil
}

// drawPanel draws the tools, tiles and floors on the left.
func (s *State) drawPanel(screen *ebiten.Image, docs frame.Docs) {
	if s.fold.Folded {
		s.drawRail(screen)

		return
	}
	defer s.fold.Button.Draw(screen, s.theme)
	height := s.size.Y - frame.StatusHeight
	ui.FillRect(screen, image.Rect(0, 0, s.panelFull(), height), ui.ColorPage())
	ui.Divider(screen, image.Pt(s.panelFull()-ui.Outline, 0), image.Pt(s.panelFull()-ui.Outline, height))
	window := screen
	if lists, shown := s.lists.Clip(screen); shown {
		screen = lists
	}
	heading := func(label string, list *ui.List) {
		s.theme.Heading(screen, label, ui.Inset, list.Rect.Min.Y-headingSpace+ui.Gap)
	}
	s.toolList.Draw(screen, s.theme)
	s.drawLayers(screen)
	for index, line := range s.npcHintLines() {
		s.theme.DrawText(screen, line, ui.Inset, s.npcHint().Min.Y+index*ui.LineHeight, ui.ColorMuted())
	}
	tilesTop := s.tileList.Rect.Min.Y
	if !s.defs.find.Rect.Empty() {
		tilesTop = s.defs.find.Rect.Min.Y
	}
	lines := s.tilesHeading()
	for index, line := range lines {
		s.theme.Heading(screen, line, ui.Inset, tilesTop-headingSpace+ui.Gap-(len(lines)-1-index)*headingLine)
	}
	s.tileList.Draw(screen, s.theme)
	s.drawKindParts(screen)
	heading(floorsHeading, s.floorList)
	s.floorList.Draw(screen, s.theme)
	s.below.Draw(window, s.theme)
	ui.DrawCap(window, s.theme, "F", s.below.Rect.Max.X, s.below.Rect.Min.Y+s.below.Rect.Dy()/ui.Half, false)
	s.previewBn.Draw(window, s.theme)
	s.lists.DrawThumb(window)
	_ = docs
}

// drawInspector draws the inspector: the zone and floor, then whatever is
// selected or under the cursor.
func (s *State) drawInspector(screen *ebiten.Image, docs frame.Docs) {
	frame.DrawInspector(screen)
	if s.pick != nil {
		s.drawPickInspector(screen)

		return
	}
	panel := frame.Inspector(s.size)
	textX := panel.Min.X + ui.Inset
	s.theme.Heading(screen, "INSPECTOR", textX, panel.Min.Y+ui.Inset)
	if body, shown := s.body.Clip(screen); shown {
		s.body.Fit(max(s.drawBody(body, docs, textX, s.down(bodyTop(panel))), s.deleteBtn.Rect.Max.Y,
			s.removeBn.Rect.Max.Y, s.replace.Rect.Max.Y) + ui.Inset)
	}
	s.drawFoot(screen, docs, textX, panel)
}

// drawBody draws the inspector's parts that scroll, from the zone's name
// down, and returns where they end.
func (s *State) drawBody(screen *ebiten.Image, docs frame.Docs, textX, textY int) int {
	line := func(text string, ink color.Color) {
		s.theme.DrawText(screen, text, textX, textY, ink)
		textY += ui.LineHeight
	}
	zoneName, floorName := "", ""
	docs.View(project.IndexID(), func(document client.Document) {
		if index, ok := document.Model.(*project.Index); ok {
			zoneName, floorName = index.Name(s.zone, ""), index.Name(s.floor, "")
		}
	})
	line("Zone: "+zoneName, ui.ColorInk())
	if s.zonePalettesShown() {
		s.zonePalettes.Draw(screen)
		textY = s.zoneListFoot + ui.Inset
	}
	loaded := docs.View(s.floor, func(document client.Document) {
		floorDoc, ok := document.Model.(*tilefloor.Document)
		if !ok {
			return
		}
		floorData := floorDoc.Floor
		line(fmt.Sprintf("Floor: %s  %d \u00d7 %d", floorName, floorData.Width(), floorData.Height()), ui.ColorInk())
		zoom := strconv.Itoa(s.camera.cellSize())
		line("revision "+strconv.FormatUint(document.Revision, 10)+"  zoom "+zoom+" px", ui.ColorSubdued())
		textY += ui.LineHeight / ui.Half
		s.drawSelected(screen, floorData, textX, &textY)
	})
	if !loaded {
		line("Floor: "+floorName, ui.ColorInk())
	}

	return textY
}

// drawSelected draws the inspector's part for what is selected, or the tool
// in hand.
func (s *State) drawSelected(screen *ebiten.Image, floorData *floor.Floor, textX int, textY *int) {
	switch {
	case !s.anchor.IsZero():
		s.drawAnchorInspector(screen, floorData, textX, textY)
	case !s.placement.IsZero():
		s.drawPlacementInspector(screen, floorData, textX, textY)
	case !s.sound.IsZero():
		s.drawSoundInspector(screen, floorData, textX, textY)
	case !s.portal.IsZero():
		s.drawPortalInspector(screen, floorData, textX, textY)
	case s.startPicked:
		s.drawStartInspector(screen, textX, textY)
	case s.cells != nil:
		s.drawCellCards(screen, textX, textY)
	case len(s.selected) > 0:
		s.theme.DrawText(screen, wallsCounted(len(s.selected))+" selected", textX, *textY, ui.ColorInk())
		s.replace.Draw(screen, s.theme)
		*textY = s.down(familyListTop)
		s.theme.DrawText(screen, "Pick a family on the left to change them.", textX, *textY, ui.ColorMuted())
		*textY += ui.LineHeight
	case s.tool == ToolResize:
		s.drawResizeInspector(screen, floorData, textX, textY)
		s.drawHover(screen, floorData, textX, textY)
	default:
		s.drawCellInspector(screen, floorData, textX, textY)
	}
}

// drawFoot draws what stays at the inspector's foot: the preview's lines,
// Clock and Watch, and Keys, and the thumb while its parts scroll.
func (s *State) drawFoot(screen *ebiten.Image, docs frame.Docs, textX int, panel image.Rectangle) {
	s.drawPreview(screen, docs, textX, footTop(panel))
	s.keysBn.Draw(screen, s.theme)
	s.body.DrawThumb(screen)
}

func (s *State) drawAnchorInspector(screen *ebiten.Image, floorData *floor.Floor, textX int, textY *int) {
	anchor, _, ok := floorData.Anchor(s.anchor)
	if !ok {
		return
	}
	s.theme.Heading(screen, "ANCHOR NAME", textX, s.down(inspectorFieldTop)-ui.LineHeight)
	s.nameField.Draw(screen)
	top := s.down(inspectorFieldTop) + ui.ButtonH + ui.Gap
	s.theme.DrawText(screen, fmt.Sprintf("at %d, %d", anchor.Col, anchor.Row), textX, top, ui.ColorInk())
	s.theme.DrawText(screen, "ID "+anchor.ID.String(), textX, top+ui.LineHeight, ui.ColorSubdued())
	s.save.Draw(screen, s.theme)
	s.deleteBtn.Draw(screen, s.theme)
	*textY = s.deleteBtn.Rect.Max.Y + ui.LineHeight
}

func (s *State) drawCellInspector(screen *ebiten.Image, floorData *floor.Floor, textX int, textY *int) {
	line := func(text string, ink color.Color) {
		s.theme.DrawText(screen, text, textX, *textY, ink)
		*textY += ui.LineHeight
	}
	for _, info := range tools() {
		if info.tool == s.tool {
			line(info.label, ui.ColorInk())
			// What a tool does is as many lines as the inspector's width
			// makes of it (increment 82): it ran past the edge as one.
			for _, each := range s.theme.Wrap(s.toolHelp(info), frame.Inspector(s.size).Dx()-ui.Half*ui.Inset) {
				line(each, ui.ColorMuted())
			}
		}
	}
	if s.tool == ToolPaint {
		s.theme.Heading(screen, "LAYER IN HAND", textX, *textY)
		*textY += ui.LineHeight
		s.theme.DrawStrong(screen, s.layerName(s.layer), textX, *textY, ui.ColorInk())
		*textY += ui.LineHeight
		for _, each := range s.layerLines(floorData) {
			line(each, ui.ColorMuted())
		}
		s.drawThing(screen, textX, textY)
	}
	s.drawHand(screen, textX, textY)
	if floorData == nil || (!s.hovering && !s.outside) {
		return
	}
	*textY += ui.LineHeight / ui.Half
	s.drawHover(screen, floorData, textX, textY)
}

// drawHover describes the cell under the cursor.
func (s *State) drawHover(screen *ebiten.Image, floorData *floor.Floor, textX int, textY *int) {
	line := func(text string, ink color.Color) {
		s.theme.DrawText(screen, text, textX, *textY, ink)
		*textY += ui.LineHeight
	}
	if s.outside {
		line(outsideLine(s.hover), ui.ColorMuted())

		return
	}
	if !s.hovering {
		return
	}
	line(fmt.Sprintf("Cell %d, %d", s.hover.X, s.hover.Y), ui.ColorInk())
	for _, held := range s.heldLines(floorData, s.hover) {
		line(held, ui.ColorInk())
	}
	if definition, ok := s.kinds.Lookup(floorData.Shown(s.hover.X, s.hover.Y)); ok {
		properties := fmt.Sprintf("passable %s, blocks sight %s", yesNo(definition.Passable), yesNo(definition.BlocksSight))
		line(properties, ui.ColorMuted())
		line("can be picked up "+yesNo(definition.Gettable), ui.ColorMuted())
	}
}

// outsideLine describes a cell beyond the floor bounds.
func outsideLine(cell Cell) string {
	return fmt.Sprintf("Cell %d, %d · outside the floor", cell.X, cell.Y)
}

func (s *State) tileName(tileID string) string {
	if tileID == "" {
		return "nothing"
	}
	if definition, ok := s.kinds.Lookup(tileID); ok {
		return definition.Name
	}

	return tileID + " (unknown)"
}

func yesNo(value bool) string {
	if value {
		return "yes"
	}

	return "no"
}

// keyRows lists the keys of the Map window for its key sheet.
func keyRows() []ui.KeyRow {
	return []ui.KeyRow{
		{Label: "Tools", Keys: []string{"S", "E", "R"}},
		{Label: "Layer below, above", Keys: []string{"[", "]"}},
		{Label: "Other layers: full, subdued, hidden", Keys: []string{"H"}},
		{Label: "Paint of the layer", Keys: []string{"1\u20139"}},
		{Label: "Floor above, below", Keys: []string{"PageUp", "PageDown"}},
		{Label: "Show floor below", Keys: []string{"F"}},
		{Label: "Pan", Keys: []string{"Scroll", "Space+drag", "Middle-drag"}},
		{Label: "Zoom", Keys: []string{"Cmd+scroll", "Cmd+=", "Cmd+-"}},
		{Label: "Reset view", Keys: []string{"Cmd+0"}},
		{Label: "Menu for a cell", Keys: []string{"Right-click", "Ctrl+click"}},
		{Label: "Preview, walk", Keys: []string{"P", "Arrows"}},
		{Label: "Delete selected", Keys: []string{"Backspace"}},
		{Label: "Undo, redo", Keys: []string{"Cmd+Z", "Cmd+Shift+Z"}},
		{Label: "New view of the zone", Keys: []string{"Cmd+N"}},
		{Label: "Save", Keys: []string{"Cmd+S"}},
		{Label: "Close tab", Keys: []string{"Cmd+W"}},
		{Label: "Tab by place, last used", Keys: []string{"Cmd+1\u20139", "Ctrl+Tab"}},
		{Label: "Tab before, after", Keys: []string{"Cmd+Shift+[", "Cmd+Shift+]"}},
		{Label: "Back, forward", Keys: []string{"Cmd+[", "Cmd+]"}},
		{Label: "Quick open", Keys: []string{"Cmd+P"}},
		{Label: "Quit the editor", Keys: []string{"Cmd+Q"}},
		{Label: "This list", Keys: []string{"?"}},
	}
}
