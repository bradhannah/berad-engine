// Package gameload gathers what a game plays from a project's documents
// (increment 62): the game settings, the start's zone and its floors, the
// NPCs placed on them, their behaviours and the workflows those call, the
// values and signals the project declares, and the art they show. It reads
// through a Source, which says of each document whether it has it yet, so the
// editor's Play tab, whose documents arrive one at a time, and a game reading
// a project folder gather the same thing by the same rules.
package gameload

import (
	"encoding/json"
	"slices"

	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/game"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/npc"
	"github.com/bradhannah/berad-engine/engine/tilefloor"
	"github.com/bradhannah/berad-engine/engine/tiles"
	flow "github.com/bradhannah/berad-engine/engine/workflow"
	"github.com/bradhannah/berad-engine/engine/worldstate"
	"github.com/bradhannah/berad-engine/engine/zone"
)

// State says whether a source has a document.
type State int

// What a source says of a document: the project holds none such, it holds
// one that has not arrived yet, or here it is.
const (
	Missing State = iota
	Waiting
	Held
)

// Document is a document as a source shows it: its name, and its content as
// the engine reads it, such as a *zone.Zone or an npc.NPC.
type Document struct {
	Name  string
	Value any
}

// Source is a project's documents. View shows one for as long as show runs:
// nothing of it may be kept past the call without copying it, and show must
// not ask the source for anything, as an editor window's documents cannot be
// viewed from inside a view. Name names a document, "" for one the project
// lacks. List lists the documents of a format, in a steady order.
type Source interface {
	View(id ids.ULID, show func(Document)) State
	Name(id ids.ULID) string
	List(format string) []ids.ULID
}

// Loaded is what a game plays and shows.
type Loaded struct {
	// Project is what the game runtime plays. Its clock's start and its seed
	// are left for whoever starts the game.
	Project game.Project
	// TileSize is the project's tile size, in pixels.
	TileSize int
	// Tiles is the tile that shows each stand-in, the player, each NPC under
	// its NPCKey, and each sprite a workflow switches an NPC to under its
	// SpriteKey.
	Tiles map[string]ids.ULID
	// Sprites is the sprite that shows each of them, under the same keys:
	// its first tile is the one in Tiles, and a ground or a thing on a cell
	// shows whichever of its tiles the cell chooses (increment 70).
	Sprites map[string]art.Sprite
	// Figures is the figure that shows the player, an NPC or what a
	// workflow switches an NPC to, under the same keys, where a figure
	// shows it and not one sprite (increment 86). The sprite in each of a
	// figure's slots is in Sprites under its SpriteKey, with its tile in
	// Tiles, and Tiles has under the figure's own key the first tile of
	// what it shows standing and facing south.
	Figures map[string]art.Figure
	// NPCSprites is the sprite, or the figure, each NPC shows as its
	// details name it.
	NPCSprites map[ids.ULID]ids.ULID
	// Cues are the cues the workflows' Play sounds play, to have ready before
	// an NPC reaches them.
	Cues []string
}

// NPCKey is what an NPC's art is kept under.
func NPCKey(npcID ids.ULID) string { return "npc:" + npcID.String() }

// SpriteKey is what a sprite a workflow switches an NPC to is kept under,
// and a sprite in a figure's slot; a figure a workflow switches an NPC to
// is kept under its own ID the same way.
func SpriteKey(sprite ids.ULID) string { return "sprite:" + sprite.String() }

// loader gathers a game's documents; ready turns false when one the project
// holds has not arrived.
type loader struct {
	source   Source
	ready    bool
	standIns map[string]ids.ULID
	// owns is whether the project has definitions of its own.
	owns bool
}

// Load gathers what a game plays. It reports false while a document the
// project holds has not arrived; what it returns then is not complete. A
// document deleted since something named it is skipped. from, when not nil,
// puts the player there in place of the player start.
func Load(source Source, from *game.Start) (Loaded, bool) {
	loaded := Loaded{
		Project: game.Project{
			Settings: game.DefaultSettings(), Zone: nil, Floors: map[ids.ULID]*tilefloor.Floor{}, Definitions: nil,
			NPCs: map[ids.ULID]npc.NPC{}, Workflows: map[ids.ULID]*flow.Workflow{}, Values: nil, Seconds: 0, Seed: 0,
			Names: NewNames(source), Signals: nil,
		},
		TileSize: art.DefaultTileSize, Tiles: map[string]ids.ULID{}, Sprites: map[string]art.Sprite{},
		Figures: map[string]art.Figure{}, NPCSprites: map[ids.ULID]ids.ULID{}, Cues: nil,
	}
	load := &loader{source: source, ready: true, standIns: map[string]ids.ULID{}, owns: false}
	load.settings(&loaded.Project, from)
	// The values are asked for before the workflows that read them. A source
	// whose documents arrive in the order they were asked for, as an editor
	// window's do, then never shows a workflow before the values it reads
	// are declared, so a game that runs while it is still being gathered,
	// as a preview does, finds them (increment 63).
	load.values(&loaded.Project)
	load.zone(&loaded.Project)
	load.definitions(&loaded.Project)
	load.layers(&loaded.Project)
	load.npcs(&loaded)
	loaded.TileSize = load.art()
	load.shown(&loaded)
	loaded.Cues = cuesOf(loaded.Project.Workflows)

	return loaded, load.ready
}

// need shows a document the project holds and reports whether it has
// arrived; one it does not hold is skipped.
func (l *loader) need(documentID ids.ULID, show func(Document)) bool {
	if documentID.IsZero() {
		return false
	}
	switch l.source.View(documentID, show) {
	case Held:
		return true
	case Waiting:
		l.ready = false
	case Missing:
	}

	return false
}

func (l *loader) settings(project *game.Project, from *game.Start) {
	l.need(game.SettingsID(), func(document Document) {
		if settings, ok := document.Value.(game.Settings); ok {
			project.Settings = settings
			if !settings.Player.IsZero() {
				l.standIns[art.Player] = settings.Player
			}
		}
	})
	if from != nil {
		project.Settings.Start = *from
	}
}

// zone reads the start's zone and its floors.
func (l *loader) zone(project *game.Project) {
	start := project.Settings.Start
	if start.IsZero() {
		return
	}
	l.need(start.Zone, func(document Document) {
		if held, ok := document.Value.(*zone.Zone); ok {
			project.Zone = held.Clone()
		}
	})
	if project.Zone == nil {
		return
	}
	for _, floorID := range project.Zone.Floors() {
		l.need(floorID, func(document Document) {
			if held, ok := document.Value.(*tilefloor.Floor); ok {
				project.Floors[floorID] = held.Clone()
			}
		})
	}
}

// definitions reads the project's own definitions and gives them to its
// floors, which are then read by them, and notes the sprite that shows
// each. A project that has made none leaves its floors to the built-in
// stand-ins and its sprites to the record of which shows each stand-in, as
// before increment 71.
func (l *loader) definitions(project *game.Project) {
	listed := l.source.List(tiles.FormatName)
	if len(listed) == 0 {
		return
	}
	l.owns = true
	held := make([]tiles.Definition, 0, len(listed))
	for _, documentID := range listed {
		l.need(documentID, func(document Document) {
			definition, ok := document.Value.(tiles.Definition)
			if !ok {
				return
			}
			definition = definition.Held(documentID, document.Name)
			held = append(held, definition)
			if !definition.Sprite.IsZero() {
				l.standIns[definition.ID] = definition.Sprite
			}
		})
	}
	project.Definitions = tiles.NewSet(held)
	for _, floor := range project.Floors {
		floor.Use(project.Definitions)
	}
}

// layers gives the project's layers to its floors, which are then drawn
// and walked by them, and moves a pickup a floor still keeps where walls
// stand to the layer of things (increment 78). A project that holds no
// list is read by the layers every project starts with.
func (l *loader) layers(project *game.Project) {
	layers := tilefloor.StartingLayers()
	l.need(tilefloor.LayersID(), func(document Document) {
		if held, ok := document.Value.(tilefloor.Layers); ok {
			layers = held
		}
	})
	for _, floor := range project.Floors {
		floor.UseLayers(layers.Grounds())
		floor.SettlePickups(nil)
	}
}

// npcs reads the NPCs placed on the zone's floors, their behaviours, the
// zone's loop and the workflows those call, in turn.
func (l *loader) npcs(loaded *Loaded) {
	project := &loaded.Project
	for _, placed := range project.Floors {
		for _, placement := range placed.Placements() {
			if _, read := project.NPCs[placement.NPC]; read {
				continue
			}
			l.need(placement.NPC, func(document Document) {
				if held, ok := document.Value.(npc.NPC); ok {
					project.NPCs[placement.NPC] = held
				}
			})
		}
	}
	var waiting []ids.ULID
	for _, definition := range project.NPCs {
		waiting = append(waiting, definition.Behaviour)
	}
	if project.Zone != nil {
		waiting = append(waiting, project.Zone.Loop)
	}
	for len(waiting) > 0 {
		workflowID := waiting[0]
		waiting = waiting[1:]
		if _, read := project.Workflows[workflowID]; read {
			continue
		}
		l.need(workflowID, func(document Document) {
			if held, ok := document.Value.(*flow.Workflow); ok {
				project.Workflows[workflowID] = held.Clone()
			}
		})
		if held, ok := project.Workflows[workflowID]; ok {
			waiting = append(waiting, held.Callees()...)
		}
	}
	for npcID, definition := range project.NPCs {
		if !definition.Sprite.IsZero() {
			loaded.NPCSprites[npcID] = definition.Sprite
		}
	}
}

// values reads the declared values: the world state's, and every NPC's and
// zone's own and the templates applied to it; and the signals.
func (l *loader) values(project *game.Project) {
	for _, owner := range Owners(l.source) {
		l.need(owner, func(Document) {})
	}
	if catalog, ready := Catalog(l.source); ready {
		project.Values = catalog
	} else {
		l.ready = false
	}
	project.Signals, _ = Signals(l.source)
}

// art reads the tile size and the record of which sprite shows each
// stand-in and the player, and returns the tile size.
func (l *loader) art() int {
	tile := art.DefaultTileSize
	l.need(art.SettingsID(), func(document Document) {
		if settings, ok := document.Value.(art.Settings); ok {
			tile = settings.TileSize
		}
	})
	l.need(art.StandInsID(), func(document Document) {
		if standIns, ok := document.Value.(*art.StandInSprites); ok {
			for _, standIn := range standIns.StandIns() {
				// A project with definitions of its own takes only the
				// player's sprite from the record, and that only while
				// its settings name none.
				if _, chosen := l.standIns[standIn]; chosen || (l.owns && standIn != art.Player) {
					continue
				}
				l.standIns[standIn], _ = standIns.Sprite(standIn)
			}
		}
	})

	return tile
}

// shown gathers the tile each stand-in, the player and each NPC shows, and
// each sprite the workflows switch an NPC to, with the sprite itself, once
// the sprite, every tile of it and the tiles' palettes have arrived. What
// shows the player, an NPC or what a workflow switches one to may be a
// figure and not a sprite (increment 86): the figure is gathered then,
// with the sprite of each of its slots under the sprite's own key.
func (l *loader) shown(loaded *Loaded) {
	shows := map[string]ids.ULID{}
	for standIn, sprite := range l.standIns {
		shows[standIn] = sprite
	}
	for npcID, sprite := range loaded.NPCSprites {
		shows[NPCKey(npcID)] = sprite
	}
	for _, workflow := range loaded.Project.Workflows {
		for _, sprite := range switchedTo(workflow) {
			shows[SpriteKey(sprite)] = sprite
		}
	}
	for key, shownBy := range shows {
		figure, isFigure := art.NewFigure(), false
		l.need(shownBy, func(document Document) { figure, isFigure = document.Value.(art.Figure) })
		if !isFigure {
			if sprite, arrived := l.sprite(shownBy); arrived {
				loaded.Tiles[key], loaded.Sprites[key] = sprite.Tile, sprite
			}

			continue
		}
		loaded.Figures[key] = figure
		for _, spriteID := range figure.Sprites() {
			if sprite, arrived := l.sprite(spriteID); arrived {
				loaded.Tiles[SpriteKey(spriteID)], loaded.Sprites[SpriteKey(spriteID)] = sprite.Tile, sprite
			}
		}
		first, ok := figure.Shows(art.Slot{Action: art.ActionStand, Facing: art.FacingSouth}, nil)
		if sprite, arrived := loaded.Sprites[SpriteKey(first.Sprite)]; ok && arrived {
			loaded.Tiles[key] = sprite.Tile
		}
	}
}

// sprite returns a sprite, and whether it, every drawing it holds, each
// tile and its frames, and the drawings' palettes have arrived.
func (l *loader) sprite(spriteID ids.ULID) (art.Sprite, bool) {
	var held art.Sprite
	if !l.need(spriteID, func(document Document) {
		if found, ok := document.Value.(art.Sprite); ok {
			held = found
		}
	}) || held.Tile.IsZero() {
		return held, false
	}
	arrived := true
	for _, tileID := range held.Held() {
		if !l.need(tileID, func(Document) {}) {
			arrived = false

			continue
		}
		for _, paletteID := range TilePalettes(l.source, tileID) {
			l.need(paletteID, func(Document) {})
		}
	}

	return held, arrived
}

// TilePalettes returns the palettes a tile is painted from: Default, and
// every other palette its colours name. A loose colour names none.
func TilePalettes(source Source, tileID ids.ULID) []ids.ULID {
	palettes := []ids.ULID{art.DefaultPaletteID()}
	source.View(tileID, func(document Document) {
		tile, ok := document.Value.(*art.Tile)
		if !ok {
			return
		}
		for _, ref := range tile.Colors() {
			if !ref.IsLoose() && !slices.Contains(palettes, ref.Palette) {
				palettes = append(palettes, ref.Palette)
			}
		}
	})

	return palettes
}

// switchedTo lists the sprites, or figures, a workflow's Set values set its
// NPC's sprite to, so their art is ready before they show.
func switchedTo(workflow *flow.Workflow) []ids.ULID {
	var found []ids.ULID
	for _, node := range workflow.Nodes() {
		ref, err := node.Ref(flow.ParamValue)
		if node.Kind != flow.KindSetValue || err != nil || ref.Value != worldstate.SpriteID() {
			continue
		}
		raw, err := node.Operand("to")
		var saved string
		if err != nil || json.Unmarshal(raw, &saved) != nil {
			continue
		}
		if sprite, err := ids.Parse(saved); err == nil && !sprite.IsZero() {
			found = append(found, sprite)
		}
	}

	return found
}

// cuesOf lists the cues the workflows' Play sounds play, each once, in
// order.
func cuesOf(workflows map[ids.ULID]*flow.Workflow) []string {
	var cues []string
	for _, workflow := range workflows {
		for _, node := range workflow.Nodes() {
			if cue, err := node.Cue("cue"); node.Kind == flow.KindPlaySound && err == nil && cue != "" {
				cues = append(cues, cue)
			}
		}
	}
	slices.Sort(cues)

	return slices.Compact(cues)
}
