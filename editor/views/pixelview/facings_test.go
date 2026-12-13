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

// TestACharactersFourFacings makes a sprite of one tile a character's
// facings (increment 85): its tile is Facing south and the other three are
// made beside it, each empty and its author's to paint. A card pressed
// takes its facing in hand, and changing how the tiles are arranged keeps
// the four.
func TestACharactersFourFacings(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.click("swatch:gloomy / grey 5")
	f.drag("pixel:1,1")
	f.settle()
	f.click("ui:tiles-facings")
	f.settle()
	want := "Made Lantern a character's facings: its tile is Facing south, with the other three to draw"
	if got := f.said(artplugin.ArrangeEdit); got != want || !f.has("arranged:facings:4") || !f.has("facings:1") ||
		!f.has("in-hand:1") {
		t.Fatalf("facings start as four tiles, the first the sprite's own: %q", got)
	}
	f.click("card:2")
	f.settle()
	if !f.has("in-hand:2") || f.has("pixel:1,1:gloomy / grey 5") {
		t.Fatal("Facing west is taken in hand, empty and not made from Facing south")
	}
	f.drag("pixel:2,2")
	f.settle()
	if !f.has("facings:2") || !f.has("pixel:2,2:gloomy / grey 5") {
		t.Fatal("Facing west is painted on, and two of the four are drawn")
	}
	f.click("ui:tiles-one")
	f.settle()
	if !f.has("arranged:one:4") {
		t.Fatal("showing the first tile keeps the four")
	}
	f.click("ui:tiles-facings")
	f.settle()
	want = "Made Lantern a character's facings: its four tiles face south, west, north and east, in their order"
	if got := f.said(artplugin.ArrangeEdit); got != want || !f.has("arranged:facings:4") || !f.has("facings:2") {
		t.Fatalf("four tiles become the four facings, in their order: %q", got)
	}
}

// TestFacingsAreForCharacters: a character's facings are refused while a
// definition shows the sprite, and to tiles that are neither one nor four,
// and to pieces (increment 85).
func TestFacingsAreForCharacters(t *testing.T) {
	t.Parallel()
	water := newFixture(t)
	water.shownBy("water")
	before := len(water.requests.Commands)
	water.click("ui:tiles-facings")
	water.settle()
	want := "Refused: “Water” is a ground and shows this sprite: Facings are for characters, an NPC or the player."
	if got := water.status(); len(water.requests.Commands) != before || got != want {
		t.Fatalf("a ground's sprite is refused facings: %q", got)
	}

	two := newFixture(t)
	two.click("ui:tiles-pattern")
	two.settle()
	two.click("ui:across-more")
	two.settle()
	before = len(two.requests.Commands)
	two.click("ui:tiles-facings")
	two.settle()
	want = "Refused: A character's facings are four tiles. Start from one tile, which becomes Facing south, " +
		"or from four."
	if got := two.status(); len(two.requests.Commands) != before || got != want {
		t.Fatalf("two tiles are refused facings: %q", got)
	}

	wall := newFixture(t)
	wall.click("ui:tiles-pieces")
	wall.settle()
	before = len(wall.requests.Commands)
	wall.click("ui:tiles-facings")
	wall.settle()
	want = "Refused: Pieces are not a character's facings. Choose One tile first: its tiles are kept."
	if got := wall.status(); len(wall.requests.Commands) != before || got != want || !wall.has("arranged:pieces:4") {
		t.Fatalf("a wall's pieces are refused facings: %q", got)
	}
}

// TestATileIsCopiedPastedAndFlipped copies Facing south, pastes it over
// Facing west and flips it (increment 85): each of the paste and the two
// flips is one paint and one step of undo, said in its own words, and the
// tile copied is left as it was.
func TestATileIsCopiedPastedAndFlipped(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.ctx.Clipboard = &memoryClipboard{text: ""}
	f.click("ui:tiles-facings")
	f.settle()
	f.click("swatch:gloomy / grey 5")
	f.drag("pixel:1,2")
	f.settle()
	f.keys("Cmd+C")
	want := "Copied Facing south of Lantern. Cmd+V pastes it over the tile in hand, in any sprite."
	if got := f.status(); got != want {
		t.Fatalf("copying says %q", got)
	}
	f.click("card:2")
	f.settle()
	before := len(f.requests.Commands)
	f.keys("Cmd+V")
	f.settle()
	if got := f.said(artplugin.PaintEdit); got != "Pasted over Facing west of Lantern" ||
		!f.has("pixel:1,2:gloomy / grey 5") || f.status() != got {
		t.Fatalf("pasting paints the tile copied over the tile in hand: %q, %q", got, f.status())
	}
	f.keys("H")
	f.settle()
	if got := f.said(artplugin.PaintEdit); got != "Flipped Facing west of Lantern left to right" ||
		!f.has("pixel:6,2:gloomy / grey 5") || f.has("pixel:1,2:gloomy / grey 5") {
		t.Fatalf("H flips the tile in hand left to right: %q", got)
	}
	f.click("ui:flip-vertical")
	f.settle()
	if got := f.said(artplugin.PaintEdit); got != "Flipped Facing west of Lantern top to bottom" ||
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
	want = "Facing south of Lantern is already the same as the tile copied"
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
	want := "Refused: No tile is on the clipboard. Copy one in the Pixel editor first."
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
