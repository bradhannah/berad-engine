package mapview

import (
	"fmt"
	"image"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	gameplugin "github.com/bradhannah/berad-engine/editor/plugins/game"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/ui/pen"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/game"
	"github.com/bradhannah/berad-engine/engine/gameload"
	"github.com/bradhannah/berad-engine/engine/ids"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
)

// Select is the one tool that selects what sits on a cell (increment 65):
// an anchor, an NPC, an ambient sound, a portal, the player start, or the
// walls. A click selects one thing, and the inspector shows it with its
// controls; where a cell holds several, a menu at the cell asks which.
// Dragging the selected thing moves it. A click with Select never adds or
// changes anything, and the tools that add never select. A click on a cell
// with nothing to select, or a box dragged from one, selects cells
// (increment 82): see cells.go.

// thingKind is a kind of thing that can be selected on a cell.
type thingKind string

// The kinds, in the order a cell's things are listed.
const (
	kindNPC    thingKind = "npc"
	kindAnchor thingKind = "anchor"
	kindPortal thingKind = "portal"
	kindSound  thingKind = "sound"
	kindStart  thingKind = "start"
	kindWalls  thingKind = "walls"
	// selectItem prefixes a kind in the menu that asks which of a cell's
	// things to select.
	selectItem = "select:"
)

// thing is one thing on a cell: its kind, its ID where it has one, the cell,
// and what the menu that asks which calls it.
type thing struct {
	kind  thingKind
	id    ids.ULID
	cell  Cell
	label string
}

// thingDrag is a press with Select on a cell that holds something: the thing
// a drag from there moves, if one is settled, and where the press was. ask
// says a click there, released where it was pressed, asks which of the
// cell's things to select.
type thingDrag struct {
	thing   thing
	settled bool
	from    Cell
	ask     bool
}

// thingsAt lists what can be selected on a cell, in a fixed order: the NPC,
// the anchor, the portal, the ambient sound, the player start, and the run
// of walls when the cell is a wall. What is on a layer that is not drawn
// is not listed (increment 80): it cannot be seen to be clicked.
func (s *State) thingsAt(floorData *floor.Floor, cell Cell) []thing {
	var things []thing
	if s.drawn(floor.LayerThings) {
		things = s.marksAt(floorData, cell)
	}
	if s.drawn(floor.LayerTop) && isWallAt(floorData, cell) {
		things = append(things, runOfWalls(cell))
	}

	return things
}

// runOfWalls is the run of walls a wall's cell belongs to, as a thing to
// select.
func runOfWalls(cell Cell) thing {
	return thing{kind: kindWalls, id: ids.ULID{}, cell: cell, label: "The run of walls"}
}

// heldAt lists everything on a cell that is a thing to select, drawn or
// not: what is selected stays selected when its layer is hidden.
func (s *State) heldAt(floorData *floor.Floor, cell Cell) []thing {
	things := s.marksAt(floorData, cell)
	if isWallAt(floorData, cell) {
		things = append(things, runOfWalls(cell))
	}

	return things
}

// marksAt lists what the layer of things holds on a cell that can be
// selected: the NPC, the anchor, the portal, the ambient sound and the
// player start.
func (s *State) marksAt(floorData *floor.Floor, cell Cell) []thing {
	var things []thing
	add := func(kind thingKind, id ids.ULID, label string) {
		things = append(things, thing{kind: kind, id: id, cell: cell, label: label})
	}
	if placement, found := floorData.PlacementAt(cell.X, cell.Y); found {
		add(kindNPC, placement.ID, "NPC: "+s.names.Name(placement.NPC, "its definition is gone"))
	}
	if anchor, found := floorData.AnchorAt(cell.X, cell.Y); found {
		add(kindAnchor, anchor.ID, "Anchor: "+anchor.Name)
	}
	if portal, found := floorData.PortalAt(cell.X, cell.Y); found {
		add(kindPortal, portal.ID, "Portal to "+s.portalNamed(portal.ID))
	}
	if sound, found := floorData.SoundAt(cell.X, cell.Y); found {
		add(kindSound, sound.ID, "Ambient sound: "+s.cueName(sound.Cue))
	}
	if s.startHere(cell) {
		add(kindStart, ids.ULID{}, "Player start")
	}

	return things
}

// wallsHidden says, where the layer of walls is not drawn, that its walls
// cannot be selected, and reports whether it said so.
func (s *State) wallsHidden(ctx *frame.Context) bool {
	if s.drawn(floor.LayerTop) {
		return false
	}
	ctx.Frame.Status(s.layerName(floor.LayerTop) + " is hidden, so its walls are not selected")

	return true
}

// portalNamed is the anchor a portal leads to, by name, or "nowhere".
func (s *State) portalNamed(portalID ids.ULID) string {
	leads := s.portals.leads[portalID]
	if leads.state != gameload.Held || leads.anchor == "" {
		return nowhereLabel
	}

	return leads.anchor
}

// clearSelection selects nothing: alone, or before something else is
// selected. Where a press on the map, a choice from a cell's menu or a
// line in History has it called, an unsaved anchor name is asked about
// before the inspector leaves it (guardAnchor). Where Escape has, it is
// not; nor is it asked about by another floor, which lets go of what is
// selected itself. The name typed is then lost, which increment 82 found
// and left as it is.
func (s *State) clearSelection() {
	s.selected, s.anchor, s.placement = nil, ids.ULID{}, ids.ULID{}
	s.sound, s.portal, s.startPicked, s.cells = ids.ULID{}, ids.ULID{}, false, nil
}

// anySelected reports whether anything is selected: a thing, walls or
// cells.
func (s *State) anySelected() bool {
	return !s.anchor.IsZero() || !s.placement.IsZero() || !s.sound.IsZero() || !s.portal.IsZero() || s.startPicked ||
		len(s.selected) > 0 || s.cells != nil
}

// selectThing selects one thing, and nothing else.
func (s *State) selectThing(floorData *floor.Floor, chosen thing) {
	switch chosen.kind {
	case kindAnchor:
		s.selectAnchor(chosen.id)
	case kindNPC:
		s.selectPlacement(chosen.id)
	case kindSound:
		s.clearSelection()
		s.sound = chosen.id
	case kindPortal:
		s.clearSelection()
		s.portal = chosen.id
	case kindStart:
		s.clearSelection()
		s.startPicked = true
	case kindWalls:
		s.clearSelection()
		s.selected = WallRun(floorData, chosen.cell)
	}
	s.focus.Set(nil)
}

// isSelected reports whether a thing is the one selected.
func (s *State) isSelected(candidate thing) bool {
	switch candidate.kind {
	case kindAnchor:
		return s.anchor == candidate.id
	case kindNPC:
		return s.placement == candidate.id
	case kindSound:
		return s.sound == candidate.id
	case kindPortal:
		return s.portal == candidate.id
	case kindStart:
		return s.startPicked
	case kindWalls:
	}

	return false
}

// syncSelection drops a selected sound or portal that is gone from the
// floor, and the player start when it is not on the floor shown.
func (s *State) syncSelection(floorData *floor.Floor) {
	if _, _, found := floorData.Sound(s.sound); !found {
		s.sound = ids.ULID{}
	}
	if _, _, found := floorData.Portal(s.portal); !found {
		s.portal = ids.ULID{}
	}
	start := s.playerStart
	if start.IsZero() || start.Zone != s.zone || start.Floor != s.floor {
		s.startPicked = false
	}
}

// updateSelect handles the Select tool. A press on a cell that holds one
// thing selects it; on a cell that holds several, releasing where it was
// pressed asks which. A drag from the selected thing's cell, or from a cell
// with one thing, moves it. A wall alone selects its run and a double-click
// inside a room its walls. A click on a cell with nothing to select selects
// that cell, and a drag from one the cells of the box (increment 82).
func (s *State) updateSelect(input *ui.Input, ctx *frame.Context, floorData *floor.Floor, cell Cell, onFloor bool) {
	if input.Pressed && onFloor {
		s.pressSelect(input, ctx, floorData, cell)
	}
	if s.rect != nil && !floorData.In(s.rect.from.X, s.rect.from.Y) {
		// The cell the box began in has left the floor, as another window
		// may make it do: the box is let go, since its far corner is kept
		// on the floor and it would select cells it was never dragged over.
		s.rect = nil
	}
	if s.rect != nil && (input.Down || input.Released) {
		// The box follows the pointer wherever it goes, also beyond the
		// floor and in the frame the button is let go in, so that one
		// dragged fast or past the floor's edge reaches as far as it was
		// taken. Its far corner is kept on the floor, so that the box
		// drawn is the box that will be selected.
		s.rect.to = nearestOn(floorData.Bounds(), cell)
	}
	if s.rect != nil && !input.Down {
		s.selectBox(ctx, floorData, s.rect.from, s.rect.to)
		s.rect = nil
	}
	if s.moving != nil && !input.Down {
		drag := s.moving
		s.moving = nil
		s.releaseSelect(ctx, floorData, *drag, cell, onFloor)
	}
}

// nearestOn is the cell of a floor nearest a cell: the cell itself where it
// is on the floor.
func nearestOn(bounds image.Rectangle, cell Cell) Cell {
	return Cell{
		X: min(max(cell.X, bounds.Min.X), bounds.Max.X-1), Y: min(max(cell.Y, bounds.Min.Y), bounds.Max.Y-1),
	}
}

// selectBox selects the cells of a box dragged with Select, or the one
// cell clicked, and says how many (increment 82). The walls among them are
// selected from there, by Select walls on the card of their layer. A box of
// more cells than are selected at once is refused, and says how many.
func (s *State) selectBox(ctx *frame.Context, floorData *floor.Floor, from, until Cell) {
	box := image.Rectangle{Min: from, Max: until}.Canon()
	box.Max = box.Max.Add(image.Pt(1, 1))
	box = box.Intersect(floorData.Bounds())
	count := box.Dx() * box.Dy()
	switch {
	case box.Empty():
	case count > maxCellsSelected:
		ctx.Frame.Refuse("That box holds " + strconv.Itoa(count) + " cells. At most " +
			strconv.Itoa(maxCellsSelected) + " are selected at once")
	default:
		s.clearSelection()
		s.cellCount++
		s.cells = &cellSel{box: box, only: nil, in: nil, narrowed: nil, serial: s.cellCount, edges: nil}
		ctx.Frame.Status("Selected " + cellsCounted(count))
	}
}

// pressSelect takes a press with Select on a cell of the floor.
func (s *State) pressSelect(input *ui.Input, ctx *frame.Context, floorData *floor.Floor, cell Cell) {
	things := s.thingsAt(floorData, cell)
	switch {
	case input.DoubleClick && len(things) == 0 && s.wallsHidden(ctx):
	case input.DoubleClick && len(things) == 0:
		walls, closed := RoomWalls(floorData, cell)
		if !closed {
			ctx.Frame.Refuse("That space is not closed in by walls and doors")

			return
		}
		s.clearSelection()
		s.selected = walls
		ctx.Frame.Status(fmt.Sprintf("Selected the %d walls around this room", len(walls)))
	case len(things) == 0:
		s.clearSelection()
		s.rect = &rectDrag{from: cell, to: cell}
	case len(things) == 1 && things[0].kind == kindWalls:
		s.selectThing(floorData, things[0])
		ctx.Frame.Status("Selected a run of " + wallsCounted(len(s.selected)))
	case len(things) == 1:
		s.selectThing(floorData, things[0])
		s.moving = &thingDrag{thing: things[0], settled: true, from: cell, ask: false}
	default:
		drag := &thingDrag{thing: things[0], settled: false, from: cell, ask: true}
		for _, each := range things {
			if s.isSelected(each) {
				drag.thing, drag.settled = each, true
			}
		}
		s.moving = drag
	}
}

// releaseSelect ends a press with Select: released where it was pressed on
// a cell with several things, it asks which to select; released on another
// cell, it moves the thing the drag settled on.
func (s *State) releaseSelect(ctx *frame.Context, floorData *floor.Floor, drag thingDrag, cell Cell, onFloor bool) {
	switch {
	case onFloor && cell == drag.from && drag.ask:
		s.askWhich(floorData, cell)
	case !onFloor || cell == drag.from || !drag.settled:
	default:
		s.moveThing(ctx, floorData, drag.thing, cell)
	}
}

// askWhich opens a menu at a cell that lists its things, to select one.
func (s *State) askWhich(floorData *floor.Floor, cell Cell) {
	things := s.thingsAt(floorData, cell)
	items := make([]ui.MenuItem, 0, len(things))
	for _, each := range things {
		items = append(items, menuItem(selectItem+string(each.kind), each.label, false))
	}
	at := pen.WindowRect(s.camera.cellRect(cell, s.stage())).Max
	s.menu = s.newMenu(items, cell, "", "")
	s.menu.OpenAt(at, s.Grid())
}

// chooseWhich selects the thing chosen in the menu that asks which, and
// reports whether the choice was one of its.
func (s *State) chooseWhich(ctx *frame.Context, floorData *floor.Floor, chosen string, cell Cell) bool {
	kind, asked := strings.CutPrefix(chosen, selectItem)
	if !asked {
		return false
	}
	for _, each := range s.thingsAt(floorData, cell) {
		if string(each.kind) == kind {
			s.selectThing(floorData, each)
			ctx.Frame.Status("Selected " + lowerFirst(each.label) + ". Drag it to move it.")
		}
	}

	return true
}

// lowerFirst starts a label with a small letter, for the middle of a
// sentence.
func lowerFirst(label string) string {
	if label == "" || strings.HasPrefix(label, "NPC") {
		return label
	}

	return strings.ToLower(label[:1]) + label[1:]
}

// moveThing moves a thing to another cell of its floor: one edit, with
// undo. A cell that already holds one of its kind refuses.
func (s *State) moveThing(ctx *frame.Context, floorData *floor.Floor, moved thing, target Cell) {
	switch moved.kind {
	case kindAnchor:
		s.moveAnchor(ctx, floorData, moved.id, target)
	case kindNPC:
		s.movePlacement(ctx, floorData, moved.id, target)
	case kindSound:
		s.moveSound(ctx, floorData, moved.id, target)
	case kindPortal:
		s.movePortal(ctx, floorData, moved.id, target)
	case kindStart:
		s.moveStart(ctx, floorData, target)
	case kindWalls:
	}
}

func (s *State) moveAnchor(ctx *frame.Context, floorData *floor.Floor, anchorID ids.ULID, target Cell) {
	moved, _, found := floorData.Anchor(anchorID)
	_, taken := floorData.AnchorAt(target.X, target.Y)
	switch {
	case !found:
	case taken:
		ctx.Frame.Refuse("Another anchor is already there")
	default:
		moved.Col, moved.Row = target.X, target.Y
		says := fmt.Sprintf("Moved %s to %d, %d", anchorName(moved.Name), target.X, target.Y)
		s.commandSaying(ctx, s.floor, tilefloor.UpdateAnchorEdit, "", says, tilefloor.UpdateAnchorArgs{Anchor: moved}, nil)
	}
}

func (s *State) movePlacement(ctx *frame.Context, floorData *floor.Floor, placementID ids.ULID, target Cell) {
	moved, _, found := floorData.Placement(placementID)
	_, taken := floorData.PlacementAt(target.X, target.Y)
	switch {
	case !found:
	case taken:
		ctx.Frame.Refuse("Another NPC is already there")
	default:
		moved.Col, moved.Row = target.X, target.Y
		says := fmt.Sprintf("Moved %s to %d, %d", s.names.Name(moved.NPC, "an NPC"), target.X, target.Y)
		update := tilefloor.UpdatePlacementArgs{Placement: moved}
		s.commandSaying(ctx, s.floor, tilefloor.UpdatePlacementEdit, "", says, update, nil)
	}
}

func (s *State) moveSound(ctx *frame.Context, floorData *floor.Floor, soundID ids.ULID, target Cell) {
	moved, _, found := floorData.Sound(soundID)
	_, taken := floorData.SoundAt(target.X, target.Y)
	switch {
	case !found:
	case taken:
		ctx.Frame.Refuse("Another ambient sound is already there")
	default:
		moved.Col, moved.Row = target.X, target.Y
		s.command(ctx, s.floor, tilefloor.UpdateSoundEdit, "", tilefloor.UpdateSoundArgs{Sound: moved},
			func(protocol.Result) {
				ctx.Frame.Status(fmt.Sprintf("Moved the ambient sound to %d,%d", target.X, target.Y))
			})
	}
}

func (s *State) movePortal(ctx *frame.Context, floorData *floor.Floor, portalID ids.ULID, target Cell) {
	moved, _, found := floorData.Portal(portalID)
	_, taken := floorData.PortalAt(target.X, target.Y)
	switch {
	case !found:
	case taken:
		ctx.Frame.Refuse("Another portal is already there")
	default:
		moved.Col, moved.Row = target.X, target.Y
		s.command(ctx, s.floor, tilefloor.UpdatePortalEdit, "", tilefloor.UpdatePortalArgs{Portal: moved},
			func(protocol.Result) { ctx.Frame.Status(fmt.Sprintf("Moved the portal to %d,%d", target.X, target.Y)) })
	}
}

func (s *State) moveStart(ctx *frame.Context, floorData *floor.Floor, target Cell) {
	if !s.canStart(floorData, target) {
		ctx.Frame.Refuse("The player cannot start there: nothing can stand on that cell")

		return
	}
	start := game.Start{Zone: s.zone, Floor: s.floor, Col: target.X, Row: target.Y}
	s.command(ctx, game.SettingsID(), gameplugin.StartEdit, "", gameplugin.StartArgs{Start: start},
		func(protocol.Result) {
			ctx.Frame.Status(fmt.Sprintf("Moved the player start to %d,%d. Launch plays from here.", target.X, target.Y))
		})
}

// drawPicked outlines in blue the cell of the selected thing, and where a
// thing being dragged would land. An anchor and an NPC also show they are
// selected by their own rings, but one may stand over the other on a cell,
// so the cell is outlined for them too.
func (s *State) drawPicked(area *ebiten.Image, floorData *floor.Floor, grid image.Rectangle) {
	outline := func(cell Cell) {
		if rect := s.camera.cellRect(cell, grid); rect.Overlaps(grid) {
			ui.StrokeRect(area, rect, ui.Outline, ui.ColorSelect())
		}
	}
	if anchor, _, found := floorData.Anchor(s.anchor); found && !s.anchor.IsZero() {
		outline(Cell{X: anchor.Col, Y: anchor.Row})
	}
	if placement, _, found := floorData.Placement(s.placement); found && !s.placement.IsZero() {
		outline(Cell{X: placement.Col, Y: placement.Row})
	}
	if sound, _, found := floorData.Sound(s.sound); found && !s.sound.IsZero() {
		outline(Cell{X: sound.Col, Y: sound.Row})
	}
	if portal, _, found := floorData.Portal(s.portal); found && !s.portal.IsZero() {
		outline(Cell{X: portal.Col, Y: portal.Row})
	}
	if s.startPicked {
		outline(Cell{X: s.playerStart.Col, Y: s.playerStart.Row})
	}
	if s.moving != nil && s.moving.settled && s.hovering && s.hover != s.moving.from {
		outline(s.hover)
	}
}

// hasSelected answers "selected:none", "selected:<kind>:C,R" when the
// thing of that kind on that cell is the one selected, and
// "selected:cells:C,R" when that cell is one of the cells selected, for
// input scripts.
func (s *State) hasSelected(value string, floorData *floor.Floor) bool {
	if value == stateNone {
		return !s.anySelected()
	}
	kind, where, _ := strings.Cut(value, ":")
	var cell Cell
	if _, err := fmt.Sscanf(where, "%d,%d", &cell.X, &cell.Y); err != nil {
		return false
	}
	if kind == cellsState {
		return s.cells != nil && s.cells.has(cell)
	}
	for _, each := range s.heldAt(floorData, cell) {
		if string(each.kind) == kind {
			return s.isSelected(each)
		}
	}

	return false
}
