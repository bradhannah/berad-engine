package main_test

import (
	"path/filepath"
	"testing"
)

// TestAGamesWalkingPaceInAWindow sets the walking pace to two cells a second
// in the Settings inspector, where it waits for Save, and launches the
// sample: a direction held for thirty-five frames walks two cells, where at
// the pace of a game that sets none it walks four (increment 88).
func TestAGamesWalkingPaceInAWindow(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	typedShot, savedShot := shotPath(t, "pace-typed.png"), shotPath(t, "pace-saved.png")
	browserScript := script(
		must("row:Sample zone", 600), wait(5), click("row:Settings"), must("state:pace:6", 120),
		click("ui:walking-pace"), keys("Cmd+A"), typed("2"), wait(5), must("state:pace:6", 2), shoot(typedShot),
		click("ui:save"), must("state:pace:2", 300), wait(20), shoot(savedShot),
		keys("Cmd+R"), must("state:tabs:2", 1800), quitWhenAlone(),
	)
	playScript := script(
		must("state:playing", 1800), must("state:player:0,2", 60), wait(30),
		step{Repeat: 35, Hold: []string{"Right"}, Front: true}, must("state:player:2,2", 60),
		wait(60), must("state:player:2,2", 2), quit(),
	)
	runEditor(t, binary, project, scripts{"browser": {browserScript}, "play": {playScript}})
	noCrashes(t, project)
	t.Logf("screenshots: %s %s", typedShot, savedShot)
}

// TestTheWalkingPaceFitsASmallWindow saves the Settings inspector in a small
// window with text at 150%, to be looked at: at its top, where the walking
// pace is below the save bar, and scrolled to the pace by a click on it.
func TestTheWalkingPaceFitsASmallWindow(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	top, shot := shotPath(t, "small-settings-top.png"), shotPath(t, "small-settings-pace.png")
	browserScript := script(
		must("row:Sample zone", 600), wait(5), click("row:Settings"), must("state:pace:6", 120), wait(20), shoot(top),
		click("ui:walking-pace"), keys("Cmd+A"), typed("4"), wait(10), shoot(shot),
		click("ui:save"), must("state:pace:4", 300), quitWhenAlone(),
	)
	runEditorWith(t, binary, project, scripts{"browser": {browserScript}}, smallWindow()...)
	noCrashes(t, project)
	t.Logf("screenshots: %s %s", top, shot)
}
