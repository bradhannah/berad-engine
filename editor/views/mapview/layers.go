package mapview

import (
	"fmt"
	"image"
	"image/color"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/editor/views/kinds"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/npc"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// The layers are the Map's tools (increment 79). Under its three tools the
// left panel lists the project's layers, top first. A click on one takes it
// in hand, and it is the brush: dragging paints on that layer with the
// paint it last had, which each layer remembers, and Erase rubs out that
// layer alone. [ and ] step down and up the list.
const (
	// thingAnchor is the paint of the layer of things that adds an anchor.
	// No definition and no NPC has it as its ID.
	thingAnchor = "+anchor"
	// anchorHeading is the ID of the heading over the anchor's chip.
	anchorHeading = "thing-heading:anchors"
	// layersHeading heads the list of layers.
	layersHeading = "LAYERS (TOP FIRST)"
	// layerState and layerPart name the layer in hand and a layer's row
	// for input scripts, and paintOfState the paint a layer last had.
	layerState   = "layer"
	layersState  = "layers"
	layerPart    = "layer"
	paintOfState = "paint-of"

	// layerLineCount is how many lines the inspector says of the layer in
	// hand, under its name.
	layerLineCount = 5
	// editLayersGap is the room between the last layer and Edit layers….
	editLayersGap = 6

	layerRadius = 5
	layerSwatch = 16
)

// brush is what a press on the map does with a layer in hand.
type brush int

const (
	// brushNone is no layer in hand: a tool is.
	brushNone brush = iota
	// brushCells paints the layer's cells with a definition.
	brushCells
	// brushAnchor adds an anchor to the cell clicked.
	brushAnchor
	// brushNPC places the NPC chosen on the cell clicked.
	brushNPC
)

// layerRow is a layer's row in the list, as laid out.
type layerRow struct {
	id   string
	name string
	rect image.Rectangle
	// eye is the part of the row that shuts and opens the layer's eye.
	eye image.Rectangle
}

// holds returns what a layer's cells hold. A layer the project no longer
// lists is a ground layer, as a floor reads one.
func (s *State) holds(layer string) floor.Holds {
	if listed, _, found := s.layers.Find(layer); found {
		return listed.Holds
	}

	return floor.HoldsGrounds
}

// layerName returns a layer's name, or its ID for one the project no longer
// lists.
func (s *State) layerName(layer string) string {
	if listed, _, found := s.layers.Find(layer); found {
		return listed.Name
	}

	return layer
}

// isNPC reports whether a paint of the layer of things is an NPC: the ID
// of one the project lists. A pickup of its author's own is known by its
// document's ID too, so an ID alone does not say; and one that was deleted
// is neither, so the layer is given another paint (keepPaint).
func (s *State) isNPC(chosen string) bool {
	npcID, err := ids.Parse(chosen)
	if err != nil {
		return false
	}
	entry, listed := s.names.Entry(npcID)

	return listed && entry.Format == npc.FormatName
}

// brush returns what a press on the map does now.
func (s *State) brush() brush {
	switch chosen := s.paints[s.layer]; {
	case s.tool != ToolPaint:
		return brushNone
	case s.holds(s.layer) != floor.HoldsThings:
		return brushCells
	case chosen == thingAnchor:
		return brushAnchor
	case s.isNPC(chosen):
		return brushNPC
	}

	return brushCells
}

// kindsOn returns the kinds of definition a layer's cells hold.
func kindsOn(holds floor.Holds) []tiles.Kind {
	switch holds {
	case floor.HoldsGrounds:
		return []tiles.Kind{tiles.KindGround}
	case floor.HoldsWalls:
		return []tiles.Kind{tiles.KindWall, tiles.KindDoor, tiles.KindStairs}
	case floor.HoldsThings:
		return []tiles.Kind{tiles.KindPickup}
	}

	return nil
}

// listedKinds returns the kinds of definition the list offers now: those of
// the layer in hand, and walls for the walls Select has selected.
func (s *State) listedKinds() []tiles.Kind {
	switch s.tool {
	case ToolPaint:
		return kindsOn(s.holds(s.layer))
	case ToolSelect:
		return []tiles.Kind{tiles.KindWall}
	case ToolErase, ToolResize:
	}

	return nil
}

// onThings reports whether the layer of things is in hand to paint on.
func (s *State) onThings() bool {
	return s.tool == ToolPaint && s.holds(s.layer) == floor.HoldsThings
}

// useLayers takes the project's list of layers. While the window cannot
// read it, the Map keeps the list it had, so a layer in hand is not
// dropped for a gap of a moment. What the Map remembers of a layer goes
// when the layer does: a layer made later may be given the ID a deleted
// one had, and it starts with its eye open and no paint of the other's.
// Cells narrowed by the layer that left go on saying so by the name it
// last had, and do not take the name of the layer made later.
func (s *State) useLayers(docs frame.Docs) {
	layers, held := kinds.LayersHeld(docs)
	if !held && s.layersHeld {
		return
	}
	s.layers, s.layersHeld = layers, held
	s.keepLayer()
	if !held {
		return
	}
	gone := func(layer string) bool {
		_, _, found := layers.Find(layer)

		return !found
	}
	maps.DeleteFunc(s.paints, func(layer, _ string) bool { return gone(layer) })
	maps.DeleteFunc(s.unseen, func(layer string, _ bool) bool { return gone(layer) })
	if s.cells == nil {
		return
	}
	for place := range s.cells.narrowed {
		each := &s.cells.narrowed[place]
		each.left = each.left || gone(each.by)
	}
}

// keepLayer keeps a layer the project lists in hand: the first ground layer
// when the one in hand is gone. A stroke in progress ends there, so it is
// not carried on to a layer its author did not take.
func (s *State) keepLayer() {
	if _, _, found := s.layers.Find(s.layer); !found {
		s.layer = floor.LayerGround
		s.stroke.active = false
	}
}

// takeLayer takes a layer in hand, to paint on with the paint it last had.
func (s *State) takeLayer(layer string) {
	s.layer = layer
	s.setTool(ToolPaint)
}

// stepLayer takes the layer a number of places down the list in hand, or
// the last that way, and paints on it whatever tool was in hand.
func (s *State) stepLayer(places int, ctx *frame.Context) {
	_, place, found := s.layers.Find(s.layer)
	if !found {
		return
	}
	place = min(max(place+places, 0), len(s.layers.Listed)-1)
	s.takeLayer(s.layers.Listed[place].ID)
	s.saysLayer(ctx)
}

// saysLayer says which layer was taken in hand and the paint it has, so a
// line said of the layer in hand before is not left standing.
func (s *State) saysLayer(ctx *frame.Context) {
	ctx.Frame.Status("Painting on " + s.layerName(s.layer) + " with " + s.paintName(s.layer))
}

// paintName names the paint a layer last had.
func (s *State) paintName(layer string) string {
	chosen := s.paints[layer]
	switch {
	case chosen == thingAnchor:
		return anchorWord
	case s.holds(layer) == floor.HoldsThings && s.isNPC(chosen):
		return s.npcName(chosen)
	case chosen == "" && s.holds(layer) == floor.HoldsGrounds:
		return "Unassigned"
	}

	return s.tileName(chosen)
}

// npcName names an NPC by the ID the list holds for it.
func (s *State) npcName(chosen string) string {
	npcID, err := ids.Parse(chosen)
	if err != nil {
		return "an NPC"
	}

	return s.names.Name(npcID, "an NPC")
}

// thingRows adds what the layer of things offers besides its pickups to
// the list's rows: the anchor, and the project's NPCs under where each
// lives. The anchor and the NPCs that can be placed here take the number
// keys after the pickups, however Find narrows the list.
func (s *State) thingRows(rows []ui.Row, narrow string, numbered int) []ui.Row {
	keyed := func(row ui.Row, counted bool) ui.Row {
		if !counted {
			return row
		}
		numbered++
		if numbered <= numberedTiles {
			row.Key = strconv.Itoa(numbered)
		}

		return row
	}
	anchor := keyed(ui.NewRow(thingAnchor, anchorWord), true)
	if narrow == "" || strings.Contains(strings.ToLower(anchor.Label), narrow) {
		rows = append(rows, ui.NewHeading(anchorHeading, "Anchors"), anchor)
	}
	var heading *ui.Row
	for _, row := range s.npcRows() {
		if row.Heading {
			heading = &row

			continue
		}
		row = keyed(row, row.Detail == "")
		if narrow != "" && !strings.Contains(strings.ToLower(row.Label), narrow) {
			continue
		}
		if heading != nil {
			rows = append(rows, *heading)
			heading = nil
		}
		rows = append(rows, row)
	}

	return rows
}

// thingChoices returns what the number keys choose after the pickups: the
// anchor, then the NPCs that can be placed here.
func (s *State) thingChoices() []string {
	chosen := []string{thingAnchor}
	for _, row := range s.npcRows() {
		if !row.Heading && row.Detail == "" {
			chosen = append(chosen, row.ID)
		}
	}

	return chosen
}

// thingCount is how many rows the layer of things lists besides its
// pickups.
func (s *State) thingCount() int {
	count := 1
	for _, row := range s.npcRows() {
		if !row.Heading {
			count++
		}
	}

	return count
}

// layoutLayers places the list of layers from top, under the switch for
// the layers not in hand, and returns where it ends.
func (s *State) layoutLayers(top int) int {
	top = s.layoutOthers(top)
	s.layerRows = s.layerRows[:0]
	for place, each := range s.layers.Listed {
		rect := image.Rect(0, top+place*ui.RowHeight, s.panelFull(), top+(place+1)*ui.RowHeight)
		eye := image.Rect(rect.Min.X+ui.Gap, rect.Min.Y, rect.Min.X+ui.Gap+eyeWidth, rect.Max.Y)
		s.layerRows = append(s.layerRows, layerRow{id: each.ID, name: each.Name, rect: rect, eye: eye})
	}

	top += len(s.layerRows)*ui.RowHeight + editLayersGap
	s.editLayers.Rect = image.Rect(ui.Inset/ui.Half+ui.Half, top, s.panelFull()-ui.Inset/ui.Half-ui.Half, top+ui.ButtonH)
	// With Select in hand the list says under it how cells are selected
	// (increment 82).
	s.selectHint = ui.Zero()
	bottom := s.editLayers.Rect.Max.Y
	if s.tool == ToolSelect {
		lines := len(s.selectHintLines())
		s.selectHint = image.Rect(ui.Inset, bottom+ui.Gap, s.panelFull()-ui.Inset/ui.Half, bottom+ui.Gap+lines*ui.LineHeight)
		bottom = s.selectHint.Max.Y
	}

	return bottom
}

// selectHintLines is how cells are selected, in the lines the list has
// room for.
func (s *State) selectHintLines() []string {
	return s.theme.Wrap(selectHintText, s.panelFull()-ui.Inset-ui.Inset/ui.Half)
}

// shiftLayers moves the list of layers and its switch with the left panel's
// lists as they scroll.
func (s *State) shiftLayers(shift image.Point) {
	s.othersTop += shift.Y
	s.editLayers.Rect = s.editLayers.Rect.Add(shift)
	s.selectHint = s.selectHint.Add(shift)
	for _, button := range s.otherBns {
		button.Rect = button.Rect.Add(shift)
	}
	for place := range s.layerRows {
		s.layerRows[place].rect = s.layerRows[place].rect.Add(shift)
		s.layerRows[place].eye = s.layerRows[place].eye.Add(shift)
	}
}

// foldLayers clears the list of layers and its switch while the panel is
// folded to its rail.
func (s *State) foldLayers() {
	s.layerRows = s.layerRows[:0]
	s.editLayers.Rect, s.selectHint = ui.Zero(), ui.Zero()
	for _, button := range s.otherBns {
		button.Rect = ui.Zero()
	}
}

// updateLayers takes a press on the switch, shuts or opens the eye
// clicked, or takes the layer clicked in hand.
func (s *State) updateLayers(input *ui.Input, ctx *frame.Context) {
	s.updateOthers(input, ctx)
	if s.editLayers.Update(input) {
		input.ClearPointer()
		s.showLayers(ctx)
	}
	s.layerOver = ""
	for _, row := range s.layerRows {
		if !input.Cursor.In(row.rect) {
			continue
		}
		s.layerOver = row.id
		switch {
		case !input.Pressed:
		case input.Cursor.In(row.eye):
			input.ClearPointer()
			s.toggleEye(row.id, ctx)
		default:
			input.ClearPointer()
			s.takeLayer(row.id)
			s.saysLayer(ctx)
		}
	}
}

// locateLayer finds a layer's row by its ID or its name, for an input
// script.
func (s *State) locateLayer(value string) (image.Point, bool) {
	for _, row := range s.layerRows {
		if (row.id == value || row.name == value) && !row.rect.Empty() {
			return ui.Center(row.rect), true
		}
	}

	return image.Pt(0, 0), false
}

// layersTop is where the heading of the list of layers starts, over the
// switch.
func (s *State) layersTop() int {
	if len(s.layerRows) == 0 {
		return 0
	}

	return s.othersTop - headingSpace + ui.Gap
}

// drawLayers draws the list of layers under its heading, with the keys
// that step through it: the layer in hand filled while it is the brush,
// and washed while a tool is in hand, since Erase rubs out that layer and
// painting comes back to it. Each row ends in the paint the layer last had.
func (s *State) drawLayers(screen *ebiten.Image) {
	if len(s.layerRows) == 0 {
		return
	}
	top := s.layersTop()
	s.theme.Heading(screen, layersHeading, ui.Inset, top)
	right, middle := s.panelFull()-ui.Gap*ui.Half-ui.Gap, top+ui.TextSize/ui.Half
	ui.DrawCap(screen, s.theme, string(ui.KeyBracketRight), right, middle, false)
	ui.DrawCap(screen, s.theme, string(ui.KeyBracketLeft),
		right-ui.CapWidth(s.theme, string(ui.KeyBracketRight))-ui.Gap/ui.Half, middle, false)
	s.drawOthers(screen)
	for _, row := range s.layerRows {
		s.drawLayer(screen, row)
	}
	s.editLayers.Draw(screen, s.theme)
	if s.selectHint.Empty() {
		return
	}
	for place, line := range s.selectHintLines() {
		s.theme.DrawText(screen, line, s.selectHint.Min.X, s.selectHint.Min.Y+place*ui.LineHeight, ui.ColorMuted())
	}
}

// showLayers brings the Project window forward at its Layers place, with
// the layer in hand selected: where layers are named, ordered, added and
// deleted, for every floor.
func (s *State) showLayers(ctx *frame.Context) {
	ctx.Requests.OpenItem(projectView, project.IndexID(), tilefloor.LayerItemPrefix+s.layer)
	ctx.Frame.Status("Showing " + s.layerName(s.layer) + " among the layers in the Project window")
}

// drawLayer draws one layer's row.
func (s *State) drawLayer(screen *ebiten.Image, row layerRow) {
	box := image.Rect(row.rect.Min.X+ui.Gap, row.rect.Min.Y+1, row.rect.Max.X-ui.Gap, row.rect.Max.Y-1)
	inHand := row.id == s.layer
	filled := inHand && s.tool == ToolPaint
	ink := ui.ColorInk()
	switch {
	case filled:
		ui.FillRound(screen, box, layerRadius, ui.ColorSelect())
		ink = ui.ColorReverse()
	case inHand:
		ui.FillRound(screen, box, layerRadius, ui.ColorSelectWash())
		ui.StrokeRound(screen, box, layerRadius, ui.Hairline, ui.ColorSelect())
	case row.id == s.layerOver:
		ui.FillRound(screen, box, layerRadius, ui.ColorHover())
	}
	swatch := image.Rect(box.Max.X-ui.Gap-layerSwatch, 0, box.Max.X-ui.Gap, layerSwatch).
		Add(image.Pt(0, row.rect.Min.Y+(row.rect.Dy()-layerSwatch)/ui.Half))
	s.drawPaintOf(screen, row.id, swatch, ink)
	s.drawEye(screen, row, ink)
	left, labelTop := row.eye.Max.X, row.rect.Min.Y+(ui.RowHeight-ui.TextSize)/ui.Half-1
	room := swatch.Min.X - ui.Gap - left
	if inHand {
		s.theme.DrawStrong(screen, s.theme.FitStrong(row.name, room), left, labelTop, ink)
	} else {
		s.theme.DrawText(screen, s.theme.FitText(row.name, room), left, labelTop, ink)
	}
}

// drawPaintOf draws the paint a layer last had in a square: a definition's
// sprite or its flat colour, the ring of an anchor, or the mark of an NPC.
func (s *State) drawPaintOf(screen *ebiten.Image, layer string, box image.Rectangle, ink color.RGBA) {
	chosen := s.paints[layer]
	icon := image.Pt(box.Min.X+(box.Dx()-ui.IconSize)/ui.Half, box.Min.Y+(box.Dy()-ui.IconSize)/ui.Half)
	switch {
	case chosen == thingAnchor:
		ui.DrawIconInk(screen, ui.IconPlace, icon, ink)
	case s.holds(layer) == floor.HoldsThings && s.isNPC(chosen):
		ui.DrawIconInk(screen, ui.IconNPC, icon, ink)
	default:
		if _, defined := s.kinds.Lookup(chosen); defined || chosen == "" {
			ui.DrawSwatch(screen, box, ui.Hex(s.kinds.ColorOf(chosen)), s.sprites.chip(chosen), ink)
		}
	}
}

// layerSays answers the states of the layers for input scripts: the layer
// in hand while it is the brush, by its ID or its name; the paint a layer
// last had, as "<layer>:<name>"; the switch's setting, as "subdued"; and
// how a layer is drawn, as "<layer>:hidden".
func (s *State) layerSays(key, want string) bool {
	layer, name, _ := strings.Cut(want, ":")
	switch key {
	case layerState:
		return s.tool == ToolPaint && (s.layer == want || s.layerName(s.layer) == want)
	case layersState:
		names := make([]string, 0, len(s.layers.Listed))
		for _, each := range s.layers.Listed {
			names = append(names, each.Name)
		}

		return strings.Join(names, ", ") == want
	case othersState:
		return strings.ToLower(showingNames()[s.others]) == want
	case drawnState:
		return s.drawnAs(layer) == name
	}

	return s.paintName(layer) == name
}

// paintingHeading is the heading over the paints of the layer in hand, as
// PAINTING ON GROUND 2 WITH: on one line where the panel is wide enough for
// it, and where it is not PAINTING ON stands over the layer's name, which
// is kept whole while the panel has room for it.
func (s *State) paintingHeading() []string {
	name := strings.ToUpper(s.layerName(s.layer))
	width := s.panelFull() - ui.Half*ui.Inset
	if whole := "PAINTING ON " + name + " WITH"; s.theme.LabelWidth(whole) <= width {
		return []string{whole}
	}

	return append([]string{"PAINTING ON"}, s.theme.WrapLabel(name+" WITH", width)...)
}

// headingRise is how far the paints' heading pushes its list down for the
// lines it has past the first.
func (s *State) headingRise() int {
	return max(0, len(s.tilesHeading())-1) * headingLine
}

// layerLines says, in the inspector's lines for the layer in hand, what it
// holds and how much of it this floor has, as "Holds grounds" and
// "12 cells on this floor", two lines since the longest, of Things, is
// wider than the inspector as one; and then where layers are set.
func (s *State) layerLines(floorData *floor.Floor) [layerLineCount]string {
	holds := "Holds grounds"
	switch s.holds(s.layer) {
	case floor.HoldsWalls:
		holds = "Holds walls, doors and stairs"
	case floor.HoldsThings:
		holds = "Holds pickups, NPCs and anchors"
	case floor.HoldsGrounds:
	}
	if floorData == nil {
		return layerLinesOf(holds, "")
	}
	count := floorData.CellsOn()[s.layer]
	if s.holds(s.layer) == floor.HoldsThings {
		count += len(floorData.Placements()) + len(floorData.Anchors())

		return layerLinesOf(holds, strconv.Itoa(count)+" on this floor")
	}

	return layerLinesOf(holds, plural(count, "1 cell", strconv.Itoa(count)+" cells")+" on this floor")
}

// layerLinesOf is the inspector's lines for a layer: what it holds, how much
// of it this floor has, and where every floor's layers are set.
func layerLinesOf(holds, held string) [layerLineCount]string {
	return [layerLineCount]string{
		holds, held, "The same layers are on every floor.", "Their names and order are set in the", "Project window.",
	}
}

// takeTop takes what a cell holds on its top layer that holds something in
// hand, with that layer, as Alt-click asks: its pickup, else what stands on
// it, else its highest ground. A layer that is not drawn is passed over.
func (s *State) takeTop(ctx *frame.Context, floorData *floor.Floor, cell Cell) {
	layer, taken := "", ""
	for _, each := range s.layers.Listed {
		if held, err := floorData.On(each.ID, cell.X, cell.Y); err == nil && held != "" && s.drawn(each.ID) {
			layer, taken = each.ID, held

			break
		}
	}
	offered := slices.ContainsFunc(s.offeredOn(layer), func(each kinds.Held) bool { return each.Definition.ID == taken })
	switch {
	case taken == "":
		ctx.Frame.Status(fmt.Sprintf("Nothing at %d, %d to take", cell.X, cell.Y))
	case !offered:
		ctx.Frame.Status(fmt.Sprintf("What is at %d, %d is no longer one of the project's definitions", cell.X, cell.Y))
	default:
		s.paints[layer] = taken
		s.takeLayer(layer)
		ctx.Frame.Status(fmt.Sprintf("Took %s from %d, %d in hand, to paint on %s", s.tileName(taken), cell.X, cell.Y,
			s.layerName(layer)))
	}
}

// toolHelp says what a tool does, naming the layer Erase rubs out.
func (s *State) toolHelp(info toolInfo) string {
	if info.tool == ToolErase {
		return "Drag to rub out " + s.layerName(s.layer) + "."
	}

	return info.help
}

// drawThing draws the inspector's part for the anchor or the NPC in hand
// on the layer of things, which are not definitions: what a click adds.
func (s *State) drawThing(screen *ebiten.Image, textX int, textY *int) {
	var says []string
	switch s.brush() {
	case brushAnchor:
		says = []string{anchorWord, "A place NPCs go to.", "Click a cell to add one."}
	case brushNPC:
		says = []string{s.npcName(s.paints[s.layer]), "Click a cell to place it.", "An NPC is placed once in the project."}
	case brushCells, brushNone:
		return
	}
	*textY += ui.LineHeight / ui.Half
	s.theme.Heading(screen, "PAINT IN HAND", textX, *textY)
	*textY += ui.LineHeight
	s.theme.DrawStrong(screen, says[0], textX, *textY, ui.ColorInk())
	*textY += ui.LineHeight
	for _, line := range says[1:] {
		s.theme.DrawText(screen, line, textX, *textY, ui.ColorMuted())
		*textY += ui.LineHeight
	}
}

// heldLines says what a cell holds on each layer, top first, as
// "Ground 2: Water": the layer of things names its pickup, the NPC placed
// there and its anchor. A layer that is not drawn says so, since the cell
// does not show what it holds there.
func (s *State) heldLines(floorData *floor.Floor, cell Cell) []string {
	lines := make([]string, 0, len(s.layers.Listed))
	for _, each := range s.layers.Listed {
		line := each.Name + ": " + strings.Join(s.heldNames(floorData, each, cell), ", ")
		if !s.drawn(each.ID) {
			line += hiddenTag
		}
		lines = append(lines, line)
	}

	return lines
}

// heldNames names what a layer holds in a cell, or says nothing: the layer
// of things names its pickup, the NPC placed there and its anchor.
func (s *State) heldNames(floorData *floor.Floor, layer floor.Layer, cell Cell) []string {
	held, _ := floorData.On(layer.ID, cell.X, cell.Y) //nolint:errcheck // The cell is on the floor.
	names := []string{}
	if held != "" {
		names = append(names, s.tileName(held))
	}
	if layer.Holds == floor.HoldsThings {
		if placement, found := floorData.PlacementAt(cell.X, cell.Y); found {
			names = append(names, s.names.Name(placement.NPC, "an NPC"))
		}
		if anchor, found := floorData.AnchorAt(cell.X, cell.Y); found {
			names = append(names, anchor.Name)
		}
	}
	if len(names) == 0 {
		names = []string{s.tileName("")}
	}

	return names
}
