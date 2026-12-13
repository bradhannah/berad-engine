package pixelview

import (
	"image"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/client"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	gameplugin "github.com/bradhannah/berad-engine/editor/plugins/game"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/editor/views/kinds"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/game"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// "Used by" says what a sprite shows (increment 71): the definitions that
// chose it, and the player when the game's settings did. A sprite that
// sits in a figure names the figure and the slot first, and has Show the
// figure, which opens it (increment 87). It is a fact to
// read, not a choice to make: a sprite is chosen from the thing it shows,
// in the Project window, and one sprite can serve several. It replaces the
// Shows menu, which tied a sprite to one built-in stand-in.

// usedLines is how many users the panel lists before it counts the rest.
const usedLines = 3

// use is one thing a sprite shows: the name floors hold for a definition,
// or art.Player, and what to call it.
type use struct {
	key, named string
	// kind is what sort of definition it is, or none for the player.
	kind tiles.Kind
}

// usedBy lists what the sprite shows: the player first, then the project's
// definitions in their order. A project that has not been given its first
// definitions is read from the record of stand-in sprites.
func (s *State) usedBy(docs frame.Docs) []use {
	var users []use
	docs.View(game.SettingsID(), func(document client.Document) {
		if settings, ok := document.Model.(*gameplugin.SettingsDocument); ok && settings.Settings.Player == s.sprite {
			users = append(users, use{key: art.Player, named: "The player", kind: ""})
		}
	})
	if !kinds.Owned(docs) {
		return append(users, s.shownByRecord(docs)...)
	}
	for _, held := range kinds.All(docs) {
		if held.Definition.Sprite == s.sprite {
			kind := held.Definition.Category.Kind()
			users = append(users, use{
				key: held.Definition.ID, named: held.Definition.Name + " · " + articled(kind), kind: kind,
			})
		}
	}

	return users
}

// shownByRecord lists the stand-ins the record of stand-in sprites says the
// sprite shows, and the player.
func (s *State) shownByRecord(docs frame.Docs) []use {
	var users []use
	docs.View(art.StandInsID(), func(document client.Document) {
		standIns, ok := document.Model.(*artplugin.StandInsDocument)
		if !ok {
			return
		}
		for _, standIn := range standIns.Sprites.StandIns() {
			if sprite, _ := standIns.Sprites.Sprite(standIn); sprite != s.sprite {
				continue
			}
			named, kind := "The player", tiles.Kind("")
			if definition, known := tiles.Lookup(standIn); known {
				kind = definition.Category.Kind()
				named = definition.Name + " · " + articled(kind)
			}
			users = append(users, use{key: standIn, named: named, kind: kind})
		}
	})

	return users
}

// articled names a kind of thing as "a ground", "stairs".
func articled(kind tiles.Kind) string {
	if kind == tiles.KindStairs {
		return "stairs"
	}

	return "a " + string(kind)
}

// shownStandIn returns the first thing the sprite shows, by the name floors
// hold for it, or "" for none: the zones it is placed in offer their
// palettes first.
func (s *State) shownStandIn(docs frame.Docs) string {
	for _, user := range s.usedBy(docs) {
		if user.key != art.Player {
			return user.key
		}
	}

	return ""
}

// shows reports whether the sprite shows a definition, by the name floors
// hold for it, or the player; "" asks whether it shows nothing.
func (s *State) shows(docs frame.Docs, key string) bool {
	users := s.usedBy(docs)
	if key == "" {
		return len(users) == 0
	}
	for _, user := range users {
		if user.key == key {
			return true
		}
	}

	return false
}

// usedNames names everything that uses the sprite: each slot of a figure
// that holds it, as "Hero · Walk · Facing east", then what it shows.
func (s *State) usedNames(docs frame.Docs) []string {
	names := make([]string, 0, len(s.sits.sits))
	for _, sits := range s.sits.sits {
		names = append(names, sits.named+" · "+artplugin.SlotLabel(sits.slot))
	}
	for _, user := range s.usedBy(docs) {
		names = append(names, user.named)
	}

	return names
}

// layoutUsedBy places the Used by heading and its lines at the foot of the
// panel, with Show the figure under them for a sprite that sits in one.
func (s *State) layoutUsedBy(docs frame.Docs, left, bottom int) {
	s.sits.show.Rect = ui.Zero()
	if !s.sits.shown.IsZero() {
		wide := s.theme.TextWidth(s.sits.show.Label) + ui.Half*ui.Inset
		s.sits.show.Rect = image.Rect(left, bottom-ui.ButtonH, left+wide, bottom)
		bottom -= ui.ButtonH + ui.Gap
	}
	lines := min(max(len(s.usedNames(docs)), 1), usedLines+1)
	s.panel.showsTop = bottom - lines*ui.LineHeight - ui.LineHeight
}

// usedByLines is what the panel lists: each thing that uses the sprite, up
// to a few and then how many more, or that nothing uses it yet.
func (s *State) usedByLines(docs frame.Docs) []string {
	users := s.usedNames(docs)
	if len(users) == 0 {
		return []string{"Nothing uses this sprite yet."}
	}
	lines := make([]string, 0, usedLines+1)
	for index, user := range users {
		if index == usedLines && len(users) > usedLines+1 {
			lines = append(lines, "and "+strconv.Itoa(len(users)-usedLines)+" more")

			break
		}
		lines = append(lines, user)
	}

	return lines
}

// drawUsedBy draws the Used by heading, what uses the sprite and, for a
// sprite that sits in a figure, Show the figure.
func (s *State) drawUsedBy(screen *ebiten.Image, docs frame.Docs, left, width int) {
	s.theme.Heading(screen, "USED BY", left, s.panel.showsTop)
	lines := s.usedByLines(docs)
	ink := ui.ColorInk()
	if len(s.usedNames(docs)) == 0 {
		ink = ui.ColorMuted()
	}
	for index, line := range lines {
		s.theme.DrawText(screen, s.theme.FitText(line, width), left, s.panel.showsTop+(index+1)*ui.LineHeight, ink)
	}
	if !s.sits.show.Rect.Empty() {
		s.sits.show.Draw(screen, s.theme)
	}
}
