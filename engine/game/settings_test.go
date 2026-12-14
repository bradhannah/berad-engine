package game_test

import (
	"errors"
	"testing"

	"github.com/bradhannah/berad-engine/engine/game"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/play"
)

func id(number byte) ids.ULID {
	var made ids.ULID
	made[15] = number

	return made
}

func TestSettingsRoundTrip(t *testing.T) {
	t.Parallel()
	settings := game.DefaultSettings()
	if settings.Columns != 19 || settings.Rows != 11 || !settings.Start.IsZero() {
		t.Fatalf("a new project's settings: %+v", settings)
	}
	data, err := settings.Encode()
	if err != nil || string(data) != `{"columns":19,"rows":11}` {
		t.Fatalf("saved as %s %v", data, err)
	}
	settings.Start = game.Start{Zone: id(1), Floor: id(2), Col: -3, Row: 4}
	data, err = settings.Encode()
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := game.DecodeSettings(data)
	if err != nil || decoded != settings {
		t.Fatalf("round trip %+v %v", decoded, err)
	}
}

func TestSettingsRefuseBadValues(t *testing.T) {
	t.Parallel()
	for _, size := range [][2]int{{18, 11}, {19, 12}, {1, 11}, {65, 11}} {
		if err := game.CheckScreen(size[0], size[1]); !errors.Is(err, game.ErrSettings) {
			t.Fatalf("%v: %v", size, err)
		}
	}
	noFloor := game.DefaultSettings()
	noFloor.Start = game.Start{Zone: id(1), Floor: ids.ULID{}, Col: 0, Row: 0}
	if err := noFloor.Validate(); !errors.Is(err, game.ErrSettings) {
		t.Fatalf("a start with no floor: %v", err)
	}
	for _, data := range []string{`{`, `{"columns":4,"rows":11}`} {
		if _, err := game.DecodeSettings([]byte(data)); !errors.Is(err, game.ErrData) {
			t.Fatalf("%s: %v", data, err)
		}
	}
}

// TestSettingsHoldAWalkingPace saves a walking pace only once one is set,
// walks at the default until then, and refuses a pace no run can walk at
// (increment 88).
func TestSettingsHoldAWalkingPace(t *testing.T) {
	t.Parallel()
	settings := game.DefaultSettings()
	if settings.Pace != 0 || settings.WalkingPace() != play.DefaultPace {
		t.Fatalf("a new project sets no pace and walks at the default: %+v", settings)
	}
	settings.Pace = 4
	data, err := settings.Encode()
	if err != nil || string(data) != `{"columns":19,"rows":11,"pace":4}` {
		t.Fatalf("saved as %s %v", data, err)
	}
	decoded, err := game.DecodeSettings(data)
	if err != nil || decoded != settings || decoded.WalkingPace() != 4 {
		t.Fatalf("round trip %+v %v", decoded, err)
	}
	for _, pace := range []int{-1, 7, 60} {
		settings.Pace = pace
		if err := settings.Validate(); !errors.Is(err, game.ErrSettings) {
			t.Fatalf("a pace of %d: %v", pace, err)
		}
	}
	if err := game.CheckPace(0); !errors.Is(err, game.ErrSettings) {
		t.Fatalf("no pace is not one to set: %v", err)
	}
	if _, err := game.DecodeSettings([]byte(`{"columns":19,"rows":11,"pace":9}`)); !errors.Is(err, game.ErrData) {
		t.Fatalf("a saved pace out of range: %v", err)
	}
}

// TestSettingsReadEarlierVersionsUnchanged reads settings saved before the
// walking pace as they are: they set none.
func TestSettingsReadEarlierVersionsUnchanged(t *testing.T) {
	t.Parallel()
	format := game.SettingsFormat()
	if format.Current != game.SettingsVersion || game.SettingsVersion != 3 {
		t.Fatalf("the format's version: %d", format.Current)
	}
	saved := []byte(`{"columns":21,"rows":13}`)
	for version := 1; version < game.SettingsVersion; version++ {
		upgrade, found := format.Migrations[version]
		if !found {
			t.Fatalf("no upgrade from version %d", version)
		}
		upgraded, err := upgrade(saved)
		if err != nil || string(upgraded) != string(saved) {
			t.Fatalf("version %d upgrades to %s %v", version, upgraded, err)
		}
	}
	settings, err := game.DecodeSettings(saved)
	if err != nil || settings.Pace != 0 || settings.WalkingPace() != play.DefaultPace {
		t.Fatalf("settings from before the pace: %+v %v", settings, err)
	}
}
