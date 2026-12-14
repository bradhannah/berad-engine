package pixelview_test

import (
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/client"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// said returns what the last command of a kind said.
func (f *fixture) said(edit string) string {
	f.t.Helper()
	sent := f.requests.Of(edit)
	if len(sent) == 0 {
		f.t.Fatalf("no %s was sent", edit)
	}

	return sent[len(sent)-1].Command.Says
}

// makeIt makes the fixture's sprite of one tile one of the other four, by
// Make it… and its menu (increment 89).
func (f *fixture) makeIt(arrange art.Arrangement) {
	f.t.Helper()
	f.click("ui:make-it")
	f.click("menu:make-" + string(arrange))
	f.settle()
}

// offers reports whether the strip has a button.
func (f *fixture) offers(button string) bool {
	_, found := f.state.Locate("ui:"+button, f.ctx.Docs)

	return found
}

// TestASpriteBecomesAPatternPaintedAsOnePicture makes a sprite a pattern
// and widens it (increment 70): the new tile is made first, as a copy of
// the first, and the sprite then takes it, in one gesture. A stroke across
// the two tiles paints each in its own document, still as one gesture.
// Narrowing the pattern again takes the tile away and deletes it.
func TestASpriteBecomesAPatternPaintedAsOnePicture(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.click("swatch:gloomy / grey 3")
	f.drag("pixel:1,1")
	f.settle()
	f.makeIt(art.ArrangePattern)
	if !f.has("arranged:pattern:1x1") || f.said(artplugin.ArrangeEdit) != "Made Lantern a pattern of 1 × 1 tiles" {
		t.Fatalf("a pattern starts as the sprite's one tile: %q", f.said(artplugin.ArrangeEdit))
	}
	before := len(f.requests.Commands)
	f.click("ui:across-more")
	f.settle()
	sent := f.requests.Commands[before:]
	if len(sent) != 2 || sent[0].Command.Edit != project.CreateEdit || sent[1].Command.Edit != artplugin.ArrangeEdit ||
		sent[0].Command.Gesture != sent[1].Command.Gesture || !f.has("arranged:pattern:2x1") {
		t.Fatalf("widening makes a tile, then gives it to the sprite, as one gesture: %+v", sent)
	}
	if says := f.said(artplugin.ArrangeEdit); says != "Made Lantern a pattern of 2 × 1 tiles. The new tile starts as a copy of the first." {
		t.Fatalf("said %q", says)
	}
	if !f.has("pixel:9,1:gloomy / grey 3") {
		t.Fatal("the new tile is a copy of the first, so its pixel 1,1 is at 9,1 on the sheet")
	}

	before = len(f.requests.Commands)
	f.click("swatch:gloomy / grey 5")
	f.drag("pixel:6,3", "pixel:9,3")
	f.settle()
	strokes := f.requests.Commands[before:]
	painted, gestures := map[string]bool{}, map[string]bool{}
	for _, stroke := range strokes {
		painted[stroke.Command.Document.String()], gestures[stroke.Command.Gesture] = true, true
	}
	if len(painted) != 2 || len(gestures) != 1 {
		t.Fatalf("a stroke across two tiles paints each, as one gesture: %d tiles, %d gestures", len(painted),
			len(gestures))
	}
	for _, pixel := range []string{"6,3", "7,3", "8,3", "9,3"} {
		if !f.has("pixel:" + pixel + ":gloomy / grey 5") {
			t.Fatalf("pixel %s of the sheet is painted", pixel)
		}
	}
	if !f.has("in-hand:1") {
		t.Fatal("the tile pressed on is the one in hand")
	}

	f.click("ui:down-more")
	f.settle()
	if !f.has("arranged:pattern:2x2") || !strings.Contains(f.said(artplugin.ArrangeEdit), "The 2 new tiles start as copies of the first.") {
		t.Fatalf("a row more is two tiles more: %q", f.said(artplugin.ArrangeEdit))
	}
	before = len(f.requests.Commands)
	f.click("ui:across-less")
	f.settle()
	if !f.has("arranged:pattern:1x2") || len(f.requests.Of(project.DeleteEdit)) != 2 ||
		f.said(artplugin.ArrangeEdit) != "Made Lantern a pattern of 1 × 2 tiles, taking away Tile 2, Tile 4" {
		t.Fatalf("narrowing takes a column away and deletes its tiles: %q, %d commands since",
			f.said(artplugin.ArrangeEdit), len(f.requests.Commands)-before)
	}
}

// TestTilesPickedAtRandom adds a tile to a sprite that picks one at random
// for each cell: a copy of the tile in hand, taken in hand and painted on
// its own; says how often each is picked; shuffles; and takes one away.
func TestTilesPickedAtRandom(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.click("swatch:gloomy / grey 3")
	f.drag("pixel:2,2")
	f.settle()
	f.makeIt(art.ArrangeRandom)
	if !f.has("arranged:random:1") || !f.has("weights:1") {
		t.Fatal("at random starts with the sprite's one tile, picked once")
	}
	f.click("ui:tile-add")
	f.settle()
	if !f.has("arranged:random:2") || !f.has("weights:1,1") || !f.has("in-hand:2") || !f.has("pixel:2,2:gloomy / grey 3") ||
		f.said(artplugin.ArrangeEdit) != "Added a copy of Tile 1 to Lantern" {
		t.Fatalf("+ Tile adds a copy of the tile in hand, as likely as the first, and takes it in hand: %q",
			f.said(artplugin.ArrangeEdit))
	}
	f.drag("pixel:4,4")
	f.settle()
	f.click("card:1")
	if !f.has("in-hand:1") || !f.has("pixel:2,2:gloomy / grey 3") || !f.has("pixel:4,4:clear") {
		t.Fatal("a card pressed takes its tile in hand, and the first tile was not painted on")
	}
	f.click("ui:weight-more-1")
	f.settle()
	if !f.has("weights:2,1") || f.said(artplugin.ArrangeEdit) != "Tile 1 of Lantern is now picked 2 times in 3" {
		t.Fatalf("the first tile is picked twice as often: %q", f.said(artplugin.ArrangeEdit))
	}
	f.click("ui:tiles-shuffle")
	f.settle()
	if says := f.said(artplugin.ArrangeEdit); says != "Shuffled Lantern: arrangement 1. Every map that uses it changes together." {
		t.Fatalf("said %q", says)
	}
	f.click("card:2")
	f.click("ui:tile-add")
	f.settle()
	if !f.has("arranged:random:3") || !f.has("in-hand:3") || !f.has("pixel:4,4:gloomy / grey 3") ||
		f.said(artplugin.ArrangeEdit) != "Added a copy of Tile 2 to Lantern" {
		t.Fatalf("+ Tile copies whichever tile is in hand: %q", f.said(artplugin.ArrangeEdit))
	}
	f.click("ui:tile-remove")
	f.settle()
	if !f.has("arranged:random:2") || !f.has("weights:2,1") || len(f.requests.Of(project.DeleteEdit)) != 1 ||
		f.said(artplugin.ArrangeEdit) != "Took Tile 3 away from Lantern" {
		t.Fatalf("Remove takes the tile in hand away and deletes it: %q", f.said(artplugin.ArrangeEdit))
	}
	if f.offers("tile-copy") {
		t.Fatal("Copy this one is gone: + Tile copies the tile in hand")
	}
}

// TestAnArrangementStays: how a sprite's tiles are arranged is chosen when
// it is made and then stays (increment 89). Only a sprite of one tile has
// Make it…, which lists the other four; once it is a pattern, tiles picked
// at random, a wall's pieces or a ground's, the strip has no way to make
// it anything else, and the row of five choices is gone.
func TestAnArrangementStays(t *testing.T) {
	t.Parallel()
	one := newFixture(t)
	if !one.offers("make-it") || !one.has("arranged:one:1") {
		t.Fatal("a sprite of one tile has Make it…")
	}
	one.click("ui:make-it")
	for _, arrange := range []art.Arrangement{
		art.ArrangePattern, art.ArrangeRandom, art.ArrangePieces, art.ArrangeGroundPieces,
	} {
		if _, listed := one.state.Locate("menu:make-"+string(arrange), one.ctx.Docs); !listed {
			t.Fatalf("Make it… lists %q", arrange)
		}
	}
	if _, listed := one.state.Locate("menu:make-", one.ctx.Docs); listed {
		t.Fatal("Make it… does not list One tile")
	}
	one.keys("Escape")
	if !one.has("arranged:one:1") || len(one.requests.Of(artplugin.ArrangeEdit)) != 0 {
		t.Fatal("Escape closes the menu and changes nothing")
	}
	for arrange, state := range map[art.Arrangement]string{
		art.ArrangePattern: "arranged:pattern:1x1", art.ArrangeRandom: "arranged:random:1",
		art.ArrangePieces: "arranged:pieces:4", art.ArrangeGroundPieces: "arranged:ground-pieces:5",
	} {
		f := newFixture(t)
		f.makeIt(arrange)
		if !f.has(state) {
			t.Fatalf("made %q: not %s", arrange, state)
		}
		for _, button := range []string{
			"make-it", "make-ground", "tiles-one", "tiles-pattern", "tiles-random", "tiles-pieces", "tiles-ground",
		} {
			if f.offers(button) {
				t.Fatalf("a sprite made %q still has %s", arrange, button)
			}
		}
	}
}

// TestASpriteOfOneTileCarryingOthers opens a sprite of one tile that
// carries two others, as one set back to one tile before its arrangement
// stayed does (increment 89): the strip lists all three, says which no
// cell shows, and offers Take the others away, which deletes them in one
// step. Made a pattern instead, it keeps them as the pattern's one row.
func TestASpriteOfOneTileCarryingOthers(t *testing.T) {
	t.Parallel()
	carrying := func() *fixture {
		f := newFixture(t)
		f.makeIt(art.ArrangeRandom)
		f.click("ui:tile-add")
		f.settle()
		f.click("ui:tile-add")
		f.settle()
		tiles := f.requests.Of(artplugin.ArrangeEdit)
		var last artplugin.ArrangeArgs
		if err := tiles[len(tiles)-1].Decode(&last); err != nil || len(last.Tiles) != 3 {
			t.Fatalf("three tiles to carry: %+v, %v", last, err)
		}
		f.docs.Put(spriteID, "Lantern", &artplugin.SpriteDocument{Sprite: art.Sprite{Tile: last.Tiles[0], More: last.Tiles[1:]}})
		f.settle()

		return f
	}
	f := carrying()
	if !f.has("arranged:one:3") || !f.offers("tiles-take-away") || !f.offers("make-it") ||
		f.state.Carried(f.ctx.Docs) != "It also carries Tile 2, Tile 3, which no cell of a map shows." {
		t.Fatalf("a sprite of one tile carrying two others says so: %q", f.state.Carried(f.ctx.Docs))
	}
	f.click("card:3")
	if !f.has("in-hand:3") {
		t.Fatal("a tile it carries can still be taken in hand")
	}
	deleted := len(f.requests.Of(project.DeleteEdit))
	f.click("ui:tiles-take-away")
	f.settle()
	if got := f.said(artplugin.ArrangeEdit); !f.has("arranged:one:1") || !f.has("in-hand:1") ||
		len(f.requests.Of(project.DeleteEdit)) != deleted+2 || f.offers("tiles-take-away") ||
		got != "Took Tile 2, Tile 3 away from Lantern, which no cell showed" {
		t.Fatalf("Take the others away deletes the two and leaves one tile: %q", got)
	}

	kept := carrying()
	kept.makeIt(art.ArrangePattern)
	if !kept.has("arranged:pattern:3x1") {
		t.Fatal("made a pattern, the tiles it carried are the pattern's one row")
	}
	refused := carrying()
	before := len(refused.requests.Commands)
	refused.makeIt(art.ArrangePieces)
	if got := refused.status(); len(refused.requests.Commands) != before ||
		got != "Refused: A wall's pieces start from one tile, the piece that joins nothing: take the others away first" {
		t.Fatalf("a sprite carrying others cannot become a wall's pieces: %q", got)
	}
}

// changing is the window's documents with its sprite changing part-way
// through a frame, as an edit arriving does: the first views of the sprite
// show it as it is, and every one after shows it as it will be.
type changing struct {
	frame.Docs

	sprite ids.ULID
	left   int
	after  *artplugin.SpriteDocument
}

// View shows a document, the sprite as it will be once its views as it is
// are used up.
func (c *changing) View(document ids.ULID, show func(client.Document)) bool {
	if document != c.sprite {
		return c.Docs.View(document, show)
	}
	if c.left > 0 {
		c.left--

		return c.Docs.View(document, show)
	}

	return c.Docs.View(document, func(held client.Document) {
		held.Model = c.after
		show(held)
	})
}

// TestTheSpriteChangesWhileItIsDrawn draws a sprite whose tiles are picked
// at random while it becomes a sprite of one tile again, as undo makes it,
// the change arriving after each view of it in turn: the strip is drawn
// for the sprite it was laid out for, whichever it was. Its author found
// the Pixel editor's tab closed by this, the cards of tiles picked at
// random drawn for a sprite that no longer had their numbers.
func TestTheSpriteChangesWhileItIsDrawn(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.makeIt(art.ArrangeRandom)
	if !f.has("arranged:random:1") {
		t.Fatal("the sprite's tile is picked at random")
	}
	one := &artplugin.SpriteDocument{Sprite: art.OneTile(tileID, ids.ULID{})}
	for views := range 40 {
		during := &changing{Docs: f.ctx.Docs, sprite: spriteID, left: views, after: one}
		f.state.Draw(ebiten.NewImage(1200, 800), during)
	}
	// And the other way: one tile becoming tiles picked at random, while
	// Make it… is pressed.
	random := &artplugin.SpriteDocument{Sprite: art.Sprite{Tile: tileID, Arrange: art.ArrangeRandom, Weights: []int{1}}}
	for views := range 40 {
		f := newFixture(t)
		during := &changing{Docs: f.ctx.Docs, sprite: spriteID, left: views, after: random}
		f.state.Draw(ebiten.NewImage(1200, 800), during)
		input := ui.NewInput(f.at("ui:make-it"))
		input.Pressed, input.Down = true, true
		ctx := *f.ctx
		ctx.Docs = &changing{Docs: f.ctx.Docs, sprite: spriteID, left: views, after: random}
		f.state.Update(&input, &ctx)
	}
}
