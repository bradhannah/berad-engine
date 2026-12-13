package art

import "image"

// A character's facings (increment 85). A character that turns faces one
// of four ways: south, down the screen and towards whoever plays; west;
// north; and east. It starts facing south, and that is what shows wherever
// nothing says which way a character faces. A sprite knows nothing of
// facing: a figure ties a sprite to each facing, for each thing a character
// does (increment 86).

// Facing is one of the four ways a character faces.
type Facing int

// The four facings, in the order a figure lists them. Rows count
// downwards, so south is down the screen.
const (
	FacingSouth Facing = iota
	FacingWest
	FacingNorth
	FacingEast
)

// FacingCount is how many facings a character has, and so how many slots a
// figure has for each action.
const FacingCount = 4

// TheFacings returns the four facings, in the order they are offered and
// held.
func TheFacings() []Facing {
	return []Facing{FacingSouth, FacingWest, FacingNorth, FacingEast}
}

// Step returns the step of one cell a character facing this way looks
// along.
func (f Facing) Step() image.Point {
	switch f {
	case FacingWest:
		return image.Pt(-1, 0)
	case FacingNorth:
		return image.Pt(0, -1)
	case FacingEast:
		return image.Pt(1, 0)
	case FacingSouth:
	}

	return image.Pt(0, 1)
}

// String names the way a facing looks: "south", "west", "north" or "east".
func (f Facing) String() string {
	switch f {
	case FacingWest:
		return "west"
	case FacingNorth:
		return "north"
	case FacingEast:
		return "east"
	case FacingSouth:
	}

	return "south"
}

// FacingOf returns the facing that looks along a step of one cell up, down,
// left or right. Any other step, none or a diagonal, is read as south, the
// way a character starts: whoever moves a character says which of the four
// it faces.
func FacingOf(step image.Point) Facing {
	for _, facing := range TheFacings() {
		if facing.Step() == step {
			return facing
		}
	}

	return FacingSouth
}
