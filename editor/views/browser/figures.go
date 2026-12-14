package browser

import (
	"encoding/json"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/client"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/figureview"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// Figures (increment 86): a figure ties a character's sprites together, a
// sprite for each action and each facing. The Figures place lists them, its
// [+] makes one with every slot empty and opens it in the Figure editor,
// and wherever a sprite is chosen to show a character, the player or an
// NPC, a figure can be chosen in its place.
const (
	sectionFigures = sectionPrefix + "figures"
	newFigure      = "new-figure"
	figureView     = figureview.ViewName
	// groupFigures and groupSprites head the two kinds that can show a
	// character, where one is chosen.
	groupFigures = "Figures"
	groupSprites = "Sprites"
)

// createFigure makes a figure with every slot empty and opens it in the
// Figure editor.
func (s *State) createFigure(ctx *frame.Context) {
	data, err := art.NewFigure().Encode()
	s.createOpened(ctx, opened{
		format: art.FigureFormatName, view: figureView,
		next: "Give its slots their sprites in the Figure editor.",
	}, data, err)
}

// opened describes a thing made and then opened in an editor of its own:
// its document type, the view that opens it and what the status bar says
// to do next.
type opened struct {
	format, view, next string
}

// createOpened makes a document in the folder shown, named for its kind
// with a number when that name is taken, selects it, opens it and says
// what to do next. An err from encoding its first contents is said and
// nothing is made.
func (s *State) createOpened(ctx *frame.Context, what opened, data json.RawMessage, err error) {
	if err != nil {
		ctx.Frame.Status(err.Error())

		return
	}
	name := uniqueName(kindOf(what.format).label, names(s.entries(ctx.Docs, what.format)))
	args := newDocument(what.format, name, ids.ULID{}, data)
	args.Folder = s.targetFolder(ctx.Docs, what.format)
	s.command(ctx, project.IndexID(), project.CreateEdit, "", args, func(result protocol.Result, _ error) {
		s.list.Selected = result.Created.String()
		ctx.Requests.Open(what.view, result.Created, false)
		ctx.Frame.Status("Made “" + name + "”. " + what.next)
	}, nil)
}

// figureHeld returns a figure, once it is loaded, when that is what an ID
// names.
func (s *State) figureHeld(docs frame.Docs, figureID ids.ULID) (art.Figure, bool) {
	found, loaded := art.NewFigure(), false
	docs.View(figureID, func(document client.Document) {
		if held, ok := document.Model.(*artplugin.FigureDocument); ok {
			found, loaded = held.Figure, true
		}
	})

	return found, loaded
}

// drawnFrom returns the documents that what shows a character is drawn
// from: a sprite itself, or a figure and the sprite in each of its slots.
// A figure not yet loaded is returned alone, so that it is asked for.
func (s *State) drawnFrom(docs frame.Docs, shownBy ids.ULID) []ids.ULID {
	if shownBy.IsZero() {
		return nil
	}
	figure, _ := s.figureHeld(docs, shownBy)

	return append([]ids.ULID{shownBy}, figure.Sprites()...)
}

// shownSprite returns the sprite whose picture stands for what shows a
// character: a sprite itself, or for a figure the one it shows standing and
// facing south, the way a character starts. A slot whose sprite has nothing
// painted on it counts as empty, as it does in a game, so a figure with
// nothing drawn for that slot has no picture.
func (s *State) shownSprite(docs frame.Docs, shownBy ids.ULID) (ids.ULID, bool) {
	figure, isFigure := s.figureHeld(docs, shownBy)
	if !isFigure {
		return shownBy, !shownBy.IsZero()
	}
	undrawn := func(sprite ids.ULID) bool {
		_, drawn := s.spritePicture(docs, sprite)

		return !drawn || s.pictures[sprite].Blank()
	}
	shown, ok := figure.Shows(art.Slot{Action: art.ActionStand, Facing: art.FacingSouth}, undrawn)

	return shown.Sprite, ok
}

// shownPicture returns the picture of shownSprite.
func (s *State) shownPicture(docs frame.Docs, shownBy ids.ULID) (*ebiten.Image, bool) {
	sprite, ok := s.shownSprite(docs, shownBy)
	if !ok {
		return nil, false
	}

	return s.spritePicture(docs, sprite)
}

// chooseShownBy asks what shows a character: nothing, a figure or a
// sprite, the figures first, each kind under its heading.
func (s *State) chooseShownBy(ctx *frame.Context, title, none string, kind dialogKind, current ids.ULID) {
	selected := noSprite
	if !current.IsZero() {
		selected = current.String()
	}
	list := ui.NewList(spriteList, selected)
	list.Rows = append(list.Rows, ui.NewRow(noSprite, none))
	index := s.index(ctx.Docs)
	for _, group := range []struct {
		heading, format string
		icon            ui.Icon
	}{
		{groupFigures, art.FigureFormatName, ui.IconFigure}, {groupSprites, art.SpriteFormatName, ui.IconSprite},
	} {
		entries := index.OfFormat(group.format)
		if len(entries) == 0 {
			continue
		}
		list.Rows = append(list.Rows, ui.NewHeading("group:"+group.heading, group.heading))
		for _, entry := range entries {
			row := ui.NewRow(entry.ID.String(), entry.Name)
			row.Icon = group.icon
			list.Rows = append(list.Rows, row)
		}
	}
	s.dialog = ui.NewDialog(title, nil, ui.DialogButton(useID, "Use"), ui.DialogButton(ui.DialogCancel, "Cancel"))
	s.dialog.List = list
	s.dialogKind = kind
}

// shownByLine names what shows a character with its kind first, as
// "Figure: Hero" or "Sprite: Pouch", or says that it is no longer in the
// project. With nothing chosen it is none, what the character is drawn as
// then.
func (s *State) shownByLine(docs frame.Docs, shownBy ids.ULID, none string) string {
	if shownBy.IsZero() {
		return none
	}
	entry, found := s.index(docs).Entry(shownBy)
	if !found {
		return brokenShownBy
	}

	return kindOf(entry.Format).label + ": " + entry.Name
}

// What the inspectors say of a character with no figure and no sprite, and
// of one whose figure or sprite was deleted.
const (
	npcToken      = "Its token"
	playerDisc    = "No sprite yet: drawn as a disc."
	brokenShownBy = "Broken: what showed it was deleted"
)

// hasShownByState answers "shown-by=<line>": what shows the selected NPC,
// as its inspector says it, such as "Figure: Hero", "Sprite: Lantern" or
// "Its token".
func (s *State) hasShownByState(docs frame.Docs, state string) (bool, bool) {
	want, asked := strings.CutPrefix(state, "shown-by=")
	if !asked {
		return false, false
	}
	npcID, selected := s.selectedNPC(docs)
	found, loaded := s.npcOf(docs, npcID)

	return selected && loaded && s.shownByLine(docs, found.Sprite, npcToken) == want, true
}

// openLabel names the button that opens what shows a character: Open
// figure for a figure, Open sprite for a sprite or for nothing yet.
func (s *State) openLabel(docs frame.Docs, shownBy ids.ULID) string {
	if entry, found := s.index(docs).Entry(shownBy); found && entry.Format == art.FigureFormatName {
		return "Open figure"
	}

	return "Open sprite"
}

// openShownBy opens what shows a character where it is changed: a figure
// in the Figure editor, a sprite in the Pixel editor.
func (s *State) openShownBy(ctx *frame.Context, shownBy ids.ULID) {
	entry, found := s.index(ctx.Docs).Entry(shownBy)
	if view, own := documentView(entry.Format); found && own {
		ctx.Requests.Open(view, shownBy, false)
	}
}
