package mapview

import (
	"image"
	"strconv"

	"github.com/bradhannah/berad-engine/editor/client"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/ids"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
)

// The right-click menu's choices.
const (
	menuWatch        = "watch-npc"
	menuRemoveNPC    = "remove-npc"
	menuDeleteAnchor = "delete-anchor"
	menuAddAnchor    = "add-anchor"
	menuPlaceNPC     = "place-npc"
	menuClearTop     = "clear-top"
	menuClearPickup  = "clear-pickup"
	menuPreviewHere  = "preview-here"
	menuExtendFloor  = "extend-floor"
)

// cellMenu is the right-click menu and the cell it was opened on.
type cellMenu struct {
	ui.Menu

	cell Cell
	// row is the definition in the left panel's list the menu was opened
	// on, by the name floors hold for it (increment 72), or "".
	row string
	// card is the button of a card of the cells selected that the menu
	// was opened under, by the button's ID, as "fill:ground" (increment
	// 82), or "". Every item of such a menu starts with it.
	card string
}

// newMenu is a menu of items: for a cell, for a definition's row in the
// list, or for the button of a card.
func (s *State) newMenu(items []ui.MenuItem, cell Cell, row, card string) *cellMenu {
	return &cellMenu{Menu: ui.Menu{Items: items, Width: ui.MenuWidth(items, s.theme)}, cell: cell, row: row, card: card}
}

func menuItem(id, label string, disabled bool) ui.MenuItem {
	return ui.MenuItem{ID: id, Label: label, Icon: ui.IconNone, Disabled: disabled, Danger: false, Rule: false}
}

func dangerItem(id, label string) ui.MenuItem {
	item := menuItem(id, label, false)
	item.Danger = true

	return item
}

// openMenu opens the right-click menu for a cell at the cursor, and lists
// the audio library again for its ambient cues.
func (s *State) openMenu(ctx *frame.Context, floorData *floor.Floor, cell Cell, onFloor bool, at image.Point) {
	s.askAudio(ctx)
	items := s.menuItems(floorData, cell, onFloor)
	s.menu = s.newMenu(items, cell, "", "")
	s.menu.OpenAt(at, s.Grid())
}

// menuItems lists what can be done at a cell: first removing what is
// there, then adding to the cell and trying the game from it. The menu adds
// and removes only (increment 65): how a thing is set is in the inspector,
// once Select has selected it. Beyond the floor bounds, the floor can grow
// to the cell.
func (s *State) menuItems(floorData *floor.Floor, cell Cell, onFloor bool) []ui.MenuItem {
	if !onFloor {
		_, fits := extendTo(floorData.Bounds(), cell)

		return []ui.MenuItem{menuItem(menuExtendFloor, "Extend floor to here", !fits)}
	}
	live := s.preview != nil || s.remote != nil
	var items []ui.MenuItem
	if _, onNPC := s.liveNPCAt(cell); live && onNPC {
		items = append(items, menuItem(menuWatch, "Watch NPC", false))
	}
	// What is on a layer that is not drawn is not offered (increment 80).
	things := s.drawn(floor.LayerThings)
	var here []ui.MenuItem
	if things {
		remove, add := s.placedItems(floorData, cell, live)
		items, here = append(items, remove...), add
	}
	top, _ := floorData.Top(cell.X, cell.Y) //nolint:errcheck // The cell is on the floor.
	if top != "" && s.drawn(floor.LayerTop) {
		here = append(here, menuItem(menuClearTop, "Remove “"+s.tileName(top)+"”", false))
	}
	if things {
		if pickup, _ := floorData.Pickup(cell.X, cell.Y); pickup != "" { //nolint:errcheck // The cell is on the floor.
			here = append(here, menuItem(menuClearPickup, "Remove “"+s.tileName(pickup)+"”", false))
		}
		remove, add := s.markItems(floorData, cell)
		items, here = append(items, remove...), append(here, add...)
	}
	here = append(here, s.gameItems(floorData, cell, live)...)
	if len(items) > 0 && len(here) > 0 {
		here[0].Rule = true
	}

	return append(items, here...)
}

// placedItems are the menu's items for a cell's NPC and its anchor: what
// removes the one there, and what adds one.
func (s *State) placedItems(floorData *floor.Floor, cell Cell, live bool) ([]ui.MenuItem, []ui.MenuItem) {
	var remove []ui.MenuItem
	_, placed := floorData.PlacementAt(cell.X, cell.Y)
	if placed && !live {
		remove = append(remove, dangerItem(menuRemoveNPC, "Remove NPC from map"))
	}
	_, anchored := floorData.AnchorAt(cell.X, cell.Y)
	if anchored {
		remove = append(remove, dangerItem(menuDeleteAnchor, "Delete anchor"))
	}
	add := []ui.MenuItem{menuItem(menuAddAnchor, "Add anchor here", anchored)}
	if name, chosen := s.chosenNPC(); chosen {
		add = append(add, menuItem(menuPlaceNPC, "Place “"+name+"” here", placed))
	} else {
		add = append(add, menuItem(menuPlaceNPC, "Place an NPC here", true))
	}

	return remove, add
}

// gameItems are the menu's items for trying the game from a cell: Preview
// from here, Play from here, Move the player here while there is a game
// whose player can be moved, and the player start.
func (s *State) gameItems(floorData *floor.Floor, cell Cell, live bool) []ui.MenuItem {
	busy := live || s.choosing || s.starting
	standable := s.canStart(floorData, cell)
	items := []ui.MenuItem{
		menuItem(menuPreviewHere, "Preview from here", busy || !standable),
		menuItem(menuPlayHere, "Play from here", !standable),
	}
	if s.canMovePlayer() {
		items = append(items, menuItem(menuMoveHere, "Move the player here", !standable))
	}

	return append(items, s.startItem(standable, cell))
}

// chooseGame carries out one of the items for trying the game from a cell.
func (s *State) chooseGame(ctx *frame.Context, chosen string, cell Cell) {
	switch chosen {
	case menuPreviewHere:
		s.startPreviewAt(ctx, cell)
	case menuPlayHere:
		s.playFrom(ctx, cell)
	case menuMoveHere:
		s.movePlayer(ctx, cell)
	}
}

// chosenNPC returns the name of the NPC chosen in the NPC list, if any.
func (s *State) chosenNPC() (string, bool) {
	npcID, err := ids.Parse(s.npc)
	if err != nil {
		return "", false
	}
	name := s.names.Name(npcID, "")

	return name, name != ""
}

// extendTo returns the floor bounds grown to include a cell, and whether the
// floor may be that large.
func extendTo(bounds image.Rectangle, cell Cell) (image.Rectangle, bool) {
	next := bounds.Union(image.Rectangle{Min: cell, Max: cell.Add(image.Pt(1, 1))})

	return next, next.Dx() <= floor.MaxSide && next.Dy() <= floor.MaxSide
}

// updateMenu handles the open right-click menu and carries out a choice.
func (s *State) updateMenu(input *ui.Input, ctx *frame.Context) {
	menu := s.menu
	chosen := menu.Update(input)
	if !menu.IsOpen() {
		s.menu = nil
	}
	if chosen == "" || s.chooseCard(ctx, chosen, menu.card) || s.chooseDefinition(ctx, chosen, menu.row) {
		return
	}
	ctx.Docs.View(s.floor, func(document client.Document) {
		if floorDoc, ok := document.Model.(*tilefloor.Document); ok {
			s.choose(ctx, floorDoc.Floor, chosen, menu.cell)
		}
	})
}

// clearOn takes off a cell what stands on it, or its pickup if that is the
// choice made, as one step of undo.
func (s *State) clearOn(ctx *frame.Context, chosen string, cell Cell) {
	s.stroke.count++
	gesture := s.window.String() + "-clear-" + strconv.Itoa(s.stroke.count)
	cleared := tilefloor.Cell{Col: cell.X, Row: cell.Y, Layer: tilefloor.LayerTop, Tile: ""}
	if chosen == menuClearPickup {
		cleared.Layer = tilefloor.LayerThings
	}
	s.command(ctx, s.floor, tilefloor.PaintEdit, gesture, tilefloor.PaintArgs{Cells: []tilefloor.Cell{cleared}}, nil)
}

// choose carries out a right-click menu choice, selecting what it acts on
// first, as a click would. Each change is an ordinary command with undo.
func (s *State) choose(ctx *frame.Context, floorData *floor.Floor, chosen string, cell Cell) {
	switch chosen {
	case menuWatch:
		if placement, onNPC := s.liveNPCAt(cell); onNPC {
			s.watch(placement, ctx)
		}
	case menuRemoveNPC:
		if placement, found := floorData.PlacementAt(cell.X, cell.Y); found {
			s.selectPlacement(placement.ID)
			s.removePlacement(ctx)
		}
	case menuDeleteAnchor:
		if anchor, found := floorData.AnchorAt(cell.X, cell.Y); found {
			s.selectAnchor(anchor.ID)
			s.deleteAnchor(ctx)
		}
	case menuAddAnchor:
		s.addAnchor(ctx, floorData, cell)
	case menuPlaceNPC:
		s.placeNPC(ctx, floorData, cell)
	case menuClearTop, menuClearPickup:
		s.clearOn(ctx, chosen, cell)
	case menuPreviewHere, menuPlayHere, menuMoveHere:
		s.chooseGame(ctx, chosen, cell)
	case menuSetStart:
		s.setStart(ctx, cell)
	case menuExtendFloor:
		if next, fits := extendTo(floorData.Bounds(), cell); fits {
			s.requestResize(ctx, floorData, next)
		}
	default:
		s.chooseMark(ctx, floorData, chosen, cell)
	}
}
