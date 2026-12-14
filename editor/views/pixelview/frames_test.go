package pixelview_test

import (
	"image"
	"strconv"
	"testing"

	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/ui/pen"
	"github.com/bradhannah/berad-engine/engine/art"
)

// spriteNow reads the fixture's sprite as its document holds it.
func (f *fixture) spriteNow() art.Sprite {
	f.t.Helper()
	sent := f.requests.Of(artplugin.ArrangeEdit)
	if len(sent) == 0 {
		f.t.Fatal("the sprite was never arranged")
	}
	var last artplugin.ArrangeArgs
	if err := sent[len(sent)-1].Decode(&last); err != nil {
		f.t.Fatal(err)
	}

	return art.Sprite{
		Tile: last.Tiles[0], More: last.Tiles[1:], Arrange: last.Arrange, Across: last.Across, Weights: last.Weights,
		Shuffle: last.Shuffle, Pieces: last.Pieces, Moves: last.Moves, Apart: last.Apart,
	}
}

// idle runs frames with nothing pressed.
func (f *fixture) idle(frames int) {
	for range frames {
		f.frame(ui.NewInput(image.Pt(0, 0)))
	}
}

// TestATileGetsFramesOfItsOwn gives a sprite's one tile a second frame
// (increment 90): a copy of the frame in hand, made first and then given
// to the sprite as one gesture, put after it and taken in hand. Each frame
// is painted on its own; a card takes its frame in hand; and a frame's
// length is changed in steps. Removing the first frame makes the second
// the tile itself.
func TestATileGetsFramesOfItsOwn(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.click("swatch:gloomy / grey 3")
	f.drag("pixel:1,1")
	f.settle()
	if !f.has("frames:1") || !f.has("frame:1") || !f.has("drawings:1") || !f.offers("frame-add") {
		t.Fatal("a tile starts with one frame, and + Frame")
	}
	for _, button := range []string{"frame-remove", "frames-play", "frame-every", "time-together", "frame-before"} {
		if f.offers(button) {
			t.Fatalf("a sprite of one tile and one frame has no %s", button)
		}
	}
	before := len(f.requests.Commands)
	f.click("ui:frame-add")
	f.settle()
	sent := f.requests.Commands[before:]
	if len(sent) != 2 || sent[0].Command.Edit != project.CreateEdit || sent[1].Command.Edit != artplugin.ArrangeEdit ||
		sent[0].Command.Gesture != sent[1].Command.Gesture {
		t.Fatalf("+ Frame makes a drawing, then gives it to the sprite, as one gesture: %+v", sent)
	}
	var made project.DocumentArgs
	if err := sent[0].Decode(&made); err != nil || made.Name != "Frame 2" {
		t.Fatalf("the new drawing is named Frame 2: %q, %v", made.Name, err)
	}
	if !f.has("frames:2") || !f.has("frame:2") || !f.has("drawings:2") || !f.has("lengths:15,15") ||
		!f.has("pixel:1,1:gloomy / grey 3") || f.said(artplugin.ArrangeEdit) != "Added frame 2 to Lantern, a copy of frame 1" {
		t.Fatalf("the new frame is a copy of the first, after it and in hand: %q", f.said(artplugin.ArrangeEdit))
	}
	for _, button := range []string{"frame-remove", "frames-play", "time-together", "time-apart", "frame-before"} {
		if !f.offers(button) {
			t.Fatalf("a tile of two frames has %s", button)
		}
	}
	f.drag("pixel:3,3")
	f.settle()
	f.click("frame:1")
	if !f.has("frame:1") || !f.has("pixel:3,3:clear") || !f.has("pixel:1,1:gloomy / grey 3") {
		t.Fatal("a card takes its frame in hand, and the first frame was not painted on")
	}
	f.click("ui:frame-more-1")
	f.settle()
	if !f.has("lengths:18,15") ||
		f.said(artplugin.ArrangeEdit) != "Frame 1 of Lantern now shows for 0.30 s: a turn of 0.55 s" {
		t.Fatalf("a frame shows for a twentieth of a second longer: %q", f.said(artplugin.ArrangeEdit))
	}
	f.click("ui:frame-less-2")
	f.settle()
	if !f.has("lengths:18,12") || !f.has("frame:1") {
		t.Fatal("the second frame shows for less, and the first stays in hand")
	}
	before = len(f.requests.Of(project.DeleteEdit))
	f.click("ui:frame-remove")
	f.settle()
	sprite := f.spriteNow()
	if !f.has("frames:1") || !f.has("drawings:1") || len(f.requests.Of(project.DeleteEdit)) != before+1 ||
		f.said(artplugin.ArrangeEdit) != "Took frame 1 away from Lantern" || sprite.Moving() || sprite.Tile != made.ID &&
		sprite.Tile == tileID {
		t.Fatalf("Remove takes the frame in hand away and deletes it: %q, %+v", f.said(artplugin.ArrangeEdit), sprite)
	}
	if !f.has("pixel:3,3:gloomy / grey 3") || sprite.Tile == tileID {
		t.Fatal("with the first frame gone, the second is the tile itself")
	}
}

// TestAFramesLengthStepsToTenSeconds makes a frame show for longer, a
// twentieth of a second at a time up to a second and a quarter of a second
// at a time beyond it.
func TestAFramesLengthStepsToTenSeconds(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.click("ui:frame-add")
	f.settle()
	for range 15 {
		f.click("ui:frame-more-1")
		f.settle()
	}
	if !f.has("lengths:60,15") {
		t.Fatal("fifteen steps of a twentieth of a second from a quarter reach a second")
	}
	f.click("ui:frame-more-1")
	f.settle()
	if !f.has("lengths:75,15") {
		t.Fatal("beyond a second a step is a quarter of a second")
	}
	f.click("ui:frame-less-1")
	f.settle()
	f.click("ui:frame-less-1")
	f.settle()
	if !f.has("lengths:57,15") {
		t.Fatal("back under a second a step is a twentieth again")
	}
}

// TestPlayTurnsTheFrames plays a tile's frames on the canvas at their real
// lengths; a press on the canvas stops them and paints nothing.
func TestPlayTurnsTheFrames(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.click("ui:frame-add")
	f.settle()
	f.click("swatch:gloomy / grey 3")
	f.click("ui:frames-play")
	if !f.has("playing") || !f.has("frame:2") {
		t.Fatal("Play plays, and the frame in hand stays in hand")
	}
	turned := 0
	for ; turned < 40 && !f.has("showing:2"); turned++ {
		f.idle(1)
	}
	for ; turned < 40 && !f.has("showing:1"); turned++ {
		f.idle(1)
	}
	if turned < 15 || turned > 32 {
		t.Fatalf("two frames of a quarter second turn in half a second: %d frames", turned)
	}
	paints := len(f.requests.Of(artplugin.PaintEdit))
	f.drag("pixel:5,5")
	f.settle()
	if !f.has("still") || !f.has("showing:2") || len(f.requests.Of(artplugin.PaintEdit)) != paints {
		t.Fatal("a press on the canvas stops the frames and paints nothing")
	}
	f.drag("pixel:5,5")
	f.settle()
	if !f.has("pixel:5,5:gloomy / grey 3") {
		t.Fatal("once still, the canvas is painted on again")
	}
}

// TestEveryTileOfAPatternGetsAFrame adds a frame to every tile of a
// pattern at once, takes a tile in hand from the pattern's small copy, has
// the cells of a map keep their own time, and narrows the pattern, which
// takes a tile away with its frames.
func TestEveryTileOfAPatternGetsAFrame(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.makeIt(art.ArrangePattern)
	f.click("ui:across-more")
	f.settle()
	if !f.offers("frame-every") || !f.has("drawings:2") {
		t.Fatal("a pattern of two tiles has + Frame in every tile")
	}
	before := len(f.requests.Commands)
	f.click("ui:frame-every")
	f.settle()
	sent := f.requests.Commands[before:]
	if len(sent) != 3 || sent[2].Command.Edit != artplugin.ArrangeEdit || sent[0].Command.Gesture != sent[2].Command.Gesture ||
		!f.has("drawings:4") || !f.has("frames:2") || !f.has("frame:2") ||
		f.said(artplugin.ArrangeEdit) != "Added a frame to each of the 2 tiles of Lantern, a copy of the frame each had in hand" {
		t.Fatalf("each tile gets a frame, as one gesture: %q, %d commands", f.said(artplugin.ArrangeEdit), len(sent))
	}
	f.click("pick:2")
	if !f.has("in-hand:2") || !f.has("frames:2") || !f.has("frame:2") {
		t.Fatal("the small copy takes a tile in hand, which has its second frame in hand too")
	}
	paints := len(f.requests.Of(artplugin.PaintEdit))
	if len(f.requests.Of(artplugin.PaintEdit)) != paints {
		t.Fatal("taking a tile in hand from the small copy paints nothing")
	}
	if !f.has("keeps:together") {
		t.Fatal("cells keep time together until told otherwise")
	}
	f.click("ui:time-apart")
	f.settle()
	if !f.has("keeps:apart") ||
		f.said(artplugin.ArrangeEdit) != "The cells of a map that show Lantern now each keep their own time" {
		t.Fatalf("cells each keep their own time: %q", f.said(artplugin.ArrangeEdit))
	}
	deleted := len(f.requests.Of(project.DeleteEdit))
	f.click("ui:across-less")
	f.settle()
	if !f.has("arranged:pattern:1x1") || !f.has("drawings:2") || len(f.requests.Of(project.DeleteEdit)) != deleted+2 ||
		!f.has("keeps:apart") {
		t.Fatal("a tile taken away goes with its frames, and the rest keep theirs")
	}
}

// TestATileIsCopiedWithItsFrames adds a tile to those picked at random: a
// copy of the tile in hand with every one of its frames; Remove takes it
// away with them.
func TestATileIsCopiedWithItsFrames(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.makeIt(art.ArrangeRandom)
	f.click("ui:frame-add")
	f.settle()
	f.click("ui:frame-more-2")
	f.settle()
	f.click("ui:tile-add")
	f.settle()
	if !f.has("arranged:random:2") || !f.has("drawings:4") || !f.has("in-hand:2") || !f.has("lengths:15,18") ||
		f.said(artplugin.ArrangeEdit) != "Added a copy of Tile 1 to Lantern, with its 2 frames" {
		t.Fatalf("+ Tile copies the tile in hand with its frames: %q", f.said(artplugin.ArrangeEdit))
	}
	deleted := len(f.requests.Of(project.DeleteEdit))
	f.click("ui:tile-remove")
	f.settle()
	if !f.has("arranged:random:1") || !f.has("drawings:2") || len(f.requests.Of(project.DeleteEdit)) != deleted+2 {
		t.Fatal("Remove takes the tile in hand away with its frames")
	}
}

// TestAPieceHasFramesOfItsOwn gives a wall's piece a frame, and every
// piece one at once; a piece put together from the others has no frames
// of its own.
func TestAPieceHasFramesOfItsOwn(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.makeIt(art.ArrangePieces)
	if !f.has("drawings:4") || !f.offers("frame-add") || !f.offers("frame-every") {
		t.Fatal("a wall's piece with a tile of its own has + Frame, and + Frame in every piece")
	}
	f.click("ui:frame-add")
	f.settle()
	if !f.has("drawings:5") || !f.has("frames:2") || f.said(artplugin.ArrangeEdit) != "Added frame 2 to Alone of Lantern, a copy of frame 1" {
		t.Fatalf("the piece in hand gets a frame: %q", f.said(artplugin.ArrangeEdit))
	}
	f.click("ui:frame-every")
	f.settle()
	if !f.has("drawings:9") || !f.has("frames:3") ||
		f.said(artplugin.ArrangeEdit) != "Added a frame to each of the 4 pieces of Lantern, a copy of the frame each had in hand" {
		t.Fatalf("every piece gets a frame: %q", f.said(artplugin.ArrangeEdit))
	}
	f.click("piece:6")
	f.settle()
	if !f.has("piece:6=together") || f.offers("frame-add") || f.offers("frame-remove") || !f.offers("frames-play") ||
		!f.offers("time-together") {
		t.Fatal("a piece put together has no frames of its own, but the sprite still plays and says how cells keep time")
	}
	f.click("piece:0")
	f.settle()
	f.click("frame:1")
	f.click("ui:frame-remove")
	f.settle()
	f.click("ui:frame-remove")
	f.settle()
	if !f.has("frames:1") || !f.has("drawings:7") || f.offers("frame-remove") || !f.offers("frames-play") {
		t.Fatal("a piece back to one frame keeps its card and Play while other pieces move")
	}
	if _, card := f.state.Locate("frame:1", f.ctx.Docs); !card || f.offers("frame-more-1") {
		t.Fatal("a tile's one frame has a card and no length")
	}
}

// TestASpriteHoldsNoMoreThanItsMost refuses a frame once the sprite holds
// as many drawings as it can.
func TestASpriteHoldsNoMoreThanItsMost(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	for range art.MaxTiles - 1 {
		f.click("ui:frame-add")
		f.settle()
	}
	if !f.has("drawings:64") {
		t.Fatal("a sprite holds sixty-four drawings")
	}
	before := len(f.requests.Commands)
	f.click("ui:frame-add")
	f.settle()
	if len(f.requests.Commands) != before || !f.has("drawings:64") {
		t.Fatal("+ Frame is not offered beyond them")
	}
}

// shrink makes the fixture's window that size.
func (f *fixture) shrink(size image.Point) {
	f.ctx.Size = size
	f.screen = pen.Layer(nil, image.Rectangle{Min: image.Pt(0, 0), Max: size})
	f.idle(2)
}

// scrolled is how far the strip is scrolled.
func (f *fixture) scrolled() int {
	f.t.Helper()
	for far := range 2000 {
		if f.has("strip:scrolled:" + strconv.Itoa(far)) {
			return far
		}
	}
	f.t.Fatal("the strip does not say how far it is scrolled")

	return 0
}

// TestAStripTooHighScrolls shows a pattern whose tiles have frames in a
// window too small for the strip (increment 90): the strip takes no more
// than leaves the canvas room, and scrolls. A button scrolled out of sight
// is scrolled to and pressed; the canvas is painted on; and a press on the
// canvas where a button of the strip is scrolled to does nothing to the
// sprite.
func TestAStripTooHighScrolls(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.makeIt(art.ArrangePattern)
	f.click("ui:across-more")
	f.settle()
	if !f.has("strip:whole") || !f.has("strip:scrolled:0") {
		t.Fatal("in a window with room, all of the strip shows")
	}
	f.shrink(image.Pt(900, 520))
	f.click("ui:frame-every")
	f.settle()
	if !f.has("frames:2") || !f.has("strip:scrolls") || !f.has("strip:scrolled:0") {
		t.Fatal("a strip higher than the room it may take scrolls, from its top")
	}
	f.click("swatch:gloomy / grey 3")
	f.drag("pixel:1,1")
	f.settle()
	if !f.has("pixel:1,1:gloomy / grey 3") {
		t.Fatal("the canvas over a strip that scrolls is painted on")
	}
	top := f.at("ui:across-more")
	f.click("ui:time-apart")
	f.settle()
	far := f.scrolled()
	if !f.has("keeps:apart") || far == 0 {
		t.Fatalf("a button scrolled out of sight is scrolled to and pressed: scrolled %d", far)
	}
	// The pattern's + is now scrolled up, to where the canvas is.
	before := len(f.requests.Commands)
	hidden := ui.NewInput(image.Pt(top.X, top.Y-far))
	hidden.Pressed, hidden.Down = true, true
	f.frame(hidden)
	f.settle()
	for _, sent := range f.requests.Commands[before:] {
		if sent.Command.Edit == artplugin.ArrangeEdit {
			t.Fatal("a button scrolled out of the strip was pressed through the canvas")
		}
	}
	if !f.has("arranged:pattern:2x1") {
		t.Fatal("the pattern is as wide as it was")
	}
	wheel := ui.NewInput(f.at("ui:time-apart"))
	wheel.WheelY = 100
	f.frame(wheel)
	if !f.has("strip:scrolled:0") {
		t.Fatalf("the wheel over the strip scrolls it back to its top: scrolled %d", f.scrolled())
	}
	f.shrink(image.Pt(1200, 800))
	if !f.has("strip:whole") {
		t.Fatal("in a window with room again, all of the strip shows")
	}
}
