package main_test

import (
	"path/filepath"
	"testing"

	"github.com/bradhannah/berad-engine/engine/art"
)

// TestASpriteIsArrangedWhenItIsMade makes two sprites in a real window
// (increment 89). New ▾ asks how the first's tiles are arranged, and it is
// made picked at random: the Pixel editor's strip says so with no row of
// choices, + Tile adds a copy of the tile in hand, and Shuffle stands
// beside the field. The second, from the Sprites' [+], is one tile: Make
// it… lists the other four, a wall's pieces makes its tile Alone with
// three more to draw, undo takes that back in one step and redo makes it
// again. Both are saved as they were arranged.
func TestASpriteIsArrangedWhenItIsMade(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	newShot, randomShot := shotPath(t, "arranged-new.png"), shotPath(t, "arranged-random.png")
	oneShot, makeShot, wallShot := shotPath(t, "arranged-one.png"), shotPath(t, "arranged-make-it.png"),
		shotPath(t, "arranged-wall.png")
	browserScript := script(
		must("row:Sample zone", 600), wait(5), click("ui:new"), must("menu:new-sprite", 60), click("menu:new-sprite"),
		must("menu:new-sprite:random", 60), wait(10), shoot(newShot), click("menu:new-sprite:random"),
		must("row:Sprite 1", 300), wait(30), click("ui:open"), must("state:tabs:2", 600), must("state:tabs:1", 3600),
		wait(10), click("ui:new-sprite"), must("menu:new-sprite:one", 60), click("menu:new-sprite:one"),
		must("row:Sprite 2", 300), wait(30), click("ui:open"), must("state:tabs:2", 600), quitWhenAlone(),
	)
	randomScript := script(
		must("state:loaded", 600), wait(5), must("state:arranged:random:1", 300),
		click("swatch:Default / red 6"), keys("G"), click("pixel:0,0"), must("state:pixel:23,23:Default / red 6", 120),
		click("ui:tile-add"), must("state:arranged:random:2", 600), must("state:in-hand:2", 120),
		must("state:pixel:5,5:Default / red 6", 120),
		click("swatch:Default / green 6"), click("pixel:0,0"), must("state:pixel:23,23:Default / green 6", 120),
		click("card:1"), must("state:in-hand:1", 60), must("state:pixel:5,5:Default / red 6", 120),
		click("ui:weight-more-1"), must("state:weights:2,1", 300), click("ui:tiles-shuffle"), wait(30),
		shoot(randomShot), quit(),
	)
	oneScript := script(
		must("state:loaded", 600), wait(5), must("state:arranged:one:1", 300), wait(10), shoot(oneShot),
		click("ui:make-it"), must("menu:make-pattern", 60), must("menu:make-random", 60), must("menu:make-pieces", 60),
		must("menu:make-ground-pieces", 60), wait(10), shoot(makeShot), click("menu:make-pieces"),
		must("state:arranged:pieces:4", 1200), wait(30), shoot(wallShot),
		keys("Cmd+Z"), must("state:arranged:one:1", 600), wait(10), keys("Cmd+Shift+Z"),
		must("state:arranged:pieces:4", 600), wait(10), quit(),
	)
	runEditor(t, binary, project, scripts{"browser": {browserScript}, "sprite": {randomScript, oneScript}})
	noCrashes(t, project)

	random, err := art.DecodeSprite(readEnvelope(t, project, "sprites/sprite-1--*.json").Data)
	if err != nil || random.Arrange != art.ArrangeRandom || len(random.More) != 1 || random.Shuffle != 1 ||
		len(random.Weights) != 2 || random.Weights[0] != 2 {
		t.Fatalf("the first sprite is saved picked at random, two tiles, shuffled once: %+v, %v", random, err)
	}
	wall, err := art.DecodeSprite(readEnvelope(t, project, "sprites/sprite-2--*.json").Data)
	if err != nil || wall.Arrange != art.ArrangePieces || len(wall.More) != 3 {
		t.Fatalf("the second sprite is saved a wall's pieces of four tiles: %+v, %v", wall, err)
	}
}

// TestTheStripsFirstLineFitsASmallWindow opens a pattern and tiles picked
// at random in a small window with text at 150% (increment 89): what the
// sprite is, its controls, its cards and its field are inside the window
// and can be pressed, and a pattern made from New ▾ starts as one tile.
func TestTheStripsFirstLineFitsASmallWindow(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	patternShot, randomShot := shotPath(t, "small-arranged-pattern.png"), shotPath(t, "small-arranged-random.png")
	makeShot := shotPath(t, "small-arranged-make-it.png")
	browserScript := script(
		must("row:Sample zone", 600), wait(5), click("ui:new"), must("menu:new-sprite", 60), click("menu:new-sprite"),
		must("menu:new-sprite:pattern", 60), click("menu:new-sprite:pattern"),
		must("row:Sprite 1", 300), wait(30), click("ui:open"), must("state:tabs:2", 600), must("state:tabs:1", 3600),
		wait(10), click("ui:new"), must("menu:new-sprite", 60), click("menu:new-sprite"),
		must("menu:new-sprite:one", 60), click("menu:new-sprite:one"),
		must("row:Sprite 2", 300), wait(30), click("ui:open"), must("state:tabs:2", 600), quitWhenAlone(),
	)
	patternScript := script(
		must("state:loaded", 600), wait(5), must("state:arranged:pattern:1x1", 300),
		click("swatch:Default / red 6"), keys("G"), click("pixel:0,0"),
		click("ui:across-more"), must("state:arranged:pattern:2x1", 600), click("ui:down-more"),
		must("state:arranged:pattern:2x2", 600), wait(30), shoot(patternShot), quit(),
	)
	randomScript := script(
		must("state:loaded", 600), wait(5), must("state:arranged:one:1", 300),
		click("ui:make-it"), must("menu:make-random", 60), wait(10), shoot(makeShot), click("menu:make-random"),
		must("state:arranged:random:1", 600),
		click("ui:tile-add"), must("state:arranged:random:2", 600), click("ui:tile-add"),
		must("state:arranged:random:3", 600), click("ui:tile-add"), must("state:arranged:random:4", 600),
		click("card:2"), must("state:in-hand:2", 60), click("ui:weight-more-2"), must("state:weights:1,2,1,1", 300),
		click("ui:tiles-shuffle"), wait(30), shoot(randomShot),
		click("ui:tile-remove"), must("state:arranged:random:3", 600), wait(10), quit(),
	)
	runEditorWith(t, binary, project, scripts{"browser": {browserScript}, "sprite": {patternScript, randomScript}},
		smallWindow()...)
	noCrashes(t, project)
}
