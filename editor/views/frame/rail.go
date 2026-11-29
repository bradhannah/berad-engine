package frame

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/ui"
)

// A view's left panel folds when told to (increment 43): by its fold button
// or Cmd+Shift+I, for every view of its kind, as the editor window keeps it.
// Folded, it is a rail of the view's tools, each by its key, so the tool in
// hand stays one click away. The Map's panel folded this way first; the
// Pixel editor's does too (increment 69).

// RailWidth is how wide a folded panel's rail is.
const RailWidth = 40

const (
	foldButton = 24
	railGap    = 4
	foldID     = "fold-left"
	railPrefix = "rail-"
)

// RailTool is a tool a rail offers: its ID and the key that chooses it,
// which is what its button shows.
type RailTool struct {
	ID, Key string
}

// Rail is a left panel's fold button and, while it is folded, a button for
// each tool, and whether the panel is folded as the frame last said.
type Rail struct {
	Folded bool
	Button *ui.Button
	tools  []RailTool
	rail   []*ui.Button
}

// NewRail returns the fold button and rail for a panel with these tools.
func NewRail(tools []RailTool) Rail {
	rail := make([]*ui.Button, 0, len(tools))
	for _, each := range tools {
		rail = append(rail, ui.NewButton(railPrefix+each.ID, each.Key))
	}

	return Rail{Folded: false, Button: ui.NewButton(foldID, "‹"), tools: tools, rail: rail}
}

// Layout places the fold button at the top right of a panel that wide, or,
// folded, at the rail's top with the tools under it, the one in hand
// filled. A view clears its own panel's widgets while it is folded.
func (r *Rail) Layout(full int, inHand string) {
	top := railGap
	if !r.Folded {
		r.Button.Label = "‹"
		r.Button.Rect = image.Rect(full-foldButton-railGap*ui.Half, top, full-railGap*ui.Half, top+foldButton)
		for _, button := range r.rail {
			button.Rect = ui.Zero()
		}

		return
	}
	r.Button.Label = "›"
	left := (RailWidth - foldButton) / ui.Half
	r.Button.Rect = image.Rect(left, top, left+foldButton, top+foldButton)
	top += foldButton + ui.Inset
	for index, button := range r.rail {
		button.Rect = image.Rect(left, top, left+foldButton, top+foldButton)
		button.On = r.tools[index].ID == inHand
		top += foldButton + railGap
	}
}

// Update folds or unfolds the panel from its button, and picks a tool from
// the rail. It returns the tool picked, or none, and whether the press was
// the fold's or the rail's.
func (r *Rail) Update(input *ui.Input, ctx *Context) (string, bool) {
	if r.Button.Update(input) {
		ctx.Frame.ShowLeft.On = !ctx.Frame.ShowLeft.On

		return "", true
	}
	for index, button := range r.rail {
		if !button.Rect.Empty() && button.Update(input) {
			return r.tools[index].ID, true
		}
	}

	return "", false
}

// Draw draws the folded panel, that high: the fold button and a button for
// each tool, the tool in hand filled.
func (r *Rail) Draw(screen *ebiten.Image, theme *ui.Theme, height int) {
	ui.FillRect(screen, image.Rect(0, 0, RailWidth, height), ui.ColorPage())
	ui.Divider(screen, image.Pt(RailWidth-ui.Outline, 0), image.Pt(RailWidth-ui.Outline, height))
	r.Button.Draw(screen, theme)
	for _, button := range r.rail {
		button.Draw(screen, theme)
	}
}

// Locate finds the fold button, "ui:fold-left", and a rail's tool,
// "ui:rail-<tool>", for input scripts.
func (r *Rail) Locate(name string) (image.Point, bool) {
	if name == "ui:"+foldID {
		return ui.Center(r.Button.Rect), !r.Button.Rect.Empty()
	}
	for _, button := range r.rail {
		if name == "ui:"+button.ID {
			return ui.Center(button.Rect), !button.Rect.Empty()
		}
	}

	return image.Pt(0, 0), false
}
