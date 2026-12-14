package browser

import (
	"fmt"
	"image"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/client"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// The Sprites and Palettes sections list the project's art, and the
// Settings row, the first in the list, holds its art settings. A sprite's
// tile is reached through its sprite, so tiles have no section.
const (
	sectionSprites  = sectionPrefix + "sprites"
	sectionPalettes = sectionPrefix + "palettes"
	settingsRow     = "settings"
	// newSprite, in New ▾, a right-click menu or the section's [+], asks
	// how a new sprite's tiles are arranged; an item that starts with
	// newSpritePrefix answers, and makes the sprite with its tiles
	// (increment 89).
	newSprite       = "new-sprite"
	newSpritePrefix = newSprite + ":"
	// firstTile names a new sprite's tile, which need only be unique within
	// its sprite.
	firstTile = "Tile 1"
	// The tile size field is this wide and holds this many bytes.
	tileSizeWidth = 64
	tileSizeBytes = 8
)

// settingsRows is the Settings row, showing the tile size. A search leaves
// it out unless its own words match.
func (s *State) settingsRows(docs frame.Docs, match matcher) []ui.Row {
	if match.active() && !match.words("Settings", "Tile size") {
		return nil
	}
	row := ui.NewRow(settingsRow, "Settings")
	row.Icon = ui.IconSettings
	if size, ok := s.projectTileSize(docs); ok {
		row.Detail = "Tile size " + strconv.Itoa(size)
	}

	return []ui.Row{row}
}

// projectTileSize reads the project's tile size from its art settings.
func (s *State) projectTileSize(docs frame.Docs) (int, bool) {
	size := 0
	docs.View(art.SettingsID(), func(document client.Document) {
		if settings, ok := document.Model.(*artplugin.SettingsDocument); ok {
			size = settings.Settings.TileSize
		}
	})

	return size, size > 0
}

// tileOf returns a sprite's tile.
func (s *State) tileOf(docs frame.Docs, spriteID ids.ULID) (ids.ULID, bool) {
	var tile ids.ULID
	docs.View(spriteID, func(document client.Document) {
		if sprite, ok := document.Model.(*artplugin.SpriteDocument); ok {
			tile = sprite.Sprite.Tile
		}
	})

	return tile, !tile.IsZero()
}

// everyProjectHolds reports a document every project holds: it keeps its
// name and cannot be deleted.
func everyProjectHolds(documentID ids.ULID) bool {
	return documentID == art.DefaultPaletteID() || documentID == art.SettingsID() || documentID == art.StandInsID()
}

// spriteKind is one way a new sprite's tiles are arranged, as New offers
// it: the arrangement, the end of its item's ID, its name, and what the
// status bar says of a sprite made that way.
type spriteKind struct {
	arrange         art.Arrangement
	id, label, made string
}

// spriteKinds are the five ways a new sprite's tiles are arranged, in the
// order New lists them. The arrangement is chosen here, when the sprite is
// made, and then stays: only a sprite of one tile can become another, once,
// in the Pixel editor.
func spriteKinds() []spriteKind {
	return []spriteKind{
		{arrange: art.ArrangeOne, id: "one", label: "One tile", made: "with one tile"},
		{arrange: art.ArrangePattern, id: "pattern", label: "A pattern", made: "a pattern, of one tile to start with"},
		{arrange: art.ArrangeRandom, id: "random", label: "Picked at random",
			made: "picked at random, with one tile to start with"},
		{arrange: art.ArrangePieces, id: "pieces", label: "A wall's pieces",
			made: "a wall's pieces, with four tiles to draw"},
		{arrange: art.ArrangeGroundPieces, id: "ground-pieces", label: "A ground's pieces",
			made: "a ground's pieces, with five tiles to draw"},
	}
}

// spriteItems lists the five as a menu's items.
func spriteItems() []ui.MenuItem {
	kinds := spriteKinds()
	items := make([]ui.MenuItem, 0, len(kinds))
	for _, kind := range kinds {
		items = append(items, ui.MenuItem{
			ID: newSpritePrefix + kind.id, Label: kind.label, Icon: ui.IconSprite, Disabled: false, Danger: false,
			Rule: false,
		})
	}

	return items
}

// askSpriteKind has a menu's Sprite open the five beside it, when the menu
// has one.
func (s *State) askSpriteKind(menu *ui.Menu) {
	menu.ClearSubs()
	for _, item := range menu.Items {
		if item.ID == newSprite {
			items := spriteItems()
			menu.SetSub(newSprite, items, ui.MenuWidth(items, s.theme))
		}
	}
}

// added makes what a section's [+] makes. The Sprites' first asks how the
// new sprite's tiles are arranged, in a menu of the five at the [+].
func (s *State) added(ctx *frame.Context, point image.Point, section string) {
	if section != sectionSprites {
		s.create(ctx, sectionNew(section))

		return
	}
	items := spriteItems()
	s.contextMenu.ClearSubs()
	s.contextMenu.Items, s.contextMenu.Width = items, ui.MenuWidth(items, s.theme)
	s.contextMenu.OpenAt(point, frame.AboveStatus(s.size))
	s.contextAt = point
}

// createSpriteKind makes a sprite arranged as an item of the five says,
// drawn to no template.
func (s *State) createSpriteKind(ctx *frame.Context, id string) {
	for _, kind := range spriteKinds() {
		if kind.id == id {
			s.createSprite(ctx, kind, ids.ULID{})
		}
	}
}

// createSpriteDrawnTo makes a sprite of one tile drawn to a template.
func (s *State) createSpriteDrawnTo(ctx *frame.Context, template ids.ULID) {
	s.createSprite(ctx, spriteKinds()[0], template)
}

// createSprite makes a sprite arranged a way, with the tiles it starts
// with at the project's tile size, drawn to a template or to none, as one
// undo step. The tiles are made first, since a sprite names its tiles: one
// called Tile 1, or a wall's four or a ground's five, each empty.
func (s *State) createSprite(ctx *frame.Context, kind spriteKind, template ids.ULID) {
	size, ok := s.projectTileSize(ctx.Docs)
	if !ok {
		size = art.DefaultTileSize
	}
	name := uniqueName("Sprite", names(s.entries(ctx.Docs, art.SpriteFormatName)))
	made := fmt.Sprintf("Created “%s”, %s, %d × %d pixels", name, kind.made, size, size)
	switch {
	case !template.IsZero():
		made = fmt.Sprintf("Created “%s”, drawn to %s, with one tile, %d × %d pixels", name,
			s.index(ctx.Docs).Name(template, "a template"), size, size)
	case kind.arrange == art.ArrangeOne:
		made = fmt.Sprintf("Created “%s” with one tile, %d × %d pixels", name, size, size)
	}
	sprite := newArt{
		name: name, folder: s.targetFolder(ctx.Docs, art.SpriteFormatName), gesture: s.gesture(), made: made,
		template: template, arrange: kind.arrange,
	}
	if count := art.StartTiles(kind.arrange); count > 1 {
		s.makeTiles(ctx, sprite.gesture, count, nil, func(tiles []ids.ULID) { s.addSprite(ctx, sprite, tiles) })

		return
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
	args := newDocument(art.TileFormatName, firstTile, ids.ULID{}, data)
	s.command(ctx, project.IndexID(), project.CreateEdit, sprite.gesture, args, func(result protocol.Result, _ error) {
		s.addSprite(ctx, sprite, []ids.ULID{result.Created})
	}, nil)
}

// newArt is a sprite on its way: its name and folder, the gesture that makes
// it with its tiles, what the status bar says once it is made, the template
// it is drawn to and how its tiles are arranged.
type newArt struct {
	name, folder, gesture, made string
	template                    ids.ULID
	arrange                     art.Arrangement
}

// addSprite makes the sprite that holds new tiles. When the sprite is
// refused, the tiles are deleted again, so no tile is left without a sprite.
func (s *State) addSprite(ctx *frame.Context, sprite newArt, tiles []ids.ULID) {
	gesture := sprite.gesture
	removeTiles := func() { s.deleteTiles(ctx, gesture, tiles) }
	started, err := art.Start(sprite.arrange, tiles, sprite.template)
	if err != nil {
		ctx.Frame.Status(err.Error())
		removeTiles()

		return
	}
	data, err := started.Encode()
	if err != nil {
		ctx.Frame.Status(err.Error())
		removeTiles()

		return
	}
	args := newDocument(art.SpriteFormatName, sprite.name, ids.ULID{}, data)
	args.Folder = sprite.folder
	s.command(ctx, project.IndexID(), project.CreateEdit, gesture, args, func(result protocol.Result, _ error) {
		s.list.Selected = result.Created.String()
		s.subscribe(result.Created, ctx)
		ctx.Frame.Status(sprite.made)
	}, removeTiles)
}

// syncSettings keeps the tile size, screen and walking pace fields showing
// what is saved; a project that sets no pace shows the one it walks at.
func (s *State) syncSettings(docs frame.Docs) {
	if size, ok := s.projectTileSize(docs); ok {
		s.tileSize.Field.SetSaved(strconv.Itoa(size))
	}
	if settings, ok := s.gameSettings(docs); ok {
		s.screenCols.Field.SetSaved(strconv.Itoa(settings.Columns))
		s.screenRows.Field.SetSaved(strconv.Itoa(settings.Rows))
		s.pace.Field.SetSaved(strconv.Itoa(settings.WalkingPace()))
	}
}

// layoutSettings places the settings' inspector: the tile size field, the
// screen's fields, the player's and the walking pace, and the save bar at
// the foot. What does not fit above the save bar scrolls, as a document's
// inspector does (increment 88).
func (s *State) layoutSettings(docs frame.Docs, left, width int) {
	top := nameFieldTop - s.scroll.offset
	s.tileSize.Rect = image.Rect(left, top, left+tileSizeWidth, top+ui.ButtonH)
	s.layoutScreen(left)
	bottom := frame.Inspector(s.size).Max.Y - ui.Inset
	s.save.Rect = image.Rect(left, bottom-ui.SaveBarHeight(width), left+width, bottom)
	s.save.Unsaved = s.Unsaved(docs)
	s.fitScroll(docs, s.paceBottom())
}

// commitTileSize saves the typed tile size, a whole number of pixels that a
// tile can be.
func (s *State) commitTileSize(ctx *frame.Context) {
	typed, changed := s.tileSize.Field.Commit()
	if !changed {
		s.focus.Set(nil)

		return
	}
	size, err := strconv.Atoi(strings.TrimSpace(typed))
	if err != nil || (art.Settings{TileSize: size}).Validate() != nil {
		s.tileSize.Field.Failed()
		ctx.Frame.Status(fmt.Sprintf("Enter a whole number of pixels from %d to %d", art.MinTileSize, art.MaxTileSize))

		return
	}
	s.command(ctx, art.SettingsID(), artplugin.TileSizeEdit, "", artplugin.TileSizeArgs{Size: size},
		func(protocol.Result, error) {
			s.focus.Set(nil)
			s.tileSize.Field.Revert()
			ctx.Frame.Status(fmt.Sprintf("Tile size set to %d. New sprites have tiles of this size.", size))
		},
		func() { s.tileSize.Field.Failed() })
}

// drawSettings draws the settings' inspector: the tile size and what it
// decides, and the game settings under it, clipped to what shows between
// the header and the save bar.
func (s *State) drawSettings(screen *ebiten.Image, docs frame.Docs, left int) {
	s.drawHeader(screen, ui.IconSettings, "Settings", art.SettingsName, left)
	body := s.bodyImage(screen)
	s.theme.Heading(body, "TILE SIZE", left, s.tileSize.Rect.Min.Y-ui.LineHeight)
	s.tileSize.Draw(body)
	s.theme.DrawText(body, "pixels square", s.tileSize.Rect.Max.X+ui.Gap*ui.Half,
		s.tileSize.Rect.Min.Y+(ui.ButtonH-ui.TextSize)/ui.Half-1, ui.ColorMuted())
	top := s.tileSize.Rect.Max.Y + ui.Gap
	for _, line := range []string{
		fmt.Sprintf("From %d to %d pixels.", art.MinTileSize, art.MaxTileSize),
		"A new sprite's tile is this size.", "Tiles of another size are flagged.",
	} {
		s.theme.DrawText(body, line, left, top, ui.ColorSubdued())
		top += ui.LineHeight
	}
	s.drawScreen(body, docs, left)
	s.drawThumb(screen)
	s.save.Draw(screen, s.theme)
}
