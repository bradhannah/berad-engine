package pixelview_test

import (
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// TestTheFourPiecesAreYoursToDraw makes a sprite a wall's pieces
// (increment 73): its tile is Alone, and the other three of the four are
// made with it in one step, each empty. None is made from another:
// Straight across starts with nothing on it and is painted straight away,
// with no button first. A corner is put together, and cannot be painted
// until it is drawn by hand, when it starts as it was put together, a
// quarter from each of its sources; Put together again takes its tile
// away.
func TestTheFourPiecesAreYoursToDraw(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.click("swatch:gloomy / grey 3")
	f.drag("pixel:1,1")
	f.settle()
	before := len(f.requests.Commands)
	f.click("ui:tiles-pieces")
	f.settle()
	sent := f.requests.Commands[before:]
	var args artplugin.ArrangeArgs
	if len(sent) != 4 || sent[3].Command.Edit != artplugin.ArrangeEdit || sent[3].Decode(&args) != nil ||
		!slices.Equal(args.Pieces, []int{10, 5, 15}) || len(args.Tiles) != 4 {
		t.Fatalf("the other three of the four are made with it: %+v", sent)
	}
	for _, each := range sent[:3] {
		if each.Command.Edit != project.CreateEdit || each.Command.Gesture != sent[3].Command.Gesture {
			t.Fatalf("each of the three is a tile made in the same step: %+v", each.Command)
		}
	}
	if said := f.said(artplugin.ArrangeEdit); !f.has("arranged:pieces:4") || !f.has("pieces:1+0") || !f.has("piece:0=drawn") ||
		said != "Made Lantern a wall's pieces: its tile is Alone, with the other three of the four to draw" {
		t.Fatalf("the sprite's tile is Alone, the one piece drawn so far: %q", said)
	}

	f.click("piece:10")
	if _, offered := f.state.Locate("ui:piece-draw", f.ctx.Docs); offered || !f.has("piece:10=empty") || !f.has("in-hand:2") {
		t.Fatal("Straight across is empty and in hand, with no button to press first")
	}
	if f.has("pixel:1,1:gloomy / grey 3") {
		t.Fatal("nothing of Alone is copied into Straight across")
	}
	f.click("swatch:gloomy / grey 5")
	f.drag("pixel:5,1")
	f.settle()
	if !f.has("pixel:5,1:gloomy / grey 5") || !f.has("piece:10=drawn") || !f.has("pieces:2+0") {
		t.Fatal("Straight across is painted straight away, and is then drawn")
	}

	f.click("piece:6")
	before = len(f.requests.Commands)
	f.drag("pixel:2,2")
	f.settle()
	if got := f.status(); !f.has("piece:6=together") || len(f.requests.Commands) != before ||
		got != "Refused: This piece is put together from the others. Draw it by hand to paint on it." {
		t.Fatalf("a corner is put together, and not painted on: %q", got)
	}
	f.click("ui:piece-draw")
	f.settle()
	if says := f.said(artplugin.ArrangeEdit); !f.has("pieces:2+1") || !f.has("piece:6=drawn") ||
		says != "Drew Corner, joins right and down of Lantern by hand, starting as it was put together" {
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
		sent[0].Command.Says != "Put Corner, joins right and down of Lantern together again" ||
		!f.has("pieces:2+0") || !f.has("piece:6=together") {
		t.Fatalf("Put together again takes the corner's tile away and deletes it: %+v", sent)
	}
	f.click("piece:5")
	f.state.Draw(ebiten.NewImage(1200, 800), f.ctx.Docs)
	if _, offered := f.state.Locate("ui:piece-drop", f.ctx.Docs); offered || !f.has("piece:5=empty") {
		t.Fatal("one of the four is never taken away")
	}
}

// TestPiecesStartFromOneTile keeps the tiles when a wall's pieces become
// one tile again, and refuses to make a sprite of several tiles a wall's
// pieces.
func TestPiecesStartFromOneTile(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.click("ui:tiles-pieces")
	f.settle()
	if !f.has("arranged:pieces:4") || !f.has("pieces:0+0") {
		t.Fatal("a wall's pieces start as four tiles, none painted")
	}
	f.click("ui:tiles-one")
	f.settle()
	if !f.has("arranged:one:4") {
		t.Fatal("going back to one tile keeps the tiles")
	}
	before := len(f.requests.Commands)
	f.click("ui:tiles-pieces")
	f.settle()
	if got := f.status(); len(f.requests.Commands) != before ||
		got != "Refused: A wall's pieces start from one tile, the piece that joins nothing: take the others away first" {
		t.Fatalf("a sprite of several tiles cannot become a wall's pieces: %q", got)
	}
}

// TestAWallMadeBeforeIsGivenTheFour opens a wall's pieces made before each
// of the four had a tile from the start, holding only Alone: taking
// Straight across in hand gives it its tile, empty, in one step, and it is
// painted straight away. Its author found one he could not paint on.
func TestAWallMadeBeforeIsGivenTheFour(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	before := art.OneTile(tileID, ids.ULID{})
	before.Arrange = art.ArrangePieces
	f.docs.Put(spriteID, "Lantern", &artplugin.SpriteDocument{Sprite: before})
	f.settle()
	if !f.has("arranged:pieces:1") {
		t.Fatal("the sprite holds only Alone")
	}
	sent := len(f.requests.Commands)
	f.click("piece:10")
	f.settle()
	made := f.requests.Commands[sent:]
	if _, button := f.state.Locate("ui:piece-draw", f.ctx.Docs); button || len(made) != 2 ||
		made[0].Command.Edit != project.CreateEdit || made[1].Command.Edit != artplugin.ArrangeEdit ||
		made[1].Command.Says != "Started Straight across of Lantern, empty" || !f.has("piece:10=empty") {
		t.Fatalf("taking Straight across in hand gives it an empty tile, with no button: %+v", made)
	}
	f.click("swatch:gloomy / grey 5")
	f.drag("pixel:5,1")
	f.settle()
	if !f.has("pixel:5,1:gloomy / grey 5") || !f.has("piece:10=drawn") {
		t.Fatal("it is painted straight away")
	}
}
