package main_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/bradhannah/berad-engine/engine/art"
)

// TestATilesSequencesInAWindow gives a sprite's tile a second sequence in
// a real window (increment 91): + Sequence adds one of one frame, a copy
// of the frame in hand, and takes it in hand; a letter takes a sequence in
// hand, and a number says how often each comes next. Set so that the first
// is always followed by the second, Play shows one and then the other.
// Undo takes each step back, the new sequence with its drawing in one.
// Shown by the player, the sprite's sequences follow one another in a
// launched game. The saved sprite holds both and their numbers.
func TestATilesSequencesInAWindow(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	addedShot, numbersShot := shotPath(t, "sequences-added.png"), shotPath(t, "sequences-numbers.png")
	playShot, gameShot := shotPath(t, "sequences-playing.png"), shotPath(t, "sequences-game.png")
	red, green, blue := "Default / red 6", "Default / green 6", "Default / blue 6"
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
		click("swatch:"+red), keys("G"), click("pixel:0,0"), must("state:pixel:23,23:"+red, 120),
		click("ui:frame-add"), must("state:frames:2", 600), must("state:sequences:1", 60),
		click("swatch:"+green), keys("R"), must("state:tool:rectangle", 60), keys("F"),
		must("state:filled:rectangle", 60), drag("pixel:4,4", "pixel:11,11"), must("state:pixel:5,5:"+green, 120),
		click("ui:sequence-add"), must("state:sequences:2", 600), must("state:sequence:2", 60),
		must("state:frames:1", 60), must("state:drawings:3", 60), must("state:next:1,0", 60),
		must("state:pixel:5,5:"+green, 120),
		click("swatch:"+blue), drag("pixel:12,12", "pixel:19,19"), must("state:pixel:13,13:"+blue, 120),
		wait(10), shoot(addedShot),
		click("ui:sequence-1"), must("state:sequence:1", 60), must("state:frames:2", 60), must("state:next:1,1", 60),
		must("state:pixel:13,13:"+red, 120),
		click("ui:next-less-1"), must("state:next:0,1", 300), wait(10), shoot(numbersShot),
		click("ui:frames-play"), must("state:playing", 60), must("state:showing-sequence:2", 120),
		must("state:showing-sequence:1", 120), must("state:showing-sequence:2", 120), shoot(playShot),
		click("pixel:20,20"), must("state:still", 60), wait(10), must("state:pixel:20,20:"+red, 60),
		keys("Cmd+Z"), must("state:next:1,1", 600), keys("Cmd+Z"), keys("Cmd+Z"), must("state:sequences:1", 600),
		must("state:drawings:2", 60),
		keys("Cmd+Shift+Z"), must("state:sequences:2", 600), keys("Cmd+Shift+Z"), keys("Cmd+Shift+Z"),
		must("state:sequences:2", 600), click("ui:sequence-1"), must("state:next:0,1", 600), wait(30), quit(),
	)
	playScript := script(
		must("state:playing", 1800), must("state:frame:player=1", 120), must("state:frame:player=2", 120),
		must("state:frame:player=3", 120), shoot(gameShot), must("state:frame:player=1", 120),
		must("state:frame:player=2", 120), must("state:frame:player=3", 120), wait(10), quit(),
	)
	runEditor(t, binary, project, scripts{
		"browser": {browserScript}, "sprite": {spriteScript}, "play": {playScript},
	})
	noCrashes(t, project)

	saved, err := art.DecodeSprite(readEnvelope(t, project, "sprites/sprite-1--*.json").Data)
	if err != nil || len(saved.Moves) != 1 {
		t.Fatalf("the sprite is saved: %+v, %v", saved, err)
	}
	motion := saved.Moves[0]
	if len(motion.Next) != 1 || !slices.Equal(motion.Then, []int{0, 1}) || len(motion.More) != 1 ||
		len(motion.More[0].Frames) != 1 || !slices.Equal(motion.More[0].Then, []int{1, 0}) {
		t.Fatalf("the sprite is saved with two sequences, the second always after the first: %+v", motion)
	}
	t.Logf("screenshots: %s %s %s %s", addedShot, numbersShot, playShot, gameShot)
}

// TestSequencesFitASmallWindow gives a tile three sequences in a small
// window with text at 150% (increment 91), to be looked at: the letters,
// + Sequence and the numbers are each inside the window and can be
// pressed, where the strip scrolls to them.
func TestSequencesFitASmallWindow(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	threeShot, playShot := shotPath(t, "small-sequences-three.png"), shotPath(t, "small-sequences-playing.png")
	firstShot := shotPath(t, "small-sequences-first.png")
	browserScript := script(
		must("row:Sample zone", 600), wait(5), click("ui:new"), must("menu:new-sprite", 60), click("menu:new-sprite"),
		must("menu:new-sprite:one", 60), click("menu:new-sprite:one"),
		must("row:Sprite 1", 300), wait(30), click("ui:open"), must("state:tabs:2", 600), quitWhenAlone(),
	)
	spriteScript := script(
		must("state:loaded", 600), wait(5), must("state:arranged:one:1", 300),
		click("swatch:Default / red 6"), keys("G"), click("pixel:0,0"),
		click("ui:frame-add"), must("state:frames:2", 600),
		click("ui:sequence-add"), must("state:sequences:2", 600),
		click("ui:sequence-add"), must("state:sequences:3", 600), must("state:sequence:3", 60),
		must("state:next:0,1,0", 60), click("swatch:Default / green 6"), click("pixel:0,0"),
		must("state:pixel:3,3:Default / green 6", 300),
		click("ui:next-more-3"), must("state:next:0,1,1", 300), click("ui:next-more-1"), must("state:next:1,1,1", 300),
		wait(20), shoot(threeShot),
		click("ui:sequence-1"), must("state:sequence:1", 60), must("state:next:1,1,0", 60), wait(20), shoot(firstShot),
		click("ui:frames-play"), must("state:playing", 60), must("state:showing-sequence:2", 600), shoot(playShot),
		click("ui:frames-play"), must("state:still", 60),
		click("ui:sequence-3"), must("state:sequence:3", 60), click("ui:frame-remove"), must("state:sequences:2", 600),
		must("state:drawings:3", 60), wait(10), quit(),
	)
	runEditorWith(t, binary, project, scripts{"browser": {browserScript}, "sprite": {spriteScript}}, smallWindow()...)
	noCrashes(t, project)

	saved, err := art.DecodeSprite(readEnvelope(t, project, "sprites/sprite-1--*.json").Data)
	if err != nil || len(saved.Moves) != 1 || len(saved.Moves[0].More) != 1 || len(saved.Held()) != 3 {
		t.Fatalf("the sprite is saved with two sequences: %+v, %v", saved, err)
	}
	t.Logf("screenshots: %s %s %s", threeShot, firstShot, playShot)
}
