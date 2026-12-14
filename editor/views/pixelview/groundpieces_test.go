package pixelview_test

import (
	"slices"
	"testing"

	"github.com/bradhannah/berad-engine/editor/client"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/engine/art"
)

// shownBy has the record of stand-in sprites say the fixture's sprite
// shows a stand-in.
func (f *fixture) shownBy(standIn string) {
	f.t.Helper()
	f.docs.View(art.StandInsID(), func(document client.Document) {
		if _, err := document.Model.(*artplugin.StandInsDocument).Sprites.Set(standIn, spriteID); err != nil {
			f.t.Fatal(err)
		}
	})
	f.docs.Touch(art.StandInsID())
	f.settle()
}

// piecesNow returns what the fixture's sprite says its tiles after the
// first join.
func (f *fixture) piecesNow() []int {
	f.t.Helper()
	var pieces []int
	f.docs.View(spriteID, func(document client.Document) {
		pieces = slices.Clone(document.Model.(*artplugin.SpriteDocument).Sprite.Pieces)
	})

	return pieces
}

// TestAGroundsFivePieces makes a sprite of one tile a ground's pieces
// (increment 77): its tile is Alone and the other four of the five are
// made beside it, each empty and its author's to paint. The strip offers
// the five and none put together, and the canvas is fitted again above it.
// Middle's shadow is its whole tile, so nothing painted on it is past the
// shadow; the other four keep a wall's.
func TestAGroundsFivePieces(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.makeIt(art.ArrangeGroundPieces)
	if got := f.said(artplugin.ArrangeEdit); !f.has("arranged:ground-pieces:5") || !f.has("pieces:0+0") ||
		got != "Made Lantern a ground's pieces: its tile is Alone, with the other four of the five to draw" {
		t.Fatalf("a ground's pieces start as five tiles, none painted: %q", got)
	}
	if got := f.piecesNow(); !slices.Equal(got, []int{10, 5, 15, 255}) {
		t.Fatalf("the sprite's tiles after the first join %v", got)
	}
	if _, corner := f.state.Locate("piece:6", f.ctx.Docs); corner {
		t.Fatal("a ground has no piece put together from the others")
	}
	if _, button := f.state.Locate("ui:piece-draw", f.ctx.Docs); button {
		t.Fatal("none of a ground's pieces waits for a button")
	}
	f.click("piece:255")
	f.settle()
	if !f.has("piece:255=empty") {
		t.Fatal("Middle is taken in hand, empty")
	}
	// The canvas is fitted again under the taller strip, so the tile's top
	// row is still on it.
	f.click("swatch:gloomy / grey 5")
	f.drag("pixel:0,0")
	f.settle()
	if !f.has("pixel:0,0:gloomy / grey 5") || !f.has("piece:255=drawn") || !f.has("past:255=0") ||
		!f.has("pieces:1+0") || f.state.PastNote() != "" {
		t.Fatalf("Middle fills its tile, so nothing on it is past the shadow: %q", f.state.PastNote())
	}
	f.click("piece:0")
	f.settle()
	f.drag("pixel:0,0")
	f.settle()
	want := "1 pixel is past the shadow, outlined in red. The shadow is a guide to the ground's edge."
	if got := f.state.PastNote(); !f.has("past:0=1") || !f.has("pieces:2+0") || got != want {
		t.Fatalf("Alone keeps its shadow, a guide to the edge: %q", got)
	}
}

// TestAWallsPiecesAGroundShowsBecomeAGrounds: a project made before
// grounds had pieces may hold a ground shown by a wall's (increment 77).
// Nothing is changed for it: the Pixel editor says how a map reads the
// four, and the strip has a button of its own that makes them a ground's
// pieces, the one change of arrangement beside Make it… (increment 89).
// The four are kept with what is painted on them and Middle is added,
// empty. A wall's pieces nothing shows, or a wall shows, have no such
// button, and a ground's pieces never go back to a wall's.
func TestAWallsPiecesAGroundShowsBecomeAGrounds(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.makeIt(art.ArrangePieces)
	f.click("piece:10")
	f.settle()
	f.click("swatch:gloomy / grey 5")
	f.drag("pixel:3,3")
	f.settle()
	if !f.has("arranged:pieces:4") || f.state.Note(f.docs) != "" || f.offers("make-ground") {
		t.Fatalf("a wall's pieces nothing shows have no note and no button: %q", f.state.Note(f.docs))
	}
	f.shownBy("wall.a")
	if f.state.Note(f.docs) != "" || f.offers("make-ground") {
		t.Fatal("a wall's pieces a wall shows stay a wall's")
	}
	f.shownBy("water")
	want := "“Water” is a ground: a map takes its edge from these four. " +
		"A ground's pieces show them so, with a Middle to draw."
	if got := f.state.Note(f.docs); got != want || !f.has("arranged:pieces:4") || !f.offers("make-ground") {
		t.Fatalf("a wall's pieces a ground shows: %q", got)
	}
	f.click("ui:make-ground")
	f.settle()
	if got := f.said(artplugin.ArrangeEdit); !f.has("arranged:ground-pieces:5") || !f.has("pieces:1+0") ||
		!slices.Equal(f.piecesNow(), []int{10, 5, 15, 255}) || f.state.Note(f.docs) != "" ||
		got != "Made Lantern a ground's pieces: its four are kept, with Middle to draw" {
		t.Fatalf("a wall's four are kept and Middle added: %q, %v", got, f.piecesNow())
	}
	f.click("piece:10")
	f.settle()
	if !f.has("pixel:3,3:gloomy / grey 5") || !f.has("piece:10=drawn") {
		t.Fatal("Straight across keeps what was painted on it")
	}
	if f.offers("make-ground") || f.offers("make-it") {
		t.Fatal("a ground's pieces stay a ground's")
	}

	hand := newFixture(t)
	hand.makeIt(art.ArrangePieces)
	hand.click("piece:6")
	hand.settle()
	hand.click("ui:piece-draw")
	hand.settle()
	hand.shownBy("water")
	before := len(hand.requests.Commands)
	hand.click("ui:make-ground")
	hand.settle()
	want = "Refused: A ground has five pieces and none drawn by hand: put those drawn by hand together again first"
	if got := hand.status(); len(hand.requests.Commands) != before || got != want {
		t.Fatalf("a piece drawn by hand is refused to a ground: %q", got)
	}
}

// TestPiecesAreForTheirKind: a wall's pieces are for walls and a ground's
// for grounds (increment 77). A sprite a ground shows is refused a wall's
// pieces, which made its author's water a square in every cell, and is
// told of a ground's; a sprite a wall shows is refused a ground's.
func TestPiecesAreForTheirKind(t *testing.T) {
	t.Parallel()
	water := newFixture(t)
	water.shownBy("water")
	before := len(water.requests.Commands)
	water.makeIt(art.ArrangePieces)
	want := "Refused: “Water” is a ground and shows this sprite: a wall's pieces are for walls. " +
		"A ground's pieces give a ground its edge."
	if got := water.status(); len(water.requests.Commands) != before || got != want {
		t.Fatalf("a ground's sprite is refused a wall's pieces: %q", got)
	}
	water.makeIt(art.ArrangeGroundPieces)
	if !water.has("arranged:ground-pieces:5") {
		t.Fatal("a ground's sprite takes a ground's pieces")
	}

	wall := newFixture(t)
	wall.shownBy("wall.a")
	before = len(wall.requests.Commands)
	wall.makeIt(art.ArrangeGroundPieces)
	want = "Refused: “Wall family A” is a wall and shows this sprite: a ground's pieces are for grounds."
	if got := wall.status(); len(wall.requests.Commands) != before || got != want {
		t.Fatalf("a wall's sprite is refused a ground's pieces: %q", got)
	}
	wall.makeIt(art.ArrangePieces)
	if !wall.has("arranged:pieces:4") {
		t.Fatal("a wall's sprite takes a wall's pieces")
	}
}
