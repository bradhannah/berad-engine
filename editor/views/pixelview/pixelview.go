// Package pixelview is the Pixel editor: a sprite's tile, magnified by a
// whole number over a checkerboard, painted with a pencil, an eraser, a fill
// and an eyedropper (increment 11), and with a line, a rectangle and an
// ellipse, the tools listed by job in a panel down the left (increment 69). Its palette panel only picks colours, from
// every palette of the project; the Palette Editor edits them (increment 12).
//
// A stroke is one undo step, shared by every view of the sprite, and other
// views of the tile show it as it is drawn.
package pixelview

import (
	"encoding/json"
	"image"
	"slices"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/client"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/ui/pen"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/editor/views/kinds"
	"github.com/bradhannah/berad-engine/editor/views/paletteview"
	"github.com/bradhannah/berad-engine/editor/views/tileart"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/game"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// ViewName is the Pixel editor's view name; its target is a sprite.
const ViewName = "sprite"

// shortID is how much of the window's ID its title shows.
const shortID = 6

// PaletteEditorView is the view Edit palette… opens.
const PaletteEditorView = paletteview.ViewName

// stroke is the pencil or eraser drag in progress; count numbers the
// window's strokes and fills, for their gestures, and skipped counts the
// pixels the stroke's template did not allow.
type stroke struct {
	active  bool
	count   int
	last    image.Point
	skipped int
	// pixels counts the pixels the stroke has painted, for its sentence.
	pixels int
}

// State is one Pixel editor window.
type State struct {
	window ids.ULID
	sprite ids.ULID
	theme  *ui.Theme
	size   image.Point
	subs   map[ids.ULID]bool
	// palettes are the palettes the window holds: every palette of the
	// project and any other a tile's colours name. first are those the
	// zones the sprite is placed in list, and folds the palettes the author
	// folded or opened in the panel.
	palettes []ids.ULID
	first    []ids.ULID
	folds    map[ids.ULID]bool
	tool     Tool
	// color is what the pencil and the fill paint with and what the palette
	// panel shows: clear or a shade.
	color art.ColorRef
	// chosen is whether a colour was chosen, or kept from the last time;
	// keeping is set until a colour chosen is kept; kept is every sprite's
	// colour as this person last left it (increment 60).
	chosen, keeping bool
	kept            protocol.PixelColours
	// zoom is the whole number each tile pixel is magnified by, zero until
	// the tile is first fitted; pan moves the tile from the canvas's centre.
	zoom   int
	pan    image.Point
	wheel  float64
	stroke stroke
	// shape is the line, rectangle or ellipse being dragged out, and filled
	// whether the rectangle and the ellipse are drawn filled, each its own.
	shape  shape
	filled map[Tool]bool
	// selected is what Select has selected, nil while nothing is, and
	// pointer a press with it that is not let go yet (increment 92).
	selected *selection
	pointer  pointer
	// current is which of the sprite's tiles is in hand: the one the fill,
	// the template's marks and the readout's warnings are about. sheetSize is
	// how many tiles the canvas shows across and down, a pattern's grid or
	// the one tile in hand, and spot the tile in hand's place among them, as
	// last laid out (increment 70). shots is each tile's picture, and strip
	// the tiles' strip under the canvas.
	current int
	// inFrame is the frame in hand of each tile that is not at its first,
	// by the tile, counted from zero; frames is the frames row on the
	// strip, play whether the frames are being played, and onion shows the
	// frame before the one in hand faintly over it (increment 90).
	inFrame map[ids.ULID]int
	// inSeq is the sequence in hand of each tile that is not at its
	// first, by the tile, counted from zero, and turns remembers the order
	// each tile's sequences show in while they play (increment 91).
	inSeq  map[ids.ULID]int
	turns  *art.Turns
	frames framesRow
	play   playing
	onion  *ui.Toggle
	// under is how far the strip is scrolled, when it needs more height
	// than the canvas can spare (increment 90).
	under     ui.Scroll
	sheetSize image.Point
	// sheetArrange is how the sprite's tiles were arranged when the sheet
	// was last laid out, and sheetMoving whether any of them moved.
	sheetArrange art.Arrangement
	sheetMoving  bool
	spot         image.Point
	shots        map[ids.ULID]*tileart.Picture
	strip        tileStrip
	// sits is the board of the figure the sprite sits in, on the strip
	// (increment 87).
	sits figureBoard
	// tileSubs is the tiles subscribed to as the sprite's. One the sprite no
	// longer holds is forgotten, so that a tile deleted and then made again,
	// as undo and redo do, is subscribed to afresh: the orchestrator drops a
	// deleted document's subscribers.
	tileSubs map[ids.ULID]bool
	// hover is the tile pixel under the cursor, when hovering.
	hover    image.Point
	hovering bool

	// toolList lists the tools by job in the left panel; fold folds the
	// panel to a rail, and left is the panel's width as dragged. outline and
	// solid choose how the rectangle or the ellipse in hand is drawn.
	toolList       *ui.List
	fold           frame.Rail
	left           int
	outline, solid *ui.Button
	// whole is the buttons that cut, copy, paste and flip what is selected
	// or the tile in hand (increments 85 and 92).
	whole   whole
	zoomOut *ui.Button
	zoomIn  *ui.Button
	zoomFit *ui.Button
	// toolbarBottom is where the toolbar's last line ends, as last laid out:
	// the canvas starts below it.
	toolbarBottom int
	grid          *ui.Toggle
	// shadowBox shows or hides the shadow behind a wall's piece and the
	// marks on what is painted past it (increment 75). It is in the toolbar
	// only for a sprite arranged as a wall's pieces.
	shadowBox *ui.Toggle
	// marks outlines the pixels the readout warns about.
	marks *ui.Toggle
	panel panelLayout
	// scroll is how far the palette panel's swatches are scrolled.
	scroll int
	// edit opens the chosen colour's palette in the Palette Editor.
	edit *ui.Button
	// templateChoice opens templateMenu, which chooses the template the
	// sprite is drawn to; overlay shows its marks and guides, and clearThem
	// clears what is painted where it does not allow it.
	templateChoice *ui.Button
	templateMenu   ui.Menu
	overlay        *ui.Toggle
	clearThem      *ui.Button
	cursor         image.Point
	picture        picture
}

// New returns the Pixel editor for a sprite.
func New(window, sprite ids.ULID, theme *ui.Theme) *State {
	view := &State{
		window: window, sprite: sprite, theme: theme, size: image.Pt(0, 0), subs: map[ids.ULID]bool{},
		palettes: []ids.ULID{art.DefaultPaletteID()}, first: nil, folds: map[ids.ULID]bool{},
		tool: ToolPencil, color: clearColor(), chosen: false, keeping: false,
		kept: protocol.PixelColours{Sprites: nil},
		zoom: 0, pan: image.Pt(0, 0), wheel: 0,
		stroke: stroke{active: false, count: 0, last: image.Pt(0, 0), skipped: 0, pixels: 0},
		shape:  noShape(), filled: map[Tool]bool{}, selected: nil, pointer: noPointer(),
		current: 0, inFrame: map[ids.ULID]int{}, frames: newFramesRow(), play: playing{on: false, clock: 0},
		inSeq: map[ids.ULID]int{}, turns: art.NewTurns(),
		under:     ui.NewScroll(),
		onion:     &ui.Toggle{ID: "frame-before", Label: "Frame before", Rect: ui.Zero(), On: false},
		sheetSize: image.Pt(1, 1), sheetArrange: art.ArrangeOne, sheetMoving: false, spot: image.Pt(0, 0),
		shots: map[ids.ULID]*tileart.Picture{},
		strip: newTileStrip(), sits: newFigureBoard(), tileSubs: map[ids.ULID]bool{},
		hover: image.Pt(0, 0), hovering: false,
		toolList: ui.NewList("tools", string(ToolPencil)), fold: frame.NewRail(railTools()), left: 0,
		outline: ui.NewButton("shape-outline", "Outline"), solid: ui.NewButton("shape-filled", "Filled"),
		whole:   newWhole(),
		zoomOut: ui.NewButton("zoom-out", "−"), zoomIn: ui.NewButton("zoom-in", "+"),
		zoomFit: ui.NewButton("zoom-fit", "Fit"), toolbarBottom: 0,
		grid:      &ui.Toggle{ID: "grid", Label: "Grid", Rect: ui.Zero(), On: true},
		shadowBox: &ui.Toggle{ID: "shadow", Label: "Shadow", Rect: ui.Zero(), On: true},
		marks:     &ui.Toggle{ID: "show-them", Label: "Show them", Rect: ui.Zero(), On: false},
		panel:     newPanelLayout(), scroll: 0, edit: ui.NewButton("edit-palette", "Edit palette…"),
		templateChoice: ui.NewButton("template-choice", "None"), templateMenu: ui.Menu{Items: nil, Width: 0},
		overlay:   &ui.Toggle{ID: "template", Label: "Template", Rect: ui.Zero(), On: true},
		clearThem: ui.NewButton("clear-them", "Clear them"),
		cursor:    image.Pt(0, 0), picture: newPicture(),
	}
	view.templateChoice.Caret = true
	view.toolList.Rows, view.toolList.InHand = toolListRows(), true

	return view
}

// clearColor is the clear colour, which erases.
func clearColor() art.ColorRef {
	return art.ColorRef{Palette: ids.ULID{}, Ramp: ids.ULID{}, Shade: ids.ULID{}, Value: 0, Opacity: 0}
}

// Tool returns the current tool.
func (s *State) Tool() Tool { return s.tool }

// Color returns the colour the pencil and the fill paint with.
func (s *State) Color() art.ColorRef { return s.color }

// Zoom returns how many screen pixels show each tile pixel.
func (s *State) Zoom() int { return s.zoom }

// Title is the window title: the sprite's name.
func (s *State) Title(docs frame.Docs) string {
	return "Sprite: " + s.spriteName(docs) + "  (view " + s.window.Short(shortID) + ")"
}

// Focused returns nil: the Pixel editor has no text fields.
func (s *State) Focused() *ui.TextField { return nil }

// Start subscribes to what the window shows. The window has already
// subscribed to the sprite; this adds the project index for names, the art
// settings for the tile size, the stand-in sprites for Shows, every palette,
// the zones and their floors, for where the sprite is placed, and the
// sprite's tile.
func (s *State) Start(ctx *frame.Context) {
	s.subscribe(project.IndexID(), ctx)
	s.subscribe(art.SettingsID(), ctx)
	s.subscribe(art.StandInsID(), ctx)
	s.subscribe(game.SettingsID(), ctx)
	s.syncSubscriptions(ctx)
}

func (s *State) subscribe(document ids.ULID, ctx *frame.Context) {
	if s.subs[document] {
		return
	}
	s.subs[document] = true
	ctx.Requests.Subscribe(document, func(err error) {
		if err != nil {
			delete(s.subs, document)
			ctx.Frame.Status(err.Error())
		}
	})
}

// Changed keeps the window subscribed to the sprite's tile, every palette,
// and the zones and floors, and works out which palettes come first.
func (s *State) Changed(update client.Update, ctx *frame.Context) {
	s.takeKept(update)
	if update.Event != nil || update.Snapshot != nil {
		if s.selected != nil {
			s.selected.stale = true
		}
		s.syncSubscriptions(ctx)
	}
}

// syncSubscriptions subscribes to the sprite's tiles and its template, every
// palette of the project and every palette a tile is painted from, the
// zones and their floors, and the figures, with what the one the sprite
// sits in shows.
func (s *State) syncSubscriptions(ctx *frame.Context) {
	sprite, _ := s.spriteNow(ctx.Docs)
	held := sprite.Held()
	for tileID := range s.tileSubs {
		if !slices.Contains(held, tileID) {
			delete(s.tileSubs, tileID)
			delete(s.subs, tileID)
		}
	}
	for _, tileID := range held {
		if tileID.IsZero() {
			continue
		}
		s.tileSubs[tileID] = true
		s.subscribe(tileID, ctx)
		ctx.Docs.View(tileID, func(document client.Document) {
			if tileDoc, isTile := document.Model.(*artplugin.TileDocument); isTile {
				for _, ref := range tileDoc.Tile.Colors() {
					if !ref.IsLoose() && !slices.Contains(s.palettes, ref.Palette) {
						s.palettes = append(s.palettes, ref.Palette)
					}
				}
			}
		})
	}
	if templateID, drawn := s.templateID(ctx.Docs); drawn {
		s.subscribe(templateID, ctx)
	}
	for _, definitionID := range kinds.Watched(ctx.Docs) {
		s.subscribe(definitionID, ctx)
	}
	s.syncPalettes(ctx.Docs)
	for _, palette := range s.palettes {
		s.subscribe(palette, ctx)
	}
	for _, document := range zonesAndFloors(ctx.Docs) {
		s.subscribe(document, ctx)
	}
	s.syncFigures(ctx)
}

// spriteNow returns the sprite, once it is loaded.
func (s *State) spriteNow(docs frame.Docs) (art.Sprite, bool) {
	var held art.Sprite
	docs.View(s.sprite, func(document client.Document) {
		if sprite, ok := document.Model.(*artplugin.SpriteDocument); ok {
			held = sprite.Sprite
		}
	})

	return held, !held.Tile.IsZero()
}

// tileID returns the drawing in hand: the frame in hand of the sprite's
// only tile, or of the one of several last pressed on or chosen in the
// strip.
func (s *State) tileID(docs frame.Docs) (ids.ULID, bool) {
	sprite, ok := s.spriteNow(docs)
	if !ok {
		return ids.ULID{}, false
	}

	return s.drawingOf(sprite, min(s.current, len(sprite.More))), true
}

// tileSize returns the size of the sprite's tile, once it is loaded.
func (s *State) tileSize(docs frame.Docs) (int, bool) {
	size := 0
	if tileID, ok := s.tileID(docs); ok {
		docs.View(tileID, func(document client.Document) {
			if tileDoc, isTile := document.Model.(*artplugin.TileDocument); isTile {
				size = tileDoc.Tile.Size()
			}
		})
	}

	return size, size > 0
}

// pixelColor returns the colour of one of the canvas's pixels, on whichever
// tile it falls.
func (s *State) pixelColor(docs frame.Docs, pixel image.Point) (art.ColorRef, bool) {
	ref, found := clearColor(), false
	if tileID, local, ok := s.split(docs, pixel); ok {
		docs.View(tileID, func(document client.Document) {
			if tileDoc, isTile := document.Model.(*artplugin.TileDocument); isTile {
				at, err := tileDoc.Tile.At(local.X, local.Y)
				ref, found = at, err == nil
			}
		})
	}

	return ref, found
}

// projectTileSize returns the project's tile size, from its art settings.
func projectTileSize(docs frame.Docs) (int, bool) {
	size := 0
	docs.View(art.SettingsID(), func(document client.Document) {
		if settings, ok := document.Model.(*artplugin.SettingsDocument); ok {
			size = settings.Settings.TileSize
		}
	})

	return size, size > 0
}

// palette returns a copy of a palette.
func palette(docs frame.Docs, paletteID ids.ULID) (*art.Palette, bool) {
	var found *art.Palette
	docs.View(paletteID, func(document client.Document) {
		if paletteDoc, ok := document.Model.(*artplugin.PaletteDocument); ok {
			found = paletteDoc.Palette.Clone()
		}
	})

	return found, found != nil
}

// colorName names a colour as the panel and the readout show it: "clear",
// a loose colour by its value, or a shade by its palette, ramp and number,
// such as "gloomy / smoke 1". A shade that has moved is named by its new
// place.
func (s *State) colorName(docs frame.Docs, ref art.ColorRef) (string, bool) {
	switch {
	case ref.IsClear():
		return "clear", true
	case ref.IsLoose():
		return "loose " + ref.Value.String(), true
	}
	found, held := palette(docs, ref.Palette)
	if !held {
		return "", false
	}
	ramp := ref.Ramp
	if _, moved, resolved := found.Resolve(ref.Ramp, ref.Shade); resolved && moved {
		ramp, _ = found.Place(ref.Shade)
	}
	name, ok := found.ShadeName(ramp, ref.Shade)
	if !ok {
		return "", false
	}
	scope := art.DefaultPaletteName
	docs.View(project.IndexID(), func(document client.Document) {
		if index, isIndex := document.Model.(*project.Index); isIndex {
			scope = index.Name(ref.Palette, scope)
		}
	})

	return scope + " / " + name, true
}

// gesture names the current stroke or fill, so it undoes as one step.
func (s *State) gesture() string {
	return s.window.String() + "-" + strconv.Itoa(s.stroke.count)
}

// command sends an edit, reporting a refusal in the status bar; done runs
// once it is applied.
func (s *State) command(ctx *frame.Context, document ids.ULID, edit, gesture string, args any, done func()) {
	s.commandSaying(ctx, document, edit, gesture, "", args, done)
}

// commandSaying sends an edit said in the Pixel editor's own words
// (increment 51), as "Painted 6 pixels of gloomy / grey 3 on Lantern".
func (s *State) commandSaying(
	ctx *frame.Context, document ids.ULID, edit, gesture, says string, args any, done func(),
) {
	s.commandAsking(ctx, sent{document: document, edit: edit, gesture: gesture, says: says}, args,
		func(protocol.Result) {
			if done != nil {
				done()
			}
		}, nil)
}

// sent is a command on its way: the document it changes, the kind of edit,
// its gesture and what it says.
type sent struct {
	document            ids.ULID
	edit, gesture, says string
}

// commandAsking sends an edit and hands its answer to done, or, refused,
// reports it in the status bar and runs failed.
func (s *State) commandAsking(ctx *frame.Context, what sent, args any, done func(protocol.Result), failed func()) {
	data, err := json.Marshal(args)
	if err != nil {
		ctx.Frame.Status(err.Error())

		return
	}
	command := protocol.Command{
		Document: what.document, Edit: what.edit, Gesture: what.gesture, Args: data, Says: what.says,
	}
	ctx.Requests.Command(command, func(result protocol.Result, err error) {
		if err != nil {
			ctx.Frame.Report("")(result, err)
			if failed != nil {
				failed()
			}

			return
		}
		done(result)
	})
}

// Update handles one frame of input.
func (s *State) Update(input *ui.Input, ctx *frame.Context) {
	defer func() { ctx.Frame.SetHand(s.handLine(ctx.Docs)) }()
	s.size = ctx.Size
	s.cursor = input.Cursor
	s.fold.Folded = !ctx.Frame.ShowLeft.On
	s.layout(ctx.Docs)
	s.checkSelected(ctx)
	if s.templateMenu.IsOpen() {
		s.updateTemplates(input, ctx)

		return
	}
	if s.sits.menu.IsOpen() {
		s.updateFigureMenu(input, ctx)

		return
	}
	if s.strip.menu.IsOpen() {
		s.updateMakeIt(input, ctx)

		return
	}
	if s.play.on {
		s.play.clock++
	}
	s.keys(input, ctx)
	frame.CommonKeys(input, ctx)
	s.updateLeft(input, ctx)
	s.updateToolbar(input, ctx)
	s.updateUnder(input, ctx)
	s.marks.Update(input)
	if s.clearThem.Update(input) {
		s.clearNotAllowed(ctx)
	}
	s.updatePanel(input, ctx)
	s.stopPlay(input)
	s.updateCanvas(input, ctx)
	s.keepColour(ctx)
}

// keys handles the window's own keys while no text field has focus: Escape
// while a shape is dragged out, which drops it; a tool's letter; Select's
// arrow keys and Escape; cutting, copying, pasting and flipping; and
// zooming.
func (s *State) keys(input *ui.Input, ctx *frame.Context) {
	if s.shape.active && input.Consume(ui.KeyEscape, ui.Plain()) {
		s.shape = noShape()
	}
	for _, info := range tools() {
		if input.Consume(info.key, ui.Plain()) {
			s.setTool(ctx, info.tool)
		}
	}
	if hasChoice(s.tool) && input.Consume(choiceKey, ui.Plain()) {
		s.switchChoice(ctx)
	}
	s.selectKeys(input, ctx)
	s.wholeKeys(input, ctx)
	switch {
	case input.Consume(ui.KeyEqual, ui.Cmd()):
		s.zoomBy(1)
	case input.Consume(ui.KeyMinus, ui.Cmd()):
		s.zoomBy(-1)
	case input.Consume(ui.Key0, ui.Cmd()):
		s.fit(ctx.Docs)
	}
}

// updateToolbar handles the zoom buttons and the grid.
func (s *State) updateToolbar(input *ui.Input, ctx *frame.Context) {
	switch {
	case s.zoomOut.Update(input):
		s.zoomBy(-1)
	case s.zoomIn.Update(input):
		s.zoomBy(1)
	case s.zoomFit.Update(input):
		s.fit(ctx.Docs)
	}
	s.grid.Update(input)
	s.onion.Update(input)
	s.shadowBox.Update(input)
	s.overlay.Update(input)
}

// setTool takes a tool. Another than Select lets go of what is selected.
func (s *State) setTool(ctx *frame.Context, tool Tool) {
	if tool != ToolSelect {
		s.letGo(ctx)
	}
	s.tool = tool
	s.stroke.active = false
	s.shape = noShape()
}

// Draw renders the window.
func (s *State) Draw(screen *ebiten.Image, docs frame.Docs) {
	s.size = pen.Bounds(screen).Size()
	s.layout(docs)
	screen.Fill(ui.ColorPage())
	s.drawCanvas(screen, docs)
	s.drawUnder(screen, docs)
	s.drawLeft(screen)
	s.drawToolbar(screen)
	s.drawReadout(screen, docs)
	s.drawPanel(screen, docs)
	s.drawTip(screen, docs, s.cursor)
	s.templateMenu.Draw(screen, s.theme)
	s.sits.menu.Draw(screen, s.theme)
	s.strip.menu.Draw(screen, s.theme)
}

// layout places everything for the window's size: the left panel, the
// toolbar, the canvas, the readout's toggle and the palette panel.
func (s *State) layout(docs frame.Docs) {
	s.layoutLeft()
	s.layoutSheet(docs)
	s.layoutStrip(docs)
	s.layoutToolbar(docs)
	s.layoutReadout(docs)
	s.layoutPanel(docs)
}
