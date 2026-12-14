package figureview_test

import (
	"errors"
	"image"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/client"
	"github.com/bradhannah/berad-engine/editor/model"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	gameplugin "github.com/bradhannah/berad-engine/editor/plugins/game"
	npcplugin "github.com/bradhannah/berad-engine/editor/plugins/npc"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/figureview"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/editor/views/frame/frametest"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/game"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/play"
)

// The fixture's documents: the figure Hero, the palette its tiles are
// painted from, the sprite Pouch, which no slot holds, and the NPC Ada
// Clerk, who shows the figure. The sprite a slot holds is slotSprite of it
// and that sprite's tile slotTile; a document made during a test gets the
// next ID from madeFirst.
const tileSize = 8

var (
	heroID   = frametest.ID(1)
	gloomyID = frametest.ID(2)
	rampID   = frametest.ID(3)
	shadeID  = frametest.ID(4)
	pouchID  = frametest.ID(5)
	pouchArt = frametest.ID(6)
	clerkID  = frametest.ID(7)
)

const madeFirst = 200

var errRefused = errors.New("refused")

func slotSprite(slot art.Slot) ids.ULID {
	return frametest.ID(byte(100 + int(slot.Action)*art.FacingCount + int(slot.Facing)))
}

func slotTile(slot art.Slot) ids.ULID {
	return frametest.ID(byte(120 + int(slot.Action)*art.FacingCount + int(slot.Facing)))
}

func slotOf(t *testing.T, named string) art.Slot {
	t.Helper()
	slot, ok := art.SlotNamed(named)
	if !ok {
		t.Fatalf("no slot %q", named)
	}

	return slot
}

type fixture struct {
	t        *testing.T
	state    *figureview.State
	docs     *frametest.Docs
	requests *frametest.Requests
	ctx      *frame.Context
	entries  []project.Entry
	applied  int
	made     byte
	screen   *ebiten.Image
}

// tile returns a tile of the project's size: painted with one pixel, or
// with nothing on it.
func tile(t *testing.T, painted bool) *art.Tile {
	t.Helper()
	made, err := art.NewTile(tileSize)
	if err != nil {
		t.Fatal(err)
	}
	if painted {
		if _, err := made.Set(0, 0, art.Named(gloomyID, rampID, shadeID)); err != nil {
			t.Fatal(err)
		}
	}

	return made
}

// newFixture opens the figure Hero in a window of a size. It holds a drawn
// sprite for standing south, standing west and walking east, and one with
// nothing drawn on it yet for walking north; its other four slots are
// empty. The player and the NPC Ada Clerk show it.
func newFixture(t *testing.T, size image.Point) *fixture {
	t.Helper()
	theme, err := ui.NewTheme()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(theme.Close)
	f := &fixture{
		t: t, state: nil, docs: frametest.NewDocs(), requests: &frametest.Requests{}, ctx: nil, entries: nil, applied: 0,
		made: madeFirst, screen: ebiten.NewImage(size.X, size.Y),
	}
	palette := art.NewPalette()
	ramp := art.Ramp{ID: rampID, Name: "grey", Shades: []art.Shade{{ID: shadeID, Color: 0x4A4A4A, Opacity: 100}}}
	if err := palette.InsertRamp(0, ramp); err != nil {
		t.Fatal(err)
	}
	f.put(gloomyID, "gloomy", &artplugin.PaletteDocument{Palette: palette})
	figure := art.NewFigure()
	for named, painted := range map[string]bool{"stand:south": true, "stand:west": true, "walk:east": true, "walk:north": false} {
		slot := slotOf(t, named)
		figure, err = figure.With(slot, slotSprite(slot))
		if err != nil {
			t.Fatal(err)
		}
		f.put(slotTile(slot), "Tile 1", &artplugin.TileDocument{Tile: tile(t, painted)})
		f.put(slotSprite(slot), artplugin.SlotSpriteName("Hero", slot),
			&artplugin.SpriteDocument{Sprite: art.OneTile(slotTile(slot), ids.ULID{})})
	}
	f.put(pouchArt, "Tile 1", &artplugin.TileDocument{Tile: tile(t, true)})
	f.put(pouchID, "Pouch", &artplugin.SpriteDocument{Sprite: art.OneTile(pouchArt, ids.ULID{})})
	f.put(heroID, "Hero", &artplugin.FigureDocument{Figure: figure})
	clerk := npcplugin.NewDocument()
	clerk.NPC.Sprite = heroID
	f.put(clerkID, "Ada Clerk", clerk)
	f.docs.Put(project.IndexID(), "Project", project.NewIndex(f.entries))
	f.docs.Put(art.SettingsID(), art.SettingsName, &artplugin.SettingsDocument{Settings: art.Settings{TileSize: tileSize}})
	settings := game.DefaultSettings()
	settings.Player = heroID
	f.docs.Put(game.SettingsID(), game.SettingsName, &gameplugin.SettingsDocument{Settings: settings})
	f.ctx = frametest.Context(f.docs, f.requests, size)
	f.state = figureview.New(frametest.ID(99), heroID, theme)
	f.state.Start(f.ctx)
	f.changed(heroID)
	f.changed(heroID)
	f.frame(ui.NewInput(image.Pt(0, 0)))

	return f
}

// put holds a document and lists it in the project.
func (f *fixture) put(id ids.ULID, named string, document model.Document) {
	f.docs.Put(id, named, document)
	f.entries = append(f.entries, project.Entry{ID: id, Name: named, Format: document.Format()})
}

func (f *fixture) changed(document ids.ULID) {
	f.state.Changed(client.Update{Snapshot: &document}, f.ctx)
}

func (f *fixture) frame(input ui.Input) {
	f.state.Update(&input, f.ctx)
	f.state.Draw(f.screen, f.docs)
}

func (f *fixture) at(named string) image.Point {
	f.t.Helper()
	point, ok := f.state.Locate(named, f.docs)
	if !ok {
		f.t.Fatalf("cannot locate %s", named)
	}

	return point
}

func (f *fixture) click(named string) {
	f.t.Helper()
	point := f.at(named)
	press := ui.NewInput(point)
	press.Pressed, press.Down = true, true
	f.frame(press)
	release := ui.NewInput(point)
	release.Released = true
	f.frame(release)
}

func (f *fixture) doubleClick(named string) {
	f.t.Helper()
	f.click(named)
	press := ui.NewInput(f.at(named))
	press.Pressed, press.Down, press.DoubleClick = true, true, true
	f.frame(press)
}

func (f *fixture) has(state string) bool {
	_, ok := f.state.Locate("state:"+state, f.docs)

	return ok
}

func (f *fixture) offers(button string) bool {
	_, ok := f.state.Locate("ui:"+button, f.docs)

	return ok
}

func (f *fixture) status() string {
	message, _ := f.ctx.Frame.Message()

	return message
}

// hold runs frames with keys held.
func (f *fixture) hold(frames int, keys ...ui.Key) {
	for range frames {
		input := ui.NewInput(image.Pt(0, 0))
		input.Keys = keys
		f.frame(input)
	}
}

// applyAll applies every command not yet applied, and those they lead to,
// as the orchestrator would.
func (f *fixture) applyAll() {
	f.t.Helper()
	for f.applied < len(f.requests.Commands) {
		f.applyNext()
	}
	f.frame(ui.NewInput(image.Pt(0, 0)))
}

// applyNext applies the next command not yet applied: a slot's edit
// changes the figure, and a document created or deleted joins or leaves
// the project.
func (f *fixture) applyNext() {
	f.t.Helper()
	command := f.requests.Commands[f.applied]
	f.applied++
	switch command.Command.Edit {
	case artplugin.SlotEdit:
		var err error
		f.docs.View(heroID, func(document client.Document) {
			_, err = artplugin.SetSlot{}.Apply(document.Model, command.Command.Args)
		})
		if err != nil {
			f.t.Fatal(err)
		}
		f.docs.Touch(heroID)
		f.changed(heroID)
		command.Succeed(ids.ULID{})
	case project.CreateEdit:
		command.Succeed(f.create(command))
	case project.DeleteEdit:
		var args project.DocumentArgs
		if err := command.Decode(&args); err != nil {
			f.t.Fatal(err)
		}
		f.docs.Remove(args.ID)
		f.entries = slices.DeleteFunc(f.entries, func(entry project.Entry) bool { return entry.ID == args.ID })
		f.docs.Put(project.IndexID(), "Project", project.NewIndex(f.entries))
		command.Succeed(ids.ULID{})
	default:
		f.t.Fatalf("sent %s", command.Command.Edit)
	}
}

// create makes the document a command asks for, with the next ID.
func (f *fixture) create(command frametest.Command) ids.ULID {
	f.t.Helper()
	var args project.DocumentArgs
	if err := command.Decode(&args); err != nil {
		f.t.Fatal(err)
	}
	decode := artplugin.DecodeSprite
	if args.Format == art.TileFormatName {
		decode = artplugin.DecodeTile
	}
	document, err := decode(args.Data)
	if err != nil {
		f.t.Fatal(err)
	}
	f.made++
	made := frametest.ID(f.made)
	f.put(made, args.Name, document)
	f.docs.Put(project.IndexID(), "Project", project.NewIndex(f.entries))
	f.changed(made)

	return made
}

// slotArgs returns the arguments of each slot edit sent, in order.
func (f *fixture) slotArgs() []artplugin.SlotArgs {
	f.t.Helper()
	var sent []artplugin.SlotArgs
	for _, command := range f.requests.Of(artplugin.SlotEdit) {
		var args artplugin.SlotArgs
		if err := command.Decode(&args); err != nil {
			f.t.Fatal(err)
		}
		sent = append(sent, args)
	}

	return sent
}

var roomy = image.Pt(1200, 800)

// TestOpensTheFigure shows a figure's board: what each slot holds, and
// what a character shows in each, by the rule for a slot that holds no
// drawn sprite of its own.
func TestOpensTheFigure(t *testing.T) {
	t.Parallel()
	f := newFixture(t, roomy)
	if title := f.state.Title(f.docs); !strings.HasPrefix(title, "Figure: Hero  (view ") {
		t.Fatalf("title %q", title)
	}
	if !f.has("loaded") || !f.has("hand:stand:south") {
		t.Fatal("the figure opens with standing south in hand")
	}
	for _, state := range []string{
		"holds:stand:south=Hero stand south", "holds:stand:east=", "holds:walk:north=Hero walk north",
		"shows:stand:south=stand:south", "shows:stand:west=stand:west", "shows:stand:east=stand:west:flipped",
		"shows:stand:north=stand:south", "shows:walk:east=walk:east", "shows:walk:west=walk:east:flipped",
		"shows:walk:south=stand:south", "shows:walk:north=stand:south",
		"used:Used by the player and Ada Clerk.",
	} {
		if !f.has(state) {
			t.Fatalf("not %s", state)
		}
	}
	for _, document := range []ids.ULID{
		project.IndexID(), art.SettingsID(), game.SettingsID(), gloomyID, clerkID,
		slotSprite(slotOf(t, "walk:east")), slotTile(slotOf(t, "walk:east")),
	} {
		if !slices.Contains(f.requests.Subscribed, document) {
			t.Fatalf("not subscribed to %s", document)
		}
	}
	if slices.Contains(f.requests.Subscribed, pouchID) {
		t.Fatal("a sprite no slot holds is not followed")
	}
}

// TestAnUndrawnSlotBecomesItsOwnOnceDrawn has a slot whose sprite has
// nothing drawn on it show what an empty one does, until something is
// drawn on it.
func TestAnUndrawnSlotBecomesItsOwnOnceDrawn(t *testing.T) {
	t.Parallel()
	f := newFixture(t, roomy)
	north := slotOf(t, "walk:north")
	f.docs.Put(slotTile(north), "Tile 1", &artplugin.TileDocument{Tile: tile(t, true)})
	f.frame(ui.NewInput(image.Pt(0, 0)))
	if !f.has("shows:walk:north=walk:north") || !f.has("shows:stand:north=stand:south") {
		t.Fatal("once drawn, the slot shows its own sprite, and lends it to no other")
	}
}

// TestAClickTakesASlotInHand takes a slot in hand with a click, opens its
// sprite in the Pixel editor with a double-click, and gives it the
// buttons that suit it.
func TestAClickTakesASlotInHand(t *testing.T) {
	t.Parallel()
	f := newFixture(t, roomy)
	if !f.offers("open-sprite") || !f.offers("choose-sprite") || f.offers("new-sprite-here") {
		t.Fatal("a slot that holds a sprite has Open and Choose…")
	}
	f.click("slot:walk:west")
	if !f.has("hand:walk:west") || len(f.requests.Opened) != 0 {
		t.Fatal("a click takes the slot in hand and opens nothing")
	}
	if !f.offers("new-sprite-here") || !f.offers("choose-sprite") || f.offers("open-sprite") {
		t.Fatal("an empty slot has New sprite here and Choose…")
	}
	f.doubleClick("slot:walk:west")
	if len(f.requests.Opened) != 0 {
		t.Fatal("a double-click on an empty slot opens nothing")
	}
	f.doubleClick("slot:walk:east")
	want := protocol.Open{View: "sprite", Target: slotSprite(slotOf(t, "walk:east")), NewView: false, Item: ""}
	if !f.has("hand:walk:east") || !slices.Equal(f.requests.Opened, []protocol.Open{want}) {
		t.Fatalf("a double-click opens the slot's sprite in the Pixel editor: %+v", f.requests.Opened)
	}
	f.click("ui:open-sprite")
	if len(f.requests.Opened) != 2 || f.requests.Opened[1] != want {
		t.Fatalf("Open opens it too: %+v", f.requests.Opened)
	}
	if len(f.requests.Commands) != 0 {
		t.Fatal("looking changes nothing")
	}
}

// TestChooseSetsTheSlotAtOnce chooses a slot's sprite from the project's,
// set as it is chosen, and empties the slot with No sprite.
func TestChooseSetsTheSlotAtOnce(t *testing.T) {
	t.Parallel()
	f := newFixture(t, roomy)
	f.click("slot:walk:south")
	f.click("ui:choose-sprite")
	if !f.has("choosing") {
		t.Fatal("Choose… asks which sprite")
	}
	f.click("ui:" + pouchID.String())
	f.click("ui:use")
	f.applyAll()
	if f.has("choosing") || !f.has("holds:walk:south=Pouch") || !f.has("shows:walk:south=walk:south") {
		t.Fatal("the slot holds the sprite chosen, and shows it")
	}
	if status := f.status(); status != "Walk · Facing south holds “Pouch”" {
		t.Fatalf("status %q", status)
	}
	f.click("ui:choose-sprite")
	f.click("ui:use")
	if len(f.requests.Commands) != 1 {
		t.Fatal("choosing the sprite the slot already holds changes nothing")
	}
	f.click("ui:choose-sprite")
	f.click("ui:none")
	f.click("ui:use")
	f.applyAll()
	if !f.has("holds:walk:south=") || !f.has("shows:walk:south=stand:south") {
		t.Fatal("No sprite empties the slot, which follows the rule again")
	}
	if status := f.status(); status != "Walk · Facing south is empty again" {
		t.Fatalf("status %q", status)
	}
	f.click("ui:choose-sprite")
	f.click("ui:cancel")
	want := []artplugin.SlotArgs{{Slot: "walk:south", Sprite: pouchID}, {Slot: "walk:south", Sprite: ids.ULID{}}}
	if sent := f.slotArgs(); !slices.Equal(sent, want) {
		t.Fatalf("sent %+v", sent)
	}
	if first, second := f.requests.Commands[0].Command, f.requests.Commands[1].Command; first.Gesture == "" ||
		first.Gesture == second.Gesture || first.Document != heroID {
		t.Fatal("each choice is a step of its own, of the figure")
	}
}

// TestNewSpriteHereMakesASpriteForItsSlot makes a sprite of one empty
// tile named for the slot in hand, puts it in the slot and opens it, as
// one undo step.
func TestNewSpriteHereMakesASpriteForItsSlot(t *testing.T) {
	t.Parallel()
	f := newFixture(t, roomy)
	f.click("slot:walk:west")
	f.click("ui:new-sprite-here")
	f.applyAll()
	if len(f.requests.Commands) != 3 {
		t.Fatalf("%d commands", len(f.requests.Commands))
	}
	gesture := f.requests.Commands[0].Command.Gesture
	for index, edit := range []string{project.CreateEdit, project.CreateEdit, artplugin.SlotEdit} {
		if sent := f.requests.Commands[index].Command; sent.Edit != edit || sent.Gesture != gesture || gesture == "" {
			t.Fatalf("command %d is %s in %q", index, sent.Edit, sent.Gesture)
		}
	}
	var madeTile, madeSprite project.DocumentArgs
	if err := errors.Join(f.requests.Commands[0].Decode(&madeTile), f.requests.Commands[1].Decode(&madeSprite)); err != nil {
		t.Fatal(err)
	}
	if madeTile.Format != art.TileFormatName || madeSprite.Format != art.SpriteFormatName ||
		madeSprite.Name != "Hero walk west" {
		t.Fatalf("made %s %q and %s %q", madeTile.Format, madeTile.Name, madeSprite.Format, madeSprite.Name)
	}
	sprite := frametest.ID(madeFirst + 2)
	if !f.has("holds:walk:west=Hero walk west") || !f.has("shows:walk:west=walk:east:flipped") {
		t.Fatal("the slot holds the new sprite, and until it is drawn shows what it did")
	}
	want := protocol.Open{View: "sprite", Target: sprite, NewView: false, Item: ""}
	if !slices.Equal(f.requests.Opened, []protocol.Open{want}) {
		t.Fatalf("the new sprite opens in the Pixel editor: %+v", f.requests.Opened)
	}
	if status := f.status(); status != "Made “Hero walk west” for Walk · Facing west" {
		t.Fatalf("status %q", status)
	}
	// A sprite of that name is there already, so the next is numbered.
	f.click("ui:choose-sprite")
	f.click("ui:none")
	f.click("ui:use")
	f.applyAll()
	f.click("ui:new-sprite-here")
	f.applyAll()
	var numbered project.DocumentArgs
	if err := f.requests.Commands[len(f.requests.Commands)-2].Decode(&numbered); err != nil {
		t.Fatal(err)
	}
	if numbered.Name != "Hero walk west 2" {
		t.Fatalf("the second is named %q", numbered.Name)
	}
}

// TestARefusedSpriteLeavesNoTile deletes the tile made for a new sprite
// when the sprite itself is refused.
func TestARefusedSpriteLeavesNoTile(t *testing.T) {
	t.Parallel()
	f := newFixture(t, roomy)
	f.click("slot:walk:west")
	f.click("ui:new-sprite-here")
	f.applyNext()
	refused := f.requests.Commands[1]
	f.applied++
	refused.Done(protocol.Result{
		OK: false, Reason: "refused", Revision: 0, Created: ids.ULID{}, Item: "", Said: "", Touched: protocol.Untouched(),
	}, errRefused)
	if len(f.requests.Commands) != 3 || f.requests.Commands[2].Command.Edit != project.DeleteEdit {
		t.Fatalf("%d commands", len(f.requests.Commands))
	}
	var deleted project.DocumentArgs
	if err := f.requests.Commands[2].Decode(&deleted); err != nil {
		t.Fatal(err)
	}
	if deleted.ID != frametest.ID(madeFirst+1) || f.requests.Commands[2].Command.Gesture != refused.Command.Gesture {
		t.Fatal("the tile made for it is deleted in the same step")
	}
	if len(f.requests.Opened) != 0 || !f.has("holds:walk:west=") {
		t.Fatal("nothing opens and the slot stays empty")
	}
}

// TestTheArrowKeysWalkTheFigure walks the figure on the stage, where it
// shows the slot a game shows: walking while a step is under way, standing
// once it is over, and an empty slot by the rule.
func TestTheArrowKeysWalkTheFigure(t *testing.T) {
	t.Parallel()
	f := newFixture(t, roomy)
	if !f.has("faces:south:stand:south") || !f.has("at:5,1") {
		t.Fatal("the figure starts in the middle of the stage, standing and facing south")
	}
	f.hold(1, ui.KeyRight)
	if !f.has("faces:east:walk:east") {
		t.Fatal("stepping right, it shows the slot for walking east")
	}
	f.hold(play.StepTicks + 1)
	if !f.has("faces:east:stand:west:flipped") || !f.has("at:6,1") {
		t.Fatal("standing again a cell to the right, it shows standing west turned over")
	}
	f.hold(1, ui.KeyLeft)
	if !f.has("faces:west:walk:east:flipped") {
		t.Fatal("stepping left, it shows walking east turned over")
	}
	f.hold(play.StepTicks + 1)
	f.hold(1, ui.KeyUp)
	if !f.has("faces:north:stand:south") {
		t.Fatal("stepping up, with no slot for north drawn, it shows standing south")
	}
	if len(f.requests.Commands) != 0 {
		t.Fatal("walking on the stage changes nothing")
	}
}

// TestTheFigureWalksAtTheGamesPace walks the figure on the stage as fast as
// the project's game walks (increment 88): at three cells a second a step
// lasts twenty ticks, where it lasts ten until a pace is set.
func TestTheFigureWalksAtTheGamesPace(t *testing.T) {
	t.Parallel()
	f := newFixture(t, roomy)
	settings := game.DefaultSettings()
	settings.Player, settings.Pace = heroID, 3
	f.docs.Put(game.SettingsID(), game.SettingsName, &gameplugin.SettingsDocument{Settings: settings})
	f.hold(1, ui.KeyRight)
	f.hold(play.StepTicks + 1)
	if !f.has("faces:east:walk:east") {
		t.Fatal("eleven ticks into a step of twenty, the figure is still walking")
	}
	f.hold(play.StepTicksAt(settings.Pace) - play.StepTicks)
	if !f.has("faces:east:stand:west:flipped") || !f.has("at:6,1") {
		t.Fatal("after twenty ticks it stands a cell to the right")
	}
}

// TestAShortWindowLeavesTheStageOut keeps the board whole in a window too
// short for the stage as well.
func TestAShortWindowLeavesTheStageOut(t *testing.T) {
	t.Parallel()
	f := newFixture(t, image.Pt(900, 420))
	if f.has("at:5,1") || f.has("faces:south:stand:south") {
		t.Fatal("there is no stage in so short a window")
	}
	f.click("slot:walk:east")
	if !f.has("hand:walk:east") {
		t.Fatal("the board still takes a slot in hand")
	}
}

// TestTheFiguresFramesTurnOnTheStage gives the sprite for walking east a
// second frame (increment 90): on the stage its frames turn from the first
// as the figure starts to walk, each for its own length, as a game turns
// them.
func TestTheFiguresFramesTurnOnTheStage(t *testing.T) {
	t.Parallel()
	f := newFixture(t, roomy)
	walkEast := slotOf(t, "walk:east")
	second := frametest.ID(200)
	f.put(second, "Frame 2", &artplugin.TileDocument{Tile: tile(t, true)})
	moving := art.OneTile(slotTile(walkEast), ids.ULID{})
	moving.Moves = []art.Motion{{Ticks: 4, Next: []art.Frame{{Tile: second, Ticks: 4}}}}
	f.docs.Put(slotSprite(walkEast), artplugin.SlotSpriteName("Hero", walkEast), &artplugin.SpriteDocument{Sprite: moving})
	f.docs.Put(project.IndexID(), "Project", project.NewIndex(f.entries))
	f.changed(slotSprite(walkEast))
	f.frame(ui.NewInput(image.Pt(0, 0)))
	if !f.has("faces:south:stand:south") || !f.has("frame:1") {
		t.Fatal("standing, the figure shows the one frame of the sprite it stands with")
	}
	var walked []string
	for range 8 {
		f.hold(1, ui.KeyRight)
		if !f.has("faces:east:walk:east") {
			t.Fatalf("the figure walks east: after %d ticks", len(walked))
		}
		shown := "frame:1"
		if f.has("frame:2") {
			shown = "frame:2"
		}
		walked = append(walked, shown)
	}
	for tick, shown := range walked {
		if want := "frame:" + strconv.Itoa(1+tick/4); shown != want {
			t.Fatalf("walking, each frame shows for four ticks from the first: %v", walked)
		}
	}
}
