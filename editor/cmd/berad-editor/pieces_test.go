package main_test

import (
	"image/color"
	"path/filepath"
	"slices"
	"testing"

	"github.com/bradhannah/berad-engine/engine/art"
)

// filled is the Pixel editor painting a whole 24-pixel tile in a colour,
// as one filled rectangle.
func filled(swatch string) []step {
	return script(
		click("swatch:"+swatch), keys("R"), drag("pixel:0,0", "pixel:23,23"), must("state:pixel:12,12:"+swatch, 300),
	)
}

// TestAWallsFourPieces draws a wall's pieces in real windows (increment
// 73). The sample's wall is shown by a sprite of one tile: Open its pieces
// makes that tile the piece that joins nothing, makes the other three of
// the four empty beside it, and opens the Pixel editor. Each of the three
// is empty and painted straight away, with no button first: Straight
// across red, Straight down green and Cross white.
// On the Map the building's runs show the straights and its top-left corner
// is put together from all four, and a launched game shows the red and the
// green too. The saved sprite holds the four pieces.
func TestAWallsFourPieces(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	piecesShot, mapShot := shotPath(t, "pieces-pixel-editor.png"), shotPath(t, "pieces-map.png")
	playShot, wallShot := shotPath(t, "pieces-play.png"), shotPath(t, "pieces-wall.png")
	// The Map is opened once the pieces are drawn and the Pixel editor has
	// taken its picture, so the tabs do not come forward over one another.
	browserScript := script(
		click("place:Definitions"), must("row:Wall family A", 600), click("row:Wall family A"), wait(10),
		must("state:definition-pieces=Brick: one tile, in every cell", 600),
		click("ui:definition-pieces"), must("state:definition-pieces=Brick: 1 of the four drawn", 600),
		must("state:definition-pieces=Brick: 4 of the four drawn", 3000), wait(300), shoot(wallShot),
		openZone(), expect("state:tabs:3", 600), quitWhenAlone(),
	)
	spriteScript := script(
		must("state:loaded", 600), wait(5), must("state:arranged:pieces:4", 1200), must("state:piece:0=drawn", 60),
		must("state:pieces:1+0", 60),
		keys("R"), must("state:tool:rectangle", 60), click("ui:shape-filled"), must("state:filled:rectangle", 60),
		click("piece:10"), must("state:piece:10=empty", 60), filled("Default / red 6"), must("state:piece:10=drawn", 300),
		click("piece:5"), must("state:piece:5=empty", 60), filled("Default / green 6"),
		click("piece:15"), must("state:piece:15=empty", 60), filled("Default / grey 16"),
		must("state:pieces:4+0", 120), click("piece:6"), must("state:piece:6=together", 60), wait(20), shoot(piecesShot),
		wait(2400), quit(),
	)
	mapScript := script(
		expect("state:loaded", 600), wait(5),
		mustInFront("state:piece:-5,-4=across", 3600), mustInFront("state:piece:-6,0=down", 600),
		mustInFront("state:piece:-6,-4=alone,across,down,cross", 600),
		wait(30), shoot(mapShot),
		keys("Cmd+R"), must("state:launched", 1800), wait(600), quit(),
	)
	playScript := script(
		must("state:playing", 1800), mustInFront("state:sprite:wall.a", 300), wait(30), shoot(playShot), quit(),
	)
	runEditor(t, binary, project, scripts{
		"browser": {browserScript}, "sprite": {spriteScript}, "map": {mapScript}, "play": {playScript},
	})
	noCrashes(t, project)

	saved, err := art.DecodeSprite(readEnvelope(t, project, "sprites/brick--*.json").Data)
	if err != nil || saved.Arrange != art.ArrangePieces || !slices.Equal(saved.Pieces, []int{10, 5, 15}) ||
		len(saved.More) != 3 {
		t.Fatalf("the saved sprite holds the wall's four pieces: %+v %v", saved, err)
	}
	red, green := color.RGBA{R: redR, G: redG, B: redB, A: 0xff}, color.RGBA{R: greenR, G: greenG, B: greenB, A: 0xff}
	for name, shot := range map[string]string{"the Map": mapShot, "the game": playShot} {
		reds, greens := countColor(t, shot, red, 2), countColor(t, shot, green, 2)
		if reds < 1000 || greens < 1000 {
			t.Fatalf("%s shows the wall's straights: %d red, %d green pixels", name, reds, greens)
		}
	}
	t.Logf("screenshots: %s %s %s %s", piecesShot, mapShot, playShot, wallShot)
}

// TestAPiecesShadowStaysInAWindow paints on a wall's piece in real windows
// (increment 75). The sample wall's pieces are opened and Straight across
// taken in hand. F fills the Rectangle. Half of the piece's shadow is
// painted green: nothing is past the shadow, and the half not painted still
// shows it. A box painted above the shadow is painted all the same, counted
// as past it, and outlined in the warning colour with the shadow's edge.
func TestAPiecesShadowStaysInAWindow(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	staysShot, pastShot := shotPath(t, "shadow-stays.png"), shotPath(t, "shadow-past.png")
	browserScript := script(
		click("place:Definitions"), must("row:Wall family A", 600), click("row:Wall family A"), wait(10),
		must("state:definition-pieces=Brick: one tile, in every cell", 600),
		click("ui:definition-pieces"), expect("state:tabs:2", 600), quitWhenAlone(),
	)
	spriteScript := script(
		must("state:loaded", 600), wait(5), must("state:arranged:pieces:4", 1200),
		click("piece:10"), must("state:piece:10=empty", 60), click("swatch:Default / green 6"),
		keys("R"), must("state:tool:rectangle", 60), keys("F"), must("state:filled:rectangle", 60),
		drag("pixel:0,6", "pixel:11,17"), must("state:piece:10=drawn", 300), must("state:past:10=0", 60),
		wait(20), shoot(staysShot),
		drag("pixel:4,3", "pixel:8,5"), must("state:past:10=15", 300), must("state:pixel:4,3:Default / green 6", 60),
		wait(20), shoot(pastShot), wait(30), quit(),
	)
	runEditor(t, binary, project, scripts{"browser": {browserScript}, "sprite": {spriteScript}})
	noCrashes(t, project)

	warn := color.RGBA{R: 0xb3, G: 0x26, B: 0x1e, A: 0xff}
	before, after := countColor(t, staysShot, warn, 2), countColor(t, pastShot, warn, 2)
	if after < before+500 {
		t.Fatalf("what is past the shadow is marked in the warning colour: %d pixels of it before, %d after", before, after)
	}
	t.Logf("screenshots: %s %s", staysShot, pastShot)
}
