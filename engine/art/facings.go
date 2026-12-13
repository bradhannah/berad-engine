package art

import (
	"image"

	"github.com/bradhannah/berad-engine/engine/ids"
)

// A character's facings (increment 85). A character that turns is drawn as
// four tiles, one for each way it faces: south, down the screen and towards
// whoever plays; west; north; and east. A sprite arranged as facings holds
// exactly the four, in that order, so its first tile is the one facing
// south, the way a character starts, and is what shows wherever nothing
// says which way a character faces. Each has a tile of its own from the
// start, empty until painted on and never made from another; one still
// empty is shown as the first, so a character is never missing where a
// facing has yet to be drawn.

// Facing is one of the four ways a character faces.
type Facing int

// The four facings, in the order a sprite holds their tiles. Rows count
// downwards, so south is down the screen.
const (
	FacingSouth Facing = iota
	FacingWest
	FacingNorth
	FacingEast
)

// FacingCount is how many facings a character has, and so how many tiles a
// sprite arranged as facings holds.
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

// Faced reports whether the sprite's tiles are a character's four facings.
func (s Sprite) Faced() bool { return s.Arrange == ArrangeFacings }

// FacingTile returns the tile a character facing a way shows: the one drawn
// for that facing, or the first, facing south, while that one is empty or
// the sprite is not arranged as facings.
func (s Sprite) FacingTile(facing Facing, empty Blank) ids.ULID {
	tiles := s.Tiles()
	if !s.Faced() || facing < 0 || int(facing) >= len(tiles) {
		return s.Tile
	}
	if tile := tiles[facing]; empty == nil || !empty(tile) {
		return tile
	}

	return s.Tile
}

// FacingsDrawn counts how many of the four facings are drawn. One whose
// tile is empty is not drawn.
func (s Sprite) FacingsDrawn(empty Blank) int {
	if !s.Faced() {
		return 0
	}
	count := 0
	for _, tile := range s.Tiles() {
		if empty == nil || !empty(tile) {
			count++
		}
	}

	return count
}
