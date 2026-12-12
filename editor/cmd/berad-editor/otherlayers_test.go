package main_test

import (
	"path/filepath"
	"testing"

	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// TestOtherLayersInAWindow steps the Map's switch for the layers not in
// hand in a real window (increment 80), with a picture of each setting.
// The sample zone opens showing every layer, with Ground 1 in hand.
// Subdued draws the walls and the things pale; Hidden leaves them out, so
// no less grass shows than before. With Walls and doors in hand Hidden
// draws the walls alone, with next to no grass, and Subdued draws the
// grass pale. Back at Full, the eye of Things hides that one layer. A
// Preview started with the others hidden shows every layer, the Map is as
// it was set when the Preview stops, and a launched game shows the grass
// too.
func TestOtherLayersInAWindow(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	full, subdued, hidden := shotPath(t, "others-full.png"), shotPath(t, "others-subdued.png"),
		shotPath(t, "others-hidden.png")
	wallsAlone, wallsPale := shotPath(t, "others-walls-alone.png"), shotPath(t, "others-walls-pale.png")
	eye, preview, play := shotPath(t, "others-eye.png"), shotPath(t, "others-preview.png"),
		shotPath(t, "others-play.png")
	mapScript := script(
		expect("state:loaded", 600), wait(5), must("state:layer=ground", 600), must("state:others=full", 60),
		must("state:drawn=top:full", 60), wait(10), shoot(full),
		click("ui:others-subdued"), must("state:others=subdued", 60), must("state:drawn=top:subdued", 60),
		must("state:drawn=things:subdued", 60), must("state:drawn=ground:full", 60),
		must("state:said:Other layers: Subdued. All but Ground 1 are drawn pale", 60),
		wait(10), shoot(subdued),
		keys("H"), must("state:others=hidden", 60), must("state:drawn=top:hidden", 60),
		must("state:said:Other layers: Hidden. Ground 1 is drawn alone", 60), wait(10), shoot(hidden),
		click("layer:top"), must("state:drawn=top:full", 60), must("state:drawn=ground:hidden", 60),
		wait(10), shoot(wallsAlone),
		click("ui:others-subdued"), must("state:drawn=ground:subdued", 60), wait(10), shoot(wallsPale),
		click("ui:others-full"), must("state:drawn=ground:full", 60),
		click("eye:things"), must("state:drawn=things:hidden", 60), must("state:drawn=top:full", 60),
		must("state:said:Things is hidden on the Map. A Preview and a game still show it", 60), wait(10), shoot(eye),
		click("ui:others-hidden"), must("state:drawn=ground:hidden", 60),
		keys("P"), click("cell:3,1"), must("state:previewing", 300), must("state:drawn=ground:full", 60),
		must("state:drawn=things:full", 60), wait(30), shoot(preview),
		keys("P"), wait(30), must("state:drawn=ground:hidden", 60), must("state:drawn=things:hidden", 60),
		keys("Cmd+R"), must("state:launched", 1800), wait(600), quit(),
	)
	playScript := script(must("state:playing", 1800), wait(30), shoot(play), quit())
	runEditor(t, binary, project, scripts{"map": {mapScript}, "browser": {browseZone()}, "play": {playScript}})
	noCrashes(t, project)

	green := tiles.ColorOf("grass")
	grass := over(green, 100, green)
	page := ui.ColorPage()
	pale := over(green, 35, uint32(page.R)<<16|uint32(page.G)<<8|uint32(page.B))
	shown := countColor(t, full, grass, 2)
	if shown < 5000 {
		t.Fatalf("the Map opens showing the grass: %d green pixels", shown)
	}
	for name, shot := range map[string]string{"Subdued": subdued, "Hidden": hidden, "an eye shut": eye} {
		if got := countColor(t, shot, grass, 2); got < shown {
			t.Fatalf("with Ground 1 in hand, %s shows no less grass: %d green pixels, %d at Full", name, got, shown)
		}
	}
	for name, shot := range map[string]string{"Hidden": wallsAlone, "Subdued": wallsPale} {
		if got := countColor(t, shot, grass, 2); got > shown/20 {
			t.Fatalf("with the walls in hand, %s shows no grass at full strength: %d green pixels", name, got)
		}
	}
	if got := countColor(t, wallsPale, pale, 3); got < shown/2 {
		t.Fatalf("with the walls in hand, Subdued draws the grass pale: %d pale pixels, %d green at Full", got, shown)
	}
	if got := countColor(t, wallsAlone, pale, 3); got > shown/20 {
		t.Fatalf("with the walls in hand, Hidden draws no pale grass: %d pale pixels", got)
	}
	if got := countColor(t, preview, grass, 2); got < shown/2 {
		t.Fatalf("a Preview shows every layer: %d green pixels, %d on the Map at Full", got, shown)
	}
	if got := countColor(t, play, grass, 2); got < 2000 {
		t.Fatalf("a launched game shows the grass: %d green pixels", got)
	}
	t.Logf("screenshots: %s %s %s %s %s %s %s %s", full, subdued, hidden, wallsAlone, wallsPale, eye, preview, play)
}
