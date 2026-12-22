package pixelview

import (
	"image"

	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/editor/views/frame/frametest"
)

// PanelScroll returns how far the palette panel's swatches are scrolled.
func (s *State) PanelScroll() int { return s.scroll }

// PanelArea returns the area the palette panel's swatches scroll in.
func (s *State) PanelArea() image.Rectangle { return s.panel.area }

// Warned counts the tile's pixels named by a moved colour, and loose ones.
func (s *State) Warned(docs frame.Docs) (int, int) { return s.warned(docs) }

// Problem is what the readout's second line says.
func (s *State) Problem(docs frame.Docs) string {
	size, _ := s.tileSize(docs)

	return s.problem(docs, size)
}

// SelectedNote is what the readout's second line says of the selected
// pixels that are painted nowhere where they are.
func (s *State) SelectedNote(docs frame.Docs) string { return s.selectedNote(docs) }

// Note is what the readout's second line says when nothing is wrong.
func (s *State) Note(docs frame.Docs) string { return s.note(docs) }

// Carried is what the strip says of the tiles a sprite of one tile carries
// beside the one it shows.
func (s *State) Carried(docs frame.Docs) string {
	sprite, _ := s.spriteNow(docs)

	return s.carried(docs, sprite)
}

// EditTemplateItem is the Template menu's Edit template… item.
func EditTemplateItem() string { return editTemplateItem }

// Toolbar names the places of the left panel's tools and its choice of
// outline or filled, of the toolbar's controls, and of the canvas.
func (s *State) Toolbar() []frametest.Part {
	zoom := image.Rect(s.zoomOut.Rect.Min.X, s.zoomOut.Rect.Min.Y, s.zoomIn.Rect.Max.X, s.zoomIn.Rect.Max.Y)

	return []frametest.Part{
		{Name: "tools", Rect: s.toolList.Rect}, {Name: "Outline", Rect: s.outline.Rect},
		{Name: "Filled", Rect: s.solid.Rect}, {Name: "zoom", Rect: zoom}, {Name: "Fit", Rect: s.zoomFit.Rect},
		{Name: "template", Rect: s.overlay.Rect}, {Name: "Grid", Rect: s.grid.Rect},
		{Name: "canvas", Rect: s.canvas()}, {Name: "Cut", Rect: s.whole.cut.Rect}, {Name: "Copy", Rect: s.whole.copyIt.Rect},
		{Name: "Paste", Rect: s.whole.paste.Rect}, {Name: "Flip horizontal", Rect: s.whole.across.Rect},
		{Name: "Flip vertical", Rect: s.whole.downward.Rect},
	}
}

// ShapePixels and Regular expose the shape tools' pixels to tests.
var (
	ShapePixels = shapePixels
	Regular     = regular
)

// SlotTip is the tip of the slot of the figure's board under a point.
func (s *State) SlotTip(docs frame.Docs, at image.Point) string {
	said, _ := s.slotTip(docs, at)

	return said
}

// UsedBy is what the panel lists under Used by.
func (s *State) UsedBy(docs frame.Docs) []string { return s.usedByLines(docs) }

// PastNote is what the readout's second line says of the pixels painted
// past the shadow of the piece in hand.
func (s *State) PastNote() string { return s.pastNote() }

// ShadowUnder is what the readout adds for a pixel outside the shadow of
// the piece in hand.
func (s *State) ShadowUnder(docs frame.Docs, pixel image.Point) string {
	size, _ := s.tileSize(docs)

	return s.shadowUnder(docs, pixel, size)
}
