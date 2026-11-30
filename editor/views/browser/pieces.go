package browser

import (
	"slices"

	"github.com/bradhannah/berad-engine/editor/client"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/definition"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/editor/views/kinds"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// A wall's pieces (increment 73). A wall is drawn as four pieces, held as
// the tiles of a sprite of its own: its inspector says how many are drawn,
// and Open its pieces makes that sprite, named as the wall, the first time,
// and opens it in the Pixel editor.

// noPieces is what a wall with no sprite says of its pieces.
const noPieces = "None drawn: its flat colour"

// spriteHeld reads a sprite from the window's copy.
func (s *State) spriteHeld(docs frame.Docs, spriteID ids.ULID) (art.Sprite, bool) {
	var found art.Sprite
	loaded := false
	docs.View(spriteID, func(document client.Document) {
		if held, ok := document.Model.(*artplugin.SpriteDocument); ok {
			found, loaded = held.Sprite, true
		}
	})

	return found, loaded
}

// piecesLine says how many of a wall's pieces are drawn, or that its
// sprite shows one tile, a pattern or a tile at random in every cell.
func (s *State) piecesLine(docs frame.Docs, held tiles.Definition) string {
	if held.Sprite.IsZero() {
		return noPieces
	}
	sprite, loaded := s.spriteHeld(docs, held.Sprite)
	name := s.index(docs).Name(held.Sprite, "Broken: its sprite was deleted")
	switch {
	case !loaded:
		return name
	case sprite.Arrange == art.ArrangePieces:
		return kinds.PiecesLine(sprite)
	case sprite.Arrange == art.ArrangeOne:
		return name + ": one tile, in every cell"
	}

	return name + ": not a wall's pieces"
}

// openPieces opens the sprite that holds a wall's pieces in the Pixel
// editor. A wall with no sprite is given one first, named as the wall, of
// one clear tile, the piece that joins nothing; a wall shown by a sprite of
// one tile has that tile become the piece that joins nothing.
func (s *State) openPieces(ctx *frame.Context, wallID ids.ULID, held tiles.Definition) {
	if held.Sprite.IsZero() {
		s.makePieces(ctx, wallID, held)

		return
	}
	sprite, loaded := s.spriteHeld(ctx.Docs, held.Sprite)
	if loaded && sprite.Arrange == art.ArrangeOne && len(sprite.More) == 0 {
		args := artplugin.ArrangeArgs{
			Tiles: sprite.Tiles(), Arrange: art.ArrangePieces, Across: 0, Weights: nil, Shuffle: 0, Pieces: nil,
		}
		s.command(ctx, held.Sprite, artplugin.ArrangeEdit, "", args, nil, nil)
	}
	ctx.Requests.Open(spriteView, held.Sprite, false)
}

// makePieces makes the sprite that holds a wall's pieces, gives it to the
// wall and opens it, as one step: its tile first, since a sprite names its
// tile.
func (s *State) makePieces(ctx *frame.Context, wallID ids.ULID, held tiles.Definition) {
	size, ok := s.projectTileSize(ctx.Docs)
	if !ok {
		size = art.DefaultTileSize
	}
	tile, err := art.NewTile(size)
	if err != nil {
		ctx.Frame.Status(err.Error())

		return
	}
	data, err := tile.Encode()
	if err != nil {
		ctx.Frame.Status(err.Error())

		return
	}
	taken := names(s.entries(ctx.Docs, art.SpriteFormatName))
	name := held.Name
	if slices.Contains(taken, name) {
		name = uniqueName(held.Name, taken)
	}
	gesture := s.gesture()
	args := newDocument(art.TileFormatName, firstTile, ids.ULID{}, data)
	s.command(ctx, project.IndexID(), project.CreateEdit, gesture, args, func(result protocol.Result, _ error) {
		s.addPieces(ctx, wallID, held, name, gesture, result.Created)
	}, nil)
}

// addPieces makes the sprite of a wall's pieces around its first tile, then
// gives it to the wall and opens it. Refused, the tile is deleted again.
func (s *State) addPieces(
	ctx *frame.Context, wallID ids.ULID, held tiles.Definition, name, gesture string, tileID ids.ULID,
) {
	removeTile := func() {
		deletion := newDocument("", "", ids.ULID{}, nil).withID(tileID)
		s.command(ctx, project.IndexID(), project.DeleteEdit, gesture, deletion, nil, nil)
	}
	pieces := art.OneTile(tileID, ids.ULID{})
	pieces.Arrange = art.ArrangePieces
	data, err := pieces.Encode()
	if err != nil {
		ctx.Frame.Status(err.Error())
		removeTile()

		return
	}
	args := newDocument(art.SpriteFormatName, name, ids.ULID{}, data)
	s.command(ctx, project.IndexID(), project.CreateEdit, gesture, args, func(result protocol.Result, _ error) {
		s.subscribe(result.Created, ctx)
		set := definition.ArgsOf(held)
		set.Sprite = result.Created
		s.command(ctx, wallID, definition.SetEdit, gesture, set, func(protocol.Result, error) {
			ctx.Frame.Status("Made the pieces of “" + held.Name + "”. Draw the four in the Pixel editor.")
			ctx.Requests.Open(spriteView, result.Created, false)
		}, nil)
	}, removeTile)
}
