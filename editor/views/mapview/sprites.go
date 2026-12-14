package mapview

import (
	"fmt"
	"image"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/client"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	gameplugin "github.com/bradhannah/berad-engine/editor/plugins/game"
	npcplugin "github.com/bradhannah/berad-engine/editor/plugins/npc"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/ui/pen"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/editor/views/kinds"
	"github.com/bradhannah/berad-engine/editor/views/tileart"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/game"
	"github.com/bradhannah/berad-engine/engine/ids"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// spriteArt is what the Map draws in place of a stand-in's flat colour, the
// player's disc or an NPC's token: a tile of its sprite, chosen under Shows
// in the Pixel editor or in the NPC's inspector. A sprite of several tiles
// shows on each cell the one that cell chooses, as a game does (increment
// 70). Each tile's picture is kept until the tile or a palette changes, so
// a stroke shows as it is drawn.
type spriteArt struct {
	pictures map[ids.ULID]*tileart.Picture
	// subscribed is the sprites, tiles and palettes subscribed to for the
	// art. One no longer in the project is forgotten, so that a document
	// deleted and then made again, as undo and redo do, is subscribed to
	// afresh: the orchestrator drops a deleted document's subscribers.
	subscribed map[ids.ULID]bool
	// shown is this frame's sprite by what it shows, a stand-in's ID,
	// art.Player or an NPC's key: only sprites whose tiles are all of the
	// project's tile size, which every zoom level scales uniformly. Art of
	// another size is not shown.
	shown map[string]art.Sprite
	// figures is this frame's figure by what it shows, art.Player or an
	// NPC's key, where a figure shows it and not one sprite (increment
	// 86). The sprite in each of its slots is in shown under the sprite's
	// own key.
	figures map[string]art.Figure
	// clock is the tick the frames of what a preview shows have turned
	// to, and turning whether the window shows a preview: a map being
	// edited shows each tile's first frame (increment 90). began is the
	// sprite each character shows and the tick it began to, so that its
	// frames turn from the first.
	clock   uint64
	turning bool
	began   map[string]beginning
	// turns remembers the order each tile's sequences show in (increment
	// 91).
	turns *art.Turns
}

// beginning is the sprite a character shows, by its key, and the tick it
// began to show it.
type beginning struct {
	key  string
	tick uint64
}

// since is how long ago that was at a tick of the clock.
func (b beginning) since(clock uint64) art.Since {
	return art.Since{Began: b.tick, Ticks: clock - b.tick}
}

// keepTime sets the tick the frames have turned to, while the window shows
// a preview; without one, every tile shows its first frame and no
// character is remembered.
func (a *spriteArt) keepTime(clock uint64, turning bool) {
	if !turning {
		clear(a.began)
	}
	a.clock, a.turning = clock, turning
}

// moved is the drawing a cell shows of one of a sprite's tiles: the tile
// itself, its first frame, or in a preview the frame the clock gives,
// which each cell counts from its own point when the sprite's cells keep
// their own time.
func (a *spriteArt) moved(sprite art.Sprite, tile ids.ULID, cell Cell) ids.ULID {
	if !a.turning {
		return tile
	}

	return a.turns.Moved(sprite, tile, sprite.CellClock(a.clock, cell.X, cell.Y))
}

// turned is the drawing a character shows of its sprite, kept under a key:
// its first tile, or in a preview the frame of it counted from when the
// character began to show that sprite, as it started to walk, stopped or
// turned.
func (a *spriteArt) turned(who, key string) ids.ULID {
	sprite := a.shown[key]
	if !a.turning {
		return sprite.Tile
	}
	began, known := a.began[who]
	if !known || began.key != key || began.tick > a.clock {
		began = beginning{key: key, tick: a.clock}
	}
	a.began[who] = began

	return a.turns.DrawingAt(sprite, 0, a.turns.Reads(sprite, 0, began.since(a.clock)))
}

// frameOf is which frame of its sprite a character was last drawn with,
// counted from zero, for what it is doing and the way it faces.
func (a *spriteArt) frameOf(who string, now doing) int {
	key, _, ok := a.slot(who, now)
	began := a.began[who]
	if !ok || !a.turning || began.key != key || began.tick > a.clock {
		return 0
	}

	return a.turns.FrameAt(a.shown[key], 0, a.turns.Reads(a.shown[key], 0, began.since(a.clock)))
}

// npcKey is what an NPC's art is kept under.
func npcKey(npcID ids.ULID) string { return "npc:" + npcID.String() }

// spriteKey is what the sprite in a figure's slot is kept under.
func spriteKey(sprite ids.ULID) string { return "sprite:" + sprite.String() }

// doing is what a character is doing and the way it faces, a step of one
// cell: what a figure goes by to choose a slot.
type doing struct {
	action art.Action
	faces  image.Point
}

// placed is a character where it is placed on a map: standing and facing
// south, the way it starts.
func placed() doing { return doing{action: art.ActionStand, faces: art.FacingSouth.Step()} }

// poseOf is what a preview's entity is doing: walking while a step of its
// is under way, and the way it faces.
func poseOf(entity protocol.PreviewEntity) doing {
	action := art.ActionStand
	if entity.Walking {
		action = art.ActionWalk
	}

	return doing{action: action, faces: image.Pt(entity.Faces[0], entity.Faces[1])}
}

// shownSprites returns what shows each stand-in, the player and every NPC
// placed on the zone's floors that has something: a sprite, or for the
// player and an NPC a figure (increment 86). During a preview it is what
// each NPC shows now, when its workflows have set it.
func (s *State) shownSprites(docs frame.Docs) map[string]ids.ULID {
	record := standInSprites(docs)
	if kinds.Owned(docs) {
		// A project with definitions of its own takes only the player's
		// sprite from the record of stand-in sprites (increment 71).
		player, shown := record[art.Player]
		record = kinds.Sprites(docs)
		if shown {
			record[art.Player] = player
		}
	}
	docs.View(game.SettingsID(), func(document client.Document) {
		// The player's sprite is chosen in the game's settings (increment
		// 71); the record of stand-in sprites shows the player only in a
		// project that has not been given its first definitions.
		if settings, ok := document.Model.(*gameplugin.SettingsDocument); ok && !settings.Settings.Player.IsZero() {
			record[art.Player] = settings.Settings.Player
		}
	})
	for _, npcID := range s.placedNPCs(docs) {
		docs.View(npcID, func(document client.Document) {
			if npcDoc, ok := document.Model.(*npcplugin.Document); ok && !npcDoc.NPC.Sprite.IsZero() {
				record[npcKey(npcID)] = npcDoc.NPC.Sprite
			}
		})
	}
	for _, entity := range s.liveNPCs() {
		if !entity.Sprite.IsZero() {
			record[npcKey(entity.NPC)] = entity.Sprite
		}
	}

	return record
}

// hasNPCSprite answers "npc-sprite:<NPC>=<sprite>", the sprite the named
// NPC shows now, or "none".
func (s *State) hasNPCSprite(state string, docs frame.Docs) bool {
	name, want, _ := strings.Cut(state, "=")
	shown := s.shownSprites(docs)
	for _, npcID := range s.placedNPCs(docs) {
		if s.names.Name(npcID, "") != name {
			continue
		}
		sprite, has := shown[npcKey(npcID)]

		return (!has && want == stateNone) || (has && s.names.Name(sprite, "") == want)
	}

	return false
}

// hasNPCFacing answers "npc-faces:<NPC>=<way>:<what>": the way the named
// NPC faces as the Map draws it now, "south", "west", "north" or "east",
// which is south where it is placed and the way it last stepped in a
// preview, and what shows for it. For an NPC a figure shows that is the
// slot whose sprite is drawn, with ":flipped" when it is turned over, as
// "west:walk:east:flipped" (increment 86); for one a sprite shows,
// "sprite", as "east:sprite".
func (s *State) hasNPCFacing(state string, docs frame.Docs) bool {
	name, want, _ := strings.Cut(state, "=")
	npcID, now, found := s.npcDoing(name, docs)

	return found && want == s.sprites.faces(npcKey(npcID), now)
}

// hasNPCFrame answers "npc-frame:<name>=<number>" for input scripts: the
// frame of its sprite the Map draws an NPC with now, counted from one,
// which is the first until a preview turns it (increment 90).
func (s *State) hasNPCFrame(state string, docs frame.Docs) bool {
	name, want, _ := strings.Cut(state, "=")
	npcID, now, found := s.npcDoing(name, docs)

	return found && want == strconv.Itoa(s.sprites.frameOf(npcKey(npcID), now)+1)
}

// npcDoing finds a placed NPC by its name, with what it is doing and the
// way it faces: standing and facing south where it is placed, or as a
// preview has it.
func (s *State) npcDoing(name string, docs frame.Docs) (ids.ULID, doing, bool) {
	for _, npcID := range s.placedNPCs(docs) {
		if s.names.Name(npcID, "") != name {
			continue
		}
		now := placed()
		for _, entity := range s.liveNPCs() {
			if entity.NPC == npcID {
				now = poseOf(entity)
			}
		}

		return npcID, now, true
	}

	return ids.ULID{}, placed(), false
}

// placedNPCs returns the NPCs placed on the zone's floors, each once.
func (s *State) placedNPCs(docs frame.Docs) []ids.ULID {
	var placed []ids.ULID
	for _, floorID := range s.floors {
		docs.View(floorID, func(document client.Document) {
			if floorDoc, ok := document.Model.(*tilefloor.Document); ok {
				for _, placement := range floorDoc.Floor.Placements() {
					if !slices.Contains(placed, placement.NPC) {
						placed = append(placed, placement.NPC)
					}
				}
			}
		})
	}

	return placed
}

func newSpriteArt() *spriteArt {
	return &spriteArt{
		pictures: map[ids.ULID]*tileart.Picture{}, subscribed: map[ids.ULID]bool{}, shown: map[string]art.Sprite{},
		figures: map[string]art.Figure{}, clock: 0, turning: false, began: map[string]beginning{},
		turns: art.NewTurns(),
	}
}

// standInSprites returns which sprite shows each stand-in.
func standInSprites(docs frame.Docs) map[string]ids.ULID {
	record := map[string]ids.ULID{}
	docs.View(art.StandInsID(), func(document client.Document) {
		if standIns, ok := document.Model.(*artplugin.StandInsDocument); ok {
			for _, standIn := range standIns.Sprites.StandIns() {
				record[standIn], _ = standIns.Sprites.Sprite(standIn)
			}
		}
	})

	return record
}

// spriteOf returns a sprite, once it is loaded.
func spriteOf(docs frame.Docs, sprite ids.ULID) (art.Sprite, bool) {
	var held art.Sprite
	docs.View(sprite, func(document client.Document) {
		if spriteDoc, ok := document.Model.(*artplugin.SpriteDocument); ok {
			held = spriteDoc.Sprite
		}
	})

	return held, !held.Tile.IsZero()
}

// figureOf returns a figure, once it is loaded, when that is what an ID
// names.
func figureOf(docs frame.Docs, figure ids.ULID) (art.Figure, bool) {
	held, found := art.NewFigure(), false
	docs.View(figure, func(document client.Document) {
		if figureDoc, ok := document.Model.(*artplugin.FigureDocument); ok {
			held, found = figureDoc.Figure, true
		}
	})

	return held, found
}

// projectTileSize returns the project's tile size, or the default until the
// art settings load.
func projectTileSize(docs frame.Docs) int {
	size := art.DefaultTileSize
	docs.View(art.SettingsID(), func(document client.Document) {
		if settings, ok := document.Model.(*artplugin.SettingsDocument); ok {
			size = settings.Settings.TileSize
		}
	})

	return size
}

// refresh redraws the art whose tile or palette changed, for what
// shownSprites returns: each sprite, and for a figure the sprite in each
// of its slots. It runs before the floors are drawn, since a document is
// viewed one at a time.
func (a *spriteArt) refresh(docs frame.Docs, tileSize int, sprites map[string]ids.ULID) {
	clear(a.shown)
	clear(a.figures)
	used := map[ids.ULID]bool{}
	for standIn, shownBy := range sprites {
		figure, isFigure := figureOf(docs, shownBy)
		if !isFigure {
			a.hold(docs, tileSize, standIn, shownBy, used)

			continue
		}
		a.figures[standIn] = figure
		for _, spriteID := range figure.Sprites() {
			a.hold(docs, tileSize, spriteKey(spriteID), spriteID, used)
		}
	}
	for tileID, picture := range a.pictures {
		if !used[tileID] {
			picture.Deallocate()
			delete(a.pictures, tileID)
		}
	}
}

// hold keeps a sprite under a key for this frame, once it and its tiles,
// with every frame of each, are loaded and all of the project's tile size,
// redrawing the pictures of those that changed and noting them as used.
func (a *spriteArt) hold(docs frame.Docs, tileSize int, key string, spriteID ids.ULID, used map[ids.ULID]bool) {
	sprite, ok := spriteOf(docs, spriteID)
	if !ok {
		return
	}
	whole := true
	for _, tileID := range sprite.Held() {
		used[tileID] = true
		picture, made := a.pictures[tileID]
		if !made {
			picture = tileart.NewPicture()
			a.pictures[tileID] = picture
		}
		whole = picture.Refresh(docs, tileID) && picture.Size() == tileSize && whole
	}
	if whole {
		a.shown[key] = sprite
	}
}

// image returns the art that shows a stand-in this frame, if a sprite does:
// its first tile, which is what a character shows. One a figure shows has
// what the figure shows standing and facing south.
func (a *spriteArt) image(standIn string) (*ebiten.Image, bool) {
	key, _, ok := a.slot(standIn, placed())
	if !ok {
		return nil, false
	}

	return a.pictures[a.shown[key].Tile].Image(), true
}

// pose is what a character shows: a picture, and whether it is drawn
// turned over left to right, as a figure's empty west or east slot shows
// its opposite (increment 86).
type pose struct {
	picture *ebiten.Image
	flipped bool
}

// pose returns what shows a character for what it is doing and the way it
// faces. One a figure shows has the sprite of that slot, or what an empty
// slot shows in its place, which may be turned over; a slot whose sprite
// is not held, or has nothing painted on it, counts as empty (increment
// 86). One a sprite shows has that sprite's first tile, as image does,
// whatever it is doing and whichever way it faces. In a preview the tile's
// frames turn, from the first when the character begins to show the sprite
// (increment 90).
func (a *spriteArt) pose(standIn string, now doing) (pose, bool) {
	key, flipped, ok := a.slot(standIn, now)
	if !ok {
		return pose{picture: nil, flipped: false}, false
	}

	return pose{picture: a.pictures[a.turned(standIn, key)].Image(), flipped: flipped}, true
}

// slot is the key of the sprite that shows a character for what it is
// doing and the way it faces, and whether it is drawn turned over.
func (a *spriteArt) slot(standIn string, now doing) (string, bool, bool) {
	figure, isFigure := a.figures[standIn]
	if !isFigure {
		_, ok := a.shown[standIn]

		return standIn, false, ok
	}
	shown, ok := figure.Shows(art.Slot{Action: now.action, Facing: art.FacingOf(now.faces)}, a.undrawn)

	return spriteKey(shown.Sprite), shown.Flipped, ok
}

// undrawn reports a sprite in a figure's slot that shows nothing: one not
// held this frame, or one whose first tile has nothing painted on it.
func (a *spriteArt) undrawn(sprite ids.ULID) bool {
	held, ok := a.shown[spriteKey(sprite)]

	return !ok || a.blank(held.Tile)
}

// faces says what shows a character for what it is doing and the way it
// faces, for input scripts, as the game's own screen says it: the facing,
// then for one a figure shows the slot whose sprite is drawn, with
// ":flipped" when it is turned over, and for one a sprite shows "sprite".
// It is empty when nothing shows it.
func (a *spriteArt) faces(standIn string, now doing) string {
	facing := art.FacingOf(now.faces)
	if figure, isFigure := a.figures[standIn]; isFigure {
		shown, ok := figure.Shows(art.Slot{Action: now.action, Facing: facing}, a.undrawn)
		if !ok {
			return ""
		}

		return shown.Said(facing)
	}
	if _, ok := a.shown[standIn]; !ok {
		return ""
	}

	return art.SaidOfOneSprite(facing)
}

// piecePart is a part of a cell drawn from pieces: a rectangle of the
// cell, in the art's own pixels, and where in one of its sprite's pictures
// that much is taken from.
type piecePart struct {
	picture *ebiten.Image
	rect    image.Rectangle
	from    image.Point
}

// source is the rectangle of its picture a part shows.
func (p piecePart) source() image.Rectangle {
	return image.Rectangle{Min: p.from, Max: p.from.Add(p.rect.Size())}
}

// blank reports whether a tile's picture has nothing painted on it: a
// wall's piece still empty is shown as the piece that joins nothing.
func (a *spriteArt) blank(tile ids.ULID) bool {
	picture, held := a.pictures[tile]

	return held && picture.Blank()
}

// pieces returns what a cell of a wall shows for what it joins, when a
// sprite arranged as a wall's pieces shows the stand-in (increment 73).
func (a *spriteArt) pieces(standIn string, joins tiles.Mask, tileSize int, cell Cell) ([]piecePart, bool) {
	sprite, ok := a.shown[standIn]
	if !ok || sprite.Arrange != art.ArrangePieces {
		return nil, false
	}

	return a.parts(sprite, cell, sprite.PieceParts(joins, tileSize, a.blank))
}

// groundPieces returns what a cell of a ground shows for the neighbours
// that are more of it, when a sprite arranged as pieces shows the stand-in
// (increment 77). A wall's pieces shown by a ground are read as a
// ground's.
func (a *spriteArt) groundPieces(
	standIn string, around [floor.Quarters]tiles.Mask, tileSize int, cell Cell,
) ([]piecePart, bool) {
	sprite, ok := a.shown[standIn]
	if !ok || !sprite.Pieced() {
		return nil, false
	}

	return a.parts(sprite, cell, sprite.GroundQuarterParts(around, tileSize, a.blank))
}

// groundPlain returns what shows a ground drawn as pieces where it has no
// neighbours to go by, behind a wall or under another ground's edge
// (increment 77): as much as lies in a rectangle of the cell of what a cell
// with more of the same all round shows.
func (a *spriteArt) groundPlain(
	standIn string, within image.Rectangle, tileSize int, cell Cell,
) ([]piecePart, bool) {
	sprite, ok := a.shown[standIn]
	if !ok || !sprite.Pieced() {
		return nil, false
	}

	return a.parts(sprite, cell, art.PartsWithin(sprite.PlainParts(tileSize, a.blank), within))
}

// parts returns the pictures of a cell's pieces, when all are held: each
// from the drawing its tile shows on that cell.
func (a *spriteArt) parts(sprite art.Sprite, cell Cell, pieces []art.PiecePart) ([]piecePart, bool) {
	parts := make([]piecePart, 0, len(pieces))
	for _, piece := range pieces {
		picture, held := a.pictures[a.moved(sprite, piece.Tile, cell)]
		if !held {
			return nil, false
		}
		parts = append(parts, piecePart{picture: picture.Image(), rect: piece.Rect, from: piece.From})
	}

	return parts, true
}

// groundPieceNames names which of its sprite's pieces each quarter of a
// ground's cell shows, for input scripts, as pieceNames does for a wall:
// one name for a piece used whole, or four. A quarter that shows the
// middle of a piece, for a Middle not yet drawn, is named "mid-" and the
// piece.
func (a *spriteArt) groundPieceNames(standIn string, around [floor.Quarters]tiles.Mask, tileSize int) string {
	sprite, ok := a.shown[standIn]
	if !ok || !sprite.Pieced() {
		return ""
	}
	var from []string
	for _, part := range sprite.GroundQuarterParts(around, tileSize, a.blank) {
		for piece, called := range pieceWords() {
			if tile, drawn := sprite.PieceTile(piece); !drawn || tile != part.Tile {
				continue
			}
			if part.From != part.Rect.Min {
				called = "mid-" + called
			}
			from = append(from, called)
		}
	}

	return strings.Join(from, ",")
}

// pieceWords is what input scripts call the pieces an author draws: a
// wall's four, and a ground's Middle.
func pieceWords() map[tiles.Mask]string {
	return map[tiles.Mask]string{
		art.PieceAlone: "alone", art.PieceAcross: "across", art.PieceDown: "down", art.PieceCross: "cross",
		art.PieceMiddle: "middle",
	}
}

// pieceNames names the pieces a wall's cell is put together from, for
// input scripts: one name for a piece used whole, or the four its quarters
// come from, top-left, top-right, bottom-left then bottom-right.
func (a *spriteArt) pieceNames(standIn string, joins tiles.Mask, tileSize int) string {
	sprite, ok := a.shown[standIn]
	if !ok || sprite.Arrange != art.ArrangePieces {
		return ""
	}
	var from []string
	for _, part := range sprite.PieceParts(joins, tileSize, a.blank) {
		name := "hand"
		for piece, called := range pieceWords() {
			if tile, drawn := sprite.PieceTile(piece); drawn && tile == part.Tile {
				name = called
			}
		}
		from = append(from, name)
	}

	return strings.Join(from, ",")
}

// chip returns the art a definition's chip shows in the list a tool paints
// with (increment 72): its sprite's first tile, or nil for its flat colour.
func (a *spriteArt) chip(standIn string) *ebiten.Image {
	sprite, ok := a.shown[standIn]
	if !ok {
		return nil
	}
	picture, held := a.pictures[sprite.Tile]
	if !held {
		return nil
	}

	return picture.Image()
}

// imageAt returns the art that shows a stand-in on a cell: the tile of its
// sprite that cell chooses, by the sprite's pattern or at random, and in a
// preview the frame of it the clock gives.
func (a *spriteArt) imageAt(standIn string, cell Cell) (*ebiten.Image, bool) {
	sprite, ok := a.shown[standIn]
	if !ok {
		return nil, false
	}

	return a.pictures[a.moved(sprite, sprite.TileAt(cell.X, cell.Y), cell)].Image(), true
}

// frameAt answers "frame-at:<stand-in>:<col>,<row>=<number>" for input
// scripts: whether that cell shows that frame, counted from one, of the
// tile of the stand-in's sprite it chooses.
func (a *spriteArt) frameAt(value string) bool {
	where, want, _ := strings.Cut(value, "=")
	standIn, cell, _ := strings.Cut(where, ":")
	sprite, shown := a.shown[standIn]
	var col, row int
	if _, err := fmt.Sscanf(cell, "%d,%d", &col, &row); err != nil || !shown {
		return false
	}
	frame := 0
	if a.turning {
		frame = a.turns.FrameAt(sprite, sprite.IndexAt(col, row), sprite.CellClock(a.clock, col, row))
	}

	return strconv.Itoa(frame+1) == want
}

// tileAt answers "tile-at:<stand-in>:<col>,<row>=<number>" for input scripts:
// whether that cell shows that tile of the stand-in's sprite, counted from
// one.
func (a *spriteArt) tileAt(value string) bool {
	where, want, _ := strings.Cut(value, "=")
	standIn, cell, _ := strings.Cut(where, ":")
	sprite, shown := a.shown[standIn]
	var col, row int
	if _, err := fmt.Sscanf(cell, "%d,%d", &col, &row); err != nil || !shown {
		return false
	}

	return strconv.Itoa(sprite.IndexAt(col, row)+1) == want
}

// artParts is how many parts "art:" names after it: a stand-in, a pixel and
// a colour.
const artParts = 3

// hasPixel answers "art:<stand-in>:<col>,<row>:#RRGGBB" for input scripts:
// whether the art drawn for a stand-in has that colour at one of its pixels,
// whatever its opacity, or "clear".
func (a *spriteArt) hasPixel(value string) bool {
	parts := strings.Split(value, ":")
	if len(parts) != artParts {
		return false
	}
	sprite, shown := a.shown[parts[0]]
	if !shown {
		return false
	}
	picture := a.pictures[sprite.Tile]
	var col, row int
	if _, err := fmt.Sscanf(parts[1], "%d,%d", &col, &row); err != nil {
		return false
	}
	pixel, inside := picture.Pixel(col, row)
	if !inside {
		return false
	}
	if pixel.A == 0 {
		return parts[2] == "clear"
	}

	return strings.EqualFold(parts[2], fmt.Sprintf("#%02X%02X%02X", pixel.R, pixel.G, pixel.B))
}

// syncArt subscribes to the art the Map draws: the art settings for the tile
// size, the record of which sprite shows each stand-in and the player, the
// NPCs placed on the zone's floors, and each of those sprites with its tile
// and palettes, or for a figure the sprite in each of its slots. A sprite
// deleted since it was chosen is left alone, and its stand-in keeps its
// flat colour.
func (s *State) syncArt(ctx *frame.Context) {
	s.subscribe(art.SettingsID(), ctx)
	s.subscribe(art.StandInsID(), ctx)
	var index *project.Index
	ctx.Docs.View(project.IndexID(), func(document client.Document) {
		if found, ok := document.Model.(*project.Index); ok {
			index = found
		}
	})
	if index == nil {
		return
	}
	exists := func(id ids.ULID) bool {
		_, found := index.Entry(id)

		return found
	}
	for _, npcID := range s.placedNPCs(ctx.Docs) {
		if exists(npcID) {
			s.subscribe(npcID, ctx)
		}
	}
	for _, definitionID := range kinds.Watched(ctx.Docs) {
		s.subscribe(definitionID, ctx)
	}
	for gone := range s.sprites.subscribed {
		if !exists(gone) {
			delete(s.sprites.subscribed, gone)
			delete(s.subs, gone)
		}
	}
	shows := func(document ids.ULID) {
		s.sprites.subscribed[document] = true
		s.subscribe(document, ctx)
	}
	for _, shownBy := range s.shownSprites(ctx.Docs) {
		if !exists(shownBy) {
			continue
		}
		shows(shownBy)
		// What shows a character may be a figure: the sprite in each of
		// its slots is then shown too (increment 86).
		figure, isFigure := figureOf(ctx.Docs, shownBy)
		if !isFigure {
			showTiles(ctx.Docs, shownBy, exists, shows)

			continue
		}
		for _, spriteID := range figure.Sprites() {
			if exists(spriteID) {
				shows(spriteID)
				showTiles(ctx.Docs, spriteID, exists, shows)
			}
		}
	}
}

// showTiles has shows take each tile of a sprite that the project holds,
// with every frame of each, and each palette one is painted from.
func showTiles(docs frame.Docs, spriteID ids.ULID, exists func(ids.ULID) bool, shows func(ids.ULID)) {
	sprite, ok := spriteOf(docs, spriteID)
	if !ok {
		return
	}
	for _, tileID := range sprite.Held() {
		if !exists(tileID) {
			continue
		}
		shows(tileID)
		for _, paletteID := range tileart.Palettes(docs, tileID) {
			if exists(paletteID) {
				shows(paletteID)
			}
		}
	}
}

// drawSprite draws a stand-in's art to fill a cell: magnified by a whole
// number without smoothing, or reduced smoothly. alpha fades it, as for the
// floor below.
func drawSprite(area, picture *ebiten.Image, rect image.Rectangle, alpha uint8) {
	drawSpritePart(area, picture, picture.Bounds(), rect, alpha)
}

// drawPose draws what a character shows to fill a cell, as drawSprite
// does, turned over left to right when the pose is.
func drawPose(area *ebiten.Image, shown pose, rect image.Rectangle, alpha uint8) {
	if !shown.flipped {
		drawSprite(area, shown.picture, rect, alpha)

		return
	}
	source := shown.picture.Bounds()
	if source.Empty() || rect.Empty() {
		return
	}
	var place ebiten.DrawImageOptions
	across := float64(rect.Dx()) / float64(source.Dx())
	down := float64(rect.Dy()) / float64(source.Dy())
	place.GeoM.Scale(-across, down)
	place.GeoM.Translate(float64(rect.Max.X), float64(rect.Min.Y))
	if min(across, down)*pen.Scale() < 1 {
		place.Filter = ebiten.FilterLinear
	}
	place.ColorScale.ScaleAlpha(float32(alpha) / fullAlpha)
	pen.DrawImage(area, shown.picture, &place)
}

// drawSpritePart draws part of a stand-in's art, source in the art's own
// pixels, to fill part of a cell, as drawSprite draws the whole: behind a
// wall a ground shows a quarter at a time (increment 68).
func drawSpritePart(area, picture *ebiten.Image, source, rect image.Rectangle, alpha uint8) {
	piece, ok := picture.SubImage(source).(*ebiten.Image)
	if !ok || source.Empty() || rect.Empty() {
		return
	}
	var place ebiten.DrawImageOptions
	across := float64(rect.Dx()) / float64(source.Dx())
	down := float64(rect.Dy()) / float64(source.Dy())
	place.GeoM.Scale(across, down)
	place.GeoM.Translate(float64(rect.Min.X), float64(rect.Min.Y))
	if min(across, down)*pen.Scale() < 1 {
		place.Filter = ebiten.FilterLinear
	}
	place.ColorScale.ScaleAlpha(float32(alpha) / fullAlpha)
	pen.DrawImage(area, piece, &place)
}

// showsPiece answers "piece:<col>,<row>=<names>" for input scripts: whether
// the wall on that cell shows the piece named, as "across", or is put
// together from the four named for its quarters, as
// "alone,across,down,cross"; "hand" is a piece drawn by hand.
func (s *State) showsPiece(value string, docs frame.Docs) bool {
	where, want, _ := strings.Cut(value, "=")
	var col, row int
	if _, err := fmt.Sscanf(where, "%d,%d", &col, &row); err != nil {
		return false
	}
	shows := false
	docs.View(s.floor, func(document client.Document) {
		floorDoc, ok := document.Model.(*tilefloor.Document)
		if !ok || !floorDoc.Floor.In(col, row) {
			return
		}
		top, _ := floorDoc.Floor.Top(col, row) //nolint:errcheck // The cell is on the floor.
		shows = s.sprites.pieceNames(top, floorDoc.Floor.Joins(col, row), s.camera.tile) == want
	})

	return shows
}

// cellOf reads where an input script asks about: "<col>,<row>", or
// "<layer>@<col>,<row>" for one layer by its ID.
func cellOf(where string) (string, int, int, bool) {
	layer, cell, named := strings.Cut(where, "@")
	if !named {
		layer, cell = "", where
	}
	var col, row int
	if _, err := fmt.Sscanf(cell, "%d,%d", &col, &row); err != nil {
		return "", 0, 0, false
	}

	return layer, col, row, true
}

// showsEdge answers "ground-piece:<col>,<row>=<names>" for input scripts,
// of a ground drawn as pieces: whether the cell shows the piece named, as
// "middle", or the four named for its quarters, as
// "alone,across,down,middle". It is asked of the ground that counts, on the
// highest layer that holds one, or with "<layer>@" before the cell, of that
// layer's.
func (s *State) showsEdge(value string, docs frame.Docs) bool {
	where, want, _ := strings.Cut(value, "=")
	layer, col, row, ok := cellOf(where)
	if !ok {
		return false
	}
	shows := false
	docs.View(s.floor, func(document client.Document) {
		floorDoc, ok := document.Model.(*tilefloor.Document)
		if !ok || !floorDoc.Floor.Open(col, row) {
			return
		}
		if layer == "" {
			layer = floorDoc.Floor.GroundLayerOf(col, row)
		}
		ground, err := floorDoc.Floor.GroundOn(layer, col, row)
		if err != nil {
			return
		}
		shows = s.sprites.groundPieceNames(ground, floorDoc.Floor.GroundJoins(layer, col, row), s.camera.tile) == want
	})

	return shows
}

// The states input scripts ask of a cell's layers: the piece a ground drawn
// as pieces shows, and what a layer holds.
const (
	groundPieceState = "ground-piece"
	onState          = "on"
)

// showsOn answers "on:<layer>@<col>,<row>=<what>" for input scripts:
// whether the cell holds that on the layer with that ID (increment 78), a
// ground on a ground layer, what stands on it on "top", or its pickup on
// "things". Nothing after the "=" asks that the layer holds nothing there.
func (s *State) showsOn(value string, docs frame.Docs) bool {
	where, want, _ := strings.Cut(value, "=")
	layer, col, row, ok := cellOf(where)
	if !ok || layer == "" {
		return false
	}
	shows := false
	docs.View(s.floor, func(document client.Document) {
		if floorDoc, isFloor := document.Model.(*tilefloor.Document); isFloor {
			held, err := floorDoc.Floor.On(layer, col, row)
			shows = err == nil && held == want
		}
	})

	return shows
}

// showsBehind answers "behind:<col>,<row>=<four grounds>" for input
// scripts: whether the cell shows those grounds in its quarters, top-left,
// top-right, bottom-left then bottom-right, with commas between them. It is
// asked of the first ground layer, or with "<layer>@" before the cell, of
// that layer.
func (s *State) showsBehind(value string, docs frame.Docs) bool {
	where, want, _ := strings.Cut(value, "=")
	layer, col, row, ok := cellOf(where)
	if !ok {
		return false
	}
	if layer == "" {
		layer = tilefloor.LayerGround
	}
	shows := false
	docs.View(s.floor, func(document client.Document) {
		if floorDoc, ok := document.Model.(*tilefloor.Document); ok {
			grounds := floorDoc.Floor.GroundBehind(layer, col, row)
			shows = strings.Join(grounds[:], ",") == want
		}
	})

	return shows
}

// hasArt answers input scripts waiting for the Map's art:
// "sprite:<stand-in>" once a sprite's tile is drawn in its place,
// "tile-at:<stand-in>:<col>,<row>=<number>" for the tile a cell shows,
// "art:<stand-in>:<col>,<row>:<colour>" once that tile has the colour at a
// pixel, "on:<layer>@<col>,<row>=<what>" for what a cell holds on a layer,
// "npc-sprite:<NPC>=<sprite>" (see hasNPCSprite),
// "npc-faces:<NPC>=<way>:<what>" (see hasNPCFacing),
// "frame-at:<stand-in>:<col>,<row>=<number>" for the frame of its tile a
// cell shows and "npc-frame:<NPC>=<number>" (see hasNPCFrame).
func (s *State) hasArt(state string, docs frame.Docs) bool {
	kind, value, _ := strings.Cut(state, ":")
	if kind == "behind" {
		return s.showsBehind(value, docs)
	}
	if kind == "tile-at" {
		return s.sprites.tileAt(value)
	}
	if kind == "piece" {
		return s.showsPiece(value, docs)
	}
	if kind == groundPieceState {
		return s.showsEdge(value, docs)
	}
	if kind == onState {
		return s.showsOn(value, docs)
	}
	if kind == "npc-sprite" {
		return s.hasNPCSprite(value, docs)
	}
	if kind == "npc-faces" {
		return s.hasNPCFacing(value, docs)
	}
	if kind == "npc-frame" {
		return s.hasNPCFrame(value, docs)
	}
	if kind == "sprite" {
		_, shown := s.sprites.image(value)

		return shown
	}
	if kind == "frame-at" {
		return s.sprites.frameAt(value)
	}

	return s.sprites.hasPixel(value)
}
