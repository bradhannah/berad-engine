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
		s.drawAnchors(area, floorDoc.Floor, grid)
		s.drawSounds(area, floorDoc.Floor, grid)
		s.drawPortals(area, floorDoc.Floor, grid)
		s.drawStart(area, grid)
		if s.preview != nil || s.remote != nil {
			s.drawLiveNPCs(area, grid)
		} else {
			s.drawPlacements(area, floorDoc.Floor, grid)
		}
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
	for row := shown.Min.Y; row < shown.Max.Y; row++ {
		for col := shown.Min.X; col < shown.Max.X; col++ {
			cell := Cell{X: col, Y: row}
			rect := s.camera.cellRect(cell, grid)
			if faint {
				s.drawFaintCell(area, floorData, cell, rect)
			} else {
				s.drawCell(area, floorData, cell, rect)
			}
		}
	}
	if s.hovering && !faint {
		ui.StrokeRect(area, s.camera.cellRect(s.hover, grid), ui.Outline, ui.ColorSelect())
	}
}

func (s *State) drawFaintCell(area *ebiten.Image, floorData *floor.Floor, cell Cell, rect image.Rectangle) {
	top, _ := floorData.Top(cell.X, cell.Y) //nolint:errcheck // Inside the floor.
	for _, part := range s.groundParts(floorData, cell, rect) {
		if part.ground != "" {
			s.drawGround(area, part, belowAlpha)
		}
	}
	if top != "" {
		s.drawTop(area, floorData, cell, rect, top, belowAlpha)
	}
}

// groundPart is part of a cell and the ground that shows there: the whole
// cell, or behind a wall one of its quarters (increment 68). source is the
// same part of the ground's art, in the art's own pixels.
type groundPart struct {
	rect, source image.Rectangle
	ground       string
}

// groundParts returns the ground a cell shows, as the game draws it: its
// own, or behind a wall the ground of the cells beside it, a quarter each.
// The cell is cut where the art is, half a tile across, rounded down.
func (s *State) groundParts(floorData *floor.Floor, cell Cell, rect image.Rectangle) []groundPart {
	tile := max(s.camera.tile, 1)
	whole := image.Rect(0, 0, tile, tile)
	grounds := floorData.GroundBehind(cell.X, cell.Y)
	if ground, one := floor.OneGround(grounds); one {
		return []groundPart{{rect: rect, source: whole, ground: ground}}
	}
	cut := tile / ui.Half
	parts := make([]groundPart, 0, floor.Quarters)
	for quarter, ground := range grounds {
		each := floor.Quarter(quarter)
		parts = append(parts, groundPart{
			rect: each.Rect(rect, rect.Dx()*cut/tile), source: each.Rect(whole, cut), ground: ground,
		})
	}

	return parts
}

// drawGround draws a ground over part of a cell: that part of the sprite
// that shows it, over the window's background, or its flat colour.
func (s *State) drawGround(area *ebiten.Image, part groundPart, alpha uint8) {
	picture, shown := s.sprites.image(part.ground)
	if !shown {
		ui.FillRect(area, part.rect, tint(part.ground, alpha))

		return
	}
	ui.FillRect(area, part.rect, ui.HexAlpha(hexWhite, alpha))
	drawSpritePart(area, picture, part.source, part.rect, alpha)
}

// drawCell draws one cell of the current floor. Unassigned ground shows a dot
// and lets the floor below show through.
func (s *State) drawCell(area *ebiten.Image, floorData *floor.Floor, cell Cell, rect image.Rectangle) {
	size := rect.Dx()
	ground, _ := floorData.Ground(cell.X, cell.Y) //nolint:errcheck // Inside the floor.
	top, _ := floorData.Top(cell.X, cell.Y)       //nolint:errcheck // Inside the floor.
	for _, part := range s.groundParts(floorData, cell, rect) {
		switch {
		case part.ground != "":
			s.drawGround(area, part, fullAlpha)
		case !s.below.On:
			ui.FillRect(area, part.rect, ui.ColorPage())
		}
	}
	if ground == "" && size >= minGridSize {
		center := ui.Center(rect)
		ui.FillRect(area, image.Rect(center.X, center.Y, center.X+dotSize, center.Y+dotSize), ui.ColorSubdued())
	}
	if top != "" {
		s.drawTop(area, floorData, cell, rect, top, fullAlpha)
	}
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

func tint(id string, alpha uint8) color.RGBA {
	return ui.HexAlpha(tiles.ColorOf(id), alpha)
}

// drawTop draws what sits on a cell: the sprite that shows it, filling the
// cell, or its stand-in. Walls are a core with an arm towards each neighbour
// they join, the stand-in for the variant art a wall family supplies per
// neighbour mask; a game draws the same shape.
func (s *State) drawTop(
	area *ebiten.Image, floorData *floor.Floor, cell Cell, rect image.Rectangle, top string, alpha uint8,
) {
	if picture, shown := s.sprites.image(top); shown {
		drawSprite(area, picture, rect, alpha)

		return
	}
	definition, known := tiles.Lookup(top)
	fill := ui.HexAlpha(tiles.ColorOf(top), alpha)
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
	case known && tiles.Climb(top) != 0:
		s.drawStairs(area, rect.Inset(size*otherObject/eighths), fill, tiles.Climb(top) > 0, alpha)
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
	if s.rect != nil {
		from := s.camera.cellRect(s.rect.from, grid)
		to := s.camera.cellRect(s.rect.to, grid)
		ui.StrokeRect(area, from.Union(to), ui.Outline, ui.ColorSelect())
	}
}

// npcHintLines is what the list of NPCs to place says while the project has
// none: nothing once it has one, or with another tool.
func (s *State) npcHintLines() []string {
	if s.tool != ToolNPC || len(s.tileList.Rows) > 0 {
		return nil
	}

	return []string{"No NPCs yet. Use New NPC", "in the project browser."}
}

// npcHint is where the hint's lines are drawn, at the top of the list's
// place.
func (s *State) npcHint() image.Rectangle {
	top := s.tileList.Rect.Min.Y + ui.Gap

	return image.Rect(ui.Inset, top, s.panelFull(), top+len(s.npcHintLines())*ui.LineHeight)
}

// floorsHeadingTop is where the heading of the floor list starts.
func (s *State) floorsHeadingTop() int { return s.floorList.Rect.Min.Y - headingSpace + ui.Gap }

// drawPanel draws the tools, tiles and floors on the left.
func (s *State) drawPanel(screen *ebiten.Image, docs frame.Docs) {
	if s.fold.folded {
		s.drawRail(screen)

		return
	}
	defer s.fold.button.Draw(screen, s.theme)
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
	tileHeading := "PAINTING WITH"
	switch s.tool {
	case ToolWalls:
		tileHeading = "DRAWING WITH"
	case ToolSelect:
		// The wall families are offered only while walls are selected.
		tileHeading = ""
		if len(s.selected) > 0 {
			tileHeading = "CHANGE SELECTED WALLS TO"
		}
	case ToolNPC:
		tileHeading = "NPC TO PLACE"
		for index, line := range s.npcHintLines() {
			s.theme.DrawText(screen, line, ui.Inset, s.npcHint().Min.Y+index*ui.LineHeight, ui.ColorMuted())
		}
	case ToolErase, ToolAnchor, ToolResize:
		tileHeading = ""
	case ToolObjects:
		tileHeading = "PLACING"
	case ToolGround:
	}
	heading(tileHeading, s.tileList)
	s.tileList.Draw(screen, s.theme)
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
	case len(s.selected) > 0:
		s.theme.DrawText(screen, fmt.Sprintf("%d walls selected", len(s.selected)), textX, *textY, ui.ColorInk())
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
			line(info.help, ui.ColorMuted())
		}
	}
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
	ground, _ := floorData.Ground(s.hover.X, s.hover.Y) //nolint:errcheck // The hover cell is on the floor.
	top, _ := floorData.Top(s.hover.X, s.hover.Y)       //nolint:errcheck // The hover cell is on the floor.
	line(fmt.Sprintf("Cell %d, %d", s.hover.X, s.hover.Y), ui.ColorInk())
	line("Ground: "+tileName(ground), ui.ColorInk())
	line("On top: "+tileName(top), ui.ColorInk())
	shown := ground
	if top != "" {
		shown = top
	}
	if definition, ok := tiles.Lookup(shown); ok {
		properties := fmt.Sprintf("passable %s, blocks sight %s", yesNo(definition.Passable), yesNo(definition.BlocksSight))
		line(properties, ui.ColorMuted())
		line("can be picked up "+yesNo(definition.Gettable), ui.ColorMuted())
	}
}

// outsideLine describes a cell beyond the floor bounds.
func outsideLine(cell Cell) string {
	return fmt.Sprintf("Cell %d, %d · outside the floor", cell.X, cell.Y)
}

func tileName(tileID string) string {
	if tileID == "" {
		return "nothing"
	}
	if definition, ok := tiles.Lookup(tileID); ok {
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
		{Label: "Tools", Keys: []string{"G", "W", "O", "E", "A", "N", "S", "R"}},
		{Label: "Tile", Keys: []string{"1\u20139"}},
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
