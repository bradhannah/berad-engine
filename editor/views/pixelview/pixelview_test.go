package pixelview_test

import (
	"fmt"
	"image"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/client"
	"github.com/bradhannah/berad-engine/editor/model"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/definition"
	gameplugin "github.com/bradhannah/berad-engine/editor/plugins/game"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/ui/pen"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/editor/views/frame/frametest"
	"github.com/bradhannah/berad-engine/editor/views/pixelview"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/game"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

const tileSize = 8

var (
	spriteID     = frametest.ID(1)
	tileID       = frametest.ID(2)
	glassRampID  = frametest.ID(3)
	glassShadeID = frametest.ID(4)
	chestID      = frametest.ID(5)
	gloomyID     = frametest.ID(6)
	greyRampID   = frametest.ID(7)
)

// grey is a shade of gloomy's grey ramp, by its number.
func grey(number int) art.ColorRef {
	return art.Named(gloomyID, greyRampID, frametest.ID(byte(10+number)))
}

func glass() art.ColorRef { return art.Named(gloomyID, glassRampID, glassShadeID) }

// gloomyPalette is the fixture's own palette: a ramp "grey" of five shades
// and a ramp "glass" of one shade at 40%.
func gloomyPalette(t *testing.T) *art.Palette {
	t.Helper()
	ramp := art.Ramp{ID: greyRampID, Name: "grey", Shades: nil}
	for number, value := range []art.RGB{0x202020, 0x4A4A4A, 0x7A7A7A, 0xABABAB, 0xDCDCDC} {
		ramp.Shades = append(ramp.Shades, art.Shade{ID: grey(number + 1).Shade, Color: value, Opacity: 100})
	}
	palette := art.NewPalette()
	glassRamp := art.Ramp{ID: glassRampID, Name: "glass", Shades: []art.Shade{{ID: glassShadeID, Color: 0x3060c0, Opacity: 40}}}
	for at, each := range []art.Ramp{ramp, glassRamp} {
		if err := palette.InsertRamp(at, each); err != nil {
			t.Fatal(err)
		}
	}

	return palette
}

type fixture struct {
	t        *testing.T
	state    *pixelview.State
	docs     *frametest.Docs
	requests *frametest.Requests
	ctx      *frame.Context
	// applied counts the commands already applied to the documents, and
	// made the IDs given to new ramps and shades.
	applied int
	made    byte
	screen  *ebiten.Image
}

// newFixture opens the sprite Lantern, whose tile is 8 pixels square, in a
// project with Default and the palette gloomy. The sprite Chest shows the
// medium pickup.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	theme, err := ui.NewTheme()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(theme.Close)
	defaults, err := art.DefaultPalette()
	if err != nil {
		t.Fatal(err)
	}
	tile, err := art.NewTile(tileSize)
	if err != nil {
		t.Fatal(err)
	}
	docs := frametest.NewDocs()
	docs.Put(project.IndexID(), "Project", project.NewIndex([]project.Entry{
		{ID: spriteID, Name: "Lantern", Format: art.SpriteFormatName},
		{ID: tileID, Name: "Tile 1", Format: art.TileFormatName},
		{ID: art.DefaultPaletteID(), Name: art.DefaultPaletteName, Format: art.PaletteFormatName},
		{ID: gloomyID, Name: "gloomy", Format: art.PaletteFormatName},
		{ID: art.SettingsID(), Name: art.SettingsName, Format: art.SettingsFormatName},
		{ID: chestID, Name: "Chest", Format: art.SpriteFormatName},
	}))
	standIns := art.NewStandInSprites()
	if _, err := standIns.Set("pickup.medium", chestID); err != nil {
		t.Fatal(err)
	}
	docs.Put(art.StandInsID(), art.StandInsName, &artplugin.StandInsDocument{Sprites: standIns})
	docs.Put(art.DefaultPaletteID(), art.DefaultPaletteName, &artplugin.PaletteDocument{Palette: defaults})
	docs.Put(gloomyID, "gloomy", &artplugin.PaletteDocument{Palette: gloomyPalette(t)})
	docs.Put(art.SettingsID(), art.SettingsName, &artplugin.SettingsDocument{Settings: art.Settings{TileSize: tileSize}})
	docs.Put(tileID, "Tile 1", &artplugin.TileDocument{Tile: tile})
	docs.Put(spriteID, "Lantern", &artplugin.SpriteDocument{Sprite: art.Sprite{Tile: tileID}})
	requests := &frametest.Requests{}
	ctx := frametest.Context(docs, requests, image.Pt(1200, 800))
	state := pixelview.New(frametest.ID(99), spriteID, theme)
	state.Start(ctx)
	f := &fixture{t: t, state: state, docs: docs, requests: requests, ctx: ctx, screen: pen.Layer(nil, image.Rect(0, 0, 1200, 800))}
	f.frame(ui.NewInput(image.Pt(0, 0)))
	f.click("palette:gloomy")

	return f
}

// frame runs one frame of input, then draws the window, as every frame does.
func (f *fixture) frame(input ui.Input) {
	f.state.Update(&input, f.ctx)
	f.state.Draw(f.screen, f.docs)
}

func (f *fixture) at(name string) image.Point {
	f.t.Helper()
	point, ok := f.state.Locate(name, f.docs)
	if !ok {
		f.t.Fatalf("cannot locate %s", name)
	}

	return point
}

func (f *fixture) click(name string) {
	f.t.Helper()
	point := f.at(name)
	press := ui.NewInput(point)
	press.Pressed, press.Down = true, true
	f.frame(press)
	release := ui.NewInput(point)
	release.Released = true
	f.frame(release)
}

// drag presses on the first part, moves through the rest with the button
// held, applying what each frame sends, and releases.
func (f *fixture) drag(names ...string) {
	f.t.Helper()
	for index, name := range names {
		input := ui.NewInput(f.at(name))
		input.Down, input.Pressed = true, index == 0
		f.frame(input)
		f.applyAll()
	}
	release := ui.NewInput(f.at(names[len(names)-1]))
	release.Released = true
	f.frame(release)
}

func (f *fixture) keys(names ...string) {
	input := ui.NewInput(image.Pt(0, 0))
	for _, name := range names {
		input.Presses = append(input.Presses, ui.ParsePress(name))
	}
	f.frame(input)
}

func (f *fixture) has(state string) bool {
	_, ok := f.state.Locate("state:"+state, f.docs)

	return ok
}

func (f *fixture) status() string {
	message, _ := f.ctx.Frame.Message()

	return message
}

// applyAll applies every command not yet applied with the art plug-in's own
// edit kinds, as the orchestrator would, then answers it; the window sees
// the change before the answer, as it does from the orchestrator. It runs no
// frame, so a drag goes on.
func (f *fixture) applyAll() {
	f.t.Helper()
	for ; f.applied < len(f.requests.Commands); f.applied++ {
		command := f.requests.Commands[f.applied]
		if command.Command.Edit == project.CreateEdit || command.Command.Edit == project.DeleteEdit {
			f.lifecycle(command)

			continue
		}
		kind := editKind(f.t, command.Command.Edit)
		args := command.Command.Args
		var err error
		f.docs.View(command.Command.Document, func(document client.Document) {
			if preparer, ok := kind.(model.Preparer); ok {
				args, err = preparer.Prepare(document.Model, args, f.newID)
			}
			if err == nil {
				_, err = kind.Apply(document.Model, args)
			}
		})
		if err != nil {
			f.t.Fatalf("%s: %v", command.Command.Edit, err)
		}
		f.docs.Touch(command.Command.Document)
		f.state.Changed(client.Update{Event: &protocol.Event{Document: command.Command.Document}}, f.ctx)
		command.Succeed(ids.ULID{})
	}
}

// lifecycle makes or deletes a tile or a sprite as the orchestrator would
// for an edit to the project index: a new one gets an ID, is held and is
// listed, and its ID is the answer; a deleted one is forgotten.
func (f *fixture) lifecycle(command frametest.Command) {
	f.t.Helper()
	var args project.DocumentArgs
	if err := command.Decode(&args); err != nil {
		f.t.Fatal(err)
	}
	made := args.ID
	entries := []project.Entry{}
	f.docs.View(project.IndexID(), func(document client.Document) {
		for _, entry := range document.Model.(*project.Index).Entries() {
			if entry.ID != args.ID {
				entries = append(entries, entry)
			}
		}
	})
	if command.Command.Edit == project.CreateEdit {
		made, _ = f.newID()
		f.docs.Put(made, args.Name, f.newModel(args))
		entries = append(entries, project.Entry{ID: made, Name: args.Name, Format: args.Format})
	} else {
		f.docs.Remove(made)
		made = ids.ULID{}
	}
	f.docs.View(project.IndexID(), func(document client.Document) {
		*document.Model.(*project.Index) = *project.NewIndex(entries)
	})
	f.docs.Touch(project.IndexID())
	f.state.Changed(client.Update{Event: &protocol.Event{Document: project.IndexID()}}, f.ctx)
	command.Succeed(made)
}

// newModel is what an edit to the project index makes: a tile, or a
// sprite.
func (f *fixture) newModel(args project.DocumentArgs) model.Document {
	f.t.Helper()
	if args.Format == art.SpriteFormatName {
		sprite, err := art.DecodeSprite(args.Data)
		if err != nil {
			f.t.Fatal(err)
		}

		return &artplugin.SpriteDocument{Sprite: sprite}
	}
	tile, err := art.DecodeTile(args.Data)
	if err != nil {
		f.t.Fatal(err)
	}

	return &artplugin.TileDocument{Tile: tile}
}

// settle applies what has been sent and runs a frame, so the window is laid
// out for the sprite as it now is.
func (f *fixture) settle() {
	f.t.Helper()
	f.applyAll()
	f.frame(ui.NewInput(image.Pt(0, 0)))
}

func (f *fixture) newID() (ids.ULID, error) {
	f.made++

	return frametest.ID(100 + f.made), nil
}

func editKind(t *testing.T, name string) model.EditKind {
	t.Helper()
	for _, kind := range artplugin.Plugin().Edits {
		if kind.Name() == name {
			return kind
		}
	}
	t.Fatalf("no art edit %s", name)

	return nil
}

// paints returns the painted pixels of every Paint command sent, and their
// gestures.
func (f *fixture) paints() ([]artplugin.Pixel, []string) {
	f.t.Helper()
	var pixels []artplugin.Pixel
	var gestures []string
	for _, command := range f.requests.Of(artplugin.PaintEdit) {
		var args artplugin.PaintArgs
		if err := command.Decode(&args); err != nil {
			f.t.Fatal(err)
		}
		pixels = append(pixels, args.Pixels...)
		if !slices.Contains(gestures, command.Command.Gesture) {
			gestures = append(gestures, command.Command.Gesture)
		}
	}

	return pixels, gestures
}

// setPixels paints the tile directly, as if drawn before the window opened.
func (f *fixture) setPixels(color art.ColorRef, pixels ...image.Point) {
	f.t.Helper()
	f.docs.View(tileID, func(document client.Document) {
		tile := document.Model.(*artplugin.TileDocument).Tile
		for _, pixel := range pixels {
			if _, err := tile.Set(pixel.X, pixel.Y, color); err != nil {
				f.t.Fatal(err)
			}
		}
	})
	f.docs.Touch(tileID)
}

func (f *fixture) pixel(col, row int) art.ColorRef {
	f.t.Helper()
	var ref art.ColorRef
	f.docs.View(tileID, func(document client.Document) {
		var err error
		if ref, err = document.Model.(*artplugin.TileDocument).Tile.At(col, row); err != nil {
			f.t.Fatal(err)
		}
	})

	return ref
}

// TestOpensTheSpriteAndItsColours opens a sprite: the window subscribes to
// its tile, every palette and the settings, names the sprite in its title,
// and fits the tile at a whole magnification.
func TestOpensTheSpriteAndItsColours(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	for _, want := range []ids.ULID{project.IndexID(), art.SettingsID(), tileID, art.DefaultPaletteID(), gloomyID} {
		if !slices.Contains(f.requests.Subscribed, want) {
			t.Fatalf("subscribed to %v, not %v", f.requests.Subscribed, want)
		}
	}
	if title := f.state.Title(f.docs); !strings.HasPrefix(title, "Sprite: Lantern  (view ") {
		t.Fatalf("title %q", title)
	}
	if !f.has("loaded") || f.state.Zoom() != 64 || f.state.Tool() != pixelview.ToolPencil || !f.has("color:clear") {
		t.Fatalf("loaded %v, zoom %d, tool %s", f.has("loaded"), f.state.Zoom(), f.state.Tool())
	}
}

// TestPencilPaintsAStrokeAsOneStep paints a drag across a row in grey 3: the
// pixels between the frames' positions are filled in, every command shares
// one gesture, and a pixel already grey 3 is not sent again. The next stroke
// has a gesture of its own.
func TestPencilPaintsAStrokeAsOneStep(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.click("swatch:gloomy / grey 3")
	if f.state.Color() != grey(3) || !f.has("color:gloomy / grey 3") {
		t.Fatalf("chosen %+v", f.state.Color())
	}
	f.drag("pixel:1,1", "pixel:4,1", "pixel:4,3")
	pixels, gestures := f.paints()
	if len(gestures) != 1 || len(pixels) != 6 {
		t.Fatalf("one stroke paints 6 pixels in one gesture: %v %v", pixels, gestures)
	}
	for _, want := range []image.Point{{1, 1}, {2, 1}, {3, 1}, {4, 1}, {4, 2}, {4, 3}} {
		if f.pixel(want.X, want.Y) != grey(3) || !f.has("pixel:"+itoa(want.X)+","+itoa(want.Y)+":gloomy / grey 3") {
			t.Fatalf("pixel %v is %+v", want, f.pixel(want.X, want.Y))
		}
	}
	before := len(f.requests.Commands)
	f.drag("pixel:2,1", "pixel:1,1")
	if len(f.requests.Commands) != before {
		t.Fatal("pixels already grey 3 are not painted again")
	}
	f.drag("pixel:0,0")
	if _, gestures := f.paints(); len(gestures) != 2 || f.pixel(0, 0) != grey(3) {
		t.Fatalf("a second stroke has its own gesture: %v", gestures)
	}
}

// TestEraserAndClearErase clears pixels with the eraser, and with the pencil
// when clear is the chosen colour.
func TestEraserAndClearErase(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.setPixels(grey(2), image.Pt(0, 0), image.Pt(1, 0), image.Pt(2, 0), image.Pt(3, 0))
	f.click("swatch:gloomy / grey 3")
	f.keys("E")
	if f.state.Tool() != pixelview.ToolEraser {
		t.Fatalf("E chooses the eraser, not %s", f.state.Tool())
	}
	f.drag("pixel:0,0", "pixel:1,0")
	if !f.pixel(0, 0).IsClear() || !f.pixel(1, 0).IsClear() || f.pixel(2, 0) != grey(2) {
		t.Fatal("the eraser clears what it is dragged over")
	}
	f.keys("B")
	f.click("swatch:clear")
	f.drag("pixel:2,0")
	if !f.pixel(2, 0).IsClear() || f.pixel(3, 0) != grey(2) {
		t.Fatal("the pencil paints clear when clear is chosen")
	}
}

// TestFillStaysInItsRegion fills the pixels of one colour joined side by
// side: a column of grey 1 bounds it, as do the tile's edges, and pixels
// joined only at a corner are left alone. Filling with the colour already
// there sends nothing.
func TestFillStaysInItsRegion(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	var wall []image.Point
	for row := range tileSize {
		wall = append(wall, image.Pt(3, row))
	}
	f.setPixels(grey(1), wall...)
	f.click("swatch:gloomy / grey 4")
	f.keys("G")
	f.click("pixel:1,1")
	f.applyAll()
	pixels, gestures := f.paints()
	if len(pixels) != 3*tileSize || len(gestures) != 1 {
		t.Fatalf("the fill paints the 24 pixels left of the wall, as one step: %d %v", len(pixels), gestures)
	}
	for _, pixel := range pixels {
		if pixel.Col >= 3 || pixel.Color != grey(4) {
			t.Fatalf("the fill crossed the wall at %+v", pixel)
		}
	}
	if f.pixel(4, 4) != (art.ColorRef{}) || f.pixel(3, 4) != grey(1) {
		t.Fatal("the wall and what lies beyond it are unchanged")
	}
	before := len(f.requests.Commands)
	f.click("pixel:0,7")
	if len(f.requests.Commands) != before {
		t.Fatal("filling with the colour already there sends nothing")
	}

	f.setPixels(grey(2), image.Pt(6, 0), image.Pt(5, 1), image.Pt(4, 2))
	f.click("swatch:gloomy / glass 1")
	f.click("pixel:7,0")
	f.applyAll()
	if f.pixel(7, 0) != glass() || f.pixel(7, 1) != glass() || f.pixel(5, 0) == glass() {
		t.Fatal("a fill passes side by side but never through a corner")
	}
}

// TestEyedropperPicksAColour picks a pixel's colour to paint with, and clear
// from a clear pixel.
func TestEyedropperPicksAColour(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.setPixels(glass(), image.Pt(5, 5))
	f.keys("I")
	f.click("pixel:5,5")
	if f.state.Color() != glass() || !f.has("color:gloomy / glass 1") || f.status() != "Painting with gloomy / glass 1" {
		t.Fatalf("picked %+v, status %q", f.state.Color(), f.status())
	}
	f.click("pixel:0,0")
	if !f.state.Color().IsClear() {
		t.Fatal("a clear pixel picks clear")
	}
	if len(f.requests.Commands) != 0 {
		t.Fatal("picking a colour changes nothing")
	}
}

// TestZoomIsAWholeNumber steps the magnification through whole numbers,
// fits it again, and keeps pixels where the tools find them.
func TestZoomIsAWholeNumber(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("Cmd+Minus")
	f.keys("Cmd+Minus")
	if f.state.Zoom() != 40 || !f.has("zoom:40") {
		t.Fatalf("zoom %d after two steps out", f.state.Zoom())
	}
	f.click("ui:zoom-in")
	if f.state.Zoom() != 48 {
		t.Fatalf("zoom %d after one step in", f.state.Zoom())
	}
	f.click("swatch:gloomy / grey 5")
	f.drag("pixel:6,6")
	if f.pixel(6, 6) != grey(5) {
		t.Fatal("the pixel under the cursor is painted at any zoom")
	}
	f.click("ui:zoom-fit")
	if f.state.Zoom() != 64 {
		t.Fatalf("Fit gives %d", f.state.Zoom())
	}
}

func itoa(value int) string {
	return string(rune('0' + value))
}

// TestUsedBySaysWhatASpriteShows lists what a sprite shows, to read and not
// to choose (increment 71). In a project not yet given its first
// definitions, that is what the record of stand-in sprites says. In one
// with definitions of its own, it is the definitions that chose the sprite,
// in their order, and the player when the game's settings did; the record
// is no longer read.
func TestUsedBySaysWhatASpriteShows(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	if !f.has("shows:") || f.state.UsedBy(f.docs)[0] != "Nothing uses this sprite yet." {
		t.Fatalf("a new sprite shows nothing: %v", f.state.UsedBy(f.docs))
	}
	f.docs.View(art.StandInsID(), func(document client.Document) {
		if _, err := document.Model.(*artplugin.StandInsDocument).Sprites.Set("pickup.small", spriteID); err != nil {
			t.Fatal(err)
		}
	})
	f.docs.Touch(art.StandInsID())
	if used := f.state.UsedBy(f.docs); !f.has("shows:pickup.small") || len(used) != 1 || used[0] != "Small pickup · a pickup" {
		t.Fatalf("with no definitions of its own, the record says what it shows: %v", used)
	}

	meadowID, brickID, otherID := frametest.ID(70), frametest.ID(71), frametest.ID(72)
	meadow, brick := definition.New(tiles.KindGround, 0x88cc66), definition.New(tiles.KindWall, 0x9b5a48)
	meadow.Definition.ID, meadow.Definition.Sprite, brick.Definition.Sprite = "grass", spriteID, spriteID
	f.docs.Put(meadowID, "Meadow", meadow)
	f.docs.Put(brickID, "Old brick", brick)
	f.docs.Put(otherID, "Road", definition.New(tiles.KindGround, 0xa8aba4))
	f.docs.Put(game.SettingsID(), game.SettingsName, &gameplugin.SettingsDocument{Settings: game.Settings{
		Columns: game.DefaultColumns, Rows: game.DefaultRows, Player: spriteID,
	}})
	f.docs.View(project.IndexID(), func(document client.Document) {
		index := document.Model.(*project.Index)
		*index = *project.NewIndex(append(index.Entries(),
			project.Entry{ID: meadowID, Name: "Meadow", Format: tiles.FormatName},
			project.Entry{ID: brickID, Name: "Old brick", Format: tiles.FormatName},
			project.Entry{ID: otherID, Name: "Road", Format: tiles.FormatName}))
	})
	f.docs.Touch(project.IndexID())
	f.frame(ui.NewInput(image.Pt(0, 0)))
	used := f.state.UsedBy(f.docs)
	if len(used) != 3 || used[0] != "The player" || used[1] != "Meadow · a ground" || used[2] != "Old brick · a wall" {
		t.Fatalf("the player and the two definitions that chose it: %v", used)
	}
	if !f.has("shows:player") || !f.has("shows:grass") || !f.has("shows:"+brickID.String()) || f.has("shows:pickup.small") {
		t.Fatal("it shows the player, the ground by its old name and the wall by its document, and not what the record said")
	}
}

// TestALongPaletteScrolls gives gloomy sixteen more ramps of sixteen shades,
// too many to fit. The swatches scroll with the wheel, between the top and
// their last row, while Edit palette… and Template stay below them; a swatch out
// of view is scrolled to and chosen.
func TestALongPaletteScrolls(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.docs.View(gloomyID, func(document client.Document) {
		shared := document.Model.(*artplugin.PaletteDocument).Palette
		for number := range 16 {
			ramp := art.Ramp{ID: longID(number * 20), Name: "r" + strconv.Itoa(number), Shades: nil}
			for shade := range 16 {
				ramp.Shades = append(ramp.Shades, art.Shade{
					ID: longID(number*20 + shade + 1), Color: art.RGB(0x0f0f0f * (shade + 1)), Opacity: 100,
				})
			}
			if err := shared.InsertRamp(len(shared.Ramps()), ramp); err != nil {
				t.Fatal(err)
			}
		}
	})
	f.docs.Touch(gloomyID)
	f.frame(ui.NewInput(image.Pt(0, 0)))
	area := f.state.PanelArea()
	up := ui.NewInput(ui.Center(area))
	up.WheelY = 1000
	f.frame(up)
	if f.state.PanelScroll() != 0 || area.Empty() {
		t.Fatalf("the swatches scroll back to the top: %d in %v", f.state.PanelScroll(), area)
	}
	last := f.at("swatch:gloomy / r15 16")
	if f.state.PanelScroll() == 0 || !last.In(area) {
		t.Fatalf("the last swatch is scrolled into view: %v in %v, scrolled %d", last, area, f.state.PanelScroll())
	}
	f.click("swatch:gloomy / r15 16")
	if !f.has("color:gloomy / r15 16") {
		t.Fatal("the last swatch is chosen")
	}
	area = f.state.PanelArea()
	for _, widget := range []string{"ui:edit-palette", "ui:template-choice"} {
		if at := f.at(widget); at.Y <= area.Max.Y {
			t.Fatalf("%s stays below the swatches: %v, area %v", widget, at, area)
		}
	}
	wheel := func(amount float64) int {
		input := ui.NewInput(ui.Center(area))
		input.WheelY = amount
		f.frame(input)

		return f.state.PanelScroll()
	}
	if top := wheel(1000); top != 0 {
		t.Fatalf("scrolling up stops at the top: %d", top)
	}
	bottom := wheel(-1000)
	if bottom <= 0 || bottom != wheel(-10) {
		t.Fatalf("scrolling down stops at the last row: %d", bottom)
	}
}

// longID is a test ID for a long palette's ramps and shades, beyond the
// fixture's.
func longID(number int) ids.ULID {
	return ids.MustParse(fmt.Sprintf("01ARZ3NDEKTSV4RRFFQ69G%04d", number))
}

// TestTheToolsFitASmallWindow lays the Pixel editor out at 800 × 555
// points, as a 1200 × 832 window is at 150%, and at 1200 × 800: the tools
// are in the left panel with Outline and Filled under them, the zoom and
// Grid are on one line beside it, and the canvas is under those, nothing
// drawn over anything else (increments 61 and 69).
func TestTheToolsFitASmallWindow(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("R")
	for _, size := range []image.Point{{800, 555}, {1200, 800}} {
		f.resize(size)
		parts := f.state.Toolbar()
		if wrong := frametest.Apart(image.Rectangle{Min: image.Point{}, Max: size}, parts...); wrong != "" {
			t.Fatal(wrong)
		}
		if parts[1].Rect.Empty() || parts[3].Rect.Min.Y != parts[6].Rect.Min.Y {
			t.Fatalf("at %v: Outline shows, and the zoom and Grid share a line: %v", size, parts)
		}
	}
}

// resize lays the window out at another size, as a frame does.
func (f *fixture) resize(size image.Point) {
	f.ctx.Size = size
	f.screen = pen.Layer(nil, image.Rectangle{Min: image.Point{}, Max: size})
	f.frame(ui.NewInput(image.Pt(0, 0)))
}
