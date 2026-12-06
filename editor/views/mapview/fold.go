package mapview

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
)

// The Map's left panel folds when told to (increment 43): by its fold
// button or Cmd+Shift+I, for every Map, as the editor window keeps it per
// kind of view. Folded, it is a rail of its tools, each by its key, so the
// tool in hand stays one click away; the status bar names it, its tile and
// what the pointer is over. The fold and the rail are the frame's, shared
// with the Pixel editor (increment 69).

// RailWidth is how wide the folded panel's rail is.
const RailWidth = frame.RailWidth

// The rail's two buttons that step the layer in hand, by their keys.
const (
	railBelow = "layer-below"
	railAbove = "layer-above"
)

// railTools lists the Map's tools for its rail, each by its key, and after
// them the keys that take the layer below or above in hand.
func railTools() []frame.RailTool {
	rail := make([]frame.RailTool, 0, len(tools())+ui.Half)
	for _, each := range tools() {
		rail = append(rail, frame.RailTool{ID: string(each.tool), Key: string(each.key)})
	}

	return append(rail, frame.RailTool{ID: railBelow, Key: string(ui.KeyBracketLeft)},
		frame.RailTool{ID: railAbove, Key: string(ui.KeyBracketRight)})
}

// panelWidth is how wide the left panel is: its rail while folded.
func (s *State) panelWidth() int {
	if s.fold.Folded {
		return RailWidth
	}

	return s.panelFull()
}

// layoutFold places the fold button at the panel's top right, or at the
// rail's top, and the rail's tools under it, clearing the panel's own
// widgets while it is folded.
func (s *State) layoutFold() {
	s.fold.Layout(s.panelFull(), string(s.tool))
	if !s.fold.Folded {
		return
	}
	s.toolList.Rect, s.tileList.Rect, s.floorList.Rect = ui.Zero(), ui.Zero(), ui.Zero()
	s.layerRows = s.layerRows[:0]
	s.below.Rect, s.previewBn.Rect = ui.Zero(), ui.Zero()
}

// updateFold folds or unfolds the panel from its button, and picks a tool
// from the rail. It reports whether the press was the fold's.
func (s *State) updateFold(input *ui.Input, ctx *frame.Context) bool {
	tool, taken := s.fold.Update(input, ctx)
	switch tool {
	case "":
	case railBelow:
		s.stepLayer(1, ctx)
	case railAbove:
		s.stepLayer(-1, ctx)
	default:
		s.setTool(Tool(tool))
	}

	return taken
}

// drawRail draws the folded panel: the fold button and a button for each
// tool, the tool in hand filled.
func (s *State) drawRail(screen *ebiten.Image) {
	s.fold.Draw(screen, s.theme, s.size.Y-frame.StatusHeight)
}

// locateSides finds the zone's palettes and sounds in the inspector, and
// the fold button and the rail on the left.
func (s *State) locateSides(name string) (image.Point, bool) {
	if at, found := s.zonePalettes.Locate(name); found {
		return at, true
	}

	return s.fold.Locate(name)
}
