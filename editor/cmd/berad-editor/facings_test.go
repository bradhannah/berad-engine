package main_test

import (
	"image/color"
	"path/filepath"
	"testing"

	"github.com/bradhannah/berad-engine/engine/art"
)

// TestACharactersFacingsInAWindow gives the sample's player the four ways
// it faces, in real windows (increment 85). Hero, the sprite that shows the
// player, is opened in the Pixel editor and set to Facings: its tile
// becomes Facing south, with the other three empty beside it. A blue mark
// is painted on the figure's left, so that a flip can be told. The tile in
// hand is copied with Cmd+C; Facing east is pressed, Cmd+V pastes the copy
// over it and H flips it left to right, so the mark is on its right;
// Facing west takes the copy as it is; and Facing north takes it from the
// Paste button and is flipped top to bottom with its own button. A
// launched game then shows the player facing south, and turns it east,
// north, west and south again as the arrow keys are held, each showing the
// tile drawn for it. The saved sprite holds the four.
func TestACharactersFacingsInAWindow(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	stripShot, eastShot := shotPath(t, "facings-pixel-editor.png"), shotPath(t, "facings-play-east.png")
	blueAt := func(pixel string) step { return must("state:pixel:"+pixel+":Default / blue 6", 300) }
	browserScript := script(
		must("row:Sample zone", 600), wait(5), click("row:Hero"), wait(30), click("ui:open"),
		expect("state:tabs:2", 600), must("state:tabs:1", 7200), wait(30),
		keys("Cmd+R"), must("state:tabs:2", 1800), quitWhenAlone(),
	)
	spriteScript := script(
		must("state:loaded", 600), wait(5), must("state:shows:player", 1800), must("state:arranged:one:1", 60),
		click("ui:tiles-facings"), must("state:arranged:facings:4", 1200), must("state:facings:1", 120),
		must("state:in-hand:1", 60),
		click("swatch:Default / blue 6"), keys("R"), must("state:tool:rectangle", 60), keys("F"),
		must("state:filled:rectangle", 60), drag("pixel:5,10", "pixel:6,11"), blueAt("6,11"),
		keys("Cmd+C"), wait(10),
		click("card:4"), must("state:in-hand:4", 60), keys("Cmd+V"), blueAt("5,10"), must("state:facings:2", 120),
		keys("H"), blueAt("18,10"),
		click("card:2"), must("state:in-hand:2", 60), keys("Cmd+V"), blueAt("5,10"), must("state:facings:3", 120),
		click("card:3"), must("state:in-hand:3", 60), click("ui:tile-paste"), blueAt("5,10"),
		click("ui:flip-vertical"), blueAt("5,13"), must("state:facings:4", 120),
		click("card:4"), wait(20), shoot(stripShot), wait(120), quit(),
	)
	playScript := script(
		must("state:playing", 1800), mustInFront("state:sprite:player", 300), must("state:faces:south:1", 120),
		hold("Right", 1), mustInFront("state:faces:east:4", 120), wait(30), shoot(eastShot),
		hold("Up", 1), mustInFront("state:faces:north:3", 120),
		hold("Left", 1), mustInFront("state:faces:west:2", 120),
		hold("Down", 1), mustInFront("state:faces:south:1", 120), quit(),
	)
	runEditor(t, binary, project, scripts{
		"browser": {browserScript}, "sprite": {spriteScript}, "play": {playScript},
	})
	noCrashes(t, project)

	saved, err := art.DecodeSprite(readEnvelope(t, project, "sprites/hero--*.json").Data)
	if err != nil || saved.Arrange != art.ArrangeFacings || len(saved.Tiles()) != art.FacingCount {
		t.Fatalf("the saved sprite holds the four facings: %+v %v", saved, err)
	}
	blue := color.RGBA{R: 0x21, G: 0x46, B: 0xAD, A: 0xff}
	if blues := countColor(t, eastShot, blue, 2); blues == 0 {
		t.Fatal("the game shows the player's mark while it faces east")
	}
	t.Logf("screenshots: %s %s", stripShot, eastShot)
}
