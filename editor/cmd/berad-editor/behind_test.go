package main_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
)

// TestTheGroundBehindAWall opens the sample zone in a real Map (increment
// 68). The building's walls show grass in the quarters that face outside
// and floor in those that face in, and so does its door, which stands in
// the wall, so the floor of the room stops at it (increment 78). A
// stroke of road painted straight across a wall is said with the cell that
// went under the wall, the wall then shows road on both sides, from the
// cells beside it, and the road under it is in the saved file. A wall with
// no art, drawn between the road and the grass, shows road in its upper
// quarters and grass in its lower ones.
func TestTheGroundBehindAWall(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	shot := shotPath(t, "ground-behind-a-wall.png")
	mapScript := script(
		expect("state:loaded", 600), wait(5),
		must("state:behind:-6,-4=grass,grass,grass,floor", 120),
		must("state:behind:0,-4=grass,grass,floor,floor", 120),
		must("state:behind:-6,0=grass,floor,grass,floor", 120),
		must("state:behind:0,4=floor,floor,grass,grass", 120),
		keys("3"), drag("cell:-12,0", "cell:-4,0"), wait(10),
		must("state:said:Painted 9 cells of Road on Ground 1 of Ground floor · 1 hidden under a wall", 120),
		must("state:behind:-6,0=road,road,road,road", 120),
		must("state:behind:-6,1=grass,floor,grass,floor", 120),
		click("layer:top"), keys("1"), drag("cell:-12,1", "cell:-9,1"), wait(10),
		must("state:behind:-11,1=road,road,grass,grass", 120),
		shoot(shot), wait(10), quit(),
	)
	runEditor(t, binary, project, scripts{"map": {mapScript}, "browser": {browseZone()}})
	noCrashes(t, project)

	ground, _ := readFloor(t, project, "ground-floor")
	if got := cellOf(t, ground, tilefloor.LayerGround, left, 0); got != "road" {
		t.Fatalf("the ground under the wall is %q, want the road painted there", got)
	}
	if got := cellOf(t, ground, tilefloor.LayerTop, left, 0); got != "wall.a" {
		t.Fatalf("the wall became %q", got)
	}
	if _, err := os.Stat(shot); err != nil {
		t.Fatalf("no screenshot of the building: %v", err)
	}
	t.Logf("the ground behind the building's walls: %s", shot)
}
