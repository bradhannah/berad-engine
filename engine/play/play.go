// Package play runs a zone: the player walking through its floors one cell at
// a time. A run changes only when it is stepped, by its input and the zone's
// floors as they are on that tick, so the editor's preview and a game behave
// alike and a test repeats exactly.
//
// A tap moves exactly one cell; holding a direction keeps walking, a step
// every StepTicks ticks, in any of eight directions. A step is taken the tick
// its key goes down: the player stands in the new cell at once, and is only
// drawn sliding into it over SlideTicks. A run walks at a pace, so many cells
// a second, which sets how long its steps and their slides last (increment
// 88); StepTicks and SlideTicks are those of DefaultPace. A key pressed while
// a step is under way cuts that step short and takes its own at once, so taps
// are never lost however quickly they come, and tapping can outrun holding
// (increment 67).
// The player cannot squeeze diagonally between two cells that block. Walking
// onto stairs takes the player to the same cell of the floor above or below;
// every floor of a zone shares the zone origin, so stairs line up.
package play

import (
	"image"
	"slices"

	"github.com/bradhannah/berad-engine/engine/clock"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tilefloor"
)

// A pace is how fast a run's characters walk, in cells a second (increment
// 88). Every pace from MinPace to MaxPace makes a step a whole number of
// ticks.
const (
	// DefaultPace is the pace of a run that is not given one.
	DefaultPace = 6
	MinPace     = 1
	MaxPace     = 6
)

// Timing, in ticks of the game loop (60 a second).
const (
	// StepTicks is how long a step lasts at DefaultPace: a held direction
	// takes the next step this many ticks after the last.
	StepTicks = clock.TicksPerSecond / DefaultPace
	// SlideTicks is how long, at DefaultPace, the player is drawn sliding
	// into the cell a step took them to, fast at first and slowing into the
	// cell, so the tick a key goes down already shows a third of the step.
	// It changes only how the step looks.
	SlideTicks = StepTicks * slideShare / slideOf
	// JoinTicks is how soon after a step a second direction, pressed while
	// the first is still held, turns it into a diagonal, so two keys pressed
	// almost together move diagonally.
	JoinTicks = 4
)

// A slide lasts four fifths of its step.
const (
	slideShare = 4
	slideOf    = 5
)

// PaceAllowed reports whether a run can walk at a pace.
func PaceAllowed(pace int) bool { return pace >= MinPace && pace <= MaxPace }

// StepTicksAt returns how long a step lasts at a pace. A pace no run can
// walk at, as zero is, walks at DefaultPace.
func StepTicksAt(pace int) int {
	if !PaceAllowed(pace) {
		pace = DefaultPace
	}

	return clock.TicksPerSecond / pace
}

// SlideTicksAt returns how long the player is drawn sliding into a step's
// cell at a pace: four fifths of the step, in whole ticks.
func SlideTicksAt(pace int) int { return StepTicksAt(pace) * slideShare / slideOf }

// Direction is a set of directions, as held keys give them.
type Direction uint8

// Directions. Rows count downwards, so North is up the screen.
const (
	North Direction = 1 << iota
	East
	South
	West
)

// Delta returns the step a set of directions asks for, one cell in each
// direction it holds. Opposite directions cancel.
func (d Direction) Delta() image.Point {
	var delta image.Point
	if d&North != 0 {
		delta.Y--
	}
	if d&South != 0 {
		delta.Y++
	}
	if d&West != 0 {
		delta.X--
	}
	if d&East != 0 {
		delta.X++
	}

	return delta
}

// Input is what the player asks for on one tick.
type Input struct {
	// Held is the directions held now.
	Held Direction
	// Pressed is the directions first pressed on this tick. Pressed while a
	// step is under way, they take a step of their own at once, whatever
	// else is still held.
	Pressed Direction
}

// Zone gives a run the zone's floors as they are now, so edits made during a
// run apply at once.
type Zone interface {
	// Floors lists the zone's floors from the bottom up.
	Floors() []ids.ULID
	// Floor calls fn with a floor, if it has loaded, and reports whether it
	// did. A run never asks for a second floor from inside fn.
	Floor(id ids.ULID, fn func(*tilefloor.Floor)) bool
}

// Level is one floor of a zone held in memory. Floor is nil until the floor
// has loaded.
type Level struct {
	ID    ids.ULID
	Floor *tilefloor.Floor
}

// Levels is a zone held in memory, its floors from the bottom up.
type Levels []Level

// Floors lists the floors from the bottom up.
func (l Levels) Floors() []ids.ULID {
	floors := make([]ids.ULID, 0, len(l))
	for _, level := range l {
		floors = append(floors, level.ID)
	}

	return floors
}

// Floor calls fn with a floor that has loaded.
func (l Levels) Floor(id ids.ULID, fn func(*tilefloor.Floor)) bool {
	index := slices.IndexFunc(l, func(level Level) bool { return level.ID == id })
	if index < 0 || l[index].Floor == nil {
		return false
	}
	fn(l[index].Floor)

	return true
}

// Player is where the player is.
type Player struct {
	// Floor and Cell are where the player stands. A step moves Cell the tick
	// it is taken.
	Floor ids.ULID
	Cell  image.Point
	// From is the cell the current step left; it equals Cell when the player
	// stands still, or when stairs took them to another floor.
	From image.Point
	// SlideX and SlideY are where the player was drawn, in cells, when the
	// current step was taken, which they are drawn sliding from: the cell
	// the step left, or a point short of it when the step cut another short.
	SlideX, SlideY float64
	// Progress counts the ticks of the current step, from 1 on the tick it
	// was taken; it is 0 between steps.
	Progress int
	// Facing is the direction of the latest step or attempt, one cell.
	Facing image.Point
	// Faces is which of the four ways the player faces, a step of one cell
	// up, down, left or right: Facing turned by Turn, so a diagonal step
	// still faces one of the four (increment 85).
	Faces image.Point
	// Pace is how fast the run walks, in cells a second, which says how
	// long the slide lasts; zero walks at DefaultPace.
	Pace int
}

// Turn returns which of the four ways a character faces after a step or an
// attempt at one, given the way it faced before: a step of one cell up,
// down, left or right (increment 85). A step up, down, left or right faces
// that way. A diagonal step keeps the way it faced when that is one of the
// step's two, so a character weaving does not flip, and otherwise faces
// left or right, the way it goes across. No step leaves it as it was.
func Turn(faces, step image.Point) image.Point {
	across, down := image.Pt(sign(step.X), 0), image.Pt(0, sign(step.Y))
	switch {
	case step.X == 0 && step.Y == 0:
		return faces
	case step.Y == 0:
		return across
	case step.X == 0 || faces == down:
		return down
	}

	return across
}

// sign is -1, 0 or 1, as a number is below, at or above zero.
func sign(value int) int {
	switch {
	case value < 0:
		return -1
	case value > 0:
		return 1
	}

	return 0
}

// Moving reports whether a step is under way, so no other can start yet.
func (p Player) Moving() bool { return p.Progress > 0 }

// At returns where the player is drawn, in cells: sliding to Cell during the
// first ticks of a step, as many as SlideTicksAt gives its pace, easing out,
// from where they were drawn when the step was taken.
func (p Player) At() (float64, float64) {
	cellX, cellY := float64(p.Cell.X), float64(p.Cell.Y)
	slide := SlideTicksAt(p.Pace)
	if !p.Moving() || p.Progress >= slide {
		return cellX, cellY
	}
	left := 1 - float64(p.Progress)/float64(slide)
	share := 1 - left*left*left

	return p.SlideX + (cellX-p.SlideX)*share, p.SlideY + (cellY-p.SlideY)*share
}

// Outcome is what a tick did that the player may need telling.
type Outcome int

// Outcomes of a tick.
const (
	// Walking is a tick with nothing to report.
	Walking Outcome = iota
	// Climbed is a tick on which stairs took the player to another floor.
	Climbed
	// NoFloor is a step onto stairs leading to a floor the zone lacks.
	NoFloor
	// StairsBlocked is a step onto stairs whose other end is outside that
	// floor or cannot be stood on.
	StairsBlocked
	// Lost is a tick on which the player's floor is no longer in the zone.
	Lost
)

// Run is one run of a zone.
type Run struct {
	tick   uint64
	player Player
}

// Start begins a run with the player standing on a cell, walking at
// DefaultPace until Walk gives it another.
func Start(floor ids.ULID, cell image.Point) *Run {
	return &Run{
		tick:   0,
		player: standing(floor, cell, image.Pt(0, 1), image.Pt(0, 1), DefaultPace),
	}
}

// Walk sets the pace the run walks at from now on, in cells a second. A step
// under way ends when it has lasted a step of the new pace. A pace no run
// can walk at walks at DefaultPace.
func (r *Run) Walk(pace int) {
	if !PaceAllowed(pace) {
		pace = DefaultPace
	}
	r.player.Pace = pace
}

// CanStand reports whether the player can stand on a cell of a floor.
func CanStand(zone Zone, floor ids.ULID, cell image.Point) bool {
	can := false
	zone.Floor(floor, func(loaded *tilefloor.Floor) { can = Standable(loaded, cell) })

	return can
}

// Place puts the player on a cell of a floor, standing still and facing as
// they were, wherever they were and whatever step was under way. The run
// goes on from there: its ticks count on.
func (r *Run) Place(floor ids.ULID, cell image.Point) {
	r.player = standing(floor, cell, r.player.Facing, r.player.Faces, r.player.Pace)
}

// standing is a player standing still on a cell, facing as given, in a run
// that walks at a pace.
func standing(floor ids.ULID, cell, facing, faces image.Point, pace int) Player {
	return Player{
		Floor: floor, Cell: cell, From: cell, SlideX: float64(cell.X), SlideY: float64(cell.Y), Progress: 0,
		Facing: facing, Faces: faces, Pace: pace,
	}
}

// Tick returns how many ticks the run has taken.
func (r *Run) Tick() uint64 { return r.tick }

// Player returns where the player is.
func (r *Run) Player() Player { return r.player }

// Step advances the run by one tick.
func (r *Run) Step(zone Zone, input Input) Outcome {
	r.tick++
	floors := zone.Floors()
	index := slices.Index(floors, r.player.Floor)
	if index < 0 {
		return Lost
	}
	climb := 0
	zone.Floor(r.player.Floor, func(floor *tilefloor.Floor) { climb = r.walk(floor, input) })
	if climb == 0 {
		return Walking
	}

	return r.climb(zone, floors, index+climb)
}

// walk moves the player on their floor for one tick. On a step onto stairs
// it returns where they lead.
//
// While a step is under way, a key pressed on this tick is taken at once: it
// turns a step just taken into a diagonal when it joins the key that took
// it, and otherwise cuts the step short and takes one of its own, in the
// direction pressed alone. A press that cannot step, into a wall, leaves the
// step under way as it is.
func (r *Run) walk(floor *tilefloor.Floor, input Input) int {
	if r.player.Moving() {
		if climb, joined := r.join(floor, input); joined {
			return climb
		}
		if climb, took := r.begin(floor, input.Pressed.Delta()); took {
			return climb
		}
		if r.player.Progress < StepTicksAt(r.player.Pace) {
			r.player.Progress++

			return 0
		}
		r.player = standing(r.player.Floor, r.player.Cell, r.player.Facing, r.player.Faces, r.player.Pace)
	}
	climb, _ := r.begin(floor, (input.Held | input.Pressed).Delta())

	return climb
}

// begin takes a step if the player can, from where they stand and drawn from
// where they are drawn now, and reports whether it did and where stairs in
// its cell lead.
func (r *Run) begin(floor *tilefloor.Floor, delta image.Point) (int, bool) {
	if delta == image.Pt(0, 0) {
		return 0, false
	}
	r.player.Facing, r.player.Faces = delta, Turn(r.player.Faces, delta)
	if !CanStep(floor, r.player.Cell, delta) {
		return 0, false
	}
	r.player.SlideX, r.player.SlideY = r.player.At()
	r.player.From, r.player.Cell, r.player.Progress = r.player.Cell, r.player.Cell.Add(delta), 1

	return climbAt(floor, r.player.Cell), true
}

// join turns a step just taken into a diagonal when a second direction is
// pressed soon after the first, with the first still held, and reports
// whether it did and where stairs in the new cell lead. Only a press joins:
// a key still held from an earlier step does not bend a later one.
func (r *Run) join(floor *tilefloor.Floor, input Input) (int, bool) {
	step := r.player.Cell.Sub(r.player.From)
	wanted := (input.Held | input.Pressed).Delta()
	if input.Pressed == 0 || r.player.Progress > JoinTicks || step == image.Pt(0, 0) ||
		(step.X != 0 && step.Y != 0) || wanted.X == 0 || wanted.Y == 0 {
		return 0, false
	}
	if (step.X == 0 || step.X == wanted.X) && (step.Y == 0 || step.Y == wanted.Y) &&
		CanStep(floor, r.player.From, wanted) {
		r.player.Cell = r.player.From.Add(wanted)
		r.player.Facing, r.player.Faces = wanted, Turn(r.player.Faces, wanted)
		r.player.Progress++

		return climbAt(floor, r.player.Cell), true
	}

	return 0, false
}

// climb takes the player up or down stairs to a floor, by its index, when
// the same cell there can be stood on.
func (r *Run) climb(zone Zone, floors []ids.ULID, target int) Outcome {
	if target < 0 || target >= len(floors) {
		return NoFloor
	}
	if !CanStand(zone, floors[target], r.player.Cell) {
		return StairsBlocked
	}
	r.player.Floor, r.player.From = floors[target], r.player.Cell
	r.player.SlideX, r.player.SlideY = float64(r.player.Cell.X), float64(r.player.Cell.Y)

	return Climbed
}

// climbAt reports where stairs on a cell lead, or 0 for none.
func climbAt(floor *tilefloor.Floor, cell image.Point) int {
	if !floor.In(cell.X, cell.Y) {
		return 0
	}
	top, _ := floor.Top(cell.X, cell.Y) //nolint:errcheck // Inside the floor.

	return floor.Kinds().Climb(top)
}

// CanStep reports whether a step can be taken: its cell can be stood on and,
// for a diagonal, the two cells beside it do not both block.
func CanStep(floor *tilefloor.Floor, from, delta image.Point) bool {
	if !Standable(floor, from.Add(delta)) {
		return false
	}
	if delta.X == 0 || delta.Y == 0 {
		return true
	}

	return Standable(floor, from.Add(image.Pt(delta.X, 0))) || Standable(floor, from.Add(image.Pt(0, delta.Y)))
}

// Standable reports whether a cell is on a floor and nothing on it blocks.
func Standable(floor *tilefloor.Floor, cell image.Point) bool {
	if !floor.In(cell.X, cell.Y) {
		return false
	}
	ground, _ := floor.Ground(cell.X, cell.Y) //nolint:errcheck // Inside the floor.
	top, _ := floor.Top(cell.X, cell.Y)       //nolint:errcheck // Inside the floor.
	pickup, _ := floor.Pickup(cell.X, cell.Y) //nolint:errcheck // Inside the floor.
	kinds := floor.Kinds()

	return kinds.Passable(ground) && kinds.Passable(top) && kinds.Passable(pickup)
}
