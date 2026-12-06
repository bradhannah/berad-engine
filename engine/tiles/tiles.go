// Package tiles defines what a tile is and the built-in stand-ins: typed
// placeholder tiles that let an author lay out a map before its art exists.
//
// Stand-ins are a fixed set for now. Editable definitions arrive with the
// definition editor; until then a floor stores stand-in IDs.
package tiles

import (
	"image"

	"github.com/bradhannah/berad-engine/engine/ids"
)

// Layer is where a tile sits on a cell. Every cell has a ground tile and at
// most one tile on top of it.
type Layer int

// Layers, bottom to top.
const (
	LayerGround Layer = iota + 1
	LayerTop
)

// Category is a tile's role, which a stand-in makes recognisable on the map.
type Category string

// Categories of stand-in.
const (
	CategoryGround       Category = "ground"
	CategoryWall         Category = "wall"
	CategoryDoor         Category = "door"
	CategoryPickupSmall  Category = "pickup-small"
	CategoryPickupMedium Category = "pickup-medium"
	CategoryStairsUp     Category = "stairs-up"
	CategoryStairsDown   Category = "stairs-down"
)

// Definition describes one kind of tile. For walls, each definition is a wall
// family: art for the family supplies one variant per Mask value.
type Definition struct {
	// ID is permanent and is what floors store.
	ID string
	// Name is the label shown to authors.
	Name     string
	Layer    Layer
	Category Category
	// Color is the stand-in colour, 0xRRGGBB.
	Color       uint32
	Passable    bool
	BlocksSight bool
	Gettable    bool
	// Sprite is the sprite that shows the definition, once its author has
	// chosen one; until then it is drawn in its flat colour. A built-in
	// stand-in has none of its own.
	Sprite ids.ULID
}

// IsWall reports whether the tile is a wall of some family.
func (d Definition) IsWall() bool { return d.Category == CategoryWall }

// IsPickup reports whether the tile is a pickup of some size.
func (d Definition) IsPickup() bool {
	return d.Category == CategoryPickupSmall || d.Category == CategoryPickupMedium
}

// Joins reports whether walls connect to this tile when their variants are
// chosen. Doors sit in wall runs, so walls join them too.
func (d Definition) Joins() bool {
	return d.Category == CategoryWall || d.Category == CategoryDoor
}

// UnassignedWall is the wall family a wall has until the author chooses one.
const UnassignedWall = "wall"

// Stand-in colours.
const (
	colorGrass    = 0x8fc06a
	colorFloor    = 0xe8dcc4
	colorRoad     = 0xa8aba4
	colorWater    = 0x5c8cc8
	colorWall     = 0x4a4f58
	colorWallA    = 0x9c4a3c
	colorWallB    = 0x6f7f96
	colorWallC    = 0x8a6a45
	colorDoor     = 0xc58f3d
	colorPickupS  = 0xd9a400
	colorPickupM  = 0x3f8f8a
	colorStairsUp = 0x8e6cc9
	colorStairsDn = 0x55468f
	colorUnknown  = 0xc9cbc5
	colorNoGround = 0xffffff
)

// StandIns returns the built-in stand-in definitions in the order the editor
// offers them. An empty ID on the ground layer means unassigned ground.
func StandIns() []Definition {
	return []Definition{
		ground("grass", "Grass", colorGrass, true),
		ground("floor", "Floor", colorFloor, true),
		ground("road", "Road", colorRoad, true),
		ground("water", "Water", colorWater, false),
		wall(UnassignedWall, "Wall (no family)", colorWall),
		wall("wall.a", "Wall family A", colorWallA),
		wall("wall.b", "Wall family B", colorWallB),
		wall("wall.c", "Wall family C", colorWallC),
		{
			ID: "door", Name: "Door", Layer: LayerTop, Category: CategoryDoor, Color: colorDoor,
			Passable: true, BlocksSight: true, Gettable: false, Sprite: ids.ULID{},
		},
		stairs("stairs.up", "Stairs up", CategoryStairsUp, colorStairsUp),
		stairs("stairs.down", "Stairs down", CategoryStairsDown, colorStairsDn),
		pickup("pickup.small", "Small pickup", CategoryPickupSmall, colorPickupS),
		pickup("pickup.medium", "Medium pickup", CategoryPickupMedium, colorPickupM),
	}
}

// The questions below ask the built-in stand-ins. A floor is read by its
// own set of definitions, the project's once it has any (increment 71), so
// what is on a floor is asked of the floor's set instead.

// Lookup returns a stand-in by ID.
func Lookup(id string) (Definition, bool) { return builtIn.Lookup(id) }

// ColorOf returns the stand-in colour for an ID: white for unassigned ground,
// a neutral grey for an ID no stand-in has.
func ColorOf(id string) uint32 { return builtIn.ColorOf(id) }

// Passable reports whether the player can stand on a stand-in.
func Passable(id string) bool { return builtIn.Passable(id) }

// Climb reports where a stairs stand-in leads: 1 up, -1 down, 0 for none.
func Climb(id string) int { return builtIn.Climb(id) }

// WallFamilies returns the wall stand-ins.
func WallFamilies() []Definition { return builtIn.Walls() }

// IsWall reports whether an ID names a wall stand-in.
func IsWall(id string) bool { return builtIn.IsWall(id) }

// Joins reports whether walls connect to the stand-in an ID names.
func Joins(id string) bool { return builtIn.Joins(id) }

func ground(id, name string, color uint32, passable bool) Definition {
	return Definition{
		ID: id, Name: name, Layer: LayerGround, Category: CategoryGround, Color: color,
		Passable: passable, BlocksSight: false, Gettable: false, Sprite: ids.ULID{},
	}
}

func wall(id, name string, color uint32) Definition {
	return Definition{
		ID: id, Name: name, Layer: LayerTop, Category: CategoryWall, Color: color,
		Passable: false, BlocksSight: true, Gettable: false, Sprite: ids.ULID{},
	}
}

func stairs(id, name string, category Category, color uint32) Definition {
	return Definition{
		ID: id, Name: name, Layer: LayerTop, Category: category, Color: color,
		Passable: true, BlocksSight: false, Gettable: false, Sprite: ids.ULID{},
	}
}

func pickup(id, name string, category Category, color uint32) Definition {
	return Definition{
		ID: id, Name: name, Layer: LayerTop, Category: category, Color: color,
		Passable: true, BlocksSight: false, Gettable: true, Sprite: ids.ULID{},
	}
}

// Mask records which of a tile's four neighbours it joins. Art for a wall
// family supplies one variant per value, so corners, ends, junctions and
// straight runs are chosen automatically.
type Mask uint8

// Neighbour bits.
const (
	North Mask = 1 << iota
	East
	South
	West
)

// Corner bits. A wall joins only the four neighbours at its sides; a ground
// drawn as pieces looks at the four at its corners too (increment 77).
const (
	NorthEast Mask = 16 << iota
	SouthEast
	SouthWest
	NorthWest
)

// Sides is the four neighbours at a cell's sides.
const Sides = North | East | South | West

// MaskOf builds a mask from the four neighbours.
func MaskOf(north, east, south, west bool) Mask {
	var mask Mask
	for bit, joined := range map[Mask]bool{North: north, East: east, South: south, West: west} {
		if joined {
			mask |= bit
		}
	}

	return mask
}

// Has reports whether the mask joins a neighbour.
func (m Mask) Has(direction Mask) bool { return m&direction != 0 }

// wallShare is how much of its cell a wall or door with no art fills
// across: its core is half a cell wide.
const wallShare = 2

// StandInWall returns what a wall or a door with no art fills in its cell:
// first a core in the middle, half the cell wide and at least minCore, then
// an arm from it towards each neighbour it joins. The ground shows in the
// rest of the cell, so the editor and a game draw it alike.
func StandInWall(cell image.Rectangle, mask Mask, minCore int) []image.Rectangle {
	size := cell.Dx()
	inset := (size - max(size/wallShare, minCore)) / wallShare
	core := image.Rect(cell.Min.X+inset, cell.Min.Y+inset, cell.Max.X-inset, cell.Max.Y-inset)
	parts := []image.Rectangle{core}
	if mask.Has(North) {
		parts = append(parts, image.Rect(core.Min.X, cell.Min.Y, core.Max.X, core.Min.Y))
	}
	if mask.Has(South) {
		parts = append(parts, image.Rect(core.Min.X, core.Max.Y, core.Max.X, cell.Max.Y))
	}
	if mask.Has(West) {
		parts = append(parts, image.Rect(cell.Min.X, core.Min.Y, core.Min.X, core.Max.Y))
	}
	if mask.Has(East) {
		parts = append(parts, image.Rect(core.Max.X, core.Min.Y, cell.Max.X, core.Max.Y))
	}

	return parts
}
