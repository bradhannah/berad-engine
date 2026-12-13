package browser

import (
	"fmt"
	"image"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/client"
	"github.com/bradhannah/berad-engine/editor/plugins/definition"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/ui/textedit"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// Definitions (increment 71): the Definitions section lists the grounds,
// walls, doors, stairs and pickups the project's author has made, New ▾
// makes one of each kind, and the inspector sets what the selected one
// does, its flat colour and the sprite that shows it, with only the
// settings that fit its kind. What is ticked or pressed applies at once;
// the colour, typed, waits for Save.
const (
	sectionDefinitions = sectionPrefix + "definitions"
	// newDefinitionPrefix prefixes a kind in New ▾'s items that make a
	// definition, such as "new-definition:ground".
	newDefinitionPrefix = "new-definition:"
	colourBytes         = 7
	swatchSide          = ui.ButtonH
	hexDigits           = 16
	colourBits          = 32
	noDefinitionSprite  = "none"
	// notUsedYet says no floor's cell names a definition, so it can be
	// deleted.
	notUsedYet = "No map uses it yet."
	// doesWidth is the width of the table's column that says what a
	// definition does, wide enough for the longest it says.
	doesWidth  = 300
	flatColour = "flat colour"
)

// definitionPanel is the inspector's part for a selected definition.
type definitionPanel struct {
	id                       ids.ULID
	walk, sight, pick        *ui.Toggle
	first, second            *ui.Button
	colour                   *ui.TextField
	chooseSprite, openSprite *ui.Button
	// pieces makes or opens a wall's pieces (increment 73).
	pieces             *ui.Button
	sprite, swatch     image.Rectangle
	doesTop, shownTop  int
	colourTop, usedTop int
	// used says where the definition is used, as last asked, and usedOf
	// which definition that was asked about.
	used   string
	usedOf ids.ULID
}

func newDefinitionPanel(theme *ui.Theme) *definitionPanel {
	colour := ui.NewTextField("definition-colour", textedit.NewField("", false, colourBytes), false, theme)
	colour.Placeholder = "#RRGGBB"

	return &definitionPanel{
		id:    ids.ULID{},
		walk:  &ui.Toggle{ID: "definition-walk", Label: "Can be walked on", Rect: ui.Zero(), On: false},
		sight: &ui.Toggle{ID: "definition-sight", Label: "Blocks sight", Rect: ui.Zero(), On: false},
		pick:  &ui.Toggle{ID: "definition-pick", Label: "Can be picked up", Rect: ui.Zero(), On: false},
		first: ui.NewButton("definition-first", ""), second: ui.NewButton("definition-second", ""),
		colour: colour, chooseSprite: ui.NewQuietButton("definition-choose-sprite", "Choose…"),
		openSprite: ui.NewQuietButton("definition-open-sprite", "Open sprite"),
		pieces:     ui.NewQuietButton("definition-pieces", "Open its pieces"),
		sprite:     ui.Zero(), swatch: ui.Zero(), doesTop: 0, shownTop: 0, colourTop: 0, usedTop: 0,
		used: "", usedOf: ids.ULID{},
	}
}

// kindName names a kind of definition.
func kindName(kind tiles.Kind) string { return definition.KindName(kind) }

// definitionItems lists New ▾'s items that make a definition, one for each
// kind, with a rule above the first.
func definitionItems() []ui.MenuItem {
	icons := map[tiles.Kind]ui.Icon{tiles.KindGround: ui.IconGround, tiles.KindWall: ui.IconWalls}
	items := make([]ui.MenuItem, 0, len(tiles.Kinds()))
	for index, kind := range tiles.Kinds() {
		icon, drawn := icons[kind]
		if !drawn {
			icon = ui.IconDoor
		}
		items = append(items, ui.MenuItem{
			ID: newDefinitionPrefix + string(kind), Label: kindName(kind), Icon: icon, Disabled: false, Danger: false,
			Rule: index == 0,
		})
	}

	return items
}

// definitionOf reads a definition from the window's copy, known by the name
// floors hold for it.
func (s *State) definitionOf(docs frame.Docs, documentID ids.ULID) (tiles.Definition, bool) {
	var found tiles.Definition
	loaded := false
	docs.View(documentID, func(document client.Document) {
		if held, ok := document.Model.(*definition.Document); ok {
			found, loaded = held.Definition.Held(documentID, document.Name), true
		}
	})

	return found, loaded
}

// selectedDefinition returns the selected document's ID when it is a
// definition.
func (s *State) selectedDefinition(docs frame.Docs) (ids.ULID, bool) {
	entry, ok := s.selected(docs)

	return entry.ID, ok && entry.Format == tiles.FormatName
}

// createDefinition makes a definition of a kind, named for it, in the flat
// colour no definition has yet, and selects it.
func (s *State) createDefinition(ctx *frame.Context, kind tiles.Kind) {
	one := kindName(kind)
	taken := map[uint32]bool{}
	for _, entry := range s.entries(ctx.Docs, tiles.FormatName) {
		if held, loaded := s.definitionOf(ctx.Docs, entry.ID); loaded {
			taken[held.Color] = true
		}
	}
	data, err := definition.New(kind, definition.FreeColour(taken)).Encode()
	if err != nil {
		ctx.Frame.Status(err.Error())

		return
	}
	name := uniqueName(one, names(s.entries(ctx.Docs, tiles.FormatName)))
	args := newDocument(tiles.FormatName, name, ids.ULID{}, data)
	args.Folder = s.targetFolder(ctx.Docs, tiles.FormatName)
	s.command(ctx, project.IndexID(), project.CreateEdit, s.gesture(), args, func(result protocol.Result, _ error) {
		s.list.Selected = result.Created.String()
		ctx.Frame.Status("Made “" + name + "”, a " + strings.ToLower(one) + ". Paint with it in a Map.")
	}, nil)
}

// syncDefinition subscribes to the project's definitions, so the list can
// say what each is, keeps the panel showing the selected one's saved
// colour, and asks where it is used.
func (s *State) syncDefinition(ctx *frame.Context) {
	for _, entry := range s.entries(ctx.Docs, tiles.FormatName) {
		s.subscribe(entry.ID, ctx)
	}
	panel := s.definition
	selectedID, ok := s.selectedDefinition(ctx.Docs)
	if !ok {
		if !panel.id.IsZero() {
			panel.colour.Field.Revert()
			panel.id = ids.ULID{}
		}

		return
	}
	if selectedID != panel.id {
		panel.colour.Field.Revert()
		panel.id = selectedID
	}
	held, loaded := s.definitionOf(ctx.Docs, selectedID)
	if !loaded {
		return
	}
	panel.colour.Field.SetSaved(fmt.Sprintf("#%06X", held.Color))
	panel.openSprite.Disabled = held.Sprite.IsZero()
	if !held.Sprite.IsZero() {
		s.subscribe(held.Sprite, ctx)
		// Its tiles too: a wall's inspector counts the pieces painted,
		// and an empty tile is a piece not yet drawn.
		if sprite, loaded := s.spriteHeld(ctx.Docs, held.Sprite); loaded {
			for _, tile := range sprite.Tiles() {
				s.subscribe(tile, ctx)
			}
		}
	}
	if panel.usedOf != selectedID {
		panel.usedOf, panel.used = selectedID, ""
		ctx.Requests.WhereUsed(selectedID, "", func(uses []protocol.Use, err error) {
			if err == nil && panel.usedOf == selectedID {
				panel.used = usedOnFloors(uses)
			}
		})
	}
}

// usedOnFloors says how many cells of how many floors name a definition,
// from the floors that refer to it.
func usedOnFloors(uses []protocol.Use) string {
	cells, floors := 0, 0
	for _, use := range uses {
		counted, isFloor := strings.CutPrefix(use.Label, tilefloor.CellsLabel)
		if count, err := strconv.Atoi(counted); isFloor && err == nil {
			cells, floors = cells+count, floors+1
		}
	}
	switch {
	case cells == 0:
		return notUsedYet
	case floors == 1:
		return plural(cells, "1 cell", strconv.Itoa(cells)+" cells") + " on 1 floor"
	}

	return strconv.Itoa(cells) + " cells on " + strconv.Itoa(floors) + " floors"
}

// layoutDefinition places the definition panel from top, below the name,
// and returns where it ends, or top for no definition.
func (s *State) layoutDefinition(docs frame.Docs, left, width, top int) int {
	panel := s.definition
	for _, toggle := range []*ui.Toggle{panel.walk, panel.sight, panel.pick} {
		toggle.Rect = ui.Zero()
	}
	panel.first.Rect, panel.second.Rect, panel.colour.Rect = ui.Zero(), ui.Zero(), ui.Zero()
	panel.chooseSprite.Rect, panel.openSprite.Rect, panel.sprite, panel.swatch = ui.Zero(), ui.Zero(), ui.Zero(), ui.Zero()
	panel.pieces.Rect = ui.Zero()
	selectedID, ok := s.selectedDefinition(docs)
	held, loaded := s.definitionOf(docs, selectedID)
	if !ok || !loaded {
		return top
	}
	panel.doesTop = top
	rowY := s.layoutDoes(held, left, width, top+ui.LineHeight)
	panel.shownTop = rowY + panelGap
	rowY = layoutChoice(panel.shownTop, left, width, &panel.sprite, panel.chooseSprite, panel.openSprite)
	if held.Category.Kind() == tiles.KindWall {
		// A wall is drawn as pieces: Open its pieces stands where Open
		// sprite does, beside Choose….
		panel.pieces.Rect, panel.openSprite.Rect = panel.openSprite.Rect, ui.Zero()
	}
	panel.colourTop = rowY
	rowY += ui.LineHeight
	panel.swatch = image.Rect(left, rowY, left+swatchSide, rowY+swatchSide)
	panel.colour.Rect = image.Rect(left+swatchSide+ui.Gap, rowY, left+width, rowY+ui.ButtonH)
	panel.usedTop = rowY + ui.ButtonH + panelGap

	return panel.usedTop + ui.Half*ui.LineHeight + panelGap
}

// layoutDoes places what a definition's kind lets its author set, from
// rowY, and returns where that ends: ticks for what a ground, a wall, a door
// or a pickup does, and a choice of two for stairs and a pickup's size.
func (s *State) layoutDoes(held tiles.Definition, left, width, rowY int) int {
	panel := s.definition
	row := func(toggle *ui.Toggle, on bool) {
		toggle.Rect, toggle.On = image.Rect(left, rowY, left+width, rowY+ui.RowHeight), on
		rowY += ui.RowHeight
	}
	half := (width - buttonGap) / ui.Half
	pair := func(first, second string, onFirst bool) {
		panel.first.Label, panel.second.Label = first, second
		panel.first.Rect = image.Rect(left, rowY, left+half, rowY+ui.ButtonH)
		panel.second.Rect = image.Rect(left+half, rowY, left+ui.Half*half, rowY+ui.ButtonH)
		panel.first.On, panel.second.On = onFirst, !onFirst
		rowY += ui.ButtonH + ui.Gap
	}
	switch held.Category.Kind() {
	case tiles.KindGround:
		row(panel.walk, held.Passable)
		row(panel.sight, held.BlocksSight)
	case tiles.KindWall, tiles.KindDoor:
		rowY += ui.LineHeight
		row(panel.sight, held.BlocksSight)
	case tiles.KindStairs:
		pair("Up", "Down", held.Category == tiles.CategoryStairsUp)
		rowY += ui.LineHeight
	case tiles.KindPickup:
		pair("Small", "Medium", held.Category == tiles.CategoryPickupSmall)
		row(panel.pick, held.Gettable)
	}

	return rowY
}

// updateDefinition handles the definition panel: what is ticked or pressed
// is set at once, and Choose… asks which sprite shows the definition.
func (s *State) updateDefinition(input *ui.Input, ctx *frame.Context) {
	selectedID, ok := s.selectedDefinition(ctx.Docs)
	held, loaded := s.definitionOf(ctx.Docs, selectedID)
	if !ok || !loaded {
		return
	}
	panel := s.definition
	set := definition.ArgsOf(held)
	switch {
	case panel.walk.Update(input):
		set.Passable = panel.walk.On
	case panel.sight.Update(input):
		set.BlocksSight = panel.sight.On
	case panel.pick.Update(input):
		set.Gettable = panel.pick.On
	case panel.first.Update(input):
		set.Category = pairOf(held.Category.Kind(), true)
	case panel.second.Update(input):
		set.Category = pairOf(held.Category.Kind(), false)
	case panel.pieces.Update(input):
		s.openPieces(ctx, selectedID, held)

		return
	case panel.chooseSprite.Update(input):
		s.chooseDefinitionSprite(ctx, held)

		return
	case panel.openSprite.Update(input):
		if !held.Sprite.IsZero() {
			ctx.Requests.Open(spriteView, held.Sprite, false)
		}

		return
	default:
		return
	}
	if set != definition.ArgsOf(held) {
		s.setDefinition(ctx, selectedID, set, "Changed “"+held.Name+"”")
	}
}

// pairOf is the category a kind's first or second choice names: stairs up
// or down, a pickup small or medium.
func pairOf(kind tiles.Kind, first bool) tiles.Category {
	switch {
	case kind == tiles.KindStairs && first:
		return tiles.CategoryStairsUp
	case kind == tiles.KindStairs:
		return tiles.CategoryStairsDown
	case first:
		return tiles.CategoryPickupSmall
	}

	return tiles.CategoryPickupMedium
}

// setDefinition sends a definition's settings as one step.
func (s *State) setDefinition(ctx *frame.Context, documentID ids.ULID, set definition.SetArgs, said string) {
	s.command(ctx, documentID, definition.SetEdit, "", set,
		func(protocol.Result, error) { ctx.Frame.Status(said) }, nil)
}

// setDefinitionSprite saves the sprite chosen in the dialog for the
// selected definition.
func (s *State) setDefinitionSprite(ctx *frame.Context, chosen string) {
	held, loaded := s.definitionOf(ctx.Docs, s.definition.id)
	if !loaded {
		return
	}
	sprite, err := ids.Parse(chosen)
	if chosen == noDefinitionSprite || err != nil {
		sprite = ids.ULID{}
	}
	if refused := s.refusedSprite(ctx.Docs, held, sprite); refused != "" {
		ctx.Frame.Refuse(refused)

		return
	}
	set := definition.ArgsOf(held)
	set.Sprite = sprite
	said := "“" + held.Name + "” is shown in its flat colour"
	if !sprite.IsZero() {
		said = "“" + held.Name + "” is shown by " + s.index(ctx.Docs).Name(sprite, "the sprite")
	}
	s.setDefinition(ctx, s.definition.id, set, said)
}

// commitColour saves the definition's flat colour, from Save or Cmd+S, or
// says what is wrong with what was typed.
func (s *State) commitColour(ctx *frame.Context) {
	panel := s.definition
	typed := strings.TrimPrefix(strings.TrimSpace(panel.colour.Field.Value()), "#")
	value, err := strconv.ParseUint(typed, hexDigits, colourBits)
	if err != nil || len(typed) != colourBytes-1 {
		s.focus.Set(panel.colour)
		ctx.Frame.Status("A flat colour is six digits, such as #8FC06A")

		return
	}
	if _, changed := panel.colour.Field.Commit(); !changed {
		s.focus.Set(nil)

		return
	}
	held, loaded := s.definitionOf(ctx.Docs, panel.id)
	if !loaded {
		return
	}
	set := definition.ArgsOf(held)
	set.Color = uint32(value)
	s.command(ctx, panel.id, definition.SetEdit, "", set,
		func(protocol.Result, error) {
			s.focus.Set(nil)
			ctx.Frame.Status("Flat colour saved")
		},
		func() { panel.colour.Field.Failed() })
}

// doesLine says what a definition's kind fixes, where it has no setting.
func doesLine(held tiles.Definition) string {
	switch held.Category.Kind() {
	case tiles.KindWall:
		return "Always blocks walking."
	case tiles.KindDoor:
		return "Walked through. Walls beside it join it."
	case tiles.KindStairs:
		if held.Category == tiles.CategoryStairsUp {
			return "Lead to the same cell one floor up."
		}

		return "Lead to the same cell one floor down."
	case tiles.KindGround, tiles.KindPickup:
	}

	return ""
}

// drawDefinition draws the definition panel.
func (s *State) drawDefinition(screen *ebiten.Image, docs frame.Docs, left int) {
	selectedID, ok := s.selectedDefinition(docs)
	held, loaded := s.definitionOf(docs, selectedID)
	if !ok || !loaded {
		return
	}
	panel := s.definition
	one := kindName(held.Category.Kind())
	s.theme.Heading(screen, strings.ToUpper(one)+" · WHAT IT DOES", left, panel.doesTop)
	if line := doesLine(held); line != "" {
		top := panel.doesTop + ui.LineHeight
		if !panel.first.Rect.Empty() {
			top = panel.first.Rect.Max.Y + ui.Gap
		}
		s.theme.DrawText(screen, line, left, top, ui.ColorMuted())
	}
	for _, toggle := range []*ui.Toggle{panel.walk, panel.sight, panel.pick} {
		if !toggle.Rect.Empty() {
			toggle.Draw(screen, s.theme)
		}
	}
	if !panel.first.Rect.Empty() {
		ui.DrawJoined(screen, s.theme, []*ui.Button{panel.first, panel.second})
	}
	ui.Box(screen, panel.sprite, ui.ColorField())
	label, ink := "No sprite yet: its flat colour", ui.ColorMuted()
	if !held.Sprite.IsZero() {
		label, ink = s.shownLine(docs, held), ui.ColorInk()
	}
	if held.Category.Kind() == tiles.KindWall {
		s.theme.Heading(screen, "PIECES", left, panel.shownTop)
		s.theme.DrawTextIn(screen, s.piecesLine(docs, held), panel.sprite, ink)
		panel.chooseSprite.Draw(screen, s.theme)
		panel.pieces.Draw(screen, s.theme)
	} else {
		s.theme.Heading(screen, "SHOWN BY", left, panel.shownTop)
		s.theme.DrawTextIn(screen, label, panel.sprite, ink)
		panel.chooseSprite.Draw(screen, s.theme)
		panel.openSprite.Draw(screen, s.theme)
	}
	s.theme.Heading(screen, "FLAT COLOUR, WITHOUT A SPRITE", left, panel.colourTop)
	ui.FillRect(screen, panel.swatch, ui.Hex(held.Color))
	ui.StrokeRect(screen, panel.swatch, ui.Hairline, ui.ColorRule())
	panel.colour.Draw(screen)
	s.theme.Heading(screen, "USED", left, panel.usedTop)
	s.theme.DrawText(screen, panel.used, left, panel.usedTop+ui.LineHeight, ui.ColorInk())
}

// definitionColumns are the table's columns for definitions: what kind each
// is and what it does.
func (s *State) definitionColumns(docs frame.Docs) []rowColumn {
	kindOfEntry := func(entry project.Entry, _ thing) string {
		held, loaded := s.definitionOf(docs, entry.ID)
		if !loaded {
			return ""
		}

		return kindName(held.Category.Kind())
	}
	does := func(entry project.Entry, _ thing) string {
		held, loaded := s.definitionOf(docs, entry.ID)
		if !loaded {
			return ""
		}

		return doesShort(held)
	}

	return []rowColumn{
		{title: "Kind", width: kindWidth, cell: kindOfEntry, key: kindOfEntry},
		{title: "What it does", width: doesWidth, cell: does, key: nil},
		changedColumn(),
	}
}

// doesShort says what a definition does in a few words, for the table.
func doesShort(held tiles.Definition) string {
	var parts []string
	switch held.Category {
	case tiles.CategoryStairsUp:
		parts = append(parts, "leads up")
	case tiles.CategoryStairsDown:
		parts = append(parts, "leads down")
	case tiles.CategoryPickupSmall:
		parts = append(parts, "small")
	case tiles.CategoryPickupMedium:
		parts = append(parts, "medium")
	case tiles.CategoryGround, tiles.CategoryWall, tiles.CategoryDoor:
		if held.Passable {
			parts = append(parts, "walked on")
		} else {
			parts = append(parts, "blocks walking")
		}
	}
	if held.BlocksSight {
		parts = append(parts, "blocks sight")
	}
	if held.Sprite.IsZero() {
		parts = append(parts, flatColour)
	}

	return strings.Join(parts, " · ")
}

// drawDefinitionPicture draws a definition as a map shows it: its sprite,
// or its flat colour.
func (s *State) drawDefinitionPicture(screen *ebiten.Image, docs frame.Docs, documentID ids.ULID, box image.Rectangle) {
	held, loaded := s.definitionOf(docs, documentID)
	if !loaded {
		return
	}
	if !held.Sprite.IsZero() {
		if picture, ok := s.spritePicture(docs, held.Sprite); ok {
			drawScaled(screen, picture, box)

			return
		}
	}
	ui.FillRect(screen, box, ui.Hex(held.Color))
	ui.StrokeRect(screen, box, ui.Hairline, ui.ColorRule())
}

// hasDefinitionState answers the states of the selected definition's panel
// and of the Settings inspector's player: "definition-kind=<kind>", the kind the
// selected definition is of, as Ground; "definition-does=<line>", what its
// kind fixes; "definition-shown=<sprite>", the sprite that shows it, or flat
// colour; "definition-used=<line>", where it is used;
// "definition-pieces=<line>", how many of a wall's pieces are drawn, or for
// anything else the line that names its sprite; and
// "player-sprite=<name>", the figure or sprite that shows the player, or
// none.
func (s *State) hasDefinitionState(docs frame.Docs, state string) (bool, bool) {
	key, want, _ := strings.Cut(state, "=")
	if key == "player-sprite" {
		settings, loaded := s.gameSettings(docs)

		return loaded && s.spriteNamed(docs, settings.Player, noDefinitionSprite) == want, true
	}
	if !strings.HasPrefix(key, "definition") {
		return false, false
	}
	selectedID, ok := s.selectedDefinition(docs)
	held, loaded := s.definitionOf(docs, selectedID)
	if !ok || !loaded {
		return false, true
	}
	switch key {
	case "definition-kind":
		return kindName(held.Category.Kind()) == want, true
	case "definition-does":
		return doesLine(held) == want, true
	case "definition-shown":
		return s.spriteNamed(docs, held.Sprite, flatColour) == want, true
	case "definition-used":
		return s.definition.used == want, true
	case "definition-pieces":
		if held.Category.Kind() != tiles.KindWall {
			return s.shownLine(docs, held) == want, true
		}

		return s.piecesLine(docs, held) == want, true
	}

	return false, false
}

// spriteNamed names a sprite by the project index, or says none is chosen.
func (s *State) spriteNamed(docs frame.Docs, sprite ids.ULID, none string) string {
	if sprite.IsZero() {
		return none
	}

	return s.index(docs).Name(sprite, "broken")
}
