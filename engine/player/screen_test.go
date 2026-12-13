package player_test

import (
	"math"
	"testing"

	"github.com/bradhannah/berad-engine/engine/player"
)

// TestAWholeNumberScaleIsNotSmoothed fits the game's screen to its room
// (increment 84). A room that is a whole number of times the screen, as a
// game's own window is when it opens, enlarges it by that number and shrinks
// it by nothing, so every pixel of the game keeps its hard edges. Any other
// room enlarges it by the next whole number and then shrinks that to fit,
// by less than 1, and only that shrinking is smooth. A room with no size
// is a scale of 0, a whole number like the others: nothing is divided by
// it.
func TestAWholeNumberScaleIsNotSmoothed(t *testing.T) {
	t.Parallel()
	for _, scale := range []float64{0, 1, 2, 3, 4, 8, 16} {
		if whole, shrink := player.Fitting(scale); float64(whole) != scale || shrink != 1 {
			t.Errorf("a scale of %v is enlarged by itself and shrunk by nothing: by %d, then by %v", scale, whole, shrink)
		}
	}
	const tolerance = 1e-9
	for scale, next := range map[float64]int{0.7: 1, 1.5: 2, 3.289: 4, 4.013: 5, 5.038: 6} {
		whole, shrink := player.Fitting(scale)
		if whole != next || shrink >= 1 || math.Abs(float64(whole)*shrink-scale) > tolerance {
			t.Errorf("a scale of %v is enlarged by %d and shrunk to fit: by %d, then by %v", scale, next, whole, shrink)
		}
	}
}
