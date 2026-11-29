package pixelview_test

import (
	"strings"
	"testing"

	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/engine/art"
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
	f.click("ui:tiles-pattern")
	f.settle()
	if !f.has("arranged:pattern:1x1") {
		t.Fatal("A pattern starts as the sprite's one tile")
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

// TestTilesPickedAtRandom adds tiles to a sprite that picks one at random
// for each cell: a clear one, taken in hand and painted on its own, and a
// copy; says how often each is picked; shuffles; and takes one away.
func TestTilesPickedAtRandom(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.click("swatch:gloomy / grey 3")
	f.drag("pixel:2,2")
	f.settle()
	f.click("ui:tiles-random")
	f.settle()
	if !f.has("arranged:random:1") || !f.has("weights:1") {
		t.Fatal("at random starts with the sprite's one tile, picked once")
	}
	f.click("ui:tile-add")
	f.settle()
	if !f.has("arranged:random:2") || !f.has("weights:1,1") || !f.has("in-hand:2") || !f.has("pixel:2,2:clear") {
		t.Fatal("+ Tile adds a clear tile, as likely as the first, and takes it in hand")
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
	f.click("ui:tile-copy")
	f.settle()
	if !f.has("arranged:random:3") || !f.has("in-hand:3") || !f.has("pixel:2,2:gloomy / grey 3") ||
		f.said(artplugin.ArrangeEdit) != "Added a copy of Tile 1 to Lantern" {
		t.Fatalf("Copy this one adds a copy of the tile in hand: %q", f.said(artplugin.ArrangeEdit))
	}
	f.click("ui:tile-remove")
	f.settle()
	if !f.has("arranged:random:2") || !f.has("weights:2,1") || len(f.requests.Of(project.DeleteEdit)) != 1 ||
		f.said(artplugin.ArrangeEdit) != "Took Tile 3 away from Lantern" {
		t.Fatalf("Remove takes the tile in hand away and deletes it: %q", f.said(artplugin.ArrangeEdit))
	}
}

// TestChangingHowTilesAreArrangedKeepsThem goes from at random to a pattern
// to one tile and back: the tiles stay, a pattern starts as one row, and
// tiles picked at random start equally likely.
func TestChangingHowTilesAreArrangedKeepsThem(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.click("ui:tiles-random")
	f.settle()
	f.click("ui:tile-add")
	f.settle()
	f.click("ui:weight-more-2")
	f.settle()
	f.click("ui:tiles-pattern")
	f.settle()
	if !f.has("arranged:pattern:2x1") || !f.has("weights:") {
		t.Fatal("tiles picked at random become a pattern of one row")
	}
	f.click("ui:tiles-one")
	f.settle()
	if !f.has("arranged:one:2") || f.said(artplugin.ArrangeEdit) != "Made Lantern show its first tile in every cell" {
		t.Fatalf("one tile keeps the other: %q", f.said(artplugin.ArrangeEdit))
	}
	f.click("card:2")
	if !f.has("in-hand:2") {
		t.Fatal("the tile kept can still be taken in hand")
	}
	f.click("ui:tiles-random")
	f.settle()
	if !f.has("arranged:random:2") || !f.has("weights:1,1") {
		t.Fatal("picked at random again, each tile is as likely as the other")
	}
	var sprite art.Sprite
	for _, sent := range f.requests.Of(artplugin.ArrangeEdit) {
		var args artplugin.ArrangeArgs
		if err := sent.Decode(&args); err != nil || len(args.Tiles) == 0 {
			t.Fatalf("an arrangement without tiles: %v", err)
		}
		sprite.Arrange = args.Arrange
	}
	if sprite.Arrange != art.ArrangeRandom {
		t.Fatalf("the last arrangement sent is %q", sprite.Arrange)
	}
}
