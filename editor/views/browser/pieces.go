package browser

import (
	"slices"
	"strconv"

	"github.com/bradhannah/berad-engine/editor/client"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/definition"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/editor/views/kinds"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// A wall's pieces (increment 73). A wall is drawn as four pieces, held as
// the tiles of a sprite arranged as Wall pieces. Its inspector says how
// many are drawn. Open its pieces makes that sprite, named as the wall,
// the first time, with a tile for each of the four, and opens it in the
// Pixel editor; Choose… gives the wall a sprite its author already has.
// A sprite is offered only to what it fits: a wall's pieces to a wall, and
// nothing else to one but a sprite of one tile.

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
// sprite shows one tile in every cell.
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
		return name + ": " + kinds.PiecesLine(sprite, kinds.Blank(docs))
	case sprite.Arrange == art.ArrangeOne:
		return name + ": one tile, in every cell"
	}

	return name + ": not a wall's pieces"
}

// shownLine says which sprite shows a definition that is not a wall, and
// of a ground's pieces how many of the five are drawn (increment 77).
func (s *State) shownLine(docs frame.Docs, held tiles.Definition) string {
	line := "Sprite: " + s.index(docs).Name(held.Sprite, "Broken: its sprite was deleted")
	if sprite, loaded := s.spriteHeld(docs, held.Sprite); loaded && sprite.Arrange == art.ArrangeGroundPieces {
		return line + " · " + kinds.PiecesLine(sprite, kinds.Blank(docs))
	}

	return line
}

// The groups a sprite is listed under when one is chosen for a
// definition.
const (
	groupPieces    = "Wall pieces"
	groupOneTile   = "One tile, shown in every cell of the wall"
	groupNotAWall  = "Not a wall's pieces: these cannot be chosen"
	groupWallsOnly = "A wall's pieces: for walls only"
	// groupGroundsOnly lists a ground's pieces for anything but a ground
	// (increment 77).
	groupGroundsOnly = "A ground's pieces: for grounds only"
	// groupCharactersOnly lists a character's facings for any definition
	// (increment 85).
	groupCharactersOnly = "A character's facings: for NPCs and the player only"
)

// spriteFits says whether a sprite can show a definition of a kind, and
// the group it is listed under when one is chosen: a wall takes a sprite
// arranged as a wall's pieces, or one of a single tile, which it shows in
// every cell; a ground takes any sprite but a wall's pieces, a ground's
// pieces among them (increment 77); anything else takes any sprite but
// pieces, a wall's or a ground's. No definition takes a character's
// facings, which are for an NPC or the player (increment 85).
func spriteFits(kind tiles.Kind, sprite art.Sprite) (string, bool) {
	pieces := sprite.Arrange == art.ArrangePieces
	switch {
	case sprite.Faced():
		return groupCharactersOnly, false
	case kind == tiles.KindWall && pieces:
		return groupPieces, true
	case kind == tiles.KindWall && sprite.Arrange == art.ArrangeOne && len(sprite.More) == 0:
		return groupOneTile, true
	case kind == tiles.KindWall:
		return groupNotAWall, false
	case pieces:
		return groupWallsOnly, false
	case sprite.Arrange == art.ArrangeGroundPieces && kind != tiles.KindGround:
		return groupGroundsOnly, false
	}

	return "", true
}

// chooseDefinitionSprite asks which sprite shows a definition, listing the
// project's sprites by whether they fit its kind: those that do first,
// each group under its heading, and those that do not last and greyed.
func (s *State) chooseDefinitionSprite(ctx *frame.Context, held tiles.Definition) {
	kind := held.Category.Kind()
	title, none := "Which sprite shows “"+held.Name+"”?", "No sprite: its flat colour"
	if kind == tiles.KindWall {
		title, none = "Which sprite holds the pieces of “"+held.Name+"”?", "None: its flat colour"
	}
	s.choose(ctx, npcChoice{
		title: title, list: spriteList, none: noDefinitionSprite, noneLabel: none, format: art.SpriteFormatName,
		icon: ui.IconSprite, kind: dialogDefinitionSprite,
	}, held.Sprite)
	grouped := map[string][]ui.Row{}
	for _, entry := range s.index(ctx.Docs).OfFormat(art.SpriteFormatName) {
		sprite, loaded := s.spriteHeld(ctx.Docs, entry.ID)
		group, fits := spriteFits(kind, sprite)
		row := ui.NewRow(entry.ID.String(), entry.Name)
		row.Icon, row.Muted = ui.IconSprite, loaded && !fits
		grouped[group] = append(grouped[group], row)
	}
	rows := []ui.Row{ui.NewRow(noDefinitionSprite, none)}
	for _, group := range []string{
		"", groupPieces, groupOneTile, groupNotAWall, groupWallsOnly, groupGroundsOnly, groupCharactersOnly,
	} {
		if len(grouped[group]) == 0 {
			continue
		}
		if group != "" {
			rows = append(rows, ui.NewHeading("group:"+group, group))
		}
		rows = append(rows, grouped[group]...)
	}
	s.dialog.List.Rows = rows
}

// refusedSprite says why a sprite cannot show a definition, or "" when it
// can.
func (s *State) refusedSprite(docs frame.Docs, held tiles.Definition, spriteID ids.ULID) string {
	sprite, loaded := s.spriteHeld(docs, spriteID)
	if spriteID.IsZero() || !loaded {
		return ""
	}
	kind := held.Category.Kind()
	if _, fits := spriteFits(kind, sprite); fits {
		return ""
	}
	name := s.index(docs).Name(spriteID, "That sprite")
	if sprite.Faced() {
		return "“" + name + "” is a character's facings, and “" + held.Name + "” is not a character. " +
			"Choose it for an NPC or the player."
	}
	if kind == tiles.KindWall {
		return "“" + name + "” is not a wall's pieces. Set it to Wall pieces in the Pixel editor, or choose one that is."
	}
	if sprite.Arrange == art.ArrangeGroundPieces {
		return "“" + name + "” is a ground's pieces, and “" + held.Name + "” is not a ground. Choose it for a ground."
	}

	return "“" + name + "” is a wall's pieces, and “" + held.Name + "” is not a wall. Choose it for a wall."
}

// openPieces opens the sprite that holds a wall's pieces in the Pixel
// editor. A wall with no sprite is given one first, named as the wall,
// with an empty tile for each of the four. A wall shown by a sprite of one
// tile has that tile become the piece that joins nothing, and the other
// three of the four made empty beside it.
func (s *State) openPieces(ctx *frame.Context, wallID ids.ULID, held tiles.Definition) {
	if held.Sprite.IsZero() {
		s.makePieces(ctx, wallID, held)

		return
	}
	sprite, loaded := s.spriteHeld(ctx.Docs, held.Sprite)
	if !loaded || sprite.Arrange != art.ArrangeOne || len(sprite.More) > 0 {
		ctx.Requests.Open(spriteView, held.Sprite, false)

		return
	}
	gesture, others := s.gesture(), art.TheFour()[1:]
	s.makeTiles(ctx, gesture, len(others), nil, func(made []ids.ULID) {
		args := artplugin.ArrangeArgs{
			Tiles: append([]ids.ULID{sprite.Tile}, made...), Arrange: art.ArrangePieces, Across: 0, Weights: nil,
			Shuffle: 0, Pieces: joinsOf(others),
		}
		s.command(ctx, held.Sprite, artplugin.ArrangeEdit, gesture, args, func(protocol.Result, error) {
			ctx.Requests.Open(spriteView, held.Sprite, false)
		}, func() { s.deleteTiles(ctx, gesture, made) })
	})
}

// joinsOf lists what pieces join, as a sprite saves it.
func joinsOf(pieces []tiles.Mask) []int {
	joins := make([]int, 0, len(pieces))
	for _, piece := range pieces {
		joins = append(joins, int(piece))
	}

	return joins
}

// makeTiles makes empty tiles of the project's tile size, one after
// another in a gesture, and hands them on; refused part-way, it deletes
// those it made.
func (s *State) makeTiles(ctx *frame.Context, gesture string, count int, made []ids.ULID, done func([]ids.ULID)) {
	if len(made) == count {
		done(made)

		return
	}
	size, ok := s.projectTileSize(ctx.Docs)
	if !ok {
		size = art.DefaultTileSize
	}
	tile, err := art.NewTile(size)
	if err != nil {
		ctx.Frame.Status(err.Error())
		s.deleteTiles(ctx, gesture, made)

		return
	}
	data, err := tile.Encode()
	if err != nil {
		ctx.Frame.Status(err.Error())
		s.deleteTiles(ctx, gesture, made)

		return
	}
	args := newDocument(art.TileFormatName, "Piece "+strconv.Itoa(len(made)+1), ids.ULID{}, data)
	s.command(ctx, project.IndexID(), project.CreateEdit, gesture, args, func(result protocol.Result, _ error) {
		s.makeTiles(ctx, gesture, count, append(made, result.Created), done)
	}, func() { s.deleteTiles(ctx, gesture, made) })
}

// deleteTiles deletes tiles made for a sprite that was then refused.
func (s *State) deleteTiles(ctx *frame.Context, gesture string, made []ids.ULID) {
	for _, tileID := range made {
		deletion := newDocument("", "", ids.ULID{}, nil).withID(tileID)
		s.command(ctx, project.IndexID(), project.DeleteEdit, gesture, deletion, nil, nil)
	}
}

// makePieces makes the sprite that holds a wall's pieces, gives it to the
// wall and opens it, as one step: its four tiles first, each empty and
// none made from another, since a sprite names its tiles.
func (s *State) makePieces(ctx *frame.Context, wallID ids.ULID, held tiles.Definition) {
	taken := names(s.entries(ctx.Docs, art.SpriteFormatName))
	name := held.Name
	if slices.Contains(taken, name) {
		name = uniqueName(held.Name, taken)
	}
	gesture, four := s.gesture(), art.TheFour()
	s.makeTiles(ctx, gesture, len(four), nil, func(made []ids.ULID) {
		pieces := art.OneTile(made[0], ids.ULID{})
		pieces.Arrange, pieces.More, pieces.Pieces = art.ArrangePieces, made[1:], joinsOf(four[1:])
		data, err := pieces.Encode()
		if err != nil {
			ctx.Frame.Status(err.Error())
			s.deleteTiles(ctx, gesture, made)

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
		}, func() { s.deleteTiles(ctx, gesture, made) })
	})
}
