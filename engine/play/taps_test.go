package play_test

import (
	"fmt"
	"image"
	"math"
	"testing"

	"github.com/bradhannah/berad-engine/engine/play"
)

// Increment 67: a key pressed while a step is under way is taken at once.

// tickMs is how long a tick lasts, in milliseconds.
const tickMs = 1000.0 / 60

// tapped plays taps of the given keys in turn, a tap every period
// milliseconds with each key down for down milliseconds, as a keyboard read
// once a tick gives them, and then lets the last step end.
func tapped(run *play.Run, levels play.Levels, keys []play.Direction, taps int, period, down float64) {
	var before play.Direction
	ticks := int(float64(taps)*period/tickMs) + 3*play.StepTicks
	for tick := range ticks {
		now := float64(tick) * tickMs
		var held play.Direction
		for index := range taps {
			if start := float64(index) * period; now >= start && now < start+down {
				held |= keys[index%len(keys)]
			}
		}
		run.Step(levels, play.Input{Held: held, Pressed: held &^ before})
		before = held
	}
}

func TestQuickTapsAreAllTaken(t *testing.T) {
	t.Parallel()
	const taps = 12
	keys := []play.Direction{play.West, play.North}
	// Before increment 67 these lost 1, 2, 4 and 5 of the twelve taps.
	for _, period := range []float64{150, 125, 100, 80} {
		t.Run(fmt.Sprintf("a tap every %.0f ms", period), func(t *testing.T) {
			t.Parallel()
			levels := oneLevel(newFloor(t, nil))
			run := play.Start(floorID(1), image.Pt(4, 4))
			tapped(run, levels, keys, taps, period, 50)
			standsAt(t, run, image.Pt(4-taps/2, 4-taps/2))
		})
	}
}

func TestRolledTapsAreAllTaken(t *testing.T) {
	t.Parallel()
	const taps = 12
	keys := []play.Direction{play.West, play.North}
	// Each key is still down for 30 ms after the next goes down.
	for _, period := range []float64{125, 100, 80} {
		t.Run(fmt.Sprintf("a tap every %.0f ms", period), func(t *testing.T) {
			t.Parallel()
			levels := oneLevel(newFloor(t, nil))
			run := play.Start(floorID(1), image.Pt(4, 4))
			tapped(run, levels, keys, taps, period, period+30)
			standsAt(t, run, image.Pt(4-taps/2, 4-taps/2))
		})
	}
}

func TestTheSameKeyTappedQuicklyOutrunsHolding(t *testing.T) {
	t.Parallel()
	const taps = 8
	levels := oneLevel(newFloor(t, nil))
	run := play.Start(floorID(1), image.Pt(-4, 0))
	tapped(run, levels, []play.Direction{play.East}, taps, 100, 50)
	standsAt(t, run, image.Pt(4, 0))

	holding := play.Start(floorID(1), image.Pt(-4, 0))
	holding.Step(levels, play.Input{Held: play.East, Pressed: play.East})
	steps(holding, levels, held(play.East), int(taps*100/tickMs)-1)
	if cell := holding.Player().Cell; cell.X >= 4 {
		t.Fatalf("holding for as long keeps its pace of a step every StepTicks: %v", cell)
	}
}

func TestAPressCutsAStepShort(t *testing.T) {
	t.Parallel()
	levels := oneLevel(newFloor(t, nil))
	run := play.Start(floorID(1), image.Pt(0, 0))
	tap(run, levels, play.East)
	steps(run, levels, held(0), play.JoinTicks+1)
	tap(run, levels, play.North)
	player := run.Player()
	if player.Cell != image.Pt(1, -1) || player.From != image.Pt(1, 0) || player.Progress != 1 {
		t.Fatalf("a press during a step takes its own at once: %+v", player)
	}
	if player.Facing != image.Pt(0, -1) {
		t.Fatalf("the player faces the way of the latest step: %v", player.Facing)
	}
	steps(run, levels, held(0), play.StepTicks)
	standsAt(t, run, image.Pt(1, -1))
}

func TestAKeyStillHeldDoesNotBendALaterStep(t *testing.T) {
	t.Parallel()
	levels := oneLevel(newFloor(t, nil))
	run := play.Start(floorID(1), image.Pt(0, 0))
	run.Step(levels, play.Input{Held: play.West, Pressed: play.West})
	steps(run, levels, held(play.West), play.JoinTicks+1)
	run.Step(levels, play.Input{Held: play.West | play.North, Pressed: play.North})
	if cell := run.Player().Cell; cell != image.Pt(-1, -1) {
		t.Fatalf("the key pressed alone decides its step: %v", cell)
	}
	steps(run, levels, held(play.West|play.North), play.StepTicks-1)
	if cell := run.Player().Cell; cell != image.Pt(-1, -1) {
		t.Fatalf("a key still held leaves the step as it is: %v", cell)
	}
	steps(run, levels, held(play.West|play.North), 1)
	if cell := run.Player().Cell; cell != image.Pt(-2, -2) {
		t.Fatalf("two keys held walk diagonally once the step ends: %v", cell)
	}
}

func TestAPressIntoAWallLeavesTheStep(t *testing.T) {
	t.Parallel()
	levels := oneLevel(newFloor(t, map[image.Point]string{{X: 1, Y: -1}: "wall"}))
	run := play.Start(floorID(1), image.Pt(0, 0))
	tap(run, levels, play.East)
	steps(run, levels, held(0), play.JoinTicks+1)
	tap(run, levels, play.North)
	player := run.Player()
	if player.Cell != image.Pt(1, 0) || player.Progress != play.JoinTicks+3 {
		t.Fatalf("a press that cannot step leaves the step under way: %+v", player)
	}
	if player.Facing != image.Pt(0, -1) {
		t.Fatalf("the player turns to face the wall: %v", player.Facing)
	}
	steps(run, levels, held(0), play.StepTicks)
	standsAt(t, run, image.Pt(1, 0))
}

func TestTheSlideCarriesOnFromWhereItWas(t *testing.T) {
	t.Parallel()
	levels := oneLevel(newFloor(t, nil))
	run := play.Start(floorID(1), image.Pt(0, 0))
	tap(run, levels, play.East)
	steps(run, levels, held(0), 1)
	wasX, wasY := run.Player().At()
	if wasX <= 0 || wasX >= 1 || wasY != 0 {
		t.Fatalf("the first slide is part way: %v,%v", wasX, wasY)
	}
	tap(run, levels, play.North)
	player := run.Player()
	if player.SlideX != wasX || player.SlideY != wasY {
		t.Fatalf("the new slide starts where the player was drawn: %v,%v, want %v,%v",
			player.SlideX, player.SlideY, wasX, wasY)
	}
	for range play.SlideTicks - 1 {
		x, y := run.Player().At()
		if x < wasX || x > 1 || y > wasY || y < -1 {
			t.Fatalf("the slide heads for the new cell from %v,%v: %v,%v", wasX, wasY, x, y)
		}
		if math.Hypot(x-wasX, y-wasY) > 0.5 { //nolint:mnd // Half a cell in a tick would be a jump.
			t.Fatalf("the slide jumps from %v,%v to %v,%v", wasX, wasY, x, y)
		}
		wasX, wasY = x, y
		steps(run, levels, held(0), 1)
	}
	if x, y := run.Player().At(); x != 1 || y != -1 {
		t.Fatalf("the slide ends in the new cell: %v,%v", x, y)
	}
}

// TestTheFourWaysACharacterFaces holds the rule of increment 85: a step up,
// down, left or right faces that way; a diagonal step keeps the way faced
// when it is one of the step's two, and otherwise faces left or right; and
// no step leaves it as it was.
func TestTheFourWaysACharacterFaces(t *testing.T) {
	t.Parallel()
	north, east, south, west := image.Pt(0, -1), image.Pt(1, 0), image.Pt(0, 1), image.Pt(-1, 0)
	for _, check := range []struct {
		name              string
		faces, step, want image.Point
	}{
		{"a step right", south, east, east},
		{"a step left", south, west, west},
		{"a step up", east, north, north},
		{"a step down", north, south, south},
		{"no step", west, image.Pt(0, 0), west},
		{"up and right while facing up", north, image.Pt(1, -1), north},
		{"up and right while facing right", east, image.Pt(1, -1), east},
		{"up and right while facing down", south, image.Pt(1, -1), east},
		{"up and right while facing left", west, image.Pt(1, -1), east},
		{"down and left while facing down", south, image.Pt(-1, 1), south},
		{"down and left while facing up", north, image.Pt(-1, 1), west},
	} {
		if faces := play.Turn(check.faces, check.step); faces != check.want {
			t.Fatalf("%s: faces %v, want %v", check.name, faces, check.want)
		}
	}
}

// TestThePlayerFacesOneOfFour holds that the player starts facing down the
// screen, turns with each step, also one a wall stops, and that a step
// bent into a diagonal keeps the way already faced.
func TestThePlayerFacesOneOfFour(t *testing.T) {
	t.Parallel()
	levels := oneLevel(newFloor(t, map[image.Point]string{image.Pt(-1, 0): "wall"}))
	run := play.Start(floorID(1), image.Pt(0, 0))
	if faces := run.Player().Faces; faces != image.Pt(0, 1) {
		t.Fatalf("the player starts facing %v, want down the screen", faces)
	}
	tap(run, levels, play.West)
	if player := run.Player(); player.Faces != image.Pt(-1, 0) || player.Cell != image.Pt(0, 0) {
		t.Fatalf("a step a wall stops still turns the player: %+v", player)
	}
	run.Step(levels, play.Input{Held: play.East, Pressed: play.East})
	run.Step(levels, play.Input{Held: play.East | play.North, Pressed: play.North})
	if player := run.Player(); player.Cell != image.Pt(1, -1) || player.Facing != image.Pt(1, -1) ||
		player.Faces != image.Pt(1, 0) {
		t.Fatalf("a step bent into a diagonal keeps the way faced: %+v", player)
	}
	run.Place(floorID(1), image.Pt(3, 3))
	if faces := run.Player().Faces; faces != image.Pt(1, 0) {
		t.Fatalf("placed elsewhere, the player faces %v, want as before", faces)
	}
}
