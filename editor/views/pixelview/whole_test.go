package pixelview_test

import (
	"encoding/json"
	"image"
	"testing"

	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/engine/art"
)

// memoryClipboard is a clipboard a test's window copies to and pastes
// from.
type memoryClipboard struct{ text string }

func (m *memoryClipboard) Read() (string, error) { return m.text, nil }

func (m *memoryClipboard) Write(text string) error {
	m.text = text

	return nil
}

// TestATileIsCopiedPastedAndFlipped copies the first of a sprite's tiles,
// pastes it over the second and flips it (increment 85): each of the paste
// and the two flips is one paint and one step of undo, said in its own
// words, and the tile copied is left as it was.
func TestATileIsCopiedPastedAndFlipped(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.ctx.Clipboard = &memoryClipboard{text: ""}
	f.makeIt(art.ArrangeRandom)
	f.click("ui:tile-add")
	f.settle()
	f.click("card:1")
	f.click("swatch:gloomy / grey 5")
	f.drag("pixel:1,2")
	f.settle()
	f.keys("Cmd+C")
	want := "Copied Tile 1 of Lantern. Cmd+V pastes it over the tile in hand, in any sprite."
	if got := f.status(); got != want {
		t.Fatalf("copying says %q", got)
	}
	f.click("card:2")
	if !f.has("in-hand:2") || !f.has("pixel:1,2:clear") {
		t.Fatal("the second tile, added while the first was clear, is in hand")
	}
	before := len(f.requests.Commands)
	f.keys("Cmd+V")
	f.settle()
	if got := f.said(artplugin.PaintEdit); got != "Pasted over Tile 2 of Lantern" ||
		!f.has("pixel:1,2:gloomy / grey 5") || f.status() != got {
		t.Fatalf("pasting paints the tile copied over the tile in hand: %q, %q", got, f.status())
	}
	f.keys("H")
	f.settle()
	if got := f.said(artplugin.PaintEdit); got != "Flipped Tile 2 of Lantern left to right" ||
		!f.has("pixel:6,2:gloomy / grey 5") || f.has("pixel:1,2:gloomy / grey 5") {
		t.Fatalf("H flips the tile in hand left to right: %q", got)
	}
	f.click("ui:flip-vertical")
	f.settle()
	if got := f.said(artplugin.PaintEdit); got != "Flipped Tile 2 of Lantern top to bottom" ||
		!f.has("pixel:6,5:gloomy / grey 5") || f.has("pixel:6,2:gloomy / grey 5") {
		t.Fatalf("Flip vertical flips the tile in hand top to bottom: %q", got)
	}
	sent := f.requests.Commands[before:]
	gestures := map[string]bool{}
	for _, command := range sent {
		gestures[command.Command.Gesture] = true
	}
	if len(sent) != 3 || len(gestures) != 3 {
		t.Fatalf("a paste and two flips are three paints, each its own step of undo: %d in %d", len(sent), len(gestures))
	}
	f.click("card:1")
	f.settle()
	before = len(f.requests.Commands)
	f.click("ui:tile-paste")
	f.settle()
	want = "Tile 1 of Lantern is already the same as the tile copied"
	if got := f.status(); !f.has("pixel:1,2:gloomy / grey 5") || len(f.requests.Commands) != before || got != want {
		t.Fatalf("the tile copied is as it was, and pasting it over itself changes nothing: %q", got)
	}
}

// TestPasteRefusesWhatDoesNotFit: text that is not a tile, and a tile of
// another size, are refused with a reason and paint nothing.
func TestPasteRefusesWhatDoesNotFit(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	clipboard := &memoryClipboard{text: "some words"}
	f.ctx.Clipboard = clipboard
	before := len(f.requests.Commands)
	f.keys("Cmd+V")
	f.settle()
	want := "Refused: Nothing from the Pixel editor is on the clipboard. Cut or copy there first."
	if got := f.status(); got != want || len(f.requests.Commands) != before {
		t.Fatalf("pasting words: %q", got)
	}
	big, err := art.NewTile(2 * tileSize)
	if err != nil {
		t.Fatal(err)
	}
	data, err := big.Encode()
	if err != nil {
		t.Fatal(err)
	}
	clip, err := json.Marshal(map[string]any{"kind": "berad-engine/tile", "tile": data})
	if err != nil {
		t.Fatal(err)
	}
	clipboard.text = string(clip)
	f.keys("Cmd+V")
	f.settle()
	want = "Refused: The tile copied is 16 pixels square and this one is 8: nothing was pasted."
	if got := f.status(); got != want || len(f.requests.Commands) != before {
		t.Fatalf("pasting a tile of another size: %q", got)
	}
}

// TestAFlipLeavesOutWhatTheTemplateDoesNotAllow: a flip paints no pixel
// where the sprite's template does not allow it, says how many it left
// out, and still clears where the tile was painted.
func TestAFlipLeavesOutWhatTheTemplateDoesNotAllow(t *testing.T) {
	t.Parallel()
	f := withTemplates(t, pickupID)
	f.setPixels(grey(3), image.Pt(0, 3), image.Pt(2, 3))
	f.settle()
	f.click("ui:flip-horizontal")
	f.settle()
	pixels, _ := f.paints()
	if len(pixels) != 3 || !f.has("pixel:5,3:gloomy / grey 3") || f.has("pixel:7,3:gloomy / grey 3") ||
		f.has("pixel:0,3:gloomy / grey 3") || f.has("pixel:2,3:gloomy / grey 3") {
		t.Fatalf("the flip clears two pixels and paints the one Pickup allows: %+v", pixels)
	}
	if got := f.status(); got != "1 pixel skipped: Pickup does not allow painting there" {
		t.Fatalf("status %q", got)
	}
}
