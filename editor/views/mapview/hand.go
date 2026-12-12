package mapview

import (
	"fmt"
	"strings"

	"github.com/bradhannah/berad-engine/editor/client"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/editor/views/frame"
)

// The status bar always names what is in hand (increments 39 and 79): the
// floor, the layer and its paint or the tool, and what the pointer is over,
// so a folded panel never hides what the next click will do.

// handLine is what the status bar says is in hand.
func (s *State) handLine(docs frame.Docs) string {
	parts := []string{s.floorName(docs, s.floor)}
	switch {
	case s.preview != nil:
		parts = append(parts, "Previewing")
	case s.pick != nil:
		parts = append(parts, "Picking on the map")
	default:
		parts = append(parts, s.handParts()...)
	}
	parts = append(parts, s.othersParts()...)
	if over := s.pointerOver(docs); over != "" {
		parts = append(parts, over)
	}

	return strings.Join(parts, " · ")
}

// toolLabel is a tool's name, as the tool list shows it.
func toolLabel(tool Tool) string {
	for _, each := range tools() {
		if each.tool == tool {
			return each.label
		}
	}

	return ""
}

// handParts names what is in hand: the layer and its paint, or a tool, with
// the layer Erase rubs out.
func (s *State) handParts() []string {
	switch s.tool {
	case ToolPaint:
		return []string{s.layerName(s.layer), s.paintName(s.layer)}
	case ToolErase:
		return []string{toolLabel(s.tool), s.layerName(s.layer)}
	case ToolSelect, ToolResize:
	}

	return []string{toolLabel(s.tool)}
}

// pointerOver says what the pointer is over: a cell and what shows there,
// or that it is outside the floor; "" off the canvas.
func (s *State) pointerOver(docs frame.Docs) string {
	if s.outside {
		return "outside the floor"
	}
	if !s.hovering {
		return ""
	}
	over := fmt.Sprintf("cell %d, %d", s.hover.X, s.hover.Y)
	docs.View(s.floor, func(document client.Document) {
		floorDoc, ok := document.Model.(*tilefloor.Document)
		if !ok {
			return
		}
		over += ": " + s.tileName(floorDoc.Floor.Shown(s.hover.X, s.hover.Y))
	})

	return over
}
