package main_test

import (
	"image/color"
	"path/filepath"
	"testing"

	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/game"
)

// TestAFigureInAWindow ties a character's sprites together with a figure,
// in real windows (increments 86 and 87). New ▾ makes a figure, which
// opens in a tab of its own with every slot empty. New sprite here makes a
// sprite for standing and facing south and opens it in the Pixel editor,
// where a blue mark is painted on its left, so that a flip can be told,
// and the tile is copied with Cmd+C. Back on the figure, the slot now
// shows its own sprite, and New sprite here for standing and facing east
// opens a second sprite, where Cmd+V pastes the copy and H flips it, so
// the mark is on its right. Under that sprite's canvas is its figure's
// board: a click on the empty slot for walking north offers New sprite
// here, which makes that sprite and opens it, and a click on the slot for
// standing south goes back to the first sprite, in a tab of its own. The
// figure then shows the east sprite for east, standing and walking, and
// the same one turned over for west, which was never drawn; north, whose
// new sprite has nothing drawn on it, shows standing south. The arrow keys
// walk the figure on its stage, showing the same. Chosen in the game's
// settings to show the player, the figure shows them in a launched game,
// each way as its slots say. The saved figure holds the three sprites.
func TestAFigureInAWindow(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	boardShot, stageShot := shotPath(t, "figure-board.png"), shotPath(t, "figure-stage.png")
	projectShot, westShot := shotPath(t, "figure-project.png"), shotPath(t, "figure-play-west.png")
	pixelShot, tipShot := shotPath(t, "figure-pixel-editor.png"), shotPath(t, "figure-pixel-tip.png")
	menuShot := shotPath(t, "figure-pixel-menu.png")
	blueAt := func(pixel string) step { return must("state:pixel:"+pixel+":Default / blue 6", 300) }
	browserScript := script(
		must("row:Sample zone", 600), wait(5), click("ui:new"), wait(10), click("menu:new-figure"),
		expect("state:tabs:2", 600), must("state:tabs:1", 7200), wait(30),
		click("place:Figures"), must("state:pane=pictures", 300), wait(60), shoot(projectShot),
		click("row:Settings"), wait(30), click("ui:player-choose-sprite"), must("state:dialog-row=Figure 1", 300),
		click("row:Figure 1"), wait(5), click("ui:use"), must("state:player-sprite=Figure 1", 600), wait(10),
		keys("Cmd+R"), must("state:tabs:2", 1800), quitWhenAlone(),
	)
	figureScript := script(
		must("state:loaded", 600), wait(5), must("state:hand:stand:south", 60),
		must("state:shows:stand:south=nothing", 60), click("ui:new-sprite-here"),
		must("state:holds:stand:south=Figure 1 stand south", 600),
		must("state:shows:stand:south=stand:south", 3600), wait(10), front(),
		click("slot:stand:east"), must("state:hand:stand:east", 60), must("state:shows:stand:east=stand:south", 60),
		click("ui:new-sprite-here"), must("state:holds:stand:east=Figure 1 stand east", 600),
		must("state:shows:stand:east=stand:east", 3600),
		must("state:holds:walk:north=Figure 1 walk north", 3600), must("state:tabs:2", 3600), wait(10),
		must("state:shows:walk:east=stand:east", 60),
		must("state:shows:stand:west=stand:east:flipped", 60), must("state:shows:walk:west=stand:east:flipped", 60),
		must("state:shows:walk:north=stand:south", 60), wait(20), front(), wait(20), shoot(boardShot),
		walk("Right"), must("state:faces:east:stand:east", 60), wait(20),
		walk("Left"), must("state:faces:west:stand:east:flipped", 60), wait(20), shoot(stageShot),
		walk("Up"), must("state:faces:north:stand:south", 60), wait(60), quit(),
	)
	southScript := script(
		must("state:loaded", 600), wait(5),
		click("swatch:Default / blue 6"), keys("R"), must("state:tool:rectangle", 60), keys("F"),
		must("state:filled:rectangle", 60), drag("pixel:5,10", "pixel:6,11"), blueAt("6,11"),
		keys("Cmd+C"), wait(30), quit(),
	)
	eastScript := script(
		must("state:loaded", 600), wait(5), keys("Cmd+V"), blueAt("5,10"), keys("H"), blueAt("18,10"),
		must("state:figure:Figure 1", 300), must("state:sits:stand:east", 60),
		must("state:slot:stand:south=Figure 1 stand south", 60), must("state:slot:walk:north=", 60),
		wait(30), shoot(pixelShot), click("figure-slot:stand:east"), wait(20), shoot(tipShot),
		click("figure-slot:walk:north"), must("menu:figure-new", 120), wait(10), shoot(menuShot),
		click("menu:figure-new"),
		must("state:slot:walk:north=Figure 1 walk north", 600), expect("state:tabs:4", 600),
		must("state:tabs:3", 3600), wait(10), click("figure-slot:stand:south"), expect("state:tabs:4", 600),
		must("state:tabs:3", 3600), wait(10), quit(),
	)
	northScript := script(
		must("state:loaded", 600), must("state:figure:Figure 1", 300), must("state:sits:walk:north", 60),
		wait(20), quit(),
	)
	againScript := script(
		must("state:loaded", 600), must("state:sits:stand:south", 300), blueAt("6,11"), wait(20), quit(),
	)
	playScript := script(
		must("state:playing", 1800), mustInFront("state:sprite:player", 300),
		must("state:faces:south:stand:south", 120),
		hold("Right", 1), mustInFront("state:faces:east:stand:east", 120), wait(30),
		hold("Left", 1), mustInFront("state:faces:west:stand:east:flipped", 120), wait(30), shoot(westShot),
		hold("Up", 1), mustInFront("state:faces:north:stand:south", 120), quit(),
	)
	runEditor(t, binary, project, scripts{
		"browser": {browserScript}, "figure": {figureScript},
		"sprite": {southScript, eastScript, northScript, againScript}, "play": {playScript},
	})
	noCrashes(t, project)

	saved, err := art.DecodeFigure(readEnvelope(t, project, "figures/figure-1--*.json").Data)
	if err != nil || len(saved.Sprites()) != 3 {
		t.Fatalf("the saved figure holds its three sprites: %+v %v", saved, err)
	}
	south := saved.Sprite(art.Slot{Action: art.ActionStand, Facing: art.FacingSouth})
	east := saved.Sprite(art.Slot{Action: art.ActionStand, Facing: art.FacingEast})
	north := saved.Sprite(art.Slot{Action: art.ActionWalk, Facing: art.FacingNorth})
	if south.IsZero() || east.IsZero() || north.IsZero() || south == east || north == south || north == east {
		t.Fatalf("each slot filled holds a sprite of its own: %s %s %s", south, east, north)
	}
	settings, err := game.DecodeSettings(readEnvelope(t, project, "game-settings/*.json").Data)
	if err != nil || settings.Player != readEnvelope(t, project, "figures/figure-1--*.json").ID {
		t.Fatalf("the figure shows the player: %+v %v", settings.Player, err)
	}
	blue := color.RGBA{R: 0x21, G: 0x46, B: 0xAD, A: 0xff}
	for _, shot := range []string{boardShot, stageShot, westShot, pixelShot} {
		if blues := countColor(t, shot, blue, 2); blues == 0 {
			t.Fatalf("%s shows the figure's mark", filepath.Base(shot))
		}
	}
	t.Logf("screenshots: %s %s %s %s %s %s %s", boardShot, stageShot, projectShot, westShot, pixelShot, tipShot,
		menuShot)
}

// TestAFigureFitsASmallWindow opens a figure in a window of 800 × 555
// points, as a 1200 × 832 window is at 150%, and saves what it shows, to
// be looked at: the eight slots and the inspector of the slot in hand,
// with the stage left out where there is no room to walk; and the Pixel
// editor on a sprite made for one of its slots, with the figure's board
// under the strip's own controls.
func TestAFigureFitsASmallWindow(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	shot, pixelShot := shotPath(t, "small-figure.png"), shotPath(t, "small-figure-pixel-editor.png")
	browserScript := script(
		must("row:Sample zone", 600), wait(5), click("ui:new"), wait(10), click("menu:new-figure"),
		expect("state:tabs:2", 600), quitWhenAlone(),
	)
	figureScript := script(
		must("state:loaded", 600), wait(5), click("slot:walk:west"), must("state:hand:walk:west", 60), wait(30),
		shoot(shot), wait(10), click("slot:stand:south"), must("state:hand:stand:south", 60),
		click("ui:new-sprite-here"), expect("state:tabs:3", 600), must("state:tabs:2", 3600), wait(10), quit(),
	)
	spriteScript := script(
		must("state:loaded", 600), must("state:figure:Figure 1", 300), must("state:sits:stand:south", 60),
		must("figure-slot:walk:east", 60), wait(30), shoot(pixelShot), wait(10), quit(),
	)
	runEditorWith(t, binary, project,
		scripts{"browser": {browserScript}, "figure": {figureScript}, "sprite": {spriteScript}}, smallWindow()...)
	noCrashes(t, project)
	t.Logf("screenshots: %s %s", shot, pixelShot)
}
