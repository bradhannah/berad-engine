package game_test

import (
	"encoding/json"
	"errors"
	"image"
	"testing"

	"github.com/bradhannah/berad-engine/engine/game"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/npc"
	"github.com/bradhannah/berad-engine/engine/play"
	"github.com/bradhannah/berad-engine/engine/tilefloor"
	flow "github.com/bradhannah/berad-engine/engine/workflow"
	"github.com/bradhannah/berad-engine/engine/worldstate"
	"github.com/bradhannah/berad-engine/engine/zone"
)

const (
	zoneID   = 1
	groundID = 2
	upperID  = 3
	clerkID  = 4
	dayID    = 5
	eight    = 8 * 3600
)

// town is a zone of two 12 by 10 grass floors: the ground has a wall at
// 6,5, stairs up at 2,2, the fountain at 8,5 and Ada Clerk, who rings a bell
// then waits an hour, at 9,8; the zone plays the town's music throughout.
func town(t *testing.T) game.Project {
	t.Helper()
	ground, err := tilefloor.New(12, 10, "grass")
	if err != nil {
		t.Fatal(err)
	}
	upper, err := tilefloor.New(12, 10, "grass")
	if err != nil {
		t.Fatal(err)
	}
	for _, set := range []struct {
		col, row int
		top      string
	}{{6, 5, "wall.a"}, {2, 2, "stairs.up"}} {
		if _, err := ground.SetTop(set.col, set.row, set.top); err != nil {
			t.Fatal(err)
		}
	}
	if err := ground.InsertSound(0, tilefloor.Sound{ID: id(20), Cue: "town/fountain", Col: 8, Row: 5}); err != nil {
		t.Fatal(err)
	}
	if err := ground.InsertPlacement(0, tilefloor.Placement{ID: id(21), NPC: id(clerkID), Col: 9, Row: 8}); err != nil {
		t.Fatal(err)
	}
	zoned := zone.New()
	for index, floorID := range []byte{groundID, upperID} {
		if err := zoned.Insert(index, id(floorID)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zoned.InsertSound(0, "music/town"); err != nil {
		t.Fatal(err)
	}
	settings := game.DefaultSettings()
	settings.Start = game.Start{Zone: id(zoneID), Floor: id(groundID), Col: 5, Row: 5}

	return game.Project{
		Settings: settings, Zone: zoned,
		Floors:    map[ids.ULID]*tilefloor.Floor{id(groundID): ground, id(upperID): upper},
		NPCs:      map[ids.ULID]npc.NPC{id(clerkID): follows(id(dayID))},
		Workflows: map[ids.ULID]*flow.Workflow{id(dayID): clerkDay(t)},
		Values:    nil, Seconds: eight, Seed: 1,
	}
}

// follows returns an NPC that follows a workflow.
func follows(behaviour ids.ULID) npc.NPC {
	made := npc.New()
	made.Behaviour = behaviour

	return made
}

// clerkDay rings a bell, then waits an hour.
func clerkDay(t *testing.T) *flow.Workflow {
	t.Helper()
	workflow, err := flow.New(id(30))
	if err != nil {
		t.Fatal(err)
	}
	ring, err := flow.NewNode(flow.KindPlaySound)
	if err != nil {
		t.Fatal(err)
	}
	ring.ID = id(31)
	if ring, err = ring.WithParam("cue", "bell"); err != nil {
		t.Fatal(err)
	}
	wait, err := flow.NewNode(flow.KindWait)
	if err != nil {
		t.Fatal(err)
	}
	wait.ID = id(32)
	if wait, err = wait.WithParam("duration", flow.Duration{Amount: 1, Unit: flow.UnitHours, Clock: flow.ClockGame}); err != nil {
		t.Fatal(err)
	}
	if err := workflow.Insert([]flow.Node{ring, wait}, nil, []flow.Link{
		{From: id(30), Output: flow.OutputNext, To: ring.ID}, {From: ring.ID, Output: flow.OutputNext, To: wait.ID},
	}); err != nil {
		t.Fatal(err)
	}

	return workflow
}

// walk holds a direction for a number of ticks, pressing it on the first.
func walk(played *game.Game, direction play.Direction, ticks int) []game.Step {
	steps := make([]game.Step, 0, ticks)
	for tick := range ticks {
		input := play.Input{Held: direction, Pressed: 0}
		if tick == 0 {
			input.Pressed = direction
		}
		steps = append(steps, played.Step(input))
	}

	return steps
}

// TestAGameStartsAtThePlayerStart starts the player on the start's cell,
// centred in a 19 by 11 view, with Ada Clerk on her placement.
func TestAGameStartsAtThePlayerStart(t *testing.T) {
	t.Parallel()
	played, err := game.New(town(t))
	if err != nil {
		t.Fatal(err)
	}
	player := played.Player()
	if player.Floor != id(groundID) || player.Cell.X != 5 || player.Cell.Y != 5 {
		t.Fatalf("player %+v", player)
	}
	if view := played.View(); view.Left != -4 || view.Top != 0 || view.Columns != 19 || view.Rows != 11 {
		t.Fatalf("view %+v", view)
	}
	characters := played.Characters()
	if len(characters) != 1 || characters[0].NPC != id(clerkID) || characters[0].X != 9 || characters[0].Y != 8 {
		t.Fatalf("characters %+v", characters)
	}
	if sounds := played.ZoneSounds(); len(sounds) != 1 || sounds[0] != "music/town" {
		t.Fatalf("zone sounds %v", sounds)
	}
}

// TestAGameRefusesABadStart refuses no start, and a start on a wall.
func TestAGameRefusesABadStart(t *testing.T) {
	t.Parallel()
	project := town(t)
	project.Settings.Start = game.NoStart()
	if _, err := game.New(project); !errors.Is(err, game.ErrNoStart) {
		t.Fatalf("no start: %v", err)
	}
	project.Settings.Start = game.Start{Zone: id(zoneID), Floor: id(groundID), Col: 6, Row: 5}
	if _, err := game.New(project); !errors.Is(err, game.ErrStart) {
		t.Fatalf("a start on a wall: %v", err)
	}
}

// TestAGameWalksHearsAndClimbs walks the player east, stopped by the wall,
// hears the fountain nearer as they go and the clerk's bell once, then
// climbs the stairs, where the fountain is not heard.
func TestAGameWalksHearsAndClimbs(t *testing.T) {
	t.Parallel()
	played, err := game.New(town(t))
	if err != nil {
		t.Fatal(err)
	}
	heard := played.Ambient()
	if len(heard) != 1 || heard[0].Cue != "town/fountain" || heard[0].Distance != 3 {
		t.Fatalf("heard %+v", heard)
	}
	steps := walk(played, play.East, 3*play.StepTicks)
	if player := played.Player(); player.Cell.X != 5 || player.Facing.X != 1 {
		t.Fatalf("the wall stops the player: %+v", player)
	}
	bells := 0
	for _, step := range steps {
		for _, cue := range step.Cues {
			if cue.Cue == "bell" {
				bells++
			}
		}
	}
	if bells != 1 {
		t.Fatalf("the bell rings once: %d", bells)
	}
	walk(played, play.North, play.StepTicks)
	walk(played, play.West, 3*play.StepTicks)
	walk(played, play.North, 2*play.StepTicks+1)
	if player := played.Player(); player.Floor != id(upperID) {
		t.Fatalf("the stairs take the player up: %+v", player)
	}
	if heard := played.Ambient(); len(heard) != 0 {
		t.Fatalf("the fountain is not heard upstairs: %+v", heard)
	}
}

func TestAGameRepeats(t *testing.T) {
	t.Parallel()
	first, err := game.New(town(t))
	if err != nil {
		t.Fatal(err)
	}
	second, err := game.New(town(t))
	if err != nil {
		t.Fatal(err)
	}
	walk(first, play.South, 2*play.StepTicks)
	walk(second, play.South, 2*play.StepTicks)
	if first.Player() != second.Player() || first.Characters()[0] != second.Characters()[0] {
		t.Fatal("the same input plays the same game")
	}
}

// node returns a node of a kind with parameters set.
func node(t *testing.T, kind string, nodeID byte, params map[string]any) flow.Node {
	t.Helper()
	made, err := flow.NewNode(kind)
	if err != nil {
		t.Fatal(err)
	}
	made.ID = id(nodeID)
	for name, value := range params {
		if made, err = made.WithParam(name, value); err != nil {
			t.Fatal(err)
		}
	}

	return made
}

// TestAGameKeepsValuesAndSeesOtherNPCs gives Ada Clerk a workflow that looks
// for another NPC within two tiles and, finding Bea beside her, counts a
// greeting in a world value, then waits an hour.
func TestAGameKeepsValuesAndSeesOtherNPCs(t *testing.T) {
	t.Parallel()
	project := town(t)
	greetings := worldstate.New(id(40), "greetings", worldstate.ScopeWorld, worldstate.TypeInteger)
	world := worldstate.NewDeclarations(worldstate.HoldsWorldState)
	if err := world.Insert(greetings); err != nil {
		t.Fatal(err)
	}
	project.Values = worldstate.NewCatalog(world, nil)
	greet, err := flow.New(id(50))
	if err != nil {
		t.Fatal(err)
	}
	seen := worldstate.New(id(41), "seen", worldstate.ScopeLocal, worldstate.TypeNPC)
	if err := greet.Locals().Insert(seen); err != nil {
		t.Fatal(err)
	}
	local := flow.ValueRef{Scope: worldstate.ScopeLocal, Value: seen.ID, Owner: ids.ULID{}, Found: ids.ULID{}}
	count := flow.ValueRef{Scope: worldstate.ScopeWorld, Value: greetings.ID, Owner: ids.ULID{}, Found: ids.ULID{}}
	find := node(t, flow.KindFindNPC, 51, map[string]any{"within": 2, "into": local})
	add := node(t, flow.KindSetValue, 52, map[string]any{
		flow.ParamValue: count, "how": flow.HowAdd, "to": json.RawMessage("1"),
	})
	rest := node(t, flow.KindWait, 53, map[string]any{
		"duration": flow.Duration{Amount: 1, Unit: flow.UnitHours, Clock: flow.ClockGame},
	})
	if err := greet.Insert([]flow.Node{find, add, rest}, nil, []flow.Link{
		{From: id(50), Output: flow.OutputNext, To: find.ID}, {From: find.ID, Output: flow.OutputFound, To: add.ID},
		{From: add.ID, Output: flow.OutputNext, To: rest.ID},
	}); err != nil {
		t.Fatal(err)
	}
	project.Workflows[id(dayID)] = greet
	bea := tilefloor.Placement{ID: id(22), NPC: id(6), Col: 10, Row: 8}
	if err := project.Floors[id(groundID)].InsertPlacement(1, bea); err != nil {
		t.Fatal(err)
	}
	project.NPCs[id(6)] = npc.New()
	played, err := game.New(project)
	if err != nil {
		t.Fatal(err)
	}
	walk(played, 0, 10)
	if got := played.Values().Get(greetings, ids.ULID{}); got.Integer != 1 {
		t.Fatalf("Ada counts one greeting: %+v", got)
	}
	if played, err = game.New(town(t)); err != nil || played.Values() != nil {
		t.Fatalf("a project that declares no values keeps none: %v", err)
	}
}

// TestAZoneLoopRunsWithItsZone plays a zone whose loop counts the hours
// and rings a bell: the loop runs as the game does, its bell heard; a loop
// running in another zone, or a workflow that is no zone loop, does not.
func TestAZoneLoopRunsWithItsZone(t *testing.T) {
	t.Parallel()
	hours := worldstate.New(id(42), "hours", worldstate.ScopeWorld, worldstate.TypeInteger)
	world := worldstate.NewDeclarations(worldstate.HoldsWorldState)
	if err := world.Insert(hours); err != nil {
		t.Fatal(err)
	}
	loop, err := flow.NewFor(id(60), flow.PurposeZoneLoop)
	if err != nil {
		t.Fatal(err)
	}
	count := flow.ValueRef{Scope: worldstate.ScopeWorld, Value: hours.ID, Owner: ids.ULID{}, Found: ids.ULID{}}
	add := node(t, flow.KindSetValue, 61, map[string]any{flow.ParamValue: count, "how": flow.HowAdd,
		"to": json.RawMessage("1")})
	ring := node(t, flow.KindPlaySound, 62, map[string]any{"cue": "town/bell"})
	rest := node(t, flow.KindWait, 63, map[string]any{
		"duration": flow.Duration{Amount: 1, Unit: flow.UnitHours, Clock: flow.ClockGame},
	})
	if err := loop.Insert([]flow.Node{add, ring, rest}, nil, []flow.Link{
		{From: id(60), Output: flow.OutputNext, To: add.ID}, {From: add.ID, Output: flow.OutputNext, To: ring.ID},
		{From: ring.ID, Output: flow.OutputNext, To: rest.ID},
	}); err != nil {
		t.Fatal(err)
	}
	played := func(runs ids.ULID, workflow *flow.Workflow) (*game.Game, bool) {
		project := town(t)
		project.Values = worldstate.NewCatalog(world, nil)
		project.Zone.Loop = id(70)
		workflow = workflow.Clone()
		workflow.SetRunsIn(runs)
		project.Workflows[id(70)] = workflow
		started, err := game.New(project)
		if err != nil {
			t.Fatal(err)
		}
		rang := false
		for _, step := range walk(started, 0, 10) {
			for _, cue := range step.Cues {
				rang = rang || cue.Cue == "town/bell"
			}
		}

		return started, rang
	}
	running, rang := played(id(zoneID), loop)
	if running.Loop() == nil || !rang || running.Values().Get(hours, ids.ULID{}).Integer != 1 {
		t.Fatal("the zone's loop runs as the game plays, counting and ringing")
	}
	if elsewhere, _ := played(id(90), loop); elsewhere.Loop() != nil {
		t.Fatal("a loop running in another zone does not run here")
	}
	if behaviour, _ := played(ids.ULID{}, clerkDay(t)); behaviour.Loop() != nil {
		t.Fatal("a workflow that is no zone loop does not run as one")
	}
}

// TestWalkAndTickApart walks the player while the world waits, as with the
// NPCs paused: the clock stands and the clerk rings no bell. Then the world
// ticks while the player stands, as a step does: the bell rings and the
// clock moves on.
func TestWalkAndTickApart(t *testing.T) {
	t.Parallel()
	played, err := game.New(town(t))
	if err != nil {
		t.Fatal(err)
	}
	began := played.Clock().Seconds()
	for range play.StepTicks {
		if outcome := played.Walk(play.Input{Held: play.West, Pressed: 0}); outcome != play.Walking {
			t.Fatalf("the player walks: %v", outcome)
		}
	}
	if player := played.Player(); player.Cell.X != 4 || played.Clock().Seconds() != began {
		t.Fatalf("the player walked a cell and the clock stood: %+v at %v", player.Cell, played.Clock().Seconds())
	}
	bells := 0
	for range 3 * play.StepTicks {
		for _, cue := range played.Tick() {
			if cue.Cue == "bell" {
				bells++
			}
		}
	}
	if player := played.Player(); bells != 1 || player.Cell.X != 4 || played.Clock().Seconds() <= began {
		t.Fatalf("the world ticked on without the player: %d bells, player %+v, clock %v", bells, player.Cell,
			played.Clock().Seconds())
	}
}

// TestRunnersShowEachNPC shows each NPC as it runs, with the workflow it
// follows, and finds the workflows the game holds; the town has no loop.
func TestRunnersShowEachNPC(t *testing.T) {
	t.Parallel()
	played, err := game.New(town(t))
	if err != nil {
		t.Fatal(err)
	}
	runners := played.Runners()
	if len(runners) != 1 || runners[0].NPC.NPC != id(clerkID) || runners[0].Behaviour != id(dayID) ||
		runners[0].Workflow == nil {
		t.Fatalf("the clerk, following her day: %+v", runners)
	}
	if _, has := played.LoopRunner(); has {
		t.Fatal("the town has no loop")
	}
	if day, found := played.Workflow(id(dayID)); !found || day != runners[0].Workflow {
		t.Fatal("the clerk's day is a workflow the game holds")
	}
	if _, found := played.Workflow(id(99)); found || played.Zone() != id(zoneID) {
		t.Fatal("no workflow the game lacks, and the zone played is the town")
	}
}

// clerkWalksLeft gives the town's clerk a day of two steps to the left and
// then a long wait.
func clerkWalksLeft(t *testing.T, project game.Project) {
	t.Helper()
	walks, err := flow.New(id(30))
	if err != nil {
		t.Fatal(err)
	}
	move, err := flow.NewNode(flow.KindMove)
	if err != nil {
		t.Fatal(err)
	}
	move.ID = id(31)
	for name, value := range map[string]any{"direction": flow.DirectionLeft, "tiles": 2} {
		if move, err = move.WithParam(name, value); err != nil {
			t.Fatal(err)
		}
	}
	wait, err := flow.NewNode(flow.KindWait)
	if err != nil {
		t.Fatal(err)
	}
	wait.ID = id(32)
	if wait, err = wait.WithParam("duration", flow.Duration{Amount: 1, Unit: flow.UnitHours, Clock: flow.ClockGame}); err != nil {
		t.Fatal(err)
	}
	if err := walks.Insert([]flow.Node{move, wait}, nil, []flow.Link{
		{From: id(30), Output: flow.OutputNext, To: move.ID}, {From: move.ID, Output: flow.OutputNext, To: wait.ID},
	}); err != nil {
		t.Fatal(err)
	}
	project.Workflows[id(dayID)] = walks
}

// TestACharacterIsWalkingWhileItTakesAStep holds what a figure goes by
// (increment 86): a character is walking for as long as a step of its is
// under way, through one step into the next with no gap, and standing
// before its first and after its last.
func TestACharacterIsWalkingWhileItTakesAStep(t *testing.T) {
	t.Parallel()
	project := town(t)
	clerkWalksLeft(t, project)
	played, err := game.New(project)
	if err != nil {
		t.Fatal(err)
	}
	if clerk := played.Characters()[0]; clerk.Walking {
		t.Fatalf("before its first step the clerk is walking: %+v", clerk)
	}
	var walked, stood int
	for range 4 * play.StepTicks {
		played.Step(play.Input{Held: 0, Pressed: 0})
		clerk := played.Characters()[0]
		switch {
		case clerk.Walking && stood > 0:
			t.Fatalf("the clerk stood for %d ticks between its two steps", stood)
		case clerk.Walking:
			walked++
		case walked > 0:
			stood++
		}
	}
	clerk := played.Characters()[0]
	if walked < 2*play.StepTicks-2 || stood == 0 || clerk.X != 7 || clerk.Faces != image.Pt(-1, 0) {
		t.Fatalf("the clerk walked for %d ticks and then stood for %d, at %v facing %v", walked, stood, clerk.X, clerk.Faces)
	}
}

// TestAGameWalksAtItsPace walks the player and an NPC at the pace the game's
// settings give, four cells a second, where a game that sets none walks at
// six; a pace changed while the game is played is walked at from then on
// (increment 88).
func TestAGameWalksAtItsPace(t *testing.T) {
	t.Parallel()
	project := town(t)
	clerkWalksLeft(t, project)
	project.Settings.Pace = 4
	played, err := game.New(project)
	if err != nil {
		t.Fatal(err)
	}
	start, clerk := played.Player().Cell, played.Characters()[0].X
	const quarter = 15
	walk(played, play.West, quarter)
	if cell := played.Player().Cell; cell.X != start.X-1 || played.Player().Pace != 4 {
		t.Fatalf("a held step lasts a quarter of a second: %v from %v", cell, start)
	}
	played.Step(play.Input{Held: play.West, Pressed: 0})
	if cell := played.Player().Cell; cell.X != start.X-2 {
		t.Fatalf("the next step comes after a quarter of a second: %v from %v", cell, start)
	}
	for range 6 {
		played.Step(play.Input{Held: 0, Pressed: 0})
	}
	if now := played.Characters()[0]; !now.Walking || now.X <= clerk-2 {
		t.Fatalf("twenty-two ticks in, when two steps at six cells a second are over, the clerk still walks: %+v", now)
	}
	for range quarter {
		played.Step(play.Input{Held: 0, Pressed: 0})
	}
	if now := played.Characters()[0]; now.Walking || now.X != clerk-2 {
		t.Fatalf("the clerk's two steps took half a second: %+v", now)
	}
	project.Settings.Pace = 2
	played.Update(project)
	before := played.Player().Cell
	walk(played, play.East, 2*quarter)
	if cell := played.Player().Cell; cell.X != before.X+1 || played.Player().Pace != 2 {
		t.Fatalf("after the pace changed to two, a step lasts half a second: %v from %v", cell, before)
	}
	project.Settings.Pace = 0
	played.Update(project)
	if pace := played.Player().Pace; pace != play.DefaultPace {
		t.Fatalf("a game that sets no pace walks at %d, want %d", pace, play.DefaultPace)
	}
}
