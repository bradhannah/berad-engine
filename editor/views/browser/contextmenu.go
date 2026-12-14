package browser

import (
	"image"
	"strings"

	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/npc"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
	"github.com/bradhannah/berad-engine/engine/tiles"
	flow "github.com/bradhannah/berad-engine/engine/workflow"
	"github.com/bradhannah/berad-engine/engine/zone"
)

// The right-click menu's own choices. Making something shares New ▾'s item
// IDs.
const (
	contextOpen   = "context-open"
	contextRename = "context-rename"
	contextMove   = "context-move"
	contextDelete = "context-delete"
)

// typeLabel names a type in the right-click menu's items, as "New zone".
func typeLabel(format string) string {
	return map[string]string{
		zone.FormatName: "zone", flow.FormatName: "workflow", npc.FormatName: npcLabel,
		art.SpriteFormatName: "sprite", art.FigureFormatName: "figure", art.PaletteFormatName: "palette",
		artplugin.TemplateFormatName: "template", tiles.FormatName: "definition",
	}[format]
}

// typeIcon is a type's icon in the right-click menu.
func typeIcon(format string) ui.Icon {
	return map[string]ui.Icon{
		zone.FormatName: ui.IconZone, flow.FormatName: ui.IconWorkflow, npc.FormatName: ui.IconNPC,
		art.SpriteFormatName: ui.IconSprite, art.FigureFormatName: ui.IconFigure,
		art.PaletteFormatName:        ui.IconPalette,
		artplugin.TemplateFormatName: ui.IconTemplate, tiles.FormatName: ui.IconGround,
	}[format]
}

// newItem is the item that makes a document of a type.
func newItem(format string) ui.MenuItem {
	return contextItem(sectionNew(formatSection(format)), "New "+typeLabel(format), typeIcon(format))
}

// makeItems lists what makes a document of a type and a folder for it. A
// type whose section has no [+], such as palettes, makes only folders.
func makeItems(format, folderLabel string) []ui.MenuItem {
	folder := contextItem(newFolderPrefix+format, folderLabel, ui.IconFolder)
	if sectionNew(formatSection(format)) == "" {
		return []ui.MenuItem{folder}
	}

	return []ui.MenuItem{newItem(format), folder}
}

// contextClick is a right-click waiting for the selection to settle: the row
// it landed on, or "" below the rows, and where the pointer was.
type contextClick struct {
	row     string
	at      image.Point
	pending bool
}

func noContextClick() contextClick { return contextClick{row: "", at: image.Pt(0, 0), pending: false} }

func contextItem(id, label string, icon ui.Icon) ui.MenuItem {
	return ui.MenuItem{ID: id, Label: label, Icon: icon, Disabled: false, Danger: false, Rule: false}
}

// ruled starts a group with an item.
func ruled(item ui.MenuItem) ui.MenuItem {
	item.Rule = true

	return item
}

// rightClicked selects what a right-click landed on, so the menu acts on
// it: a document or a folder. A section heading or the space below the rows
// selects nothing, so what the menu makes goes at the top of its section.
func (s *State) rightClicked(row string, point image.Point) {
	selected := row
	if row == "" || strings.HasPrefix(row, sectionPrefix) {
		selected = ""
	}
	if s.list.Selected != selected {
		s.list.Selected = selected
		s.focus.Set(nil)
	}
	s.context = contextClick{row: row, at: point, pending: true}
}

// openContextMenu opens the right-click menu once the selection has settled.
// When the inspector's unsaved changes held the selection back, it does not
// open.
func (s *State) openContextMenu(docs frame.Docs) {
	click := s.context
	s.context = noContextClick()
	if !click.pending || s.guard.Active() {
		return
	}
	if row := click.row; row != "" && !strings.HasPrefix(row, sectionPrefix) && s.list.Selected != row {
		return
	}
	items := s.contextItems(docs, click.row)
	if len(items) == 0 {
		return
	}
	s.contextMenu.Items, s.contextMenu.Width = items, ui.MenuWidth(items, s.theme)
	s.askSpriteKind(&s.contextMenu)
	s.contextMenu.OpenAt(click.at, frame.AboveStatus(s.size))
	s.contextAt = click.at
}

// contextItems lists what a right-click offers where it landed. On a section
// heading it makes a document or a folder of that type; on a folder it makes
// a document or a folder inside it, and renames, moves or deletes it; on a
// document it opens it, makes another beside it, and renames, moves or
// deletes it. Below the rows it offers what the place in hand holds.
func (s *State) contextItems(docs frame.Docs, row string) []ui.MenuItem {
	if audioItem(row) {
		return s.audioContextItems()
	}
	if _, isLayer := strings.CutPrefix(row, layerRowPrefix); isLayer || row == "" && s.place == sectionLayers {
		// A layer is changed in its inspector alone.
		return nil
	}
	if row == "" {
		return s.belowItems(docs)
	}
	if format := sectionFormat(row); strings.HasPrefix(row, sectionPrefix) {
		if format == "" {
			return nil
		}

		return makeItems(format, "New "+typeLabel(format)+" folder")
	}
	if folder, isFolder := parseFolderRow(row); isFolder {
		index := s.index(docs)
		remove := ruled(dangerous(contextItem(contextDelete, "Delete folder", ui.IconNone)))
		remove.Disabled = hasChildren(index.Folders(folder.Format), index.OfFormat(folder.Format), folder.Path)

		return append(makeItems(folder.Format, "New folder"),
			ruled(contextItem(contextRename, "Rename", ui.IconNone)),
			contextItem(contextMove, "Move to…", ui.IconNone),
			remove,
		)
	}
	entry, ok := s.selected(docs)
	if !ok {
		return nil
	}
	if entry.Format == floor.FormatName {
		return s.floorItems(docs, entry)
	}

	return s.documentItems(docs, entry)
}

// itemSection returns the section that lists what a New ▾ item makes, or
// "" for a floor, which belongs to a zone.
func itemSection(item string) string {
	if format, isFolder := strings.CutPrefix(item, newFolderPrefix); isFolder {
		return formatSection(format)
	}
	if _, drawn := drawnItem(item); drawn {
		return sectionSprites
	}
	switch {
	case strings.HasPrefix(item, newDefinitionPrefix):
		return sectionDefinitions
	case item == newZoneLoop:
		return sectionWorkflows
	}

	return newSection(item)
}

// belowItems lists what a right-click below the rows offers (increment
// 74): what the place in hand holds, a thing of its kind and a folder for
// it, each made in the folder in hand. Home and a search's matches, which
// list everything, offer everything New ▾ makes; World state and Settings,
// where nothing is made this way, offer nothing. A floor is never offered:
// it is added to a zone.
func (s *State) belowItems(docs frame.Docs) []ui.MenuItem {
	everything := s.place == placeHome || s.place == placeMatches
	kind := kindOfPlace(s.place)
	var items []ui.MenuItem
	for _, item := range s.newItems(docs) {
		if item.ID == newFloor || (!everything && (kind == "" || itemSection(item.ID) != kind)) {
			continue
		}
		if !everything {
			// One kind's lines stand together, with a rule above its
			// folder alone.
			item.Rule = len(items) > 0 && strings.HasPrefix(item.ID, newFolderPrefix)
		}
		items = append(items, item)
	}

	return items
}

func dangerous(item ui.MenuItem) ui.MenuItem {
	item.Danger = true

	return item
}

// documentItems lists a zone's, workflow's, NPC's, sprite's or palette's
// right-click menu. A zone can gain a floor; an NPC opens its behaviour. A
// document every project holds keeps its name and cannot be deleted.
func (s *State) documentItems(docs frame.Docs, entry project.Entry) []ui.MenuItem {
	open := contextItem(contextOpen, "Open", ui.IconNone)
	open.Disabled = kindOf(entry.Format).open == ""
	if entry.Format == npc.FormatName {
		open.Label = "Open behaviour"
		found, loaded := s.npcOf(docs, entry.ID)
		open.Disabled = !loaded || found.Behaviour.IsZero()
	}
	makes := makeItems(entry.Format, "New folder")
	makes[0] = ruled(makes[0])
	items := append([]ui.MenuItem{open}, makes...)
	if entry.Format == zone.FormatName {
		items = append(items, contextItem(newFloor, "Add floor", ui.IconFloor))
	}
	fixed := everyProjectHolds(entry.ID)
	rename := ruled(contextItem(contextRename, "Rename", ui.IconNone))
	remove := ruled(dangerous(contextItem(contextDelete, "Delete", ui.IconNone)))
	rename.Disabled, remove.Disabled = fixed, fixed

	items = append(items, s.homeItems(entry)...)

	return append(items, rename, contextItem(contextMove, "Move to…", ui.IconNone), remove)
}

// floorItems lists a floor's right-click menu. A floor stays with its zone,
// so it cannot move into a folder.
func (s *State) floorItems(docs frame.Docs, entry project.Entry) []ui.MenuItem {
	_, inZone := s.zoneOf(docs, entry.ID)
	open := contextItem(contextOpen, "Open map", ui.IconNone)
	open.Disabled = !inZone
	addFloor := ruled(contextItem(newFloor, "Add floor", ui.IconFloor))
	addFloor.Disabled = !inZone

	items := append([]ui.MenuItem{open, addFloor}, s.homeItems(entry)...)

	return append(items,
		ruled(contextItem(contextRename, "Rename", ui.IconNone)),
		ruled(dangerous(contextItem(contextDelete, "Delete", ui.IconNone))))
}

// chooseFromContext carries out a right-click menu choice on the selection.
func (s *State) chooseFromContext(ctx *frame.Context, chosen string) {
	switch chosen {
	case "":
	case contextOpen:
		s.openSelected(ctx)
	case contextOpenAudio:
		s.openCue(ctx)
	case contextRename:
		s.startRename(ctx.Docs)
	case contextMove:
		if s.moveItems(ctx.Docs) {
			s.moveMenu.OpenAt(s.contextAt, frame.AboveStatus(s.size))
		}
	case contextDelete:
		s.deleteSelected(ctx)
	case contextPin:
		s.togglePin(ctx)
	case contextReveal:
		if entry, ok := s.selected(ctx.Docs); ok {
			s.reveal(ctx.Docs, entry.ID)
		}
	default:
		s.create(ctx, chosen)
	}
}

// startRename focuses the selection's name with all of it selected, ready
// to type over.
func (s *State) startRename(docs frame.Docs) {
	s.syncName(docs)
	s.layout(docs)
	s.focus.Set(s.name)
	if buffer := s.name.Field.Buffer(); buffer != nil {
		buffer.SelectAll()
	}
}
