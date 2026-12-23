package pixelview

import (
	"cmp"
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/client"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/ui/pen"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/editor/views/tileart"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// Toolbar and canvas geometry, in screen pixels.
const (
	zoomStep    = 30
	zoomLabel   = 56
	zoomFitW    = 44
	gridWidth   = 60
	shadowWidth = 84
	marksWidth  = 96
	zoomPercent = 100
	// canvasMargin is kept clear round a fitted tile, and readoutSpace below
	// the canvas holds the readout's two lines.
	canvasMargin = 24
	readoutSpace = 2*ui.LineHeight + ui.Gap
	// The checkerboard under clear pixels follows the tile's pixels, each
	// split into checksPerPixel by checksPerPixel squares once magnified to
	// minSplitZoom; the pixel grid shows from minGridZoom.
	checksPerPixel = 2
	minSplitZoom   = 8
	minGridZoom    = 4
	maxZoom        = 64
	hoverWidth     = 2
	gridAlpha      = 0x30
	hexChecker     = 0xe4e5e1
)

// zoomSteps are the magnifications + and − step through; Fit can choose any
// whole number between.
func zoomSteps() []int { return []int{1, 2, 3, 4, 6, 8, 10, 12, 16, 20, 24, 32, 40, 48, 64} }

// toolbarTop is the top of the toolbar; the canvas starts below it.
func toolbarTop() int { return ui.Inset }

// layoutToolbar places the zoom, the template toggle, while the sprite has
// a template, the grid toggle and, while a tile of the sprite moves, Frame
// before at the right of the toolbar, which runs from the left panel. The tools themselves are in that panel
// (increment 69).
func (s *State) layoutToolbar(docs frame.Docs) {
	content := frame.Content(s.size)
	_, templated := s.templateID(docs)
	trail := []int{zoomStep + zoomLabel + zoomStep, zoomFitW}
	if templated {
		trail = append(trail, templateWidth)
	}
	trail = append(trail, gridApart+gridWidth)
	sprite, _ := s.spriteNow(docs)
	moving, pieced := sprite.Moving(), sprite.Pieced()
	if moving {
		trail = append(trail, beforeWidth)
	}
	if pieced {
		trail = append(trail, shadowWidth)
	}
	row := image.Rect(s.panelWidth()+ui.Inset, toolbarTop(), content.Max.X-ui.Inset, toolbarTop())
	_, trails, bottom := ui.WrapRow(row, nil, trail, ui.Gap)
	zoom := trails[0]
	s.zoomOut.Rect = image.Rect(zoom.Min.X, zoom.Min.Y, zoom.Min.X+zoomStep, zoom.Max.Y)
	s.zoomIn.Rect = image.Rect(zoom.Max.X-zoomStep, zoom.Min.Y, zoom.Max.X, zoom.Max.Y)
	s.zoomFit.Rect = trails[1]
	s.overlay.Rect = ui.Zero()
	if templated {
		s.overlay.Rect = trails[2]
	}
	s.shadowBox.Rect, s.onion.Rect = ui.Zero(), ui.Zero()
	if pieced {
		s.shadowBox.Rect, trails = trails[len(trails)-1], trails[:len(trails)-1]
	}
	if moving {
		s.onion.Rect, trails = trails[len(trails)-1], trails[:len(trails)-1]
	}
	grid := trails[len(trails)-1]
	s.grid.Rect = image.Rect(grid.Max.X-gridWidth, grid.Min.Y, grid.Max.X, grid.Max.Y)
	s.toolbarBottom = bottom
	s.zoomOut.Disabled = s.zoom <= 1
	s.zoomIn.Disabled = s.zoom >= maxZoom
}

// gridApart is the further room kept before the grid toggle.
const gridApart = ui.Inset - ui.Gap

// canvas is the area that shows the tile, between the toolbar and the
// readout.
func (s *State) canvas() image.Rectangle { return s.canvasOver(s.strip.height) }

// canvasOver is the canvas over a strip that high.
func (s *State) canvasOver(strip int) image.Rectangle {
	content := frame.Content(s.size)
	top := max(s.toolbarBottom, toolbarTop()+ui.ButtonH) + ui.Inset

	return image.Rect(s.panelWidth(), top, content.Max.X, max(top, content.Max.Y-readoutSpace-strip))
}

// stage is the canvas in its own points, where the tile is placed: the
// author's scale for text and controls does not change its magnification
// (increment 56).
func (s *State) stage() image.Rectangle { return pen.CanvasRect(s.canvas()) }

// sheetRect is where the tiles the canvas shows are, in the canvas's
// points: a pattern's whole grid, or the one tile in hand, centred in the
// canvas, then panned.
func (s *State) sheetRect(size int) image.Rectangle {
	side := size * max(s.zoom, 1)
	whole := image.Pt(side*s.sheetSize.X, side*s.sheetSize.Y)
	corner := ui.Center(s.stage()).Add(s.pan).Sub(image.Pt(whole.X/ui.Half, whole.Y/ui.Half))

	return image.Rectangle{Min: corner, Max: corner.Add(whole)}
}

// placeRect is where the tile at a place on the sheet shows.
func (s *State) placeRect(place image.Point, size int) image.Rectangle {
	side := size * max(s.zoom, 1)
	corner := s.sheetRect(size).Min.Add(place.Mul(side))

	return image.Rectangle{Min: corner, Max: corner.Add(image.Pt(side, side))}
}

// pixelAt returns the pixel of the sheet under a point in the canvas's
// points, counted from the sheet's top-left corner, and whether the point
// is on the sheet within the canvas. Points off it give pixels outside it,
// so a stroke dragged off and back draws up to the edge.
func (s *State) pixelAt(point image.Point, size int) (image.Point, bool) {
	rect := s.sheetRect(size)
	zoom := max(s.zoom, 1)
	local := point.Sub(rect.Min)
	pixel := image.Pt(floorDiv(local.X, zoom), floorDiv(local.Y, zoom))

	return pixel, point.In(rect) && point.In(s.stage())
}

// pixelRect returns the screen rectangle of a pixel of the sheet.
func (s *State) pixelRect(pixel image.Point, size int) image.Rectangle {
	zoom := max(s.zoom, 1)
	corner := s.sheetRect(size).Min.Add(pixel.Mul(zoom))

	return image.Rectangle{Min: corner, Max: corner.Add(image.Pt(zoom, zoom))}
}

func floorDiv(value, divisor int) int {
	quotient := value / divisor
	if value%divisor != 0 && value < 0 {
		quotient--
	}

	return quotient
}

// fitZoom is the largest whole magnification at which a tile fits the
// canvas.
func fitZoom(size int, canvas image.Rectangle) int {
	room := min(canvas.Dx(), canvas.Dy()) - ui.Half*canvasMargin

	return max(1, min(maxZoom, room/size))
}

// fit magnifies the tile as much as fits, and centres it.
func (s *State) fit(docs frame.Docs) {
	if size, ok := s.tileSize(docs); ok {
		s.zoom = fitZoom(size*s.span(), s.stage())
		s.pan = image.Pt(0, 0)
	}
}

// zoomBy steps the magnification in or out, keeping the canvas's centre
// still.
func (s *State) zoomBy(steps int) {
	previous := max(s.zoom, 1)
	next := previous
	for _, step := range zoomSteps() {
		if steps > 0 && step > previous {
			next = step

			break
		}
		if steps < 0 && step < previous {
			next = step
		}
	}
	s.zoom = next
	s.pan = image.Pt(s.pan.X*next/previous, s.pan.Y*next/previous)
}

// updateCanvas fits a newly loaded tile, pans and zooms, and runs the current
// tool on the tile.
func (s *State) updateCanvas(input *ui.Input, ctx *frame.Context) {
	size, ok := s.tileSize(ctx.Docs)
	if !ok {
		s.hovering = false

		return
	}
	canvas := s.canvas()
	if s.zoom == 0 {
		s.zoom = fitZoom(size*s.span(), s.stage())
		s.pan = image.Pt(0, 0)
	}
	s.panAndZoom(input, canvas)
	pixel, onTile := s.pixelAt(pen.CanvasPoint(input.Cursor), size)
	s.hover, s.hovering = pixel, onTile
	if input.Pressed && onTile {
		s.takeInHand(pixel, size)
	}
	s.useTool(input, ctx, pixel, onTile)
	if !input.Down {
		s.stroke.active = false
	}
}

// useTool runs the current tool at a pixel of the sheet.
func (s *State) useTool(input *ui.Input, ctx *frame.Context, pixel image.Point, onTile bool) {
	switch s.tool {
	case ToolSelect:
		s.updateSelect(input, ctx, pixel)
	case ToolPencil, ToolEraser:
		if s.erasesBox() {
			// The Eraser set to a box is dragged out like a shape.
			s.updateShape(input, ctx, pixel, onTile)

			break
		}
		s.updateStroke(input, ctx, pixel, onTile)
	case ToolLine, ToolRectangle, ToolEllipse:
		s.updateShape(input, ctx, pixel, onTile)
	case ToolFill:
		if input.Pressed && onTile {
			s.fill(ctx, pixel)
		}
	case ToolEyedropper:
		if input.Pressed && onTile {
			s.pick(ctx, pixel)
		}
	}
}

// panAndZoom pans the tile with the wheel or a trackpad, and zooms with the
// wheel while Cmd is held.
func (s *State) panAndZoom(input *ui.Input, canvas image.Rectangle) {
	if !input.Cursor.In(canvas) || (input.WheelX == 0 && input.WheelY == 0) {
		return
	}
	if !input.Held.Shortcut {
		s.pan = s.pan.Add(pen.CanvasDelta(input.WheelPan()))

		return
	}
	s.wheel += input.WheelY
	for s.wheel >= 1 {
		s.zoomBy(1)
		s.wheel--
	}
	for s.wheel <= -1 {
		s.zoomBy(-1)
		s.wheel++
	}
}

// picture is the checkerboard drawn under a tile; the tiles' own pictures
// are the window's shots.
type picture struct {
	checker     *ebiten.Image
	checkerZoom int
}

func newPicture() picture {
	return picture{checker: nil, checkerZoom: 0}
}

// refresh redraws the picture of each of the sprite's drawings, every
// frame of every tile, whose tile or palette changed, and forgets those of
// drawings it no longer has. It reports whether every one is there to show.
func (s *State) refresh(docs frame.Docs) bool {
	sprite, ok := s.spriteNow(docs)
	if !ok {
		return false
	}
	ready := true
	used := map[ids.ULID]bool{}
	for _, tileID := range sprite.Held() {
		used[tileID] = true
		ready = s.shot(tileID).Refresh(docs, tileID) && ready
	}
	for tileID, shown := range s.shots {
		if !used[tileID] {
			shown.Deallocate()
			delete(s.shots, tileID)
		}
	}

	return ready
}

// shot is a tile's picture, at one image pixel per tile pixel, kept until
// the tile or a palette changes.
func (s *State) shot(tileID ids.ULID) *tileart.Picture {
	shown, made := s.shots[tileID]
	if !made {
		shown = tileart.NewPicture()
		s.shots[tileID] = shown
	}

	return shown
}

// checkerboard returns the checkerboard for a tile shown at a size, drawn
// again only when the size or the zoom changes. Its squares line up with
// the tile's pixels, so the grid never cuts one.
func (s *State) checkerboard(size image.Point) *ebiten.Image {
	zoom := max(s.zoom, 1)
	if s.picture.checker != nil && s.picture.checker.Bounds().Size() == size && s.picture.checkerZoom == zoom {
		return s.picture.checker
	}
	split := 1
	if zoom >= minSplitZoom {
		split = checksPerPixel
	}
	board := image.NewNRGBA(image.Rectangle{Min: image.Pt(0, 0), Max: size})
	light, dark := color.NRGBA(ui.ColorField()), color.NRGBA(ui.Hex(hexChecker))
	for row := range size.Y {
		for col := range size.X {
			ink := light
			if (col*split/zoom+row*split/zoom)%ui.Half == 1 {
				ink = dark
			}
			board.SetNRGBA(col, row, ink)
		}
	}
	s.picture.checkerZoom = zoom
	if s.picture.checker != nil {
		s.picture.checker.Deallocate()
	}
	s.picture.checker = ebiten.NewImageFromImage(board)

	return s.picture.checker
}

// drawCanvas draws the tile over its checkerboard, magnified, with the pixel
// grid and the pixel under the cursor outlined.
func (s *State) drawCanvas(screen *ebiten.Image, docs frame.Docs) {
	canvas := s.canvas()
	ui.FillRect(screen, canvas, ui.ColorStage())
	ui.Divider(screen, canvas.Min, image.Pt(canvas.Max.X, canvas.Min.Y))
	size, ok := s.tileSize(docs)
	area, clipped := pen.Clip(screen, canvas)
	if !ok || !clipped || !s.refresh(docs) {
		s.theme.DrawText(screen, "Loading the sprite…", canvas.Min.X+ui.Inset, canvas.Min.Y+ui.Inset, ui.ColorStageInk())

		return
	}
	// The tile is drawn at its own magnification, without the author's
	// scale for text and controls (increment 56).
	pen.OnCanvas(func() { s.drawTile(area, docs, size) })
}

// drawTile draws the sheet: each tile over its checkerboard, the tiles
// beside it faintly, the grid, the template and the marks, in the canvas's
// points.
func (s *State) drawTile(area *ebiten.Image, docs frame.Docs, size int) {
	sprite, _ := s.spriteNow(docs)
	pieced := sprite.Pieced()
	if pieced {
		s.drawPieceSheet(area, sprite, size)
	} else {
		s.drawRepeats(area, sprite, size)
		s.drawSheet(area, sprite, size)
	}
	rect := s.sheetRect(size)
	if s.grid.On && s.zoom >= minGridZoom {
		s.drawGrid(area, rect, size)
	}
	ui.StrokeRect(area, rect, ui.Hairline, ui.ColorRule())
	if pieced {
		s.drawPieceMarks(area, size)
		s.drawPastShadow(area, size)
	}
	s.drawTemplate(area, docs, size)
	if s.marks.On {
		s.drawMarks(area, docs, size)
		s.drawTemplateMarks(area, docs, size)
	}
	if s.shape.active {
		s.drawPending(area, docs, size)
	}
	s.drawSelected(area, docs, size)
	if s.hovering {
		ui.StrokeRect(area, s.pixelRect(s.hover, size), hoverWidth, ui.ColorSelect())
	}
}

// drawMarks outlines the pixels the readout warns about: those painted with
// a colour that has moved, and loose colours.
func (s *State) drawMarks(screen *ebiten.Image, docs frame.Docs, size int) {
	colors := s.colors(docs)
	tileID, ok := s.tileID(docs)
	if !ok {
		return
	}
	docs.View(tileID, func(document client.Document) {
		tileDoc, isTile := document.Model.(*artplugin.TileDocument)
		if !isTile {
			return
		}
		for row := range size {
			for col := range size {
				ref, err := tileDoc.Tile.At(col, row)
				if err == nil && (ref.IsLoose() || colors.Moved(ref)) {
					marked := s.pixelRect(s.onSheet(image.Pt(col, row), size), size)
					ui.StrokeRect(screen, marked.Inset(1), hoverWidth, ui.ColorWarn())
				}
			}
		}
	})
}

// drawToolbar draws the zoom and the grid toggle.
func (s *State) drawToolbar(screen *ebiten.Image) {
	s.zoomOut.Draw(screen, s.theme)
	s.zoomIn.Draw(screen, s.theme)
	s.zoomFit.Draw(screen, s.theme)
	label := fmt.Sprintf("%d%%", max(s.zoom, 1)*zoomPercent)
	between := image.Rect(s.zoomOut.Rect.Max.X, s.zoomOut.Rect.Min.Y, s.zoomIn.Rect.Min.X, s.zoomOut.Rect.Max.Y)
	s.theme.DrawMono(screen, label, between.Min.X+(between.Dx()-s.theme.MonoWidth(label))/ui.Half,
		between.Min.Y+(between.Dy()-ui.MonoSize)/ui.Half-1, ui.ColorInk())
	s.grid.Draw(screen, s.theme)
	if !s.onion.Rect.Empty() {
		s.onion.Draw(screen, s.theme)
	}
	if !s.shadowBox.Rect.Empty() {
		s.shadowBox.Draw(screen, s.theme)
	}
	if !s.overlay.Rect.Empty() {
		s.overlay.Draw(screen, s.theme)
	}
}

// drawReadout draws the two lines below the canvas: the pixel under the
// cursor and its colour, or the tool's help, with the tile's name and size
// at the right; and below, anything wrong with the tile.
func (s *State) drawReadout(screen *ebiten.Image, docs frame.Docs) {
	canvas := s.canvas()
	top := canvas.Max.Y + s.strip.height + ui.Gap
	size, ok := s.tileSize(docs)
	if !ok {
		return
	}
	line := s.readoutLine(docs, size)
	left := canvas.Min.X + ui.Inset
	measure := s.measure(docs, size)
	measured := canvas.Max.X - ui.Inset - s.theme.TextWidth(measure)
	s.theme.DrawText(screen, s.theme.FitText(line, measured-ui.Inset-left), left, top, ui.ColorInk())
	s.theme.DrawText(screen, measure, measured, top, ui.ColorMuted())
	room := canvas.Dx() - ui.Half*ui.Inset
	for _, widget := range []image.Rectangle{s.clearThem.Rect, s.marks.Rect} {
		if !widget.Empty() {
			room = min(room, widget.Min.X-ui.Gap-left)
		}
	}
	problem := s.problem(docs, size)
	if problem == "" {
		problem = s.pastNote()
	}
	if problem != "" {
		s.theme.DrawText(screen, s.theme.FitText(problem, room), left, top+ui.LineHeight, ui.ColorWarn())
	} else if note := cmp.Or(s.selectedNote(docs), s.note(docs)); note != "" {
		s.theme.DrawText(screen, s.theme.FitText(note, room), left, top+ui.LineHeight, ui.ColorMuted())
	}
	if !s.clearThem.Rect.Empty() {
		s.clearThem.Draw(screen, s.theme)
	}
	if !s.marks.Rect.Empty() {
		s.marks.Draw(screen, s.theme)
	}
}

// readoutLine is the readout's first line: what is being dragged out, the
// pixel under the cursor, or the tool's help.
func (s *State) readoutLine(docs frame.Docs, size int) string {
	switch {
	case s.shape.active:
		return s.shapeReadout(docs)
	case s.boxing():
		return s.selectReadout()
	case !s.hovering && s.selected != nil:
		return selectedHelp
	case !s.hovering:
		return toolHelp(s.tool)
	}
	line := fmt.Sprintf("Pixel %d, %d", s.hover.X, s.hover.Y) + s.tileUnder(docs, s.hover, size) +
		s.shadowUnder(docs, s.hover, size)
	if ref, found := s.pixelColor(docs, s.hover); found {
		if name, named := s.colorName(docs, ref); named {
			line += " · " + name
		}
	}

	return line
}

// measure says how large the sprite is: its tile's size, and for a sprite
// of several tiles how many, as a pattern's grid or a count.
func (s *State) measure(docs frame.Docs, size int) string {
	pixels := fmt.Sprintf("%d × %d pixels", size, size)
	sprite, ok := s.spriteNow(docs)
	switch {
	case !ok || len(sprite.More) == 0:
		return pixels
	case sprite.Arrange == art.ArrangePattern:
		return fmt.Sprintf("%d × %d tiles of %s", sprite.Across, sprite.Down(), pixels)
	}

	return fmt.Sprintf("%d tiles of %s", 1+len(sprite.More), pixels)
}

// layoutReadout places Show them at the right of the readout's second line,
// while there are pixels to mark, and Clear them before it while pixels are
// painted where the sprite's template does not allow them.
func (s *State) layoutReadout(docs frame.Docs) {
	s.marks.Rect, s.clearThem.Rect = ui.Zero(), ui.Zero()
	moved, loose := s.warned(docs)
	discouraged, notAllowed := s.templatePixels(docs)
	if moved+loose+len(discouraged)+len(notAllowed) == 0 {
		return
	}
	canvas := s.canvas()
	top := canvas.Max.Y + s.strip.height + ui.Gap + ui.LineHeight - ui.Gap
	right := canvas.Max.X - ui.Inset
	s.marks.Rect = image.Rect(right-marksWidth, top, right, top+ui.ButtonH)
	if len(notAllowed) > 0 {
		right = s.marks.Rect.Min.X - ui.Gap
		s.clearThem.Rect = image.Rect(right-clearWidth, top, right, top+ui.ButtonH)
	}
}

// warned counts the tile's pixels painted with a colour that has moved, and
// its loose colours.
func (s *State) warned(docs frame.Docs) (int, int) {
	colors := s.colors(docs)
	moved, loose := 0, 0
	if tileID, ok := s.tileID(docs); ok {
		docs.View(tileID, func(document client.Document) {
			if tileDoc, isTile := document.Model.(*artplugin.TileDocument); isTile {
				moved = tileDoc.Tile.Count(colors.Moved)
				loose = tileDoc.Tile.Count(art.ColorRef.IsLoose)
			}
		})
	}

	return moved, loose
}

// problem says what is wrong with the tile, if anything: a size other than
// the project's tile size, pixels whose colour cannot be found, pixels
// painted with a colour that has moved, loose colours, or pixels painted
// where the sprite's template does not allow them. The last three stay until
// the pixels are repainted or cleared.
func (s *State) problem(docs frame.Docs, size int) string {
	if project, ok := projectTileSize(docs); ok && project != size {
		return fmt.Sprintf("This tile is %d × %d, but the project's tiles are %d × %d.", size, size, project, project)
	}
	inHand, _ := s.tileID(docs)
	switch missing := s.shot(inHand).Missing(); {
	case missing == 1:
		return "1 pixel's colour cannot be found in its palette, so it shows clear."
	case missing > 1:
		return fmt.Sprintf("%d pixels' colours cannot be found in their palettes, so they show clear.", missing)
	}
	moved, loose := s.warned(docs)
	switch {
	case moved > 0:
		return pixels(moved) + " name a colour that has moved to another ramp. Repaint them to clear this."
	case loose > 0:
		return pixels(loose) + " are loose colours, outside every palette. Repaint them to clear this."
	}

	return s.templateProblem(docs)
}

// pixels counts pixels in words.
func pixels(count int) string {
	if count == 1 {
		return "1 pixel"
	}

	return fmt.Sprintf("%d pixels", count)
}
