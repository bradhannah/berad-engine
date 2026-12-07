package mapview

import (
	"fmt"
	"image"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/plugins/definition"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/ui/textedit"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/editor/views/kinds"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// The list of what a layer is painted with (increments 72 and 79) holds
// every definition of the project that the layer in hand holds, under its
// folder's name, each showing its sprite or its flat colour. Find narrows
// it once there are more than nine, + New makes one in place, a right-click
// moves one up or down or shows it in the Project window, and Alt-click on
// a cell takes what is there in hand. The inspector says what is in hand.
const (
	// findAfter is how many definitions a tool lists before Find appears.
	findAfter = 9
	// folderRow prefixes a folder's path in the ID of its heading.
	folderRow = "folder:"
	// projectView is the Project window, which shows a definition when
	// asked.
	projectView = "browser"
	// spriteView is the Pixel editor, which opens a wall's pieces.
	spriteView = "sprite"

	menuShowInProject = "show-definition"
	menuMoveUp        = "definition-up"
	menuMoveDown      = "definition-down"
	// menuNewKind prefixes a kind in the menu + New… opens under the tool
	// that paints doors, stairs and pickups.
	menuNewKind = "new-definition:"

	colourDigits = 6
	colourBytes  = colourDigits + 1
	hexBase      = 16
	colourBits   = 32
	// handLines is how many lines of text the inspector's part for what is
	// in hand has above its button: a heading, a name, what it does and
	// its sprite.
	handLines = 4
)

// kindList is the Map's parts for the definitions a tool paints with.
type kindList struct {
	// held is the project's definitions this frame, in their author's
	// order, or the built-in stand-ins while it has none of its own;
	// owned says they are its own, and arrived that every one has come.
	held    []kinds.Held
	owned   bool
	arrived bool
	find    *ui.TextField
	add     *ui.Button
	show    *ui.Button
	// pieces opens the pieces of the wall in hand (increment 73).
	pieces *ui.Button
	form   kindForm
	// made is the definition Make has just made and taken in hand, by its
	// document, until it arrives among the project's.
	made string
	// handTop is where the inspector's part for what is in hand starts,
	// and hintTop where the left panel says the project has no NPCs yet.
	handTop int
	hintTop int
}

// kindForm is the few fields that make a definition in place.
type kindForm struct {
	open         bool
	kind         tiles.Kind
	name, colour *ui.TextField
	walk         *ui.Toggle
	make, cancel *ui.Button
	top          int
	swatch       image.Rectangle
}

func newKindList(theme *ui.Theme) *kindList {
	field := func(id string, limit int) *ui.TextField {
		made := ui.NewTextField(id, textedit.NewField("", false, limit), false, theme)
		// What is typed here is not a change waiting for Save.
		made.Unmarked = true

		return made
	}
	list := &kindList{
		held: nil, owned: false, arrived: false, find: field("find-definition", project.MaxNameLength),
		add: ui.NewQuietButton("new-definition", ""), show: ui.NewQuietButton("show-in-project", "Show in Project"),
		pieces: ui.NewQuietButton("open-pieces", "Open its pieces"),
		form: kindForm{
			open: false, kind: tiles.KindGround, name: field("new-name", project.MaxNameLength),
			colour: field("new-colour", colourBytes),
			walk:   &ui.Toggle{ID: "new-walk", Label: "Can be walked on", Rect: ui.Zero(), On: true},
			make:   ui.NewButton("make-definition", "Make"), cancel: ui.NewQuietButton("cancel-definition", "Cancel"),
			top: 0, swatch: ui.Zero(),
		},
		made: "", handTop: 0, hintTop: 0,
	}
	list.form.name.Placeholder, list.form.colour.Placeholder = "Name", "#RRGGBB"
	list.form.make.Primary = true

	return list
}

// nounOf names what a list of those kinds of definition offers, as
// "ground".
func nounOf(fits []tiles.Kind) string {
	switch {
	case len(fits) == 0:
		return ""
	case fits[0] == tiles.KindGround:
		return "ground"
	case fits[0] == tiles.KindPickup:
		return "pickup"
	case len(fits) == 1:
		return "wall"
	}

	return "wall, door or stairs"
}

// takeDefinitions takes the project's definitions for the lists: its own
// in their author's order, or the built-in stand-ins while it has none.
// Once every one has come, a tool holding one that is gone holds the first
// in its list instead.
func (s *State) takeDefinitions(docs frame.Docs) {
	defs := s.defs
	defs.held, defs.owned, defs.arrived = kinds.All(docs), kinds.Owned(docs), kinds.Arrived(docs)
	if len(defs.held) == 0 {
		for _, standIn := range tiles.BuiltIn().All() {
			defs.held = append(defs.held, kinds.Held{Document: ids.ULID{}, Definition: standIn, Folder: ""})
		}
	}
	if !defs.arrived {
		return
	}
	for _, layer := range s.layers.Listed {
		s.keepPaint(layer)
	}
}

// keepPaint leaves a layer the paint it has while its list still offers
// that, and gives it the first of its list when the paint is gone or the
// layer has not been painted on yet.
func (s *State) keepPaint(layer floor.Layer) {
	defs := s.defs
	offered := s.offeredOn(layer.ID)
	chosen, painted := s.paints[layer.ID]
	held := painted && slices.ContainsFunc(offered, func(each kinds.Held) bool { return each.Definition.ID == chosen })
	if layer.Holds == floor.HoldsThings && (chosen == thingAnchor || s.isNPC(chosen)) {
		held = true
	}
	switch {
	case held && chosen == defs.made:
		defs.made = ""
	case !held && chosen == defs.made && defs.made != "":
		// Just made: the project's list of what it holds has not yet
		// come with it.
	case !held && len(offered) > 0:
		s.paints[layer.ID] = offered[0].Definition.ID
	case !held && layer.Holds == floor.HoldsThings:
		s.paints[layer.ID] = thingAnchor
	}
}

// offered returns the definitions the list offers now: those of the layer
// in hand, or the walls Select offers for the walls it has selected.
func (s *State) offered() []kinds.Held { return s.offeredOf(s.listedKinds()) }

// offeredOn returns the definitions a layer is painted with.
func (s *State) offeredOn(layer string) []kinds.Held { return s.offeredOf(kindsOn(s.holds(layer))) }

// offeredOf returns the definitions of some kinds, in the order a list
// shows them: those in no folder, then each folder's, every group in its
// author's order. Grounds end with no ground at all.
func (s *State) offeredOf(fits []tiles.Kind) []kinds.Held {
	var offered []kinds.Held
	for _, each := range s.defs.held {
		if slices.Contains(fits, each.Definition.Category.Kind()) {
			offered = append(offered, each)
		}
	}
	if slices.Contains(fits, tiles.KindGround) {
		offered = append(offered, kinds.Held{Document: ids.ULID{}, Folder: "", Definition: tiles.Definition{
			ID: "", Name: "Unassigned", Layer: tiles.LayerGround, Category: tiles.CategoryGround,
			Color: s.kinds.ColorOf(""), Passable: true, BlocksSight: false, Gettable: false, Sprite: ids.ULID{},
		}})
	}
	slices.SortStableFunc(offered, func(one, other kinds.Held) int { return strings.Compare(one.Folder, other.Folder) })

	return offered
}

// inHand returns the definition the layer in hand is painted with, if it
// is painted with one: the layer of things may hold the anchor or an NPC.
func (s *State) inHand() (kinds.Held, bool) {
	if s.brush() != brushCells {
		return noDefinition(), false
	}
	for _, each := range s.offeredOn(s.layer) {
		if each.Definition.ID == s.paints[s.layer] {
			return each, true
		}
	}

	return noDefinition(), false
}

// noDefinition is no definition at all, where one is looked for and not
// found.
func noDefinition() kinds.Held {
	return kinds.Held{Document: ids.ULID{}, Folder: "", Definition: tiles.Definition{
		ID: "", Name: "", Layer: tiles.LayerGround, Category: tiles.CategoryGround, Color: 0, Passable: false,
		BlocksSight: false, Gettable: false, Sprite: ids.ULID{},
	}}
}

// findShown reports whether the list has Find above it: the layer in hand
// offers more than Find appears after.
func (s *State) findShown() bool {
	if s.tool != ToolPaint {
		return false
	}
	offered := len(s.offered())
	if s.onThings() {
		offered += s.thingCount()
	}

	return offered > findAfter
}

// narrowing is what Find narrows the list to, in lower case, or "".
func (s *State) narrowing() string {
	if !s.findShown() {
		return ""
	}

	return strings.ToLower(strings.TrimSpace(s.defs.find.Field.Value()))
}

// kindRows lists what the layer in hand is painted with as chips: its
// definitions, each folder's under its name, and for the layer of things
// the anchor and the NPCs, narrowed by Find. The first nine of the whole
// list keep their number keys however it is narrowed.
func (s *State) kindRows() []ui.Row {
	offered := s.offered()
	narrow, folder := s.narrowing(), ""
	rows := make([]ui.Row, 0, len(offered))
	for index, each := range offered {
		if narrow != "" && !strings.Contains(strings.ToLower(each.Definition.Name), narrow) {
			continue
		}
		if each.Folder != folder {
			folder = each.Folder
			rows = append(rows, ui.NewHeading(folderRow+folder, folder))
		}
		swatch := ui.Hex(each.Definition.Color)
		row := ui.NewRow(each.Definition.ID, chipName(each.Definition))
		if index < numberedTiles {
			row.Key = strconv.Itoa(index + 1)
		}
		row.Swatch, row.Picture = &swatch, s.sprites.chip(each.Definition.ID)
		rows = append(rows, row)
	}
	if s.onThings() {
		rows = s.thingRows(rows, narrow, len(offered))
	}

	return rows
}

// numbered returns what the number keys choose: the first of the whole
// list of the layer in hand, whatever Find narrows it to, or of the wall
// families Select offers.
func (s *State) numbered() []string {
	var chosen []string
	for _, each := range s.offered() {
		chosen = append(chosen, each.Definition.ID)
	}
	if s.onThings() {
		chosen = append(chosen, s.thingChoices()...)
	}
	if s.tool == ToolSelect && len(s.selected) == 0 {
		return nil
	}

	return chosen
}

// layoutFind places Find above the list from rowY, once the tool lists
// more than nine, and returns where the list starts.
func (s *State) layoutFind(rowY int) int {
	find := s.defs.find
	find.Rect = ui.Zero()
	if !s.findShown() {
		find.Field.Revert()
		if s.focus.Current() == find {
			s.focus.Set(nil)
		}

		return rowY
	}
	find.Placeholder = "Find a " + nounOf(s.listedKinds())
	if s.onThings() {
		find.Placeholder += " or NPC"
	}
	find.Rect = image.Rect(ui.Gap, rowY, s.panelFull()-ui.Gap, rowY+ui.ButtonH)

	return find.Rect.Max.Y + ui.Gap
}

// layoutNew places + New under the list from rowY, or the fields that make
// a definition while they are open, and returns where they end. A project
// with no definitions of its own, which no editor has opened, has neither.
func (s *State) layoutNew(rowY int) int {
	defs := s.defs
	form := &defs.form
	defs.add.Rect, form.name.Rect, form.colour.Rect, form.walk.Rect = ui.Zero(), ui.Zero(), ui.Zero(), ui.Zero()
	form.make.Rect, form.cancel.Rect, form.swatch = ui.Zero(), ui.Zero(), ui.Zero()
	if s.tool != ToolPaint || !defs.owned {
		s.closeForm()

		return rowY
	}
	rowY += ui.Gap
	left, right := ui.Gap, s.panelFull()-ui.Gap
	if !form.open {
		defs.add.Label = "+ New " + newNoun(s.listedKinds()) + "…"
		defs.add.Rect = image.Rect(left, rowY, right, rowY+ui.ButtonH)

		return defs.add.Rect.Max.Y
	}
	form.top = rowY
	rowY += ui.LineHeight
	form.name.Rect = image.Rect(left, rowY, right, rowY+ui.ButtonH)
	rowY += ui.ButtonH + ui.Gap
	form.swatch = image.Rect(left, rowY, left+ui.ButtonH, rowY+ui.ButtonH)
	form.colour.Rect = image.Rect(left+ui.ButtonH+ui.Gap, rowY, right, rowY+ui.ButtonH)
	rowY += ui.ButtonH + ui.Gap
	if form.kind == tiles.KindGround {
		form.walk.Rect = image.Rect(left, rowY, right, rowY+ui.RowHeight)
		rowY += ui.RowHeight
	}
	half := (right - left - ui.Gap) / ui.Half
	form.make.Rect = image.Rect(left, rowY, left+half, rowY+ui.ButtonH)
	form.cancel.Rect = image.Rect(left+half+ui.Gap, rowY, right, rowY+ui.ButtonH)

	return form.make.Rect.Max.Y
}

// newNoun is what + New makes for a layer: a ground, a pickup, or one of
// three that it asks about, so its button lists them.
func newNoun(fits []tiles.Kind) string {
	if len(fits) > 1 {
		return "wall, door, stairs"
	}

	return nounOf(fits)
}

// shiftKindParts moves the list's own parts with the left panel's lists as
// they scroll.
func (s *State) shiftKindParts(shift image.Point) {
	form := &s.defs.form
	for _, rect := range []*image.Rectangle{
		&s.defs.find.Rect, &s.defs.add.Rect, &form.name.Rect, &form.colour.Rect, &form.walk.Rect, &form.make.Rect,
		&form.cancel.Rect, &form.swatch,
	} {
		if !rect.Empty() {
			*rect = rect.Add(shift)
		}
	}
	form.top += shift.Y
	s.defs.hintTop += shift.Y
}

// updateKindParts handles + New and the fields that make a definition.
func (s *State) updateKindParts(input *ui.Input, ctx *frame.Context) {
	form := &s.defs.form
	switch {
	case !form.open && s.defs.add.Update(input):
		s.startNew(input.Cursor)
	case form.open && form.walk.Update(input):
	case form.open && form.make.Update(input):
		s.makeDefinition(ctx)
	case form.open && form.cancel.Update(input):
		s.closeForm()
	}
}

// fieldOutcome carries out Enter or Escape in one of the list's fields:
// Enter in a field of a new definition makes it, Enter in Find leaves it
// narrowed, and Escape in Find clears it.
func (s *State) fieldOutcome(field *ui.TextField, outcome textedit.Outcome, ctx *frame.Context) {
	form := &s.defs.form
	switch {
	case outcome == textedit.OutcomeCommit && (field == form.name || field == form.colour):
		s.makeDefinition(ctx)
	case outcome == textedit.OutcomeCommit && field == s.defs.find:
		s.focus.Set(nil)
	case outcome == textedit.OutcomeBlur && field == s.defs.find:
		field.Field.Revert()
	}
}

// startNew opens the fields for a new definition of the kind the tool in
// hand paints with, asking which first when it paints with several.
func (s *State) startNew(where image.Point) {
	fits := s.listedKinds()
	if len(fits) == 1 {
		s.openForm(fits[0])

		return
	}
	items := make([]ui.MenuItem, 0, len(fits))
	for _, kind := range fits {
		items = append(items, menuItem(menuNewKind+string(kind), definition.KindName(kind), false))
	}
	s.menu = &cellMenu{Menu: ui.Menu{Items: items, Width: ui.MenuWidth(items, s.theme)}, cell: image.Pt(0, 0), row: ""}
	s.menu.OpenAt(where, image.Rectangle{Min: image.Pt(0, 0), Max: s.size})
}

// openForm opens the fields for a new definition of a kind, with a name no
// definition has and a flat colour none has.
func (s *State) openForm(kind tiles.Kind) {
	form := &s.defs.form
	taken, names := map[uint32]bool{}, map[string]bool{}
	for _, each := range s.defs.held {
		taken[each.Definition.Color], names[each.Definition.Name] = true, true
	}
	name := definition.KindName(kind)
	for number := 1; ; number++ {
		if candidate := name + " " + strconv.Itoa(number); !names[candidate] {
			name = candidate

			break
		}
	}
	form.open, form.kind, form.walk.On = true, kind, true
	form.name.Field.SetDraft(name)
	form.colour.Field.SetDraft(fmt.Sprintf("#%06X", definition.FreeColour(taken)))
	s.focus.Set(form.name)
}

// closeForm puts the fields for a new definition away, forgetting what was
// typed.
func (s *State) closeForm() {
	form := &s.defs.form
	if !form.open {
		return
	}
	form.open = false
	form.name.Field.Revert()
	form.colour.Field.Revert()
	if current := s.focus.Current(); current == form.name || current == form.colour {
		s.focus.Set(nil)
	}
}

// typedColour reads the flat colour typed for a new definition.
func (f *kindForm) typedColour() (uint32, bool) {
	typed := strings.TrimPrefix(strings.TrimSpace(f.colour.Field.Value()), "#")
	value, err := strconv.ParseUint(typed, hexBase, colourBits)

	return uint32(value), err == nil && len(typed) == colourDigits
}

// makeDefinition makes the definition the fields describe, at the top of
// the project's definitions, and takes it in hand.
func (s *State) makeDefinition(ctx *frame.Context) {
	form := &s.defs.form
	name := strings.TrimSpace(form.name.Field.Value())
	colour, isColour := form.typedColour()
	switch {
	case name == "":
		s.focus.Set(form.name)
		ctx.Frame.Refuse("Give it a name first")

		return
	case !isColour:
		s.focus.Set(form.colour)
		ctx.Frame.Refuse("A flat colour is six digits, such as #8FC06A")

		return
	}
	made := definition.New(form.kind, colour)
	if form.kind == tiles.KindGround {
		made.Definition.Passable = form.walk.On
	}
	data, err := made.Encode()
	if err != nil {
		ctx.Frame.Status(err.Error())

		return
	}
	args := project.DocumentArgs{
		ID: ids.ULID{}, Format: tiles.FormatName, Name: name, Version: 0, Revision: 0, Scope: ids.ULID{}, Folder: "",
		Tags: nil, Kind: "", Data: data, Layout: nil, Changed: time.Time{},
	}
	layer, one := s.layer, strings.ToLower(definition.KindName(form.kind))
	s.command(ctx, project.IndexID(), project.CreateEdit, "", args, func(result protocol.Result) {
		s.paints[layer], s.defs.made = result.Created.String(), result.Created.String()
		s.closeForm()
		ctx.Frame.Status("Made “" + name + "”, a " + one + ", and took it in hand. Its sprite is set in the Project window.")
	})
}

// group returns the definitions listed with one: those the layer in hand
// is painted with that are kept in the same folder, in their order.
func (s *State) group(of kinds.Held) []kinds.Held {
	var group []kinds.Held
	for _, each := range s.offered() {
		if each.Folder == of.Folder && !each.Document.IsZero() {
			group = append(group, each)
		}
	}

	return group
}

// heldAs finds a definition the layer in hand is painted with by the name
// floors hold for it.
func (s *State) heldAs(name string) (kinds.Held, bool) {
	for _, each := range s.offered() {
		if each.Definition.ID == name && !each.Document.IsZero() {
			return each, true
		}
	}

	return noDefinition(), false
}

// openChipMenu opens the menu of a definition in the list: Show in Project,
// and Move up and Move down among those of its folder, which wait while
// Find narrows the list.
func (s *State) openChipMenu(row string, where image.Point) {
	held, ok := s.heldAs(row)
	if !ok || s.tool != ToolPaint {
		return
	}
	group := s.group(held)
	place := slices.IndexFunc(group, func(each kinds.Held) bool { return each.Document == held.Document })
	narrowed := s.narrowing() != ""
	items := []ui.MenuItem{
		menuItem(menuShowInProject, "Show in Project", false),
		menuItem(menuMoveUp, "Move up", narrowed || place <= 0),
		menuItem(menuMoveDown, "Move down", narrowed || place == len(group)-1),
	}
	items[1].Rule = true
	s.menu = &cellMenu{Menu: ui.Menu{Items: items, Width: ui.MenuWidth(items, s.theme)}, cell: image.Pt(0, 0), row: row}
	s.menu.OpenAt(where, image.Rectangle{Min: image.Pt(0, 0), Max: s.size})
}

// chooseDefinition carries out a choice from a definition's menu or from
// + New's, and reports whether the choice was one of those.
func (s *State) chooseDefinition(ctx *frame.Context, chosen, row string) bool {
	if kind, isNew := strings.CutPrefix(chosen, menuNewKind); isNew {
		s.openForm(tiles.Kind(kind))

		return true
	}
	held, ok := s.heldAs(row)
	switch chosen {
	case menuShowInProject:
		if ok {
			s.showInProject(ctx, held)
		}
	case menuMoveUp:
		s.moveDefinition(ctx, held, -1)
	case menuMoveDown:
		s.moveDefinition(ctx, held, 1)
	default:
		return false
	}

	return true
}

// showInProject brings the Project window forward with a definition
// selected.
func (s *State) showInProject(ctx *frame.Context, held kinds.Held) {
	ctx.Requests.OpenItem(projectView, project.IndexID(), held.Document.String())
	ctx.Frame.Status("Showing “" + held.Definition.Name + "” in the Project window")
}

// moveDefinition moves a definition one place up or down among those of
// its folder, as one edit to the order every map lists them in.
func (s *State) moveDefinition(ctx *frame.Context, held kinds.Held, places int) {
	group := s.group(held)
	place := slices.IndexFunc(group, func(each kinds.Held) bool { return each.Document == held.Document })
	if place < 0 || place+places < 0 || place+places >= len(group) {
		return
	}
	all := make([]string, 0, len(s.defs.held))
	for _, each := range s.defs.held {
		all = append(all, each.Definition.ID)
	}
	says := "Moved " + held.Definition.Name + " up"
	if places > 0 {
		says = "Moved " + held.Definition.Name + " down"
	}
	listed := definition.Moved(all, held.Definition.ID, group[place+places].Definition.ID)
	s.commandSaying(ctx, definition.OrderID(), definition.OrderEdit, "", says, definition.OrderArgs{Listed: listed},
		func(protocol.Result) { ctx.Frame.Status(says + " in the list, on every map") })
}

// takes reports whether a press is an Alt-click on a cell with a layer in
// hand, and if so takes what the cell holds on its top layer that holds
// something in hand, with that layer: nothing is painted.
func (s *State) takes(input *ui.Input, ctx *frame.Context, floorData *floor.Floor, cell Cell, onFloor bool) bool {
	if !input.Pressed || !onFloor || !input.Held.Alt || s.tool != ToolPaint {
		return false
	}
	s.takeTop(ctx, floorData, cell)

	return true
}

// drawKindParts draws Find, and + New or the fields that make a
// definition, with the left panel's lists.
func (s *State) drawKindParts(screen *ebiten.Image) {
	defs := s.defs
	form := &defs.form
	if !defs.find.Rect.Empty() {
		defs.find.Draw(screen)
	}
	if !defs.add.Rect.Empty() {
		defs.add.Draw(screen, s.theme)
	}
	if !form.open || form.name.Rect.Empty() {
		return
	}
	s.theme.Heading(screen, "NEW "+strings.ToUpper(definition.KindName(form.kind)), ui.Inset, form.top)
	form.name.Draw(screen)
	if colour, isColour := form.typedColour(); isColour {
		ui.FillRect(screen, form.swatch, ui.Hex(colour))
	}
	ui.StrokeRect(screen, form.swatch, ui.Hairline, ui.ColorRule())
	form.colour.Draw(screen)
	if !form.walk.Rect.Empty() {
		form.walk.Draw(screen, s.theme)
	}
	form.make.Draw(screen, s.theme)
	form.cancel.Draw(screen, s.theme)
}

// handShown reports whether the inspector describes what is in hand: a
// layer, and nothing selected or picked.
func (s *State) handShown() bool {
	return s.tool == ToolPaint && s.pick == nil && !s.anySelected()
}

// layoutHand places the inspector's part for what is in hand, under the
// tool's name and what it does, and its button.
func (s *State) layoutHand(left, width int) {
	defs := s.defs
	defs.show.Rect, defs.pieces.Rect = ui.Zero(), ui.Zero()
	held, ok := s.inHand()
	if !s.handShown() || !ok {
		return
	}
	// What is above it: the zone and its palettes, the floor and its
	// revision, half a line, then the layer in hand, its name and the two
	// lines of what it holds.
	top := s.down(bodyTop(frame.Inspector(s.size))) + ui.LineHeight
	if s.zonePalettesShown() {
		top = s.zoneListFoot + ui.Inset
	}
	const linesAbove = 4 + layerLineCount
	defs.handTop = top + linesAbove*ui.LineHeight + ui.LineHeight
	if !held.Document.IsZero() {
		buttonTop := defs.handTop + handLines*ui.LineHeight + ui.Gap/ui.Half
		defs.show.Rect = image.Rect(left, buttonTop, left+width, buttonTop+ui.ButtonH)
		defs.show.Rect = ui.FitButton(s.theme, defs.show)
		if held.Definition.IsWall() && !held.Definition.Sprite.IsZero() {
			beside := defs.show.Rect.Max.X + ui.Gap
			defs.pieces.Rect = image.Rect(beside, buttonTop, left+width, buttonTop+ui.ButtonH)
			defs.pieces.Rect = ui.FitButton(s.theme, defs.pieces)
		}
	}
}

// handDoes says what the definition in hand does, in a line.
func handDoes(held tiles.Definition) string {
	var does string
	switch held.Category {
	case tiles.CategoryGround:
		does = "Can be walked on"
		if !held.Passable {
			does = "Cannot be walked on"
		}
	case tiles.CategoryWall:
		does = "Blocks walking"
	case tiles.CategoryDoor:
		does = "Walked through"
	case tiles.CategoryStairsUp:
		does = "Lead one floor up"
	case tiles.CategoryStairsDown:
		does = "Lead one floor down"
	case tiles.CategoryPickupSmall:
		does = "A small pickup"
	case tiles.CategoryPickupMedium:
		does = "A medium pickup"
	}
	if held.BlocksSight {
		does += " · blocks sight"
	}

	return does
}

// handSprite says which sprite shows the definition in hand and how its
// tiles are arranged, or that it has none.
func (s *State) handSprite(held kinds.Held) string {
	if held.Definition.Sprite.IsZero() {
		return "No sprite yet: its flat colour"
	}
	line := "Sprite: " + s.names.Name(held.Definition.Sprite, "one that was deleted")
	sprite, shown := s.sprites.shown[held.Definition.ID]
	if !shown {
		return line
	}
	switch sprite.Arrange {
	case art.ArrangePieces:
		return kinds.PiecesLine(sprite, s.sprites.blank)
	case art.ArrangeGroundPieces:
		return line + " · " + kinds.PiecesLine(sprite, s.sprites.blank)
	case art.ArrangePattern:
		return fmt.Sprintf("%s, a pattern, %d tiles", line, len(sprite.Tiles()))
	case art.ArrangeRandom:
		return fmt.Sprintf("%s, at random, %d tiles", line, len(sprite.Tiles()))
	case art.ArrangeOne:
	}

	return line + ", one tile"
}

// drawHand draws the inspector's part for what is in hand, and moves the
// inspector's text on past it.
func (s *State) drawHand(screen *ebiten.Image, textX int, textY *int) {
	held, ok := s.inHand()
	if !s.handShown() || !ok {
		return
	}
	top := s.defs.handTop
	s.theme.Heading(screen, "PAINT IN HAND", textX, top)
	top += ui.LineHeight
	s.theme.DrawStrong(screen, held.Definition.Name, textX, top, ui.ColorInk())
	top += ui.LineHeight
	if held.Document.IsZero() && held.Definition.ID == "" {
		s.theme.DrawText(screen, "Paints no ground at all.", textX, top, ui.ColorMuted())
		*textY = top + ui.Half*ui.LineHeight
	} else {
		s.theme.DrawText(screen, handDoes(held.Definition), textX, top, ui.ColorInk())
		s.theme.DrawText(screen, s.handSprite(held), textX, top+ui.LineHeight, ui.ColorInk())
		*textY = top + ui.Half*ui.LineHeight + ui.Gap/ui.Half
	}
	if !s.defs.show.Rect.Empty() {
		s.defs.show.Draw(screen, s.theme)
		*textY = s.defs.show.Rect.Max.Y + ui.Gap
	}
	if !s.defs.pieces.Rect.Empty() {
		s.defs.pieces.Draw(screen, s.theme)
	}
	for _, hint := range s.handHints() {
		s.theme.DrawText(screen, hint, textX, *textY, ui.ColorMuted())
		*textY += ui.LineHeight
	}
}

// handHints say what a drag does, and the ways to take another paint or
// another layer in hand without the lists.
func (s *State) handHints() []string {
	layer := s.layerName(s.layer)

	return []string{
		"Drag to paint on " + layer + ".", "Erase (E) rubs out " + layer + " only.",
		"Alt-click a cell to take what is on top.", "1 to 9 take the first nine in the list.",
		"[ and ] step through the layers.",
	}
}

// inLeftPanel reports whether a widget is one of the list's own in the left
// panel, which scrolls with its lists.
func (s *State) inLeftPanel(widget string) bool {
	form := &s.defs.form
	for _, button := range s.otherBns {
		if button.ID == widget {
			return true
		}
	}
	if widget == s.editLayers.ID {
		return true
	}

	return slices.Contains([]string{
		s.defs.find.ID, s.defs.add.ID, form.name.ID, form.colour.ID, form.walk.ID, form.make.ID, form.cancel.ID,
	}, widget)
}

// listedNames is the list's chips in order, joined by commas, a folder's
// name in square brackets before its own.
func (s *State) listedNames() string {
	var listed []string
	for _, row := range s.kindRows() {
		if row.Heading {
			listed = append(listed, "["+row.Label+"]")
		} else {
			listed = append(listed, row.Label)
		}
	}

	return strings.Join(listed, ",")
}

// locateKindPart finds one of the list's own widgets for an input script.
func (s *State) locateKindPart(widget string) (image.Point, bool) {
	form := &s.defs.form
	for _, field := range []*ui.TextField{s.defs.find, form.name, form.colour} {
		if field.ID == widget && !field.Rect.Empty() {
			return field.Center(), true
		}
	}
	buttons := []*ui.Button{s.defs.add, s.defs.show, s.defs.pieces, form.make, form.cancel, s.editLayers}
	for _, button := range append(buttons, s.otherBns[:]...) {
		if button.ID == widget && !button.Rect.Empty() {
			return ui.Center(button.Rect), true
		}
	}
	if form.walk.ID == widget && !form.walk.Rect.Empty() {
		return ui.Center(form.walk.Rect), true
	}

	return image.Pt(0, 0), false
}

// kindState answers the list's states for input scripts: "in-hand=<name>",
// the definition the layer in hand is painted with; "layer=<id or name>",
// the layer in hand while it is the brush; "paint-of=<layer>:<name>", the
// paint a layer last had;
// "find", Find shown above the list; "making=<kind>", the fields for a new
// definition open, as Ground; "listed=<names>", the list's chips in order,
// a folder's name in square brackets before its own; "hand-does=<line>"
// and "hand-sprite=<line>", what the inspector says of what is in hand.
func (s *State) kindState(state string) (bool, bool) {
	key, want, _ := strings.Cut(state, "=")
	held, inHand := s.inHand()
	switch key {
	case "in-hand":
		return inHand && held.Definition.Name == want, true
	case "find":
		return s.findShown(), true
	case "making":
		return s.defs.form.open && definition.KindName(s.defs.form.kind) == want, true
	case "listed":
		return s.tool == ToolPaint && s.listedNames() == want, true
	case layerState, layersState, paintOfState, othersState, drawnState:
		return s.layerSays(key, want), true
	case "hand-does":
		return inHand && s.handShown() && handDoes(held.Definition) == want, true
	case "hand-sprite":
		return inHand && s.handShown() && s.handSprite(held) == want, true
	}

	return false, false
}
