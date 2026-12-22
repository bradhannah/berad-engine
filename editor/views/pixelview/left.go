package pixelview

import (
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
)

// The Pixel editor's tools are listed down the left, grouped by job, each
// with its key, as the Map's are (increment 69). The panel folds to a rail
// of the tools by key, and is as wide as the author drags it; the editor
// window keeps both for every Pixel editor. Under the tools, a rectangle or
// an ellipse in hand is told to be drawn in outline or filled.

// Left panel sizes, in screen pixels.
const (
	// PanelWidth is the left panel's width until it is dragged.
	PanelWidth   = 190
	panelGap     = 10
	headingSpace = 22
	// toolGroup prefixes a group's heading row in the tool list.
	toolGroup = "tool-group:"
)

// toolListRows lists the tools under the heading of each group, each with
// its key as a cap.
func toolListRows() []ui.Row {
	var rows []ui.Row
	group := ""
	for _, info := range tools() {
		if info.group != group {
			group = info.group
			rows = append(rows, ui.NewHeading(toolGroup+group, group))
		}
		row := ui.NewRow(string(info.tool), info.label)
		row.Key = string(info.key)
		rows = append(rows, row)
	}

	return rows
}

// railTools lists the tools for the folded panel's rail, each by its key.
func railTools() []frame.RailTool {
	rail := make([]frame.RailTool, 0, len(tools()))
	for _, info := range tools() {
		rail = append(rail, frame.RailTool{ID: string(info.tool), Key: string(info.key)})
	}

	return rail
}

// panelFull is the left panel's width while it shows.
func (s *State) panelFull() int {
	if s.left > 0 {
		return s.left
	}

	return PanelWidth
}

// panelWidth is how wide the left panel is: its rail while folded.
func (s *State) panelWidth() int {
	if s.fold.Folded {
		return frame.RailWidth
	}

	return s.panelFull()
}

// LeftEdge is where the left panel ends, while it shows unfolded.
func (s *State) LeftEdge() (int, bool) { return s.panelFull(), !s.fold.Folded }

// SetLeftWidth sets the left panel's width; zero is PanelWidth.
func (s *State) SetLeftWidth(width int) { s.left = width }

// layoutLeft places the fold button, the tools and, for a rectangle or an
// ellipse in hand, Outline and Filled side by side under them; and under
// those, the buttons that cut, copy, paste and flip what is selected or the
// tile in hand (increments 85 and 92).
func (s *State) layoutLeft() {
	s.fold.Layout(s.panelFull(), string(s.tool))
	s.toolList.Rect, s.outline.Rect, s.solid.Rect = ui.Zero(), ui.Zero(), ui.Zero()
	s.toolList.Selected = string(s.tool)
	if s.fold.Folded {
		s.layoutWhole(0)

		return
	}
	top := ui.Half * ui.Gap
	s.toolList.Rect = image.Rect(0, top, s.panelFull(), top+len(s.toolList.Rows)*ui.RowHeight)
	if !hasChoice(s.tool) {
		s.layoutWhole(s.toolList.Rect.Max.Y)

		return
	}
	s.outline.Label, s.solid.Label = "Outline", "Filled"
	if s.tool == ToolEraser {
		s.outline.Label, s.solid.Label = "A pixel", "A box"
	}
	top = s.toolList.Rect.Max.Y + panelGap + headingSpace
	each := (s.panelFull() - ui.Half*ui.Inset) / ui.Half
	s.outline.Rect = image.Rect(ui.Inset, top, ui.Inset+each, top+ui.ButtonH)
	s.solid.Rect = image.Rect(ui.Inset+each, top, ui.Inset+ui.Half*each, top+ui.ButtonH)
	s.outline.On, s.solid.On = !s.filled[s.tool], s.filled[s.tool]
	s.layoutWhole(s.outline.Rect.Max.Y)
}

// updateLeft folds the panel, takes a tool from the list or the rail,
// chooses outline or filled for the shape in hand, and cuts, copies, pastes
// or flips what is selected or the tile in hand.
func (s *State) updateLeft(input *ui.Input, ctx *frame.Context) {
	if tool, _ := s.fold.Update(input, ctx); tool != "" {
		s.setTool(ctx, Tool(tool))
	}
	if s.toolList.Update(input).Changed {
		s.setTool(ctx, Tool(s.toolList.Selected))
	}
	switch {
	case s.outline.Update(input):
		s.filled[s.tool] = false
	case s.solid.Update(input):
		s.filled[s.tool] = true
	}
	s.updateWhole(input, ctx)
}

// drawLeft draws the left panel: the tools by job and what the shape in
// hand is, or folded, its rail.
func (s *State) drawLeft(screen *ebiten.Image) {
	height := s.size.Y - frame.StatusHeight
	if s.fold.Folded {
		s.fold.Draw(screen, s.theme, height)

		return
	}
	ui.FillRect(screen, image.Rect(0, 0, s.panelFull(), height), ui.ColorPage())
	ui.Divider(screen, image.Pt(s.panelFull()-ui.Outline, 0), image.Pt(s.panelFull()-ui.Outline, height))
	s.toolList.Draw(screen, s.theme)
	if !s.outline.Rect.Empty() {
		heading := "THE " + strings.ToUpper(toolLabel(s.tool)) + " IS"
		if s.tool == ToolEraser {
			heading = "THE ERASER TAKES"
		}
		top := s.outline.Rect.Min.Y - headingSpace + ui.Gap
		s.theme.Heading(screen, heading, ui.Inset, top)
		ui.DrawCap(screen, s.theme, string(choiceKey), s.solid.Rect.Max.X, top+ui.Gap, false)
		ui.DrawJoined(screen, s.theme, []*ui.Button{s.outline, s.solid})
	}
	s.drawWhole(screen)
	s.fold.Button.Draw(screen, s.theme)
}
