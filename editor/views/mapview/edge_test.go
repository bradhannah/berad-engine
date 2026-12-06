package mapview_test

import (
	"testing"

	"github.com/bradhannah/berad-engine/editor/client"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/views/frame/frametest"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
)

// withPond gives the fixture's floor a pond of water, three cells square
// from 8,1 to 10,3 with one more cell at 9,4, and gives water a sprite
// arranged as a ground's pieces, with a tile for Alone and for each further
// piece given, by what it joins.
//
//	. . . . . . . . ~ ~ ~ .   row 1
//	. . W W W W W W ~ ~ ~ .   row 2
//	. . W _ _ _ _ W ~ ~ ~ .   row 3
//	. . W _ _ _ _ W . ~ . .   row 4
func withPond(t *testing.T, f *fixture, drawn ...int) {
	t.Helper()
	withPondAs(t, f, art.ArrangeGroundPieces, floor.LayerGround, drawn...)
}

// withPondAs is withPond with water's sprite arranged as given and the
// water on the ground layer named: the first, in place of the grass, or a
// layer above it, with the grass left under it.
func withPondAs(t *testing.T, f *fixture, arranged art.Arrangement, layer string, drawn ...int) {
	t.Helper()
	withArt(t, f)
	ground := groundFloor(t)
	for _, cell := range [][2]int{
		{8, 1}, {9, 1}, {10, 1}, {8, 2}, {9, 2}, {10, 2}, {8, 3}, {9, 3}, {10, 3}, {9, 4},
	} {
		if _, err := ground.Floor.SetGroundOn(layer, cell[0], cell[1], "water"); err != nil {
			t.Fatal(err)
		}
	}
	f.docs.Put(groundID, "Ground", ground)
	ripples := frametest.ID(80)
	entries := []project.Entry{
		{ID: zoneID, Name: "Town", Format: "zone"}, {ID: groundID, Name: "Ground", Format: floor.FormatName},
		{ID: upperID, Name: "Upper", Format: floor.FormatName},
		{ID: gloomyID, Name: "gloomy", Format: art.PaletteFormatName},
		{ID: ripples, Name: "Ripples", Format: art.SpriteFormatName},
	}
	sprite := art.OneTile(frametest.ID(81), ids.ULID{})
	sprite.Arrange = arranged
	for index, joins := range append([]int{0}, drawn...) {
		tileID := frametest.ID(byte(81 + index))
		tile, err := art.NewTile(artTileSize)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tile.Set(0, 0, grey(1+index%5)); err != nil {
			t.Fatal(err)
		}
		f.docs.Put(tileID, "Tile", &artplugin.TileDocument{Tile: tile})
		entries = append(entries, project.Entry{ID: tileID, Name: "Tile", Format: art.TileFormatName})
		if index > 0 {
			sprite.More, sprite.Pieces = append(sprite.More, tileID), append(sprite.Pieces, joins)
		}
	}
	f.docs.Put(ripples, "Ripples", &artplugin.SpriteDocument{Sprite: sprite})
	f.docs.Put(project.IndexID(), "Project", project.NewIndex(entries))
	standIns := art.NewStandInSprites()
	if _, err := standIns.Set("water", ripples); err != nil {
		t.Fatal(err)
	}
	f.docs.Put(art.StandInsID(), art.StandInsName, &artplugin.StandInsDocument{Sprites: standIns})
	for _, changed := range []ids.ULID{art.StandInsID(), groundID} {
		snapshot := changed
		f.state.Changed(client.Update{Snapshot: &snapshot}, f.ctx)
	}
	f.draw()
	f.draw()
}

// TestAGroundShowsItsEdge draws a pond whose five pieces are drawn
// (increment 77): its middle shows Middle whole, a bank shows a straight
// towards the land and Middle towards the water, a corner is put together
// from four of the five, and a corner of land in it shows Cross. Beside a
// wall it goes by the ground that shows behind the wall: it runs up to a
// run of wall that shows water on its side, and keeps its bank by the
// wall's corner, where grass shows. With Middle not drawn the middle of a
// lake shows the middle of Cross, and with only Alone drawn the middle of
// Alone, so a lake is whole from the first drawing on.
func TestAGroundShowsItsEdge(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	withPond(t, f, 10, 5, 15, 255)
	for state, why := range map[string]string{
		"ground-piece:9,2=middle":                      "the pond's middle has water all round",
		"ground-piece:9,1=across,across,middle,middle": "its top bank is a straight above and the middle below",
		"ground-piece:10,1=across,alone,middle,down":   "its top-right corner is put together from four of the five",
		"ground-piece:10,2=middle,down,middle,down":    "its right bank is the middle towards the water",
		"ground-piece:9,3=middle,middle,cross,cross":   "where land comes into it at a corner, it shows Cross",
		"ground-piece:8,2=down,middle,middle,middle":   "by the wall's corner it keeps its bank where grass is behind",
		"ground-piece:8,3=middle,middle,across,across": "beside the wall's run it runs up to the wall, with no edge",
		"ground-piece:9,4=down,down,alone,alone":       "the cell below it is the end of a stream",
		"on:ground@9,1=water":                          "painted on the first ground layer, the water is in place of the grass",
		"on:ground-2@9,1=":                             "and nothing is over it",
	} {
		if !f.has(state) {
			t.Errorf("%s: %s", why, state)
		}
	}
	if f.has("ground-piece:5,5=alone") || f.has("ground-piece:3,2=alone") {
		t.Error("grass with one tile, and a cell with a wall on it, show no edge")
	}

	noMiddle := newFixture(t)
	withPond(t, noMiddle, 10, 5, 15)
	if !noMiddle.has("ground-piece:9,2=mid-cross,mid-cross,mid-cross,mid-cross") ||
		!noMiddle.has("ground-piece:9,1=across,across,mid-cross,mid-cross") {
		t.Error("with Middle not drawn, the middle of a lake shows the middle of Cross")
	}
	only := newFixture(t)
	withPond(t, only)
	if !only.has("ground-piece:9,2=mid-alone,mid-alone,mid-alone,mid-alone") ||
		!only.has("ground-piece:9,1=alone,alone,mid-alone,mid-alone") {
		t.Error("with only Alone drawn, a bank comes from it and the middle shows its middle")
	}
}

// TestWaterOverGrassHasItsEdge paints the pond on the second ground layer,
// with the grass left under it (increment 78): the water is the ground
// that counts, its edge is worked out on its own layer and is the same as
// when it lay in place of the grass, and under it the cell still holds its
// grass, which is what shows where the edge is clear. Behind the wall
// beside it each layer shows what the cells beside the wall hold on that
// layer.
func TestWaterOverGrassHasItsEdge(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	withPondAs(t, f, art.ArrangeGroundPieces, floor.SecondGround, 10, 5, 15, 255)
	for state, why := range map[string]string{
		"on:ground-2@9,1=water":                               "the water is on the second ground layer",
		"on:ground@9,1=grass":                                 "and the grass is still under it",
		"on:things@9,1=":                                      "with no pickup on it",
		"ground-piece:9,2=middle":                             "the pond's middle has water all round",
		"ground-piece:9,1=across,across,middle,middle":        "its top bank is a straight above and the middle below",
		"ground-piece:ground-2@10,1=across,alone,middle,down": "asked of its own layer, its corner is put together the same",
		"ground-piece:8,2=down,middle,middle,middle":          "by the wall's corner it keeps its bank",
		"ground-piece:8,3=middle,middle,across,across":        "beside the wall's run it runs up to the wall, with no edge",
		"behind:ground-2@7,3=,water,,water":                   "behind that wall the second layer shows water on the pond's side only",
		"behind:7,3=grass,grass,grass,grass":                  "and the first layer the grass either side of it, under the pond too",
	} {
		if !f.has(state) {
			t.Errorf("%s: %s", why, state)
		}
	}
	if f.has("ground-piece:ground@9,1=across,across,middle,middle") {
		t.Error("the grass under the bank has no edge of its own")
	}
}

// TestAGroundShownByAWallsPieces: a project made before grounds had pieces
// may hold a ground shown by a wall's. A map reads them as a ground's with
// no Middle, so the pond has its edge without anything being changed.
func TestAGroundShownByAWallsPieces(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	withPondAs(t, f, art.ArrangePieces, floor.LayerGround, 10, 5, 15)
	for state, why := range map[string]string{
		"ground-piece:9,2=mid-cross,mid-cross,mid-cross,mid-cross": "the pond's middle is whole, from the middle of Cross",
		"ground-piece:9,1=across,across,mid-cross,mid-cross":       "its top bank is a straight above",
		"ground-piece:10,1=across,alone,mid-cross,down":            "its corner is put together from the four",
		"ground-piece:9,4=down,down,alone,alone":                   "the cell below it is the end of a stream",
	} {
		if !f.has(state) {
			t.Errorf("%s: %s", why, state)
		}
	}
}
