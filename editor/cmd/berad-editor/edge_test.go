package main_test

import (
	"image/color"
	"path/filepath"
	"slices"
	"testing"

	"github.com/bradhannah/berad-engine/engine/art"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// boxed is the Pixel editor painting a filled box on the piece in hand, in
// the colour and with the tool already chosen.
func boxed(from, to string) []step {
	return script(drag("pixel:"+from, "pixel:"+to), must("state:pixel:"+to+":Default / blue 6", 300))
}

// TestAGroundsEdgeInAWindow gives water an edge in real windows (increment
// 77). A new sprite is chosen for Water. Wall pieces is refused it, since
// water is a ground; Ground pieces makes its tile Alone with the other four
// of the five empty beside it, and each is painted blue to its shadow, the
// Middle to fill its tile. A pond three cells square is then painted beside
// the building: on the Map its middle shows Middle, its top bank a straight
// above and the middle below, its corner four of the five, and the side
// against the building's wall, which shows the water behind it on that
// side, runs up to it with no edge. A launched game shows the pond too, and
// the saved sprite holds the five pieces.
//
// The pond is painted in place of the grass, so nothing lies under its
// bank and nothing is worked out to show there (increment 78). The project
// is then opened again and the pond is put on the second ground layer with
// grass under it, in the Map (increment 79): ] takes Ground 2 in hand,
// where the water is painted over the pond, and [ goes back to Ground 1,
// where grass is painted under it. Erase with Ground 1 in hand rubs out
// the grass of a cell and leaves its water, and Alt-click there takes the
// water in hand with its layer. The Map and a launched game show the same
// pond with the grass under its bank, which is more green in each picture
// than before, and the saved floor holds both layers.
func TestAGroundsEdgeInAWindow(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	piecesShot, mapShot := shotPath(t, "edge-pixel-editor.png"), shotPath(t, "edge-map.png")
	playShot, groundShot := shotPath(t, "edge-play.png"), shotPath(t, "edge-ground.png")
	// The Map is opened once the five are drawn, so the tabs do not come
	// forward over one another.
	browserScript := script(
		expect("row:Sample zone", 600), wait(5),
		rightClick("section:sprites"), must("menu:new-sprite", 60), click("menu:new-sprite"), click("menu:new-sprite:one"),
		must("row:Sprite 1", 300), wait(30), click("ui:open"), wait(30),
		showWith("Water", "Sprite 1"), must("state:definition-pieces=Sprite: Sprite 1", 600),
		must("state:definition-pieces=Sprite: Sprite 1 · 5 of the five drawn", 3600), wait(30), shoot(groundShot),
		openZone(), expect("state:tabs:3", 600), quitWhenAlone(),
	)
	spriteScript := script(
		must("state:loaded", 600), wait(5), must("state:shows:water", 1800),
		click("ui:make-it"), must("menu:make-pieces", 60), click("menu:make-pieces"), wait(60),
		must("state:arranged:one:1", 60),
		click("ui:make-it"), must("menu:make-ground-pieces", 60), click("menu:make-ground-pieces"),
		must("state:arranged:ground-pieces:5", 1200), must("state:pieces:0+0", 120),
		click("swatch:Default / blue 6"), keys("R"), must("state:tool:rectangle", 60), keys("F"),
		must("state:filled:rectangle", 60),
		boxed("6,6", "17,17"), must("state:piece:0=drawn", 300),
		click("piece:10"), must("state:piece:10=empty", 60), boxed("0,6", "23,17"),
		click("piece:5"), must("state:piece:5=empty", 60), boxed("6,0", "17,23"),
		click("piece:15"), must("state:piece:15=empty", 60), boxed("0,6", "23,17"), boxed("6,0", "17,23"),
		must("state:past:15=0", 60),
		click("piece:255"), must("state:piece:255=empty", 60), boxed("0,0", "23,23"), must("state:past:255=0", 60),
		must("state:pieces:5+0", 300), click("piece:15"), wait(20), shoot(piecesShot), wait(3000), quit(),
	)
	mapScript := script(
		expect("state:loaded", 600), wait(5), must("tile:Water", 600), click("tile:Water"), wait(5),
		drag("cell:7,-1", "cell:8,-1", "cell:9,-1"), wait(10), drag("cell:7,0", "cell:8,0", "cell:9,0"), wait(10),
		drag("cell:7,1", "cell:8,1", "cell:9,1"), wait(10),
		mustInFront("state:ground-piece:8,0=middle", 3600),
		mustInFront("state:ground-piece:8,-1=across,across,middle,middle", 600),
		mustInFront("state:ground-piece:9,-1=across,alone,middle,down", 600),
		mustInFront("state:ground-piece:7,0=middle", 600), must("state:on:ground@8,-1=water", 120),
		must("state:on:ground-2@8,-1=", 60), wait(30), shoot(mapShot),
		keys("Cmd+R"), must("state:launched", 1800), wait(600), quit(),
	)
	playScript := script(
		must("state:playing", 1800), mustInFront("state:sprite:water", 300), wait(30), shoot(playShot), quit(),
	)
	runEditor(t, binary, project, scripts{
		"browser": {browserScript}, "sprite": {spriteScript}, "map": {mapScript}, "play": {playScript},
	})
	noCrashes(t, project)

	saved, err := art.DecodeSprite(readEnvelope(t, project, "sprites/sprite-1--*.json").Data)
	if err != nil || saved.Arrange != art.ArrangeGroundPieces || !slices.Equal(saved.Pieces, []int{10, 5, 15, 255}) ||
		len(saved.More) != 4 {
		t.Fatalf("the saved sprite holds the ground's five pieces: %+v %v", saved, err)
	}
	blue := color.RGBA{R: 0x21, G: 0x46, B: 0xAD, A: 0xff}
	for name, shot := range map[string]string{"the Map": mapShot, "the game": playShot} {
		if blues := countColor(t, shot, blue, 2); blues < 2000 {
			t.Fatalf("%s shows the pond: %d blue pixels", name, blues)
		}
	}
	t.Logf("screenshots: %s %s %s %s", piecesShot, mapShot, playShot, groundShot)

	overMap, overPlay := shotPath(t, "edge-map-over-grass.png"), shotPath(t, "edge-play-over-grass.png")
	pond := script(
		drag("cell:7,-1", "cell:8,-1", "cell:9,-1"), wait(10), drag("cell:7,0", "cell:8,0", "cell:9,0"), wait(10),
		drag("cell:7,1", "cell:8,1", "cell:9,1"), wait(10),
	)
	runEditor(t, binary, project, scripts{
		"browser": {browseZone()},
		"map": {script(
			expect("state:loaded", 600), wait(5), must("state:layer=ground", 600), must("state:on:ground@8,-1=water", 600),
			keys("]"), must("state:layer=ground-2", 60), must("state:said:Painting on Ground 2 with Grass", 60),
			click("tile:Water"), must("state:paint-of=ground-2:Water", 60), pond,
			must("state:said:Painted 3 cells of Water on Ground 2 of Ground floor", 120),
			must("state:on:ground-2@8,-1=water", 600),
			keys("["), must("state:layer=ground", 60), must("state:said:Painting on Ground 1 with Grass", 60), pond,
			must("state:said:Painted 3 cells of Grass on Ground 1 of Ground floor", 120),
			must("state:on:ground@8,-1=grass", 600), mustInFront("state:ground-piece:8,0=middle", 3600),
			mustInFront("state:ground-piece:8,-1=across,across,middle,middle", 600),
			mustInFront("state:ground-piece:7,0=middle", 600),
			keys("E"), click("cell:8,0"), must("state:on:ground@8,0=", 300), must("state:on:ground-2@8,0=water", 60),
			must("state:said:Cleared 1 cell of Ground 1 on Ground floor", 120),
			keys("Cmd+Z"), must("state:on:ground@8,0=grass", 600), click("layer:ground"), wait(5),
			altClick("cell:8,0"), must("state:layer=ground-2", 60), must("state:in-hand=Water", 60),
			wait(30), shoot(overMap),
			keys("Cmd+R"), must("state:launched", 1800), wait(600), quit(),
		)},
		"play": {script(
			must("state:playing", 1800), mustInFront("state:sprite:water", 300), wait(30), shoot(overPlay), quit(),
		)},
	})
	noCrashes(t, project)
	green := tiles.BuiltIn().ColorOf("grass")
	grass := color.RGBA{R: uint8(green >> 16), G: uint8(green >> 8), B: uint8(green), A: 0xff} //nolint:gosec // A colour's channels.
	for name, shots := range map[string][2]string{"the Map": {mapShot, overMap}, "the game": {playShot, overPlay}} {
		if blues := countColor(t, shots[1], blue, 2); blues < 2000 {
			t.Fatalf("%s shows the pond over grass: %d blue pixels", name, blues)
		}
		before, after := countColor(t, shots[0], grass, 2), countColor(t, shots[1], grass, 2)
		if after < before+600 {
			t.Fatalf("%s shows the grass under the pond's bank: %d green pixels, %d with nothing under it", name, after, before)
		}
	}
	ground, _ := readFloor(t, project, "ground-floor")
	for col := 7; col <= 9; col++ {
		for row := -1; row <= 1; row++ {
			under, _ := ground.On(floor.LayerGround, col, row)
			if over, _ := ground.On(floor.SecondGround, col, row); under != "grass" || over != "water" {
				t.Fatalf("the saved pond's cell %d, %d holds %q under %q", col, row, under, over)
			}
		}
	}
	t.Logf("screenshots: %s %s", overMap, overPlay)
}
