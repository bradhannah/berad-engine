package main_test

import (
	"image/color"
	"path/filepath"
	"testing"

	"github.com/bradhannah/berad-engine/engine/art"
)

// The two colours the pattern's tiles are filled with, Default's red 6 and
// green 6, as a screenshot shows them.
const (
	redHex                 = "A60034"
	redR, redG, redB       = 0xA6, 0x00, 0x34
	greenR, greenG, greenB = 0x00, 0x68, 0x3C
)

// TestASpritesTilesAsAPattern makes a sprite that shows grass and turns it
// into a pattern of two tiles in a real Pixel editor (increment 70): the
// first filled red, the second, made as a copy and then filled, green.
// Widening the pattern is one step: undo takes the new tile away again and
// redo brings it back. A
// stroke across both is taken back by one undo, and a last white pixel on
// the first tile tells the Map the drawing is done. The Map shows the second
// tile on every other column, left of the zone's origin as right of it, and
// a game launched from it shows both tiles too. The saved sprite holds two
// tiles, two across.
func TestASpritesTilesAsAPattern(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	patternShot, mapShot := shotPath(t, "pattern-pixel-editor.png"), shotPath(t, "pattern-map.png")
	playShot := shotPath(t, "pattern-play.png")
	browserScript := script(
		openZone(), wait(30),
		rightClick("section:sprites"), must("menu:new-sprite", 60), click("menu:new-sprite"), click("menu:new-sprite:one"),
		must("row:Sprite 1", 300), wait(30), click("ui:open"), wait(30), showWith("Grass", "Sprite 1"), quitWhenAlone(),
	)
	spriteScript := script(
		must("state:loaded", 600), wait(5),
		must("state:shows:grass", 1200),
		click("swatch:Default / red 6"), keys("G"), click("pixel:0,0"), must("state:pixel:23,23:Default / red 6", 120),
		click("ui:make-it"), must("menu:make-pattern", 60), click("menu:make-pattern"),
		must("state:arranged:pattern:1x1", 300),
		click("ui:across-more"), must("state:arranged:pattern:2x1", 300), wait(30),
		must("state:pixel:30,5:Default / red 6", 120),
		keys("Cmd+Z"), must("state:arranged:pattern:1x1", 300), wait(30),
		keys("Cmd+Shift+Z"), must("state:arranged:pattern:2x1", 300), wait(30),
		must("state:pixel:30,5:Default / red 6", 120),
		click("swatch:Default / green 6"), click("pixel:30,5"), must("state:pixel:47,23:Default / green 6", 120),
		must("state:pixel:5,5:Default / red 6", 60),
		click("swatch:Default / grey 16"), keys("B"), drag("pixel:20,10", "pixel:28,10"),
		must("state:pixel:20,10:Default / grey 16", 120), must("state:pixel:28,10:Default / grey 16", 120),
		shoot(patternShot),
		keys("Cmd+Z"), must("state:pixel:20,10:Default / red 6", 120), must("state:pixel:28,10:Default / green 6", 120),
		drag("pixel:0,0"), must("state:pixel:0,0:Default / grey 16", 120), wait(1800), quit(),
	)
	mapScript := script(
		expect("state:loaded", 600), wait(5),
		mustInFront("state:art:grass:0,0:#FFFFFF", 3600), mustInFront("state:art:grass:20,10:#"+redHex, 600),
		mustInFront("state:tile-at:grass:1,0=2", 600), mustInFront("state:tile-at:grass:-1,0=2", 60),
		mustInFront("state:tile-at:grass:0,0=1", 60), mustInFront("state:tile-at:grass:-2,7=1", 60),
		wait(30), shoot(mapShot),
		keys("Cmd+R"), must("state:launched", 1800), wait(600), quit(),
	)
	playScript := script(
		must("state:playing", 1800), mustInFront("state:sprite:grass", 300), wait(30), shoot(playShot), quit(),
	)
	runEditor(t, binary, project, scripts{
		"browser": {browserScript}, "sprite": {spriteScript}, "map": {mapScript}, "play": {playScript},
	})
	noCrashes(t, project)

	spriteFile := readEnvelope(t, project, "sprites/sprite-1--*.json")
	sprite, err := art.DecodeSprite(spriteFile.Data)
	if err != nil || sprite.Arrange != art.ArrangePattern || sprite.Across != 2 || len(sprite.More) != 1 {
		t.Fatalf("the saved sprite is a pattern of two tiles, two across: %+v %v", sprite, err)
	}
	if spriteFile.Version != art.SpriteVersion {
		t.Fatalf("the sprite is saved as version %d, want %d", spriteFile.Version, art.SpriteVersion)
	}
	red, green := color.RGBA{R: redR, G: redG, B: redB, A: 0xff}, color.RGBA{R: greenR, G: greenG, B: greenB, A: 0xff}
	for name, shot := range map[string]string{"the Map": mapShot, "the game": playShot} {
		reds, greens := countColor(t, shot, red, 2), countColor(t, shot, green, 2)
		if reds < 2000 || greens < 2000 || reds > 3*greens || greens > 3*reds {
			t.Fatalf("%s shows both tiles of the grass, about as much of each: %d red, %d green pixels", name, reds, greens)
		}
	}
	t.Logf("screenshots: %s %s %s", patternShot, mapShot, playShot)
}
