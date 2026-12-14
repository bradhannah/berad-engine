// Package figureview is the Figure editor (increment 86): a figure's board,
// with a slot for each action and each facing, the inspector of the slot in
// hand, and a stage where the arrow keys walk the figure as a game shows
// it. A slot's sprite is chosen here and drawn in the Pixel editor.
package figureview

import (
	"image"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/client"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/ui/pen"
	"github.com/bradhannah/berad-engine/editor/views/figureart"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/game"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/npc"
)

// ViewName is the Figure editor's view name; its target is a figure.
const ViewName = "figure"

// UndoGroup is the undo list the Figure editors of one figure share.
func UndoGroup(figure ids.ULID) string { return "figure:" + figure.String() }

// shortID is how much of the window's ID its title shows.
const shortID = 6

// spriteView is the Pixel editor's view name, which draws a slot's sprite.
const spriteView = "sprite"

// Button IDs, for input scripts.
const (
	newHereID = "new-sprite-here"
	chooseID  = "choose-sprite"
	openID    = "open-sprite"
)

// State is one Figure editor window.
type State struct {
	window ids.ULID
	figure ids.ULID
	theme  *ui.Theme
	size   image.Point
	subs   map[ids.ULID]bool
	// watched is the documents subscribed to for what the figure shows and
	// who uses it. One no longer in the project is forgotten, so that a
	// document deleted and then made again, as undo and redo do, is
	// subscribed to afresh: the orchestrator drops a deleted document's
	// subscribers.
	watched map[ids.ULID]bool
	// slot is the slot in hand, which the inspector shows.
	slot art.Slot
	// art is the pictures of the sprites in the slots.
	art *figureart.SlotArt
	// board is where the slots' cards are, and panel what the inspector
	// says, both as last laid out.
	board board
	panel panel
	// newHere, choose and open are the inspector's buttons.
	newHere, choose, open *ui.Button
	// dialog asks which sprite the slot in hand holds, while it is open.
	dialog *ui.Dialog
	// gestures numbers the window's changes, so each undoes as one step.
	gestures int
	// stage is where the arrow keys walk the figure.
	stage *stage
}

// New returns the Figure editor for a figure.
func New(window, figure ids.ULID, theme *ui.Theme) *State {
	return &State{
		window: window, figure: figure, theme: theme, size: image.Pt(0, 0), subs: map[ids.ULID]bool{},
		watched: map[ids.ULID]bool{}, slot: art.Slot{Action: art.ActionStand, Facing: art.FacingSouth},
		art: figureart.New(), board: newBoard(), panel: newPanel(),
		newHere: ui.NewButton(newHereID, "New sprite here"), choose: ui.NewButton(chooseID, "Choose…"),
		open: ui.NewButton(openID, "Open"), dialog: nil, gestures: 0, stage: newStage(),
	}
}

// Title is the window title: the figure's name.
func (s *State) Title(docs frame.Docs) string {
	return "Figure: " + figureart.Name(docs, s.figure, "Figure") + "  (view " + s.window.Short(shortID) + ")"
}

// Focused returns nil: the Figure editor has no text field.
func (s *State) Focused() *ui.TextField { return nil }

// Start subscribes to the project index, for names, the art settings, for
// the tile size, and the game's settings, for whether the figure shows the
// player.
func (s *State) Start(ctx *frame.Context) {
	s.subscribe(project.IndexID(), ctx)
	s.subscribe(art.SettingsID(), ctx)
	s.subscribe(game.SettingsID(), ctx)
	s.subscribe(art.DefaultPaletteID(), ctx)
	s.sync(ctx)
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

// Changed keeps the sprites in the slots, their tiles and palettes, and the
// NPCs that may show the figure, subscribed.
func (s *State) Changed(_ client.Update, ctx *frame.Context) { s.sync(ctx) }

// sync subscribes to what the board draws and what the heading says: each
// slot's sprite with its tiles and the palettes they are painted from, and
// every NPC of the project, any of which may show the figure.
func (s *State) sync(ctx *frame.Context) {
	index, ok := figureart.IndexOf(ctx.Docs)
	if !ok {
		return
	}
	exists := func(id ids.ULID) bool {
		_, found := index.Entry(id)

		return found
	}
	for gone := range s.watched {
		if !exists(gone) {
			delete(s.watched, gone)
			delete(s.subs, gone)
		}
	}
	watch := func(document ids.ULID) {
		if exists(document) {
			s.watched[document] = true
			s.subscribe(document, ctx)
		}
	}
	for _, entry := range index.OfFormat(npc.FormatName) {
		watch(entry.ID)
	}
	for _, entry := range index.OfFormat(art.PaletteFormatName) {
		watch(entry.ID)
	}
	figure, loaded := s.current(ctx.Docs)
	if !loaded {
		return
	}
	for _, spriteID := range figure.Sprites() {
		watch(spriteID)
		sprite, held := figureart.SpriteOf(ctx.Docs, spriteID)
		if !held {
			continue
		}
		for _, tileID := range sprite.Tiles() {
			watch(tileID)
		}
	}
}

// current returns the figure as saved.
func (s *State) current(docs frame.Docs) (art.Figure, bool) {
	return figureart.FigureOf(docs, s.figure)
}

// Update handles one frame of input: a click takes a slot in hand, a
// double-click opens its sprite, the inspector's buttons change the slot,
// and the arrow keys walk the figure on the stage.
func (s *State) Update(input *ui.Input, ctx *frame.Context) {
	s.size = ctx.Size
	figure, ok := s.current(ctx.Docs)
	if !ok {
		return
	}
	s.art.Refresh(ctx.Docs, figure, figureart.TileSize(ctx.Docs))
	s.layout(ctx.Docs, figure)
	if s.dialog != nil {
		s.updateDialog(input, ctx)

		return
	}
	frame.CommonKeys(input, ctx)
	s.updateInspector(input, ctx, figure)
	s.updateBoard(input, ctx, figure)
	s.stage.step(heldKeys(input), walkingPace(ctx.Docs))
}

// updateBoard takes the slot pressed in hand, and on a double-click opens
// the sprite it holds in the Pixel editor.
func (s *State) updateBoard(input *ui.Input, ctx *frame.Context, figure art.Figure) {
	if !input.Pressed {
		return
	}
	for _, slot := range art.TheSlots() {
		if !input.Cursor.In(s.board.card(slot)) {
			continue
		}
		s.slot = slot
		if sprite := figure.Sprite(slot); input.DoubleClick && !sprite.IsZero() {
			ctx.Requests.Open(spriteView, sprite, false)
		}

		return
	}
}

// updateInspector handles the inspector's buttons for the slot in hand.
func (s *State) updateInspector(input *ui.Input, ctx *frame.Context, figure art.Figure) {
	switch {
	case s.newHere.Update(input):
		figureart.MakeSprite(ctx, s.figure, s.slot, s.gesture())
	case s.choose.Update(input):
		s.openChoose(ctx.Docs, figure)
	case s.open.Update(input):
		if sprite := figure.Sprite(s.slot); !sprite.IsZero() {
			ctx.Requests.Open(spriteView, sprite, false)
		}
	}
}

// gesture names the window's next change, so it undoes as one step.
func (s *State) gesture() string {
	s.gestures++

	return s.window.String() + "-" + strconv.Itoa(s.gestures)
}

// Draw renders the window.
func (s *State) Draw(screen *ebiten.Image, docs frame.Docs) {
	s.size = pen.Bounds(screen).Size()
	screen.Fill(ui.ColorPage())
	figure, ok := s.current(docs)
	if !ok {
		s.theme.DrawText(screen, "Loading the figure…", ui.Inset, ui.Inset, ui.ColorMuted())

		return
	}
	s.art.Refresh(docs, figure, figureart.TileSize(docs))
	s.layout(docs, figure)
	s.drawBoard(screen, docs, figure)
	s.drawStage(screen, docs, figure)
	s.drawInspector(screen, figure)
	if s.dialog != nil {
		s.dialog.Draw(screen, s.theme)
	}
}

// layout places the board, the stage and the inspector for the window's
// size.
func (s *State) layout(docs frame.Docs, figure art.Figure) {
	s.layoutBoard()
	s.layoutStage(docs)
	s.layoutInspector(docs, figure)
}
