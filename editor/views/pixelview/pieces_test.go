package pixelview_test

import (
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
)

// TestAWallsPiecesAreDrawnOneAtATime makes a sprite a wall's pieces
// (increment 73): its tile is Alone. Straight across is put together until
// Draw it gives it a tile, which starts as Alone looks and is then painted
// on. A corner drawn by hand starts as it was put together, a quarter from
// each of its sources, and Put together again takes its tile away.
func TestAWallsPiecesAreDrawnOneAtATime(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.click("swatch:gloomy / grey 3")
	f.drag("pixel:1,1")
	f.settle()
	f.click("ui:tiles-pieces")
	f.settle()
	if !f.has("arranged:pieces:1") || !f.has("pieces:1+0") || !f.has("piece:0=drawn") ||
		f.said(artplugin.ArrangeEdit) != "Made Lantern a wall's pieces: its tile is the piece that joins nothing" {
		t.Fatalf("the sprite's tile becomes Alone: %q", f.said(artplugin.ArrangeEdit))
	}
	f.click("piece:10")
	before := len(f.requests.Commands)
	f.drag("pixel:5,1")
	f.settle()
	if got := f.status(); !f.has("piece:10=together") || len(f.requests.Commands) != before ||
		got != "Refused: This piece is put together from the others. Draw it by hand to paint on it." {
		t.Fatalf("a piece only put together cannot be painted on: %q", got)
	}
	f.click("ui:piece-draw")
	f.settle()
	sent := f.requests.Commands[before:]
	var args artplugin.ArrangeArgs
	if len(sent) != 2 || sent[0].Command.Edit != project.CreateEdit || sent[1].Command.Edit != artplugin.ArrangeEdit ||
		sent[0].Command.Gesture != sent[1].Command.Gesture || sent[1].Decode(&args) != nil ||
		!slices.Equal(args.Pieces, []int{10}) || len(args.Tiles) != 2 {
		t.Fatalf("Draw it makes a tile, then gives it to the sprite as Straight across, in one gesture: %+v", sent)
	}
	if says := f.said(artplugin.ArrangeEdit); says != "Started Straight across of Lantern, as Alone looks" ||
		!f.has("pieces:2+0") || !f.has("piece:10=drawn") || !f.has("in-hand:2") || !f.has("pixel:1,1:gloomy / grey 3") {
		t.Fatalf("Straight across is drawn, in hand, and starts as Alone looks: %q", says)
	}
	f.click("swatch:gloomy / grey 5")
	f.drag("pixel:5,1")
	f.settle()
	if !f.has("pixel:5,1:gloomy / grey 5") {
		t.Fatal("the piece in hand is painted on")
	}

	f.click("piece:6")
	if !f.has("piece:6=together") {
		t.Fatal("a corner is put together until it is drawn by hand")
	}
	f.click("ui:piece-draw")
	f.settle()
	if says := f.said(artplugin.ArrangeEdit); !f.has("pieces:2+1") || !f.has("piece:6=drawn") ||
		says != "Drew Corner, joins east and south of Lantern by hand, starting as it was put together" {
		t.Fatalf("a corner drawn by hand: %q", says)
	}
	if !f.has("pixel:1,1:gloomy / grey 3") || !f.has("pixel:5,1:gloomy / grey 5") {
		t.Fatal("it starts as it was put together: its top-left from Alone, its top-right from Straight across")
	}
	before = len(f.requests.Commands)
	f.click("ui:piece-drop")
	f.settle()
	sent = f.requests.Commands[before:]
	if len(sent) != 2 || sent[0].Command.Edit != artplugin.ArrangeEdit || sent[1].Command.Edit != project.DeleteEdit ||
		sent[0].Command.Says != "Put Corner, joins east and south of Lantern together again" ||
		!f.has("pieces:2+0") || !f.has("piece:6=together") {
		t.Fatalf("Put together again takes the corner's tile away and deletes it: %+v", sent)
	}
	f.state.Draw(ebiten.NewImage(1200, 800), f.ctx.Docs)
}

// TestPiecesStartFromOneTile refuses to make a sprite of several tiles a
// wall's pieces, and keeps the tiles when pieces become one tile again.
func TestPiecesStartFromOneTile(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.click("ui:tiles-pieces")
	f.settle()
	f.click("piece:5")
	f.click("ui:piece-draw")
	f.settle()
	f.click("ui:tiles-one")
	f.settle()
	if !f.has("arranged:one:2") {
		t.Fatal("going back to one tile keeps the tiles")
	}
	before := len(f.requests.Commands)
	f.click("ui:tiles-pieces")
	f.settle()
	if got := f.status(); len(f.requests.Commands) != before ||
		got != "Refused: A wall's pieces start from one tile, the piece that joins nothing: take the others away first" {
		t.Fatalf("a sprite of two tiles cannot become a wall's pieces: %q", got)
	}
}
