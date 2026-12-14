package art_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

func TestSprite(t *testing.T) {
	t.Parallel()
	sprite := art.Sprite{Tile: id(5)}
	data, err := sprite.Encode()
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := art.DecodeSprite(data)
	if err != nil || !decoded.Equal(sprite) {
		t.Fatalf("round trip: %+v %v", decoded, err)
	}
	if _, err := art.DecodeSprite([]byte(`{"tile":"00000000000000000000000000"}`)); !errors.Is(err, art.ErrData) {
		t.Fatalf("a sprite without a tile: %v", err)
	}
}

func TestSpriteTemplate(t *testing.T) {
	t.Parallel()
	sprite := art.Sprite{Tile: id(5), Template: id(6)}
	data, err := sprite.Encode()
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := art.DecodeSprite(data)
	if err != nil || !decoded.Equal(sprite) {
		t.Fatalf("round trip: %+v %v", decoded, err)
	}
	plain, err := art.Sprite{Tile: id(5), Template: ids.ULID{}}.Encode()
	if err != nil || strings.Contains(string(plain), "template") {
		t.Fatalf("a sprite drawn to no template is saved as %s: %v", plain, err)
	}
	if art.SpriteFormat().Current != 3 || art.SpriteFormat().Migrations[1] == nil ||
		art.SpriteFormat().Migrations[2] == nil {
		t.Fatal("sprites are version 3 and read versions 1 and 2")
	}
	upgraded, err := art.SpriteFormat().Migrations[1](plain)
	if err != nil || string(upgraded) != string(plain) {
		t.Fatalf("a version 1 sprite reads unchanged: %s %v", upgraded, err)
	}
}

func TestSettings(t *testing.T) {
	t.Parallel()
	if art.DefaultSettings().TileSize != 24 {
		t.Fatal("projects start with 24-pixel tiles")
	}
	data, err := art.Settings{TileSize: 24}.Encode()
	if err != nil || string(data) != `{"tileSize":24}` {
		t.Fatalf("settings saved as %s: %v", data, err)
	}
	decoded, err := art.DecodeSettings(data)
	if err != nil || decoded.TileSize != 24 {
		t.Fatalf("round trip: %+v %v", decoded, err)
	}
	for _, bad := range []string{`{"tileSize":4}`, `{"tileSize":500}`, `{}`, `[`} {
		if _, err := art.DecodeSettings([]byte(bad)); err == nil {
			t.Fatalf("decoded settings %s", bad)
		}
	}
}

func TestStandInSprites(t *testing.T) {
	t.Parallel()
	record := art.NewStandInSprites()
	for _, standIn := range []string{"no-such-stand-in", ""} {
		if _, err := record.Set(standIn, id(1)); !errors.Is(err, art.ErrStandIn) {
			t.Fatalf("stand-in %q: %v", standIn, err)
		}
	}
	if !art.CanShowSprite("door") || !art.CanShowSprite("grass") || !art.CanShowSprite("wall.b") ||
		!art.CanShowSprite(tiles.UnassignedWall) || !art.CanShowSprite(art.Player) {
		t.Fatal("every stand-in, walls included, and the player can show a sprite")
	}
	if previous, err := record.Set("pickup.small", id(1)); err != nil || !previous.IsZero() {
		t.Fatalf("first sprite: %v %v", previous, err)
	}
	if _, err := record.Set("door", id(2)); err != nil {
		t.Fatal(err)
	}
	if previous, err := record.Set("pickup.small", id(3)); err != nil || previous != id(1) {
		t.Fatalf("replacing a sprite returns the old one: %v %v", previous, err)
	}
	data, err := record.Encode()
	if err != nil {
		t.Fatal(err)
	}
	want := `{"sprites":{"door":"01J00000000000000000000002","pickup.small":"01J00000000000000000000003"}}`
	if string(data) != want {
		t.Fatalf("saved as %s", data)
	}
	decoded, err := art.DecodeStandInSprites(data)
	if err != nil || !decoded.Equal(record) {
		t.Fatalf("round trip: %v", err)
	}
	if _, err := record.Set("door", ids.ULID{}); err != nil {
		t.Fatal(err)
	}
	if _, shown := record.Sprite("door"); shown || len(record.StandIns()) != 1 {
		t.Fatal("a zero sprite puts the stand-in back to its flat colour")
	}
	if _, err := art.DecodeStandInSprites([]byte(`{"sprites":{"no-such":"01J00000000000000000000002"}}`)); err == nil {
		t.Fatal("decoded a sprite showing a stand-in there is no such")
	}
}

// TestAPatternRepeatsFromTheOrigin lays six tiles three across and two
// down: the cell at a column and row shows the tile at the column and row
// within the grid, which repeats in every direction and does not break at
// the origin (increment 70).
func TestAPatternRepeatsFromTheOrigin(t *testing.T) {
	t.Parallel()
	sprite := art.Sprite{
		Tile: id(1), More: []ids.ULID{id(2), id(3), id(4), id(5), id(6)}, Arrange: art.ArrangePattern, Across: 3,
	}
	if err := sprite.Validate(); err != nil || sprite.Down() != 2 {
		t.Fatalf("six tiles three across are two down: %d %v", sprite.Down(), err)
	}
	for _, check := range []struct{ col, row, want int }{
		{0, 0, 0}, {2, 0, 2}, {3, 0, 0}, {0, 1, 3}, {2, 1, 5}, {0, 2, 0},
		{-1, 0, 2}, {-3, -1, 3}, {-4, -2, 2}, {7, 5, 4},
	} {
		if got := sprite.IndexAt(check.col, check.row); got != check.want {
			t.Errorf("cell %d,%d shows tile %d, want %d", check.col, check.row, got, check.want)
		}
	}
	if got := sprite.TileAt(4, 1); got != id(5) {
		t.Fatalf("cell 4,1 shows %v, want the fifth tile", got)
	}
	if one := art.OneTile(id(1), ids.ULID{}); one.IndexAt(7, -3) != 0 || one.TileAt(7, -3) != id(1) {
		t.Fatal("a sprite of one tile shows it in every cell")
	}
}

// TestRandomPicksAreFixed holds the tile each cell picks at random. These
// answers must never change: every map painted with a random sprite shows
// them, in the editor and in a game. Another arrangement number moves the
// picks, and the weights are kept to.
func TestRandomPicksAreFixed(t *testing.T) {
	t.Parallel()
	sprite := art.Sprite{
		Tile: id(1), More: []ids.ULID{id(2), id(3)}, Arrange: art.ArrangeRandom, Weights: []int{3, 2, 1}, Shuffle: 4,
	}
	if err := sprite.Validate(); err != nil {
		t.Fatal(err)
	}
	picks := func(row int) string {
		line := ""
		for col := -2; col < 6; col++ {
			line += string(rune('0' + sprite.IndexAt(col, row)))
		}

		return line
	}
	for row, want := range map[int]string{-1: "11110000", 0: "12022022", 1: "01112000", 2: "10221101"} {
		if got := picks(row); got != want {
			t.Errorf("row %d, columns -2 to 5, arrangement 4: %s, want %s", row, got, want)
		}
	}
	var counts [3]int
	for row := range 100 {
		for col := range 100 {
			counts[sprite.IndexAt(col, row)]++
		}
	}
	if counts != [3]int{5021, 3314, 1665} {
		t.Errorf("ten thousand cells at 3 to 2 to 1: %v", counts)
	}
	sprite.Shuffle = 5
	if got := picks(0); got != "01010110" {
		t.Errorf("arrangement 5 picks afresh: %s", got)
	}
}

// TestSpriteTilesMustFitHowTheyAreArranged refuses a pattern that is not a
// full grid or is too large, weights that do not match the tiles or are out
// of range, and an arrangement it does not know.
func TestSpriteTilesMustFitHowTheyAreArranged(t *testing.T) {
	t.Parallel()
	many := make([]ids.ULID, art.MaxTiles)
	for index := range many {
		many[index] = id(100 + index)
	}
	for name, sprite := range map[string]art.Sprite{
		"five tiles two across":   {Tile: id(1), More: []ids.ULID{id(2), id(3), id(4), id(5)}, Arrange: art.ArrangePattern, Across: 2},
		"a pattern none across":   {Tile: id(1), More: []ids.ULID{id(2)}, Arrange: art.ArrangePattern},
		"nine across":             {Tile: id(1), More: many[:8], Arrange: art.ArrangePattern, Across: 9},
		"two tiles, one weight":   {Tile: id(1), More: []ids.ULID{id(2)}, Arrange: art.ArrangeRandom, Weights: []int{1}},
		"a weight of none":        {Tile: id(1), More: []ids.ULID{id(2)}, Arrange: art.ArrangeRandom, Weights: []int{1, 0}},
		"a weight of ten":         {Tile: id(1), More: []ids.ULID{id(2)}, Arrange: art.ArrangeRandom, Weights: []int{1, 10}},
		"an unknown arrangement":  {Tile: id(1), Arrange: "spiral"},
		"a tile with no ID":       {Tile: id(1), More: []ids.ULID{{}}},
		"more tiles than allowed": {Tile: id(1), More: many},
	} {
		data, err := sprite.Encode()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := art.DecodeSprite(data); !errors.Is(err, art.ErrData) {
			t.Errorf("%s: %v", name, err)
		}
	}
	kept := art.Sprite{Tile: id(1), More: []ids.ULID{id(2), id(3)}}
	if err := kept.Validate(); err != nil || kept.IndexAt(5, 5) != 0 {
		t.Fatalf("a sprite showing one tile keeps its others: %v", err)
	}
	old, err := art.DecodeSprite([]byte(`{"tile":"` + id(5).String() + `"}`))
	if err != nil || !old.Equal(art.OneTile(id(5), ids.ULID{})) {
		t.Fatalf("a sprite saved before reads as one tile: %+v %v", old, err)
	}
}

// TestASpriteStartsArrangedAWay makes a sprite of each arrangement as the
// editor does (increment 89): one tile; a pattern of one tile; one tile
// picked every time; a wall's four pieces and a ground's five, the first
// tile Alone. Each is a sprite that can be saved, and each refuses any
// other number of tiles.
func TestASpriteStartsArrangedAWay(t *testing.T) {
	t.Parallel()
	five := make([]ids.ULID, 0, 5)
	for index := range 5 {
		five = append(five, id(40+index))
	}
	template := id(50)
	for arrange, count := range map[art.Arrangement]int{
		art.ArrangeOne: 1, art.ArrangePattern: 1, art.ArrangeRandom: 1, art.ArrangePieces: 4,
		art.ArrangeGroundPieces: 5,
	} {
		if art.StartTiles(arrange) != count {
			t.Fatalf("a sprite arranged %q starts with %d tiles, not %d", arrange, art.StartTiles(arrange), count)
		}
		sprite, err := art.Start(arrange, five[:count], template)
		if err != nil || sprite.Arrange != arrange || sprite.Tile != five[0] || len(sprite.More) != count-1 ||
			sprite.Template != template {
			t.Fatalf("started %q: %+v, %v", arrange, sprite, err)
		}
		data, err := sprite.Encode()
		if err != nil {
			t.Fatal(err)
		}
		if read, err := art.DecodeSprite(data); err != nil || !read.Equal(sprite) {
			t.Fatalf("a sprite started %q is saved and read back: %+v, %v", arrange, read, err)
		}
		if _, err := art.Start(arrange, five[:count%5+1], template); !errors.Is(err, art.ErrData) {
			t.Fatalf("a sprite arranged %q with another number of tiles: %v", arrange, err)
		}
	}
	pattern, _ := art.Start(art.ArrangePattern, five[:1], ids.ULID{})
	random, _ := art.Start(art.ArrangeRandom, five[:1], ids.ULID{})
	if pattern.Across != 1 || pattern.Down() != 1 || len(random.Weights) != 1 || random.Weights[0] != 1 {
		t.Fatalf("a pattern starts as one tile, and one tile picked at random is picked once: %+v, %+v", pattern, random)
	}
	wall, _ := art.Start(art.ArrangePieces, five[:4], ids.ULID{})
	ground, _ := art.Start(art.ArrangeGroundPieces, five, ids.ULID{})
	for index, piece := range art.TheFour() {
		if tile, drawn := wall.PieceTile(piece); !drawn || tile != five[index] {
			t.Fatalf("a wall's piece %d has the tile at its place: %v, %v", piece, tile, drawn)
		}
	}
	for index, piece := range art.TheFive() {
		if tile, drawn := ground.PieceTile(piece); !drawn || tile != five[index] {
			t.Fatalf("a ground's piece %d has the tile at its place: %v, %v", piece, tile, drawn)
		}
	}
	if _, err := art.Start("sideways", five[:1], ids.ULID{}); !errors.Is(err, art.ErrData) {
		t.Fatalf("an arrangement there is none of: %v", err)
	}
}
