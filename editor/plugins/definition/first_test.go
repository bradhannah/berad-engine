package definition_test

import (
	"slices"
	"testing"

	"github.com/bradhannah/berad-engine/editor/model"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/definition"
	gameplugin "github.com/bradhannah/berad-engine/editor/plugins/game"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/game"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// held is a project's documents in memory, as a starter reads them.
type held map[ids.ULID]model.Document

func (h held) Document(documentID ids.ULID) (model.Document, bool) {
	document, ok := h[documentID]

	return document, ok
}

func (h held) OfFormat(format string) []ids.ULID {
	var listed []ids.ULID
	for documentID, document := range h {
		if document.Format() == format {
			listed = append(listed, documentID)
		}
	}
	slices.SortFunc(listed, func(a, b ids.ULID) int { return a.Compare(b) })

	return listed
}

// start runs the starter that makes a project's first definitions and takes
// in what it made.
func start(t *testing.T, project held) model.Started {
	t.Helper()

	return runStarter(t, project, 0)
}

// settle runs the starter that moves pickups to the layer of things, which
// comes after the first, and takes in what it changed.
func settle(t *testing.T, project held) model.Started {
	t.Helper()

	return runStarter(t, project, 1)
}

// runStarter runs one of the plug-in's two starters on a project and takes
// in what it made.
func runStarter(t *testing.T, project held, which int) model.Started {
	t.Helper()
	starters := definition.Plugin().Starters
	if len(starters) != 2 {
		t.Fatalf("two starters, the definitions then the pickups: %+v", starters)
	}
	started, err := starters[which].Run(project)
	if err != nil {
		t.Fatal(err)
	}
	for _, add := range started.Add {
		if _, holds := project[add.ID]; !holds {
			project[add.ID] = add.Document
		}
	}
	for documentID, changed := range started.Change {
		project[documentID] = changed
	}

	return started
}

// before is a project made before definitions: a floor of grass with a
// wall of family B and a pickup on it, a sprite showing the grass, one the
// pickup and one the player.
func before(t *testing.T) held {
	t.Helper()
	level, err := tilefloor.NewDocument(4, 3, "grass")
	if err != nil {
		t.Fatal(err)
	}
	for col, top := range []string{"wall.b", "wall", "pickup.small"} {
		if _, err := level.Floor.SetTop(col, 1, top); err != nil {
			t.Fatal(err)
		}
	}
	shown := art.NewStandInSprites()
	for standIn, sprite := range map[string]ids.ULID{"grass": id(50), "pickup.small": id(51), art.Player: id(52)} {
		if _, err := shown.Set(standIn, sprite); err != nil {
			t.Fatal(err)
		}
	}
	order, err := definition.DecodeOrder([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}

	return held{
		definition.OrderID(): order, id(1): level,
		art.StandInsID():  &artplugin.StandInsDocument{Sprites: shown},
		game.SettingsID(): &gameplugin.SettingsDocument{Settings: game.DefaultSettings()},
	}
}

// TestAProjectMadeBeforeKeepsWhatItHad makes a project's first definitions
// (increment 71): the built-in ten, each under the name its floors hold and
// the ID that stand-in always becomes; of the lettered wall families only
// the one a floor uses; each sprite with the thing it showed; the player's
// sprite in the game's settings; and the old record left empty. No cell of
// the floor changes.
func TestAProjectMadeBeforeKeepsWhatItHad(t *testing.T) {
	t.Parallel()
	project := before(t)
	cells := project[id(1)].(*tilefloor.Document).Floor.Clone()
	started := start(t, project)
	made := map[string]tiles.Definition{}
	for _, add := range started.Add {
		document, ok := add.Document.(*definition.Document)
		wanted, known := tiles.BuiltInID(document.Definition.ID)
		if !ok || !known || add.ID != wanted {
			t.Fatalf("%s is made under the ID its stand-in becomes: %v", add.Name, add.ID)
		}
		made[add.Name] = document.Definition
	}
	if len(made) != 11 || made["Wall"].ID != "wall" || made["Wall family B"].ID != "wall.b" {
		t.Fatalf("the ten and the one family a floor uses: %d made, %v", len(made), slices.Sorted(maps(made)))
	}
	if _, also := made["Wall family A"]; also {
		t.Fatal("a wall family no floor uses is not brought across")
	}
	if made["Grass"].Sprite != id(50) || made["Small pickup"].Sprite != id(51) || !made["Floor"].Sprite.IsZero() {
		t.Fatal("each sprite goes with the thing it showed, and the rest have none")
	}
	if settings := project[game.SettingsID()].(*gameplugin.SettingsDocument).Settings; settings.Player != id(52) {
		t.Fatalf("the player's sprite is in the game's settings: %v", settings.Player)
	}
	if left := project[art.StandInsID()].(*artplugin.StandInsDocument).Sprites.StandIns(); len(left) != 0 {
		t.Fatalf("the record of stand-in sprites is left empty: %v", left)
	}
	if !project[id(1)].(*tilefloor.Document).Floor.Equal(cells) {
		t.Fatal("no cell of the floor changes")
	}
	order := project[definition.OrderID()].(*definition.OrderDocument)
	if !order.Made || len(order.Listed) != 11 || order.Listed[0] != "grass" {
		t.Fatalf("the record says the first definitions are made, and lists them: %+v", order)
	}
	set := []tiles.Definition{}
	for _, name := range order.Listed {
		documentID, _ := tiles.DocumentOf(name)
		set = append(set, project[documentID].(*definition.Document).Definition.Held(documentID, "x"))
	}
	level := project[id(1)].(*tilefloor.Document).Floor
	level.Use(tiles.NewSet(set))
	if level.Joins(1, 1) != tiles.West || level.Kinds().Climb("stairs.up") != 1 {
		t.Fatal("read by its first definitions, the floor's walls join as they did")
	}
}

// TestTheFirstDefinitionsAreMadeOnce runs the starter again after one of
// its definitions is deleted: nothing is made, so what its author deleted
// stays deleted.
func TestTheFirstDefinitionsAreMadeOnce(t *testing.T) {
	t.Parallel()
	project := before(t)
	start(t, project)
	grass, _ := tiles.BuiltInID("grass")
	delete(project, grass)
	again := start(t, project)
	if _, back := project[grass]; back || len(again.Add) != 0 || len(again.Change) != 0 {
		t.Fatalf("a second run makes and changes nothing: %+v", again)
	}
}

// TestANewProjectStartsWithTheTen starts a project with no floors and no
// sprites: the ten, and none of the lettered wall families.
func TestANewProjectStartsWithTheTen(t *testing.T) {
	t.Parallel()
	order, err := definition.DecodeOrder([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	started := start(t, held{definition.OrderID(): order})
	if len(started.Add) != 10 || len(started.Change) != 1 {
		t.Fatalf("a new project starts with the ten: %d made, %d changed", len(started.Add), len(started.Change))
	}
}

// maps lists a map's keys, for a failure's message.
func maps(made map[string]tiles.Definition) func(func(string) bool) {
	return func(yield func(string) bool) {
		for name := range made {
			if !yield(name) {
				return
			}
		}
	}
}

// TestPickupsMoveToTheLayerOfThings opens a project saved before layers
// (increment 78): its pickup, kept where walls stand, moves to the layer of
// things, and its walls stay. So does a pickup of the author's own, which
// floors know by its document's ID. A second run changes nothing, and
// neither does a run on a project with no pickup to move.
func TestPickupsMoveToTheLayerOfThings(t *testing.T) {
	t.Parallel()
	project := before(t)
	start(t, project)
	gem := definition.New(tiles.KindPickup, 0x3366cc)
	project[id(60)] = gem
	level := project[id(1)].(*tilefloor.Document).Floor
	if _, err := level.SetTop(3, 1, id(60).String()); err != nil {
		t.Fatal(err)
	}
	before := level.Clone()
	settled := settle(t, project)
	if len(settled.Add) != 0 || len(settled.Change) != 1 {
		t.Fatalf("only the floor changes: %+v", settled)
	}
	level = project[id(1)].(*tilefloor.Document).Floor
	for col, want := range [][2]string{{"wall.b", ""}, {"wall", ""}, {"", "pickup.small"}, {"", id(60).String()}} {
		top, _ := level.Top(col, 1)       //nolint:errcheck // On the floor.
		pickup, _ := level.Pickup(col, 1) //nolint:errcheck // On the floor.
		if top != want[0] || pickup != want[1] {
			t.Errorf("cell %d holds %q with pickup %q, want %q", col, top, pickup, want)
		}
	}
	if top, _ := before.Top(2, 1); top != "pickup.small" { //nolint:errcheck // On the floor.
		t.Fatal("the floor the starter was shown is not changed, only its copy")
	}
	if again := settle(t, project); len(again.Add) != 0 || len(again.Change) != 0 {
		t.Fatalf("a second run changes nothing: %+v", again)
	}
}

// TestPickupsMoveByTheBuiltInsWithNoDefinitions settles a project that has
// no definitions at all, which a game and the editor's views read by the
// built-in stand-ins: its pickup moves by those too, so the editor and a
// game hold the same floor.
func TestPickupsMoveByTheBuiltInsWithNoDefinitions(t *testing.T) {
	t.Parallel()
	project := before(t)
	if settled := settle(t, project); len(settled.Change) != 1 {
		t.Fatalf("the floor changes: %+v", settled)
	}
	level := project[id(1)].(*tilefloor.Document).Floor
	top, _ := level.Top(2, 1)       //nolint:errcheck // On the floor.
	pickup, _ := level.Pickup(2, 1) //nolint:errcheck // On the floor.
	wall, _ := level.Top(1, 1)      //nolint:errcheck // On the floor.
	if top != "" || pickup != "pickup.small" || wall != "wall" {
		t.Fatalf("the pickup moved and the wall stayed: top %q, pickup %q, wall %q", top, pickup, wall)
	}
}
