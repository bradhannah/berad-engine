package pixelview

import (
	"strconv"
	"strings"

	"github.com/bradhannah/berad-engine/editor/client"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/views/frame"
)

// The status bar names what is in hand in the Pixel editor (increment 49),
// as it does in a Map and a Workflow: the sprite, the tool, the colour it
// paints with, and the pixel the pointer is over with its colour.

// spriteName is the sprite's name, or "Sprite" until the project's index
// has it.
func (s *State) spriteName(docs frame.Docs) string {
	name := "Sprite"
	docs.View(project.IndexID(), func(document client.Document) {
		if index, ok := document.Model.(*project.Index); ok {
			name = index.Name(s.sprite, name)
		}
	})

	return name
}

// toolLabel is a tool's name, as the toolbar shows it.
func toolLabel(tool Tool) string {
	for _, info := range tools() {
		if info.tool == tool {
			return info.label
		}
	}

	return ""
}

// toolInHand is the tool's name, and for a rectangle or an ellipse whether
// it is drawn in outline or filled.
func (s *State) toolInHand() string {
	switch {
	case s.erasesBox():
		return toolLabel(s.tool) + ", a box"
	case !hasFill(s.tool):
		return toolLabel(s.tool)
	case s.filled[s.tool]:
		return toolLabel(s.tool) + ", filled"
	}

	return toolLabel(s.tool) + ", outline"
}

// handLine is what the status bar says is in hand.
func (s *State) handLine(docs frame.Docs) string {
	parts := []string{s.spriteName(docs), s.toolInHand()}
	if paints(s.tool) {
		if name, named := s.colorName(docs, s.color); named && s.chosen {
			parts = append(parts, name)
		} else if !s.chosen {
			parts = append(parts, "no colour")
		}
	}
	parts = append(parts, s.selectedInHand(docs)...)
	if s.hovering {
		over := "pixel " + strconv.Itoa(s.hover.X) + ", " + strconv.Itoa(s.hover.Y)
		if ref, read := s.pixelColor(docs, s.hover); read {
			if name, named := s.colorName(docs, ref); named {
				over += ": " + name
			}
		}
		parts = append(parts, over)
	}

	return strings.Join(parts, " · ")
}
