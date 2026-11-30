package definition

import "github.com/bradhannah/berad-engine/engine/tiles"

// KindName names a kind of definition, as Ground or Pickup.
func KindName(kind tiles.Kind) string {
	switch kind {
	case tiles.KindGround:
		return "Ground"
	case tiles.KindWall:
		return "Wall"
	case tiles.KindDoor:
		return "Door"
	case tiles.KindStairs:
		return "Stairs"
	case tiles.KindPickup:
		return "Pickup"
	}

	return "Definition"
}

// firstColours are the flat colours a new definition is given, the first
// that no definition has yet.
func firstColours() []uint32 {
	return []uint32{
		0x8fc06a, 0xc9bd6e, 0xa8aba4, 0x5c8cc8, 0x9c4a3c, 0x6f7f96, 0x8a6a45, 0xc58f3d, 0x8e6cc9, 0x3f8f8a, 0xd9a400,
		0xb86f8f,
	}
}

// FreeColour returns the flat colour a new definition starts with: the
// first of a fixed few that none of the project's definitions has, or the
// first of them once all are taken.
func FreeColour(taken map[uint32]bool) uint32 {
	for _, offered := range firstColours() {
		if !taken[offered] {
			return offered
		}
	}

	return firstColours()[0]
}
