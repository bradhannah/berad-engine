package mapview_test

import (
	"image"
	"strings"
	"testing"

	"github.com/bradhannah/berad-engine/editor/client"
	"github.com/bradhannah/berad-engine/editor/plugins/definition"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame/frametest"
	"github.com/bradhannah/berad-engine/engine/ids"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// own is a definition the fixture's project is given: its name, the name
// floors hold for it ("" for its document), its kind and its folder.
type own struct {
	name, key string
	kind      tiles.Kind
	folder    string
}

// withOwn gives the fixture's project definitions of its own, listed in
// the order given, and returns each one's document by its name. Those the
// fixture's floors name keep those names: grass, wall.a and door.
func (f *fixture) withOwn(more ...own) map[string]ids.ULID {
	f.t.Helper()
	all := append([]own{
		{"Grass", "grass", tiles.KindGround, ""}, {"Floor", "floor", tiles.KindGround, ""},
		{"Brick", "wall.a", tiles.KindWall, ""}, {"Door", "door", tiles.KindDoor, ""},
	}, more...)
	entries := []project.Entry{
		{ID: zoneID, Name: "Town", Format: "zone"}, {ID: groundID, Name: "Ground", Format: floor.FormatName},
		{ID: upperID, Name: "Upper", Format: floor.FormatName},
	}
	made, listed := map[string]ids.ULID{}, []string{}
	for index, each := range all {
		documentID := frametest.ID(byte(120 + index))
		held := definition.New(each.kind, uint32(0x101010*(index+1)))
		held.Definition.ID = each.key
		f.docs.Put(documentID, each.name, held)
		entries = append(entries, project.Entry{ID: documentID, Name: each.name, Format: tiles.FormatName, Folder: each.folder})
		made[each.name] = documentID
		listed = append(listed, held.Definition.Held(documentID, each.name).ID)
	}
	f.docs.Put(definition.OrderID(), definition.OrderName, &definition.OrderDocument{Made: true, Listed: listed})
	f.docs.Put(project.IndexID(), "Project", project.NewIndex(entries))
	f.frame(ui.NewInput(image.Pt(0, 0)))

	return made
}

// altClick presses on a place with Alt held, and lets go.
func (f *fixture) altClick(name string) {
	f.t.Helper()
	at := f.at(name)
	press := pointer(at, true, true, false)
	press.Held.Alt = true
	f.frame(press)
	f.frame(pointer(at, false, false, true))
}

// TestTheListGroupsDefinitionsByFolder lists the grounds the project has:
// those in no folder, then each folder's under its name, in the order kept
// for them. The number keys take the first nine as listed, and Find stays
// away while there are no more than nine.
func TestTheListGroupsDefinitionsByFolder(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.withOwn(own{"Sand", "", tiles.KindGround, "Outdoors"}, own{"Moss", "", tiles.KindGround, "Outdoors"},
		own{"Tiles", "", tiles.KindGround, "Indoors"})
	if !f.has("listed=Grass,Floor,Unassigned,[Indoors],Tiles,[Outdoors],Sand,Moss") || f.has("find") {
		t.Fatal("grounds are listed by folder, in the order kept, with no Find for so few")
	}
	if !f.has("in-hand=Grass") || !f.has("hand-does=Can be walked on") ||
		!f.has("hand-sprite=No sprite yet: its flat colour") {
		t.Fatal("the inspector says what is in hand")
	}
	f.keys("4")
	if !f.has("in-hand=Tiles") {
		t.Fatal("4 takes the fourth as listed, the first of a folder")
	}
	f.press("layer:top", false)
	if !f.has("listed=Brick,Door") || !f.has("in-hand=Brick") || !f.has("hand-does=Blocks walking · blocks sight") {
		t.Fatal("Walls and doors lists the project's, and a layer whose stand-in is gone holds the first")
	}
	f.press("tile:door", false)
	if !f.has("in-hand=Door") || !f.has("hand-does=Walked through · blocks sight") {
		t.Fatal("a door is taken in hand from the same list")
	}
	f.press("layer:things", false)
	if !f.has("listed=[Anchors],Anchor") || !f.has("paint-of=things:Anchor") {
		t.Fatal("with no pickups, Things offers the anchor and holds it")
	}
}

// TestFindNarrowsALongList shows Find once a tool lists more than nine,
// narrows the list as it is typed in, keeps the number keys to the whole
// list, and clears with Escape.
func TestFindNarrowsALongList(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	var more []own
	for _, name := range []string{"Sand", "Moss", "Mud", "Snow", "Ash", "Clay", "Peat", "Moor"} {
		more = append(more, own{name, "", tiles.KindGround, ""})
	}
	f.withOwn(more...)
	if !f.has("find") {
		t.Fatal("Find appears once there are more than nine")
	}
	f.click("ui:find-definition")
	typed := ui.NewInput(image.Pt(0, 0))
	typed.Text = "mo"
	f.frame(typed)
	if !f.has("listed=Moss,Moor") {
		t.Fatal("Find narrows the list to the names that hold what is typed")
	}
	f.keys("2")
	if !f.has("in-hand=Grass") {
		t.Fatal("a number typed into Find takes nothing in hand")
	}
	f.keys("Enter")
	f.keys("2")
	if !f.has("in-hand=Floor") || !f.has("listed=Moss,Moor") {
		t.Fatal("Enter leaves the list narrowed, and 2 still takes the second of the whole list")
	}
	f.click("ui:find-definition")
	f.keys("Escape")
	if !f.has("listed=Grass,Floor,Sand,Moss,Mud,Snow,Ash,Clay,Peat,Moor,Unassigned") {
		t.Fatal("Escape clears Find")
	}
	f.press("layer:top", false)
	if f.has("find") {
		t.Fatal("a tool with few to list has no Find")
	}
}

// created decodes the one definition the Map asked to make.
func (f *fixture) created() (frametest.Command, project.DocumentArgs, tiles.Definition) {
	f.t.Helper()
	sent := f.requests.Of(project.CreateEdit)
	var args project.DocumentArgs
	if len(sent) != 1 || sent[0].Decode(&args) != nil {
		f.t.Fatalf("one definition is made: %+v", sent)
	}
	held, err := tiles.Decode(args.Data)
	if err != nil {
		f.t.Fatal(err)
	}

	return sent[0], args, held
}

// TestADefinitionMadeInPlace makes a ground from the Map: + New opens a
// name no definition has, a flat colour none has and Can be walked on;
// Cancel makes nothing; Make sends one definition and takes it in hand.
func TestADefinitionMadeInPlace(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	if _, offered := f.state.Locate("ui:new-definition", f.ctx.Docs); offered {
		t.Fatal("a project with no definitions of its own has no + New")
	}
	f.withOwn(own{"Ground 1", "", tiles.KindGround, ""})
	f.click("ui:new-definition")
	if !f.has("making=Ground") {
		t.Fatal("+ New ground… opens its fields")
	}
	f.click("ui:cancel-definition")
	if f.has("making=Ground") || len(f.requests.Of(project.CreateEdit)) != 0 {
		t.Fatal("Cancel makes nothing")
	}
	f.click("ui:new-definition")
	f.click("ui:new-colour")
	f.keys("Cmd+A")
	f.typed("red")
	f.click("ui:make-definition")
	if got := f.status(); len(f.requests.Of(project.CreateEdit)) != 0 ||
		got != "Refused: A flat colour is six digits, such as #8FC06A" {
		t.Fatalf("a colour that is not six digits is refused: %q", got)
	}
	f.keys("Cmd+A")
	f.typed("#3366CC")
	f.click("ui:new-walk")
	f.click("ui:make-definition")
	sent, args, held := f.created()
	if args.Format != tiles.FormatName || args.Name != "Ground 2" || args.Folder != "" ||
		held.Category != tiles.CategoryGround || held.Passable || held.Color != 0x3366cc {
		t.Fatalf("Make sends the ground the fields describe, named as no other is: %+v %+v", args, held)
	}
	dry := frametest.ID(90)
	sent.Succeed(dry)
	if got := f.status(); f.has("making=Ground") ||
		got != "Made “Ground 2”, a ground, and took it in hand. Its sprite is set in the Project window." {
		t.Fatalf("Make puts the fields away and says what it made: %q", got)
	}
	// The answer comes before the project's list of what it holds does:
	// what was made stays in hand meanwhile.
	f.frame(ui.NewInput(image.Pt(0, 0)))
	f.docs.Put(dry, "Ground 2", definition.New(tiles.KindGround, 0x3366cc))
	var index *project.Index
	f.docs.View(project.IndexID(), func(document client.Document) { index, _ = document.Model.(*project.Index) })
	f.docs.Put(project.IndexID(), "Project", project.NewIndex(append(index.Entries(),
		project.Entry{ID: dry, Name: "Ground 2", Format: tiles.FormatName})))
	f.frame(ui.NewInput(image.Pt(0, 0)))
	if !f.has("in-hand=Ground 2") {
		t.Fatal("what was made is in hand once it arrives")
	}
	f.press("cell:9,8", false)
	f.release("cell:9,8")
	if cells := paints(t, f.requests); len(cells) != 1 || cells[0].Tile != dry.String() {
		t.Fatalf("what was made is in hand, ready to paint with: %+v", cells)
	}
}

// TestWallsAndDoorsAsksWhichToMake opens + New with Walls and doors in
// hand, which asks which of the three it holds, then shows the fields
// without Can be walked on.
func TestWallsAndDoorsAsksWhichToMake(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.withOwn()
	f.press("layer:top", false)
	f.click("ui:new-definition")
	if got := f.menu(); got != "new-definition:wall, new-definition:door, new-definition:stairs" {
		t.Fatalf("+ New asks which of the three: %q", got)
	}
	f.click("menu:new-definition:stairs")
	if _, shown := f.state.Locate("ui:new-walk", f.ctx.Docs); !f.has("making=Stairs") || shown {
		t.Fatal("the fields are for stairs, which have no Can be walked on")
	}
	f.keys("Enter")
	if _, args, held := f.created(); args.Name != "Stairs 1" || held.Category != tiles.CategoryStairsUp {
		t.Fatalf("Enter in a field makes it: %+v %+v", args, held)
	}
}

// TestMovingADefinitionInTheList right-clicks a ground in the list: Move
// up sets the project's order with it one place up among those of its
// folder, the first cannot move up, and Show in Project asks the Project
// window to show it.
func TestMovingADefinitionInTheList(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	made := f.withOwn(own{"Sand", "", tiles.KindGround, ""})
	f.rightClick("tile:Sand")
	if got := f.menu(); got != "show-definition, definition-up, definition-down (disabled)" {
		t.Fatalf("the last of its folder cannot move down: %q", got)
	}
	f.click("menu:definition-up")
	sent := f.requests.Of(definition.OrderEdit)
	var args definition.OrderArgs
	want := "grass," + made["Sand"].String() + ",floor,wall.a,door"
	if len(sent) != 1 || sent[0].Decode(&args) != nil || sent[0].Command.Document != definition.OrderID() ||
		strings.Join(args.Listed, ",") != want || sent[0].Command.Says != "Moved Sand up" {
		t.Fatalf("Move up sets the order with Sand above Floor: %+v", sent)
	}
	sent[0].Succeed(ids.ULID{})
	if got := f.status(); got != "Moved Sand up in the list, on every map" {
		t.Fatalf("status %q", got)
	}
	f.rightClick("tile:grass")
	if got := f.menu(); got != "show-definition, definition-up (disabled), definition-down" {
		t.Fatalf("the first of its folder cannot move up: %q", got)
	}
	f.click("menu:show-definition")
	opened := f.requests.Opened[len(f.requests.Opened)-1]
	if opened.View != "browser" || opened.Target != project.IndexID() || opened.Item != made["Grass"].String() {
		t.Fatalf("Show in Project asks the Project window for the definition: %+v", opened)
	}
	f.click("ui:show-in-project")
	if len(f.requests.Opened) != 2 || f.status() != "Showing “Grass” in the Project window" {
		t.Fatalf("the inspector's Show in Project does the same: %+v %q", f.requests.Opened, f.status())
	}
}

// TestAltClickTakesWhatACellHolds takes in hand what a cell holds on its
// top layer that holds something, with that layer: the ground of a bare
// cell, whatever layer was in hand, and the wall or the door of a cell
// with one. No cell is painted.
func TestAltClickTakesWhatACellHolds(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.withOwn()
	f.keys("2")
	f.altClick("cell:9,8")
	if got := f.status(); !f.has("in-hand=Grass") || got != "Took Grass from 9, 8 in hand, to paint on Ground 1" {
		t.Fatalf("Alt-click takes the cell's ground in hand: %q", got)
	}
	f.press("layer:top", false)
	f.altClick("cell:9,8")
	if !f.has("layer=ground") || !f.has("in-hand=Grass") {
		t.Fatalf("on a cell with no wall it takes the ground, and its layer with it: %q", f.status())
	}
	f.altClick("cell:2,3")
	if got := f.status(); !f.has("layer=top") || !f.has("in-hand=Brick") ||
		got != "Took Brick from 2, 3 in hand, to paint on Walls and doors" {
		t.Fatalf("on a wall it takes the wall, and the layer of walls: %q", got)
	}
	f.press("layer:ground-2", false)
	f.altClick("cell:4,6")
	if got := f.status(); !f.has("layer=top") || got != "Took Door from 4, 6 in hand, to paint on Walls and doors" {
		t.Fatalf("on a door it takes the door: %q", got)
	}
	if len(f.requests.Of(tilefloor.PaintEdit)) != 0 {
		t.Fatal("Alt-click paints nothing")
	}
}

// TestADefinitionGoneGivesWayToTheFirst deletes the ground in hand: the
// tool holds the first in its list instead.
func TestADefinitionGoneGivesWayToTheFirst(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.withOwn(own{"Sand", "", tiles.KindGround, ""})
	f.click("tile:Sand")
	if !f.has("in-hand=Sand") {
		t.Fatal("Sand is in hand")
	}
	f.withOwn()
	if !f.has("in-hand=Grass") {
		t.Fatal("with Sand gone, the layer holds the first in its list")
	}
}

// stacked fails unless parts follow one another down a panel, none over
// another.
func stacked(t *testing.T, parts []frametest.Part, names ...string) {
	t.Helper()
	if len(parts) != len(names) {
		t.Fatalf("the panel holds %d parts, want %v: %+v", len(parts), names, parts)
	}
	for index, part := range parts {
		if part.Name != names[index] {
			t.Fatalf("part %d is %s, want %s", index, part.Name, names[index])
		}
		if index > 0 && part.Rect.Min.Y < parts[index-1].Rect.Max.Y {
			t.Fatalf("%s at %v lies over %s at %v", part.Name, part.Rect, parts[index-1].Name, parts[index-1].Rect)
		}
	}
}

// TestTheListsPartsFollowOneAnother lays the left panel out with Find, the
// list and + New, then with the fields that make a ground open, each under
// the one before; and in the inspector, Show in Project sits under what is
// said of the ground in hand.
func TestTheListsPartsFollowOneAnother(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	var more []own
	for _, name := range []string{"Sand", "Moss", "Mud", "Snow", "Ash", "Clay", "Peat", "Moor"} {
		more = append(more, own{name, "", tiles.KindGround, ""})
	}
	f.withOwn(more...)
	stacked(t, f.state.KindParts(), "Find", "the list", "+ New", "the floors")
	f.click("ui:new-definition")
	f.frame(ui.NewInput(image.Pt(0, 0)))
	stacked(t, f.state.KindParts(), "Find", "the list", "Name", "Flat colour", "Can be walked on", "Make", "the floors")
	top, show := f.state.HandParts()
	body, _, _, _ := f.state.InspectorParts(f.ctx.Docs)
	if show.Empty() || show.Min.Y <= top || !show.In(body) {
		t.Fatalf("Show in Project is under the ground in hand, in the inspector: %v from %d in %v", show, top, body)
	}
	f.draw()
}
