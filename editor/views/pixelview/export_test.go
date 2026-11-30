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

// Note is what the readout's second line says when nothing is wrong.
func (s *State) Note(docs frame.Docs) string { return s.templateNote(docs) }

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
		{Name: "canvas", Rect: s.canvas()},
	}
}

// ShapePixels and Regular expose the shape tools' pixels to tests.
var (
	ShapePixels = shapePixels
	Regular     = regular
)

// UsedBy is what the panel lists under Used by.
func (s *State) UsedBy(docs frame.Docs) []string { return s.usedByLines(docs) }
