package art

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// DefaultTileSize is the tile size a project starts with.
const DefaultTileSize = 24

// Arrangement is how a cell of a map chooses among a sprite's tiles
// (increment 70).
type Arrangement string

// The arrangements. One shows the first tile in every cell. A pattern lays
// the tiles in a grid that repeats across the map. Random picks one for
// each cell by the cell's position, so it is the same every time. Pieces
// are a wall's: a cell shows the piece for what the wall joins there
// (increment 73). Ground pieces are a ground's: a cell shows the piece for
// which of its eight neighbours hold the same ground, so the ground has an
// edge (increment 77).
const (
	ArrangeOne          Arrangement = ""
	ArrangePattern      Arrangement = "pattern"
	ArrangeRandom       Arrangement = "random"
	ArrangePieces       Arrangement = "pieces"
	ArrangeGroundPieces Arrangement = "ground-pieces"
)

// Limits on a sprite's tiles: a pattern is at most MaxPattern tiles across
// and down, a tile picked at random has a weight from 1 to MaxWeight, and
// a sprite holds at most MaxTiles.
const (
	MaxPattern = 8
	MaxWeight  = 9
	MaxTiles   = MaxPattern * MaxPattern
)

// Sprite is what a definition shows: one or more tiles, each one cell in
// size; bigger sprites come later.
//
// Tile is the sprite's first tile, which is all a character shows, and More
// its others in order. Arrange says how a cell of a map chooses among them:
// for a pattern, Across is how many tiles wide its grid is, the tiles laid
// in rows; for random, Weights has a number for each tile, how often it is
// picked beside the others, and Shuffle numbers the arrangement, so another
// number moves every pick; for pieces, Pieces says what each tile after
// the first joins, the first being the piece that joins nothing. The
// editor chooses how a sprite is arranged when it makes one (increment 89):
// Start is a sprite as it is made.
//
// Moves says how each tile moves, one for each tile in order, when any has
// a frame after its first (increment 90); a sprite none of whose tiles
// moves has none. Apart says that the cells of a map each keep their own
// time, and not all the same.
//
// Template names the template the sprite is drawn to in the editor, if any:
// rules about where it may be painted and guides to draw to (increment 16).
// It never changes how the sprite looks, and games ignore it.
type Sprite struct {
	Tile     ids.ULID    `json:"tile"`
	More     []ids.ULID  `json:"more,omitempty"`
	Arrange  Arrangement `json:"arrange,omitempty"`
	Across   int         `json:"across,omitempty"`
	Weights  []int       `json:"weights,omitempty"`
	Shuffle  int         `json:"shuffle,omitempty"`
	Pieces   []int       `json:"pieces,omitempty"`
	Moves    []Motion    `json:"moves,omitempty"`
	Apart    bool        `json:"apart,omitempty"`
	Template ids.ULID    `json:"template,omitzero"`
}

// OneTile returns a sprite of one tile, drawn to a template or to none.
func OneTile(tile, template ids.ULID) Sprite {
	return Sprite{
		Tile: tile, More: nil, Arrange: ArrangeOne, Across: 0, Weights: nil, Shuffle: 0, Pieces: nil, Moves: nil,
		Apart: false, Template: template,
	}
}

// StartTiles is how many tiles a sprite arranged a way is made with: one,
// or a tile for each piece its author draws, a wall's four or a ground's
// five.
func StartTiles(arrange Arrangement) int {
	switch arrange {
	case ArrangePieces:
		return len(TheFour())
	case ArrangeGroundPieces:
		return len(TheFive())
	case ArrangeOne, ArrangePattern, ArrangeRandom:
	}

	return 1
}

// Start returns a sprite as it is made, arranged a way, from the tiles it
// starts with, as many as StartTiles says: one tile; a pattern of that one
// tile, to be made larger; one tile picked every time, to be joined by
// others; or a wall's or a ground's pieces, the first tile the piece Alone
// and the others the rest of the four or the five, in their order.
func Start(arrange Arrangement, tiles []ids.ULID, template ids.ULID) (Sprite, error) {
	sprite := OneTile(ids.ULID{}, template)
	if len(tiles) != StartTiles(arrange) {
		return sprite, fmt.Errorf("%w: a sprite arranged %q starts with %d tiles, not %d", ErrData, arrange,
			StartTiles(arrange), len(tiles))
	}
	sprite.Tile, sprite.Arrange = tiles[0], arrange
	switch arrange {
	case ArrangePattern:
		sprite.Across = 1
	case ArrangeRandom:
		sprite.Weights = []int{1}
	case ArrangePieces:
		sprite.More, sprite.Pieces = slices.Clone(tiles[1:]), joined(TheFour()[1:])
	case ArrangeGroundPieces:
		sprite.More, sprite.Pieces = slices.Clone(tiles[1:]), joined(TheFive()[1:])
	case ArrangeOne:
	}

	return sprite, sprite.Validate()
}

// joined lists what pieces join, as a sprite saves it.
func joined(pieces []tiles.Mask) []int {
	joins := make([]int, 0, len(pieces))
	for _, piece := range pieces {
		joins = append(joins, int(piece))
	}

	return joins
}

// Tiles returns the sprite's tiles in order, the first first.
func (s Sprite) Tiles() []ids.ULID {
	return append([]ids.ULID{s.Tile}, s.More...)
}

// Equal reports whether two sprites hold the same tiles, arranged the same
// way and moving the same way, drawn to the same template.
func (s Sprite) Equal(other Sprite) bool {
	return s.Tile == other.Tile && slices.Equal(s.More, other.More) && s.Arrange == other.Arrange &&
		s.Across == other.Across && slices.Equal(s.Weights, other.Weights) && s.Shuffle == other.Shuffle &&
		slices.Equal(s.Pieces, other.Pieces) && slices.EqualFunc(s.Moves, other.Moves, Motion.Equal) &&
		s.Apart == other.Apart && s.Template == other.Template
}

// Down is how many tiles tall a pattern's grid is.
func (s Sprite) Down() int {
	if s.Across < 1 {
		return 1
	}

	return (1 + len(s.More)) / s.Across
}

// IndexAt returns which of the sprite's tiles the cell of a map at a column
// and row shows, counted from the zone's origin: always the first for one
// tile; the tile at the column and row within the pattern, which repeats
// in every direction and never breaks at the origin; or for random, one
// picked by the cell's position and the arrangement's number, the same in
// the editor and in a game.
func (s Sprite) IndexAt(col, row int) int {
	switch s.Arrange {
	case ArrangePattern:
		if s.Across < 1 {
			return 0
		}

		return wrap(row, s.Down())*s.Across + wrap(col, s.Across)
	case ArrangeRandom:
		return s.pick(col, row)
	case ArrangeOne, ArrangePieces, ArrangeGroundPieces:
	}

	return 0
}

// TileAt returns the tile the cell of a map at a column and row shows.
func (s Sprite) TileAt(col, row int) ids.ULID {
	if index := s.IndexAt(col, row); index > 0 && index <= len(s.More) {
		return s.More[index-1]
	}

	return s.Tile
}

// wrap is the remainder that is never negative, so a pattern repeats to
// the left of and above the origin as it does to the right and below.
func wrap(value, size int) int {
	if size < 1 {
		return 0
	}

	return ((value % size) + size) % size
}

// The numbers a cell's position is mixed with to pick its tile at random.
// They never change: a different mix would move every random tile of every
// map already painted. TestRandomPicksAreFixed holds them.
const (
	mixCol     = 0x9E3779B97F4A7C15
	mixRow     = 0xC2B2AE3D27D4EB4F
	mixShuffle = 0x165667B19E3779F9
	mixFirst   = 0xBF58476D1CE4E5B9
	mixSecond  = 0x94D049BB133111EB
	shiftFirst = 30
	shiftNext  = 27
	shiftLast  = 31
)

// pick returns the tile a cell shows when one is picked at random: the
// cell's column and row and the arrangement's number, mixed into one
// number, choose among the tiles by their weights.
func (s Sprite) pick(col, row int) int {
	total := 0
	for _, weight := range s.Weights {
		total += max(weight, 0)
	}
	if total < 1 {
		return 0
	}
	//nolint:gosec // The total of at most 64 weights of at most 9 fits either way.
	chosen := int(mixed(col, row, s.Shuffle) % uint64(total))
	for index, weight := range s.Weights {
		if chosen < weight {
			return index
		}
		chosen -= max(weight, 0)
	}

	return 0
}

// mixed is a cell's column and row and a number that moves every cell
// together, mixed into one number.
func mixed(col, row, salt int) uint64 {
	//nolint:gosec // A position is mixed as bits, whatever its sign.
	mix := uint64(col)*mixCol ^ uint64(row)*mixRow ^ uint64(salt)*mixShuffle
	mix ^= mix >> shiftFirst
	mix *= mixFirst
	mix ^= mix >> shiftNext
	mix *= mixSecond
	mix ^= mix >> shiftLast

	return mix
}

// Validate reports a sprite whose tiles do not fit how they are arranged,
// or whose frames do not fit its tiles.
func (s Sprite) Validate() error {
	count := 1 + len(s.More)
	switch {
	case s.Tile.IsZero() || slices.ContainsFunc(s.More, ids.ULID.IsZero):
		return fmt.Errorf("%w: sprite has a tile with no ID", ErrData)
	case count > MaxTiles:
		return fmt.Errorf("%w: sprite has %d tiles, more than %d", ErrData, count, MaxTiles)
	}
	if err := s.validateMoves(); err != nil {
		return err
	}
	if s.Pieced() || len(s.Pieces) > 0 {
		return s.validatePieces()
	}

	return s.validateArranged(count)
}

// validateArranged reports tiles that do not fit one tile, a pattern or
// tiles picked at random.
func (s Sprite) validateArranged(count int) error {
	switch s.Arrange {
	case ArrangeOne:
		return nil
	case ArrangePattern:
		if s.Across < 1 || s.Across > MaxPattern || count%s.Across != 0 || count/s.Across > MaxPattern {
			return fmt.Errorf("%w: %d tiles do not make a pattern %d across", ErrData, count, s.Across)
		}

		return nil
	case ArrangeRandom:
		if len(s.Weights) != count {
			return fmt.Errorf("%w: %d tiles picked at random have %d weights", ErrData, count, len(s.Weights))
		}
		for _, weight := range s.Weights {
			if weight < 1 || weight > MaxWeight {
				return fmt.Errorf("%w: a weight of %d", ErrData, weight)
			}
		}

		return nil
	case ArrangePieces, ArrangeGroundPieces:
	}

	return fmt.Errorf("%w: sprite arranged %q", ErrData, s.Arrange)
}

// Encode returns the sprite's saved data.
func (s Sprite) Encode() (json.RawMessage, error) {
	data, err := json.Marshal(s)
	if err != nil {
		return nil, fmt.Errorf("encode sprite: %w", err)
	}

	return data, nil
}

// DecodeSprite reads saved sprite data in the current format.
func DecodeSprite(data json.RawMessage) (Sprite, error) {
	var sprite Sprite
	if err := json.Unmarshal(data, &sprite); err != nil {
		return sprite, fmt.Errorf("%w: %w", ErrData, err)
	}
	if sprite.Tile.IsZero() {
		return sprite, fmt.Errorf("%w: sprite has no tile", ErrData)
	}
	if err := sprite.Validate(); err != nil {
		return sprite, err
	}

	return sprite, nil
}

// Settings are a game's art settings: for now, its tile size.
type Settings struct {
	TileSize int `json:"tileSize"`
}

// DefaultSettings returns the settings a project starts with.
func DefaultSettings() Settings { return Settings{TileSize: DefaultTileSize} }

// Validate reports settings out of range.
func (s Settings) Validate() error {
	if s.TileSize < MinTileSize || s.TileSize > MaxTileSize {
		return fmt.Errorf("%w: %d", ErrSize, s.TileSize)
	}

	return nil
}

// Encode returns the settings' saved data.
func (s Settings) Encode() (json.RawMessage, error) {
	data, err := json.Marshal(s)
	if err != nil {
		return nil, fmt.Errorf("encode art settings: %w", err)
	}

	return data, nil
}

// DecodeSettings reads saved art settings in the current format.
func DecodeSettings(data json.RawMessage) (Settings, error) {
	var settings Settings
	if err := json.Unmarshal(data, &settings); err != nil {
		return settings, fmt.Errorf("%w: %w", ErrData, err)
	}
	if err := settings.Validate(); err != nil {
		return settings, fmt.Errorf("%w: %w", ErrData, err)
	}

	return settings, nil
}

// Player is what the stand-in sprites record the player's sprite under, beside
// the stand-ins; no stand-in has this ID.
const Player = "player"

// CanShowSprite reports whether a stand-in can be shown by a sprite: any
// built-in stand-in, or the player. A wall shows one sprite in every cell,
// with no corner or edge pieces, until wall families supply a sprite for each
// neighbour arrangement (increment 14).
func CanShowSprite(standIn string) bool {
	_, ok := tiles.Lookup(standIn)

	return ok || standIn == Player
}

// StandInSprites records which sprite shows each stand-in, and the player,
// until definitions can be edited and carry their own sprites.
type StandInSprites struct {
	sprites map[string]ids.ULID
}

type wireStandIns struct {
	Sprites map[string]ids.ULID `json:"sprites"`
}

// NewStandInSprites returns a record with no stand-in shown by a sprite.
func NewStandInSprites() *StandInSprites {
	return &StandInSprites{sprites: map[string]ids.ULID{}}
}

// Sprite returns the sprite that shows a stand-in.
func (s *StandInSprites) Sprite(standIn string) (ids.ULID, bool) {
	sprite, ok := s.sprites[standIn]

	return sprite, ok
}

// StandIns returns the stand-ins shown by a sprite, in sorted order.
func (s *StandInSprites) StandIns() []string {
	return slices.Sorted(maps.Keys(s.sprites))
}

// Set chooses the sprite that shows a stand-in, or with a zero sprite goes
// back to its flat colour. It returns the sprite that showed it before, or
// zero.
func (s *StandInSprites) Set(standIn string, sprite ids.ULID) (ids.ULID, error) {
	if !CanShowSprite(standIn) {
		var none ids.ULID

		return none, fmt.Errorf("%w: %q", ErrStandIn, standIn)
	}
	previous := s.sprites[standIn]
	if sprite.IsZero() {
		delete(s.sprites, standIn)
	} else {
		s.sprites[standIn] = sprite
	}

	return previous, nil
}

// Clone returns an independent copy.
func (s *StandInSprites) Clone() *StandInSprites {
	return &StandInSprites{sprites: maps.Clone(s.sprites)}
}

// Equal reports whether two records show the same stand-ins by the same
// sprites.
func (s *StandInSprites) Equal(other *StandInSprites) bool {
	return maps.Equal(s.sprites, other.sprites)
}

// Encode returns the record's saved data, stand-ins in sorted order.
func (s *StandInSprites) Encode() (json.RawMessage, error) {
	data, err := json.Marshal(wireStandIns{Sprites: s.sprites})
	if err != nil {
		return nil, fmt.Errorf("encode stand-in sprites: %w", err)
	}

	return data, nil
}

// DecodeStandInSprites reads saved stand-in sprites in the current format.
func DecodeStandInSprites(data json.RawMessage) (*StandInSprites, error) {
	var wire wireStandIns
	if err := json.Unmarshal(data, &wire); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrData, err)
	}
	record := NewStandInSprites()
	for _, standIn := range slices.Sorted(maps.Keys(wire.Sprites)) {
		sprite := wire.Sprites[standIn]
		if sprite.IsZero() {
			return nil, fmt.Errorf("%w: %q has no sprite", ErrData, standIn)
		}
		if _, err := record.Set(standIn, sprite); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrData, err)
		}
	}

	return record, nil
}
