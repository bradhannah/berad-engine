package main_test

import (
	"path/filepath"
	"testing"

	"github.com/bradhannah/berad-engine/engine/art"
)

// TestATilesFramesInAWindow gives a sprite's tile a second frame in a real
// window (increment 90): + Frame adds a copy of the frame in hand and takes
// it in hand, each frame is painted on its own, a card takes its frame in
// hand, and a frame's length is changed in steps. Play turns the frames on
// the canvas, and a press on the canvas stops them and paints nothing.
// Undo takes each step back, the new frame with its drawing in one. Shown
// by the player, the sprite's frames turn in a launched game by the game's
// clock. The saved sprite holds both frames and their lengths.
func TestATilesFramesInAWindow(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	oneShot, twoShot := shotPath(t, "frames-one.png"), shotPath(t, "frames-two.png")
	beforeShot, playShot := shotPath(t, "frames-before.png"), shotPath(t, "frames-playing.png")
	gameShot := shotPath(t, "frames-game.png")
	red, green := "Default / red 6", "Default / green 6"
	browserScript := script(
		must("row:Sample zone", 600), wait(5), click("ui:new-sprite"), must("menu:new-sprite:one", 60),
		click("menu:new-sprite:one"), must("row:Sprite 1", 300), wait(30), click("ui:open"),
		must("state:tabs:2", 600), must("state:tabs:1", 7200), wait(30),
		click("row:Settings"), wait(30), click("ui:player-choose-sprite"), must("state:dialog-row=Sprite 1", 300),
		click("row:Sprite 1"), wait(5), click("ui:use"), must("state:player-sprite=Sprite 1", 600), wait(10),
		keys("Cmd+R"), must("state:tabs:2", 1800), quitWhenAlone(),
	)
	spriteScript := script(
		must("state:loaded", 600), wait(5), must("state:arranged:one:1", 300), must("state:frames:1", 60),
		click("swatch:"+red), keys("G"), click("pixel:0,0"), must("state:pixel:23,23:"+red, 120), wait(10),
		shoot(oneShot),
		click("ui:frame-add"), must("state:frames:2", 600), must("state:frame:2", 60), must("state:drawings:2", 60),
		must("state:strip:whole", 60),
		must("state:lengths:15,15", 60), must("state:pixel:5,5:"+red, 120),
		click("swatch:"+green), keys("R"), must("state:tool:rectangle", 60), keys("F"),
		must("state:filled:rectangle", 60), drag("pixel:4,4", "pixel:11,11"), must("state:pixel:5,5:"+green, 120),
		wait(10), shoot(twoShot),
		click("frame:1"), must("state:frame:1", 60), must("state:pixel:5,5:"+red, 120),
		click("ui:frame-before"), wait(10), shoot(beforeShot), click("ui:frame-before"),
		click("ui:frame-more-1"), must("state:lengths:18,15", 300),
		click("ui:frames-play"), must("state:playing", 60), must("state:showing:2", 120), must("state:showing:1", 120),
		must("state:showing:2", 120), shoot(playShot),
		click("pixel:20,20"), must("state:still", 60), wait(10), must("state:pixel:20,20:"+red, 60),
		keys("Cmd+Z"), must("state:lengths:15,15", 600), keys("Cmd+Z"), must("state:pixel:5,5:"+red, 600),
		keys("Cmd+Z"), must("state:frames:1", 600), must("state:drawings:1", 60),
		keys("Cmd+Shift+Z"), must("state:frames:2", 600), keys("Cmd+Shift+Z"), keys("Cmd+Shift+Z"),
		must("state:lengths:18,15", 600), wait(30), quit(),
	)
	playScript := script(
		must("state:playing", 1800), must("state:frame:player=1", 120), must("state:frame:player=2", 120),
		shoot(gameShot), must("state:frame:player=1", 120), must("state:frame:player=2", 120), wait(10), quit(),
	)
	runEditor(t, binary, project, scripts{
		"browser": {browserScript}, "sprite": {spriteScript}, "play": {playScript},
	})
	noCrashes(t, project)

	saved, err := art.DecodeSprite(readEnvelope(t, project, "sprites/sprite-1--*.json").Data)
	if err != nil || len(saved.Moves) != 1 || saved.Moves[0].Ticks != 18 || len(saved.Moves[0].Next) != 1 ||
		saved.Moves[0].Next[0].Ticks != 15 || saved.Apart {
		t.Fatalf("the sprite is saved with two frames, of 18 and 15 ticks: %+v, %v", saved, err)
	}
	t.Logf("screenshots: %s %s %s %s %s", oneShot, twoShot, beforeShot, playShot, gameShot)
}

// TestTheFramesRowFitsASmallWindow opens a pattern and a wall's pieces in
// a small window with text at 150% (increment 90), to be looked at: every
// tile of the pattern is given a frame at once, the pattern's small copy
// takes a tile in hand, which is given a third, and the cells of a map are
// set to keep their own time; a wall's piece is given a frame. Each
// control is inside the window and can be pressed. The strip is higher
// there than the room it may take, so it scrolls and leaves the canvas room
// to paint on.
func TestTheFramesRowFitsASmallWindow(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	patternShot, playShot := shotPath(t, "small-frames-pattern.png"), shotPath(t, "small-frames-playing.png")
	wallShot, togetherShot := shotPath(t, "small-frames-wall.png"), shotPath(t, "small-frames-together.png")
	startShot := shotPath(t, "small-frames-start.png")
	browserScript := script(
		must("row:Sample zone", 600), wait(5), click("ui:new"), must("menu:new-sprite", 60), click("menu:new-sprite"),
		must("menu:new-sprite:pattern", 60), click("menu:new-sprite:pattern"),
		must("row:Sprite 1", 300), wait(30), click("ui:open"), must("state:tabs:2", 600), must("state:tabs:1", 7200),
		wait(10), click("ui:new"), must("menu:new-sprite", 60), click("menu:new-sprite"),
		must("menu:new-sprite:pieces", 60), click("menu:new-sprite:pieces"),
		must("row:Sprite 2", 300), wait(30), click("ui:open"), must("state:tabs:2", 600), quitWhenAlone(),
	)
	patternScript := script(
		must("state:loaded", 600), wait(5), must("state:arranged:pattern:1x1", 300),
		click("swatch:Default / red 6"), keys("G"), click("pixel:0,0"),
		click("ui:across-more"), must("state:arranged:pattern:2x1", 600), click("ui:down-more"),
		must("state:arranged:pattern:2x2", 600), must("state:drawings:4", 60),
		click("ui:frame-every"), must("state:drawings:8", 1200), must("state:frames:2", 60),
		must("state:strip:scrolls", 60), must("state:strip:scrolled:0", 60), wait(20),
		shoot(startShot), click("pick:3"), must("state:in-hand:3", 60), must("state:frame:2", 60),
		click("swatch:Default / green 6"), click("pixel:2,30"), must("state:pixel:2,30:Default / green 6", 300),
		click("ui:frame-add"), must("state:frames:3", 600), must("state:drawings:9", 60),
		click("ui:frame-more-3"), must("state:lengths:15,15,18", 300),
		click("ui:time-apart"), must("state:keeps:apart", 300), wait(20), shoot(patternShot),
		click("ui:frames-play"), must("state:playing", 60), wait(40), shoot(playShot),
		click("ui:frames-play"), must("state:still", 60), click("ui:frame-remove"), must("state:frames:2", 600),
		must("state:drawings:8", 60), wait(10), quit(),
	)
	wallScript := script(
		must("state:loaded", 600), wait(5), must("state:arranged:pieces:4", 300), must("state:frames:1", 60),
		click("swatch:Default / blue 6"), keys("G"), click("pixel:0,0"), must("state:piece:0=drawn", 300),
		click("ui:frame-add"), must("state:frames:2", 600), must("state:drawings:5", 60),
		must("state:strip:scrolls", 60),
		click("swatch:Default / red 6"), click("pixel:0,0"), must("state:pixel:3,3:Default / red 6", 300),
		wait(20), shoot(wallShot),
		click("piece:6"), must("state:piece:6=together", 60), must("ui:time-together", 60), wait(20),
		shoot(togetherShot), click("ui:time-apart"), must("state:keeps:apart", 300), wait(10), quit(),
	)
	runEditorWith(t, binary, project, scripts{"browser": {browserScript}, "sprite": {patternScript, wallScript}},
		smallWindow()...)
	noCrashes(t, project)

	pattern, err := art.DecodeSprite(readEnvelope(t, project, "sprites/sprite-1--*.json").Data)
	if err != nil || len(pattern.Moves) != 4 || !pattern.Apart || len(pattern.Held()) != 8 {
		t.Fatalf("the pattern is saved with two frames a tile, its cells keeping their own time: %+v, %v", pattern, err)
	}
	wall, err := art.DecodeSprite(readEnvelope(t, project, "sprites/sprite-2--*.json").Data)
	if err != nil || len(wall.Held()) != 5 || !wall.Apart {
		t.Fatalf("the wall's pieces are saved with a second frame for Alone: %+v, %v", wall, err)
	}
	t.Logf("screenshots: %s %s %s %s %s", patternShot, playShot, startShot, wallShot, togetherShot)
}
