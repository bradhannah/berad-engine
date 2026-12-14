package game

import (
	"errors"
	"fmt"
	"hash/fnv"
	"image"
	"math"
	"slices"

	"github.com/bradhannah/berad-engine/engine/clock"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/npc"
	"github.com/bradhannah/berad-engine/engine/npcrun"
	"github.com/bradhannah/berad-engine/engine/play"
	"github.com/bradhannah/berad-engine/engine/show"
	"github.com/bradhannah/berad-engine/engine/tilefloor"
	"github.com/bradhannah/berad-engine/engine/tiles"
	flow "github.com/bradhannah/berad-engine/engine/workflow"
	"github.com/bradhannah/berad-engine/engine/worldstate"
	"github.com/bradhannah/berad-engine/engine/zone"
)

// ErrNoStart reports a project with no player start.
var ErrNoStart = errors.New("no player start")

// ErrStart reports a player start the game cannot begin at.
var ErrStart = errors.New("the player cannot start there")

// Project is what a game plays, as it was when the game started: the game
// settings, the start's zone with its floors, the NPCs placed on them with
// their behaviours, the zone's loop, and the values the project declares.
// Nothing in it changes while the game runs.
type Project struct {
	Settings Settings
	Zone     *zone.Zone
	Floors   map[ids.ULID]*tilefloor.Floor
	// Definitions are the project's own grounds, walls and the rest, which
	// its floors are read by; nil for a project that has made none, whose
	// floors are read by the built-in stand-ins (increment 71).
	Definitions *tiles.Set
	NPCs        map[ids.ULID]npc.NPC
	Workflows   map[ids.ULID]*flow.Workflow
	// Values are the project's declared values; nil when it declares none,
	// so the value nodes carry on.
	Values *worldstate.Catalog
	// Seconds is the time of day the clock starts at.
	Seconds float64
	// Seed fixes the NPCs' random choices, so a run repeats.
	Seed uint64
	// Names names documents and places for values' text forms; nil leaves
	// them as IDs.
	Names npcrun.Names
	// Signals are the signals the project declares.
	Signals []worldstate.Signal
}

// Game is a project being played: the player at the start, the NPCs on
// their placements, the clock, and the values as they are now, each its
// default when the game starts.
type Game struct {
	settings Settings
	// zone is the zone being played, the one that is alive; seed fixes its
	// NPCs' random choices, and started counts the NPCs it has started, each
	// seeded by its place in that count.
	zone    ids.ULID
	seed    uint64
	started uint64
	levels  play.Levels
	sounds  []string
	run     *play.Run
	npcs    []*npcrun.NPC
	flows   map[ids.ULID]*flow.Workflow
	// behaviours names each NPC's behaviour, and workflows holds every
	// workflow, for Calls to call.
	behaviours map[ids.ULID]ids.ULID
	workflows  map[ids.ULID]*flow.Workflow
	clock      *clock.Clock
	values     *worldstate.Store
	// loop runs the zone's loop, loopFlow, nil when it has none that fits
	// it; loopID is the loop's workflow.
	loop     *npcrun.NPC
	loopFlow *flow.Workflow
	loopID   ids.ULID
	names    npcrun.Names
	// stage is the message boxes and the shake every workflow shares.
	stage *show.Stage
	// cueTicks says how long each cue plays, for a Play sound that waits.
	cueTicks func(cue string) int
	// signals are the project's signals, and sent those sent on the latest
	// tick, which land on the next.
	signals []worldstate.Signal
	sent    []npcrun.Sent
	// passage is the player on their way through a portal.
	passage passage
}

// Character is an NPC as the game shows it: which NPC, the floor it is on,
// where it is in cells, between two cells during a step, which of the four
// ways it faces, a step of one cell, whether it is taking a step, which a
// figure shows as walking (increment 86), and the line it is saying, if
// any.
type Character struct {
	NPC      ids.ULID
	Floor    ids.ULID
	X, Y     float64
	Faces    image.Point
	Walking  bool
	Line     show.Line
	Speaking bool
}

// Heard is an ambient sound on the player's floor and how far from the
// player it is, in cells; a player of sounds turns the distance into a gain
// on the cue's own curve.
type Heard struct {
	Sound    ids.ULID
	Cue      string
	Distance float64
}

// Step is what one tick did: the player's outcome, and the cues the NPCs
// asked for, each once.
type Step struct {
	Outcome play.Outcome
	Cues    []npcrun.Sound
}

// View is what the screen shows: the floor the player is on, and its cell
// rectangle in cells, the player's cell in the middle. Left and Top are
// fractional while the player is between cells.
type View struct {
	Floor         ids.ULID
	Left, Top     float64
	Columns, Rows int
}

// New starts a game at the project's player start.
func New(project Project) (*Game, error) {
	start := project.Settings.Start
	if start.IsZero() {
		return nil, ErrNoStart
	}
	if project.Zone == nil {
		return nil, fmt.Errorf("%w: its zone is not in the project", ErrStart)
	}
	levels := levelsOf(project)
	cell := image.Pt(start.Col, start.Row)
	if !play.CanStand(levels, start.Floor, cell) {
		return nil, fmt.Errorf("%w: cell %d,%d of its floor", ErrStart, start.Col, start.Row)
	}
	run := play.Start(start.Floor, cell)
	run.Walk(project.Settings.WalkingPace())
	game := &Game{
		settings: project.Settings, zone: start.Zone, seed: project.Seed, started: 0, levels: levels,
		sounds: project.Zone.Sounds(),
		run:    run,
		npcs:   nil, flows: map[ids.ULID]*flow.Workflow{}, behaviours: map[ids.ULID]ids.ULID{},
		workflows: project.Workflows, clock: clock.New(project.Seconds, clock.MinutePerSecond), values: nil,
		loop: nil, loopFlow: nil, loopID: ids.ULID{}, names: project.Names, stage: show.NewStage(), cueTicks: nil,
		signals: project.Signals, sent: nil, passage: passage{leaving: nil, landed: false, out: 0, in: 0},
	}
	if project.Values != nil {
		game.values = worldstate.NewStore(project.Values)
	}
	game.syncRunners()
	game.follow(project)
	game.startLoop(project)

	return game, nil
}

// startLoop starts the zone's loop, when it has one that is a zone loop
// running in the zone or in any zone. It runs while the zone is alive,
// which is the whole game while a game plays one zone.
func (g *Game) startLoop(project Project) {
	loopID, loop := loopOf(project, g.zone)
	if loop == nil {
		return
	}
	g.loop, g.loopFlow, g.loopID = npcrun.StartLoop(g.zone, seed(g.seed, loopOrder)), loop, loopID
}

// loopOf is the loop a project's zone runs, nil when it has none that fits
// the zone: a zone loop running there or in any zone.
func loopOf(project Project, zoneID ids.ULID) (ids.ULID, *flow.Workflow) {
	if project.Zone == nil {
		return ids.ULID{}, nil
	}
	loopID := project.Zone.Loop
	loop := project.Workflows[loopID]
	if loopID.IsZero() || loop == nil || loop.Purpose() != flow.PurposeZoneLoop ||
		(!loop.RunsIn().IsZero() && loop.RunsIn() != zoneID) {
		return ids.ULID{}, nil
	}

	return loopID, loop
}

// Loop returns the zone's loop as it runs, nil when the zone has none.
func (g *Game) Loop() *npcrun.NPC {
	if g.loopFlow == nil {
		return nil
	}

	return g.loop
}

// loopOrder is the place of the zone's loop among the zone's runners, for
// its seed: after every NPC.
const loopOrder = math.MaxUint64

// seed is a runner's random seed: the game's, and the runner's place among
// those the zone has started, in the order their placements were made. It
// does not use a placement's ID, so a project made again, whose documents
// have new IDs, plays the same from the same seed (increment 63).
func seed(game, order uint64) uint64 {
	hash := fnv.New64a()
	var bytes [16]byte
	for index := range 8 {
		bytes[index] = byte(game >> (8 * index))    //nolint:gosec,mnd // One byte of the seed at a time.
		bytes[8+index] = byte(order >> (8 * index)) //nolint:gosec,mnd // One byte of the order at a time.
	}
	_, _ = hash.Write(bytes[:])

	return hash.Sum64()
}

// Step runs the game for one tick: the player walks, then the world ticks.
func (g *Game) Step(input play.Input) Step {
	outcome := g.Walk(input)

	return Step{Outcome: outcome, Cues: g.Tick()}
}

// Walk moves the player for one tick, unless a message box holds them until
// they close it, or they are on their way through a portal. A step that
// lands on a portal starts them leaving by it; see Leaving. On its own Walk
// leaves the world as it is, as when an author pauses the NPCs and walks on.
func (g *Game) Walk(input play.Input) play.Outcome {
	if g.stage.Holding() || g.waiting() {
		input = play.Input{Held: 0, Pressed: 0}
	}
	before := g.run.Player()
	outcome := g.run.Step(g.levels, input)
	g.pass(before, outcome)

	return outcome
}

// Tick runs the world for one tick without the player: the boxes and the
// shake count down, the clock moves on, the signals sent on the tick before
// land, and the NPCs and the zone's loop follow their workflows, each seeing
// where the others were as the tick began. It returns the cues they asked
// for, each once. Ticks run one after another without a Walk between them
// hurry the world on while the player stands, as a step does.
func (g *Game) Tick() []npcrun.Sound {
	g.stage.Tick()
	passed := g.clock.Advance()
	others := make([]npcrun.Other, 0, len(g.npcs))
	for _, character := range g.npcs {
		others = append(others, npcrun.Other{
			Placement: character.Placement, NPC: character.NPC, Floor: character.Floor, Cell: character.Cell,
		})
	}
	var cues []npcrun.Sound
	npcrun.Deliver(g.sent, g.runners(), g.zone)
	g.sent = g.sent[:0]
	for _, character := range g.npcs {
		world := npcrun.World{
			Names: g.names, Zone: g.levels, Workflow: g.flows[character.NPC], Behaviour: g.behaviours[character.NPC],
			Workflows: g.Workflow, Clock: g.clock, Passed: passed, State: g.values, Here: g.zone,
			Others: others, Stage: g.stage, CueTicks: g.cueTicks, Signals: g.signals, Pace: g.settings.WalkingPace(),
		}
		character.Step(world, g.run.Tick())
		cues = heard(cues, character.Sounds)
		g.sent = append(g.sent, character.Sent...)
	}
	if g.loop != nil && g.loopFlow != nil {
		g.loop.Step(npcrun.World{
			Names: g.names, Zone: g.levels, Workflow: g.loopFlow, Behaviour: g.loopID, Workflows: g.Workflow, Clock: g.clock,
			Passed: passed, State: g.values, Here: g.zone, Others: others, Stage: g.stage,
			CueTicks: g.cueTicks, Signals: g.signals, Pace: g.settings.WalkingPace(),
		}, g.run.Tick())
		cues = heard(cues, g.loop.Sounds)
		g.sent = append(g.sent, g.loop.Sent...)
	}

	return cues
}

// KnowCues tells the game how many ticks each cue plays for, from its
// audio library, so a Play sound can wait until its sound has played.
func (g *Game) KnowCues(cueTicks func(cue string) int) { g.cueTicks = cueTicks }

// runners are the NPCs, then the zone's loop when it has one to run.
func (g *Game) runners() []*npcrun.NPC {
	if g.loop == nil || g.loopFlow == nil {
		return g.npcs
	}

	return append(slices.Clip(g.npcs), g.loop)
}

// heard adds the cues asked for to those heard this tick, each once.
func heard(cues, asked []npcrun.Sound) []npcrun.Sound {
	for _, sound := range asked {
		if !slices.ContainsFunc(cues, func(other npcrun.Sound) bool { return other.Cue == sound.Cue }) {
			cues = append(cues, sound)
		}
	}

	return cues
}

// Workflow finds a workflow the game holds, as a Call finds the one it
// calls.
func (g *Game) Workflow(target ids.ULID) (*flow.Workflow, bool) {
	found, ok := g.workflows[target]

	return found, ok && found != nil
}

// Runner is an NPC, or the zone's loop, as the game runs it: its runner,
// the workflow it follows, nil for none, and which workflow that is. The
// runner is the game's own, for showing what it is doing; only the game
// steps it.
type Runner struct {
	NPC       *npcrun.NPC
	Workflow  *flow.Workflow
	Behaviour ids.ULID
}

// Runners returns the NPCs as they run, in placement order.
func (g *Game) Runners() []Runner {
	runners := make([]Runner, 0, len(g.npcs))
	for _, character := range g.npcs {
		runners = append(runners, Runner{
			NPC: character, Workflow: g.flows[character.NPC], Behaviour: g.behaviours[character.NPC],
		})
	}

	return runners
}

// LoopRunner returns the zone's loop as it runs, if the zone has one.
func (g *Game) LoopRunner() (Runner, bool) {
	if g.loop == nil || g.loopFlow == nil {
		return Runner{NPC: nil, Workflow: nil, Behaviour: ids.ULID{}}, false
	}

	return Runner{NPC: g.loop, Workflow: g.loopFlow, Behaviour: g.loopID}, true
}

// Zone returns the zone being played.
func (g *Game) Zone() ids.ULID { return g.zone }

// Ticks is how many ticks the player has been stepped: the tick the NPCs
// take their steps on.
func (g *Game) Ticks() uint64 { return g.run.Tick() }

// Stage returns the message boxes and the shake, for drawing them and for
// closing a box the player must close.
func (g *Game) Stage() *show.Stage { return g.stage }

// Player returns the player.
func (g *Game) Player() play.Player { return g.run.Player() }

// Clock returns the game's clock.
func (g *Game) Clock() *clock.Clock { return g.clock }

// Values returns the values as they are now; nil when the project declares
// none.
func (g *Game) Values() *worldstate.Store { return g.values }

// Floor calls fn with a floor of the zone, and reports whether it has one.
func (g *Game) Floor(floorID ids.ULID, fn func(*tilefloor.Floor)) bool {
	return g.levels.Floor(floorID, fn)
}

// Characters returns the NPCs where they are now, in placement order.
func (g *Game) Characters() []Character {
	characters := make([]Character, 0, len(g.npcs))
	for _, character := range g.npcs {
		x, y := character.At()
		line, speaking := character.Saying()
		characters = append(characters, Character{
			NPC: character.NPC, Floor: character.Floor, X: x, Y: y, Faces: character.Faces,
			Walking: character.Moving(), Line: line, Speaking: speaking,
		})
	}

	return characters
}

// View returns what the screen shows now: the settings' columns and rows
// with the player in the middle.
func (g *Game) View() View {
	player := g.run.Player()
	x, y := player.At()
	columns, rows := g.settings.Columns, g.settings.Rows

	return View{
		Floor: player.Floor, Left: x - float64(columns/2), Top: y - float64(rows/2), //nolint:mnd // The middle cell.
		Columns: columns, Rows: rows,
	}
}

// Ambient returns the ambient sounds on the player's floor, each with its
// distance from the player in cells.
func (g *Game) Ambient() []Heard {
	player := g.run.Player()
	x, y := player.At()
	var heard []Heard
	g.levels.Floor(player.Floor, func(floor *tilefloor.Floor) {
		for _, sound := range floor.Sounds() {
			distance := math.Hypot(float64(sound.Col)-x, float64(sound.Row)-y)
			heard = append(heard, Heard{Sound: sound.ID, Cue: sound.Cue, Distance: distance})
		}
	})

	return heard
}

// ZoneSounds returns the cues the zone plays throughout.
func (g *Game) ZoneSounds() []string { return slices.Clone(g.sounds) }
