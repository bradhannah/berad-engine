package player_test

import (
	"testing"
	"testing/fstest"

	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/player"
)

// The documents of a field whose grass moves: its sprite, its tile and the
// tile's second frame, then the second frame of the player's walk east and
// the grass's third frame.
const (
	grassSprite = 80
	grassTile   = 81
	grassSecond = 82
	walkSecond  = 83
	grassThird  = 84
)

// painted is a tile with one pixel painted on it.
func painted(t *testing.T) *art.Tile {
	t.Helper()
	tile, err := art.NewTile(art.DefaultTileSize)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tile.Set(0, 0, art.Loose(0x336699, art.MaxOpacity)); err != nil {
		t.Fatal(err)
	}

	return tile
}

// movingField is the field a figure's player walks, whose grass moves as
// one motion says and whose player's walk east moves as the other says.
// The frames either may name are painted: the grass's second and third,
// and the walk's second.
func movingField(t *testing.T, grassMoves, walkMoves art.Motion) fstest.MapFS {
	t.Helper()
	folder := figuredField(t)
	grass := art.OneTile(id(grassTile), ids.ULID{})
	grass.Moves = []art.Motion{grassMoves}
	folder["sprites/grass.json"] = document(t, art.SpriteFormatName, art.SpriteVersion, id(grassSprite), "Grass", grass.Encode)
	for name, number := range map[string]byte{
		"grass": grassTile, "grass-2": grassSecond, "grass-3": grassThird, "walk-2": walkSecond,
	} {
		folder["tiles/"+name+".json"] = document(t, art.TileFormatName, art.TileVersion, id(number), name, painted(t).Encode)
	}
	shows := art.NewStandInSprites()
	if _, err := shows.Set("grass", id(grassSprite)); err != nil {
		t.Fatal(err)
	}
	folder["standin-sprites/standins.json"] = document(t, art.StandInsFormatName, art.StandInsVersion, art.StandInsID(),
		art.StandInsName, shows.Encode)
	east := art.Slot{Action: art.ActionWalk, Facing: art.FacingEast}
	walk := art.OneTile(id(slotNumber(east)+slotTile), ids.ULID{})
	walk.Moves = []art.Motion{walkMoves}
	name := "hero-" + east.Action.String() + "-" + east.Facing.String()
	folder["sprites/"+name+".json"] = document(t, art.SpriteFormatName, art.SpriteVersion, id(slotNumber(east)), name, walk.Encode)

	return folder
}

// TestSequencesFollowOneAnotherInAGame plays a folder whose grass has two
// sequences (increment 91): the first, of two frames, is always followed
// by the second, of one, which always follows itself. The game shows the
// first once through and the second from then on. The player's walk east
// has two sequences of one frame each, each always followed by the other:
// a step starts at the first, whatever the clock says, and shows the
// second four ticks on and the first again four after that.
func TestSequencesFollowOneAnotherInAGame(t *testing.T) {
	t.Parallel()
	folder := movingField(t,
		art.Motion{
			Ticks: 20, Next: []art.Frame{{Tile: id(grassSecond), Ticks: 10}}, Then: []int{0, 1},
			More: []art.Sequence{{Frames: []art.Frame{{Tile: id(grassThird), Ticks: 15}}, Then: []int{0, 1}}},
		},
		art.Motion{
			Ticks: 4, Next: nil, Then: []int{0, 1},
			More: []art.Sequence{{Frames: []art.Frame{{Tile: id(walkSecond), Ticks: 4}}, Then: []int{1, 0}}},
		})
	var reported []string
	window, err := player.Open(player.Options{
		Project: folder, Title: "Field", Seed: 1,
		Report: func(problem string) { reported = append(reported, problem) },
		Script: []player.ScriptStep{
			{Repeat: 10, Must: "playing"}, {Repeat: 10, Must: "sprite:grass"},
			// The first sequence's second frame, then the second sequence,
			// whose frame is the tile's third.
			{Repeat: 30, Must: "frame:grass:0,0=2"}, {Repeat: 11, Must: "frame:grass:0,0=3"},
			{Repeat: 1, Must: "frame:grass:7,3=3"},
			// The second follows itself: the first would show again
			// fifteen ticks on, and its second frame twenty after that.
			{Repeat: 16}, {Repeat: 1, Must: "frame:grass:0,0=3"}, {Repeat: 19}, {Repeat: 1, Must: "frame:grass:0,0=3"},
			{Repeat: 37}, {Repeat: 1, Must: "frame:grass:11,9=3"},
			// A step east starts at the walk's first sequence.
			{Repeat: 1, Hold: []string{"Right"}, Must: "faces:east:walk:east"},
			{Repeat: 1, Hold: []string{"Right"}, Must: "frame:player=1"},
			{Repeat: 2, Hold: []string{"Right"}}, {Repeat: 1, Hold: []string{"Right"}, Must: "frame:player=2"},
			{Repeat: 3, Hold: []string{"Right"}}, {Repeat: 1, Hold: []string{"Right"}, Must: "frame:player=1"},
			{Repeat: 60, Must: "faces:east:stand:east"}, {Repeat: 1, Must: "frame:player=1"},
			// The next step starts at the first sequence again.
			{Repeat: 1, Hold: []string{"Right"}, Must: "faces:east:walk:east"},
			{Repeat: 1, Hold: []string{"Right"}, Must: "frame:player=1"},
			{Repeat: 60, Must: "player:7,5"},
			{Repeat: 1, Quit: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	run(t, window)
	if window.Err() != nil || len(reported) != 0 {
		t.Fatalf("the sequences follow one another, with nothing to report: %v %v", window.Err(), reported)
	}
	if err := window.Close(); err != nil {
		t.Fatal(err)
	}
}

// TestFramesTurnByTheClock plays a folder whose grass has two frames, of
// twenty ticks and ten, and whose player a figure shows, walking east with
// two frames of four ticks each (increment 90). Every cell of the grass
// shows the same frame, turned by the game's clock. The player's walk
// starts at its first frame when the step begins, whatever the clock says,
// and turns for as long as the step lasts; standing again shows the one
// frame standing has.
func TestFramesTurnByTheClock(t *testing.T) {
	t.Parallel()
	folder := movingField(t,
		art.Motion{Ticks: 20, Next: []art.Frame{{Tile: id(grassSecond), Ticks: 10}}},
		art.Motion{Ticks: 4, Next: []art.Frame{{Tile: id(walkSecond), Ticks: 4}}})
	var reported []string
	window, err := player.Open(player.Options{
		Project: folder, Title: "Field", Seed: 1,
		Report: func(problem string) { reported = append(reported, problem) },
		Script: []player.ScriptStep{
			{Repeat: 10, Must: "playing"}, {Repeat: 10, Must: "sprite:grass"},
			// The grass turns: its first frame, then its second, and round.
			{Repeat: 30, Must: "frame:grass:0,0=2"}, {Repeat: 1, Must: "frame:grass:7,3=2"},
			{Repeat: 11, Must: "frame:grass:0,0=1"}, {Repeat: 1, Must: "frame:grass:11,9=1"},
			{Repeat: 21, Must: "frame:grass:0,0=2"},
			// Standing has one frame.
			{Repeat: 1, Must: "frame:player=1"},
			// A step east: the walk starts at its first frame, shows its
			// second four ticks on, and its first again four after that.
			{Repeat: 1, Hold: []string{"Right"}, Must: "faces:east:walk:east"},
			{Repeat: 1, Hold: []string{"Right"}, Must: "frame:player=1"},
			{Repeat: 2, Hold: []string{"Right"}}, {Repeat: 1, Hold: []string{"Right"}, Must: "frame:player=2"},
			{Repeat: 3, Hold: []string{"Right"}}, {Repeat: 1, Hold: []string{"Right"}, Must: "frame:player=1"},
			{Repeat: 60, Must: "faces:east:stand:east"}, {Repeat: 1, Must: "frame:player=1"},
			// The next step starts at the first frame again.
			{Repeat: 1, Hold: []string{"Right"}, Must: "faces:east:walk:east"},
			{Repeat: 1, Hold: []string{"Right"}, Must: "frame:player=1"},
			{Repeat: 60, Must: "player:7,5"},
			{Repeat: 1, Quit: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	run(t, window)
	if window.Err() != nil || len(reported) != 0 {
		t.Fatalf("the frames turn, with nothing to report: %v %v", window.Err(), reported)
	}
	if err := window.Close(); err != nil {
		t.Fatal(err)
	}
}
