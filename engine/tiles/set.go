package tiles

// Set is the definitions a project has: what the cells of its floors name
// (increment 71). A floor is read by a set, so walking, stairs, the joins of
// walls and what a cell is drawn as all follow the project's own
// definitions. A project that has made none is read by the built-in ten.
//
// A nil set is the built-in one.
type Set struct {
	listed []Definition
	places map[string]int
}

// NewSet returns a set of definitions, in the order given, which is the
// order they are offered in. A later definition with an ID already taken is
// left out.
func NewSet(definitions []Definition) *Set {
	set := &Set{listed: make([]Definition, 0, len(definitions)), places: make(map[string]int, len(definitions))}
	for _, definition := range definitions {
		if _, taken := set.places[definition.ID]; taken {
			continue
		}
		set.places[definition.ID] = len(set.listed)
		set.listed = append(set.listed, definition)
	}

	return set
}

// builtIn is the set of stand-ins, made once.
var builtIn = NewSet(StandIns()) //nolint:gochecknoglobals // The fixed list, read only.

// BuiltIn returns the built-in stand-ins as a set: what a floor is read by
// until it is given a project's own.
func BuiltIn() *Set { return builtIn }

// held is the set itself, or for a nil set the built-in one.
func (s *Set) held() *Set {
	if s == nil {
		return builtIn
	}

	return s
}

// All returns the definitions in the order they are offered.
func (s *Set) All() []Definition {
	return append([]Definition(nil), s.held().listed...)
}

// Lookup returns a definition by ID.
func (s *Set) Lookup(id string) (Definition, bool) {
	set := s.held()
	place, ok := set.places[id]
	if !ok {
		var none Definition

		return none, false
	}

	return set.listed[place], true
}

// ColorOf returns the flat colour for an ID: white for unassigned ground, a
// neutral grey for an ID no definition has.
func (s *Set) ColorOf(id string) uint32 {
	if id == "" {
		return colorNoGround
	}
	if definition, ok := s.Lookup(id); ok {
		return definition.Color
	}

	return colorUnknown
}

// Passable reports whether the player can stand on a tile. Unassigned
// ground and IDs that no definition has never block.
func (s *Set) Passable(id string) bool {
	definition, ok := s.Lookup(id)

	return !ok || definition.Passable
}

// Climb reports where stairs on a tile lead: 1 for the floor above, -1 for
// the floor below and 0 for a tile that is not stairs.
func (s *Set) Climb(id string) int {
	definition, _ := s.Lookup(id)
	switch definition.Category {
	case CategoryStairsUp:
		return 1
	case CategoryStairsDown:
		return -1
	case CategoryGround, CategoryWall, CategoryDoor, CategoryPickupSmall, CategoryPickupMedium:
		return 0
	default:
		return 0
	}
}

// IsWall reports whether an ID names a wall.
func (s *Set) IsWall(id string) bool {
	definition, ok := s.Lookup(id)

	return ok && definition.IsWall()
}

// IsPickup reports whether an ID names a pickup.
func (s *Set) IsPickup(id string) bool {
	definition, ok := s.Lookup(id)

	return ok && definition.IsPickup()
}

// Joins reports whether walls connect to the tile an ID names.
func (s *Set) Joins(id string) bool {
	definition, ok := s.Lookup(id)

	return ok && definition.Joins()
}

// Walls returns the wall definitions, in order.
func (s *Set) Walls() []Definition {
	var walls []Definition
	for _, definition := range s.held().listed {
		if definition.IsWall() {
			walls = append(walls, definition)
		}
	}

	return walls
}
