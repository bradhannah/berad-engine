package mapview_test

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"testing"

	"github.com/bradhannah/berad-engine/editor/client"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	zoneplugin "github.com/bradhannah/berad-engine/editor/plugins/zone"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/editor/views/frame/frametest"
	"github.com/bradhannah/berad-engine/editor/views/mapview"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/play"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
)

// An anchor's name that is typed and not saved is asked about before
// whatever lets go of the anchor, and not lost with it (increment 83):
// Escape, another floor, a thing the Map is asked to show, and the stairs a
// preview takes. A press on the map asked already (saving_test.go); what
// it leaves selected after Cancel is here too.
//
// The Map is asked to show an NPC by Show on map in the Project window,
// and an anchor by Open on a portal that leads to it. A line in History and
// Back ask it the same way, but the window does not pass those on while a
// name waits for Save (increment 45).

var (
	loftID  = frametest.ID(85)
	aloftID = frametest.ID(86)
)

// deskTwo is the one rename a test here asks the project for: the Desk, on
// the ground floor where it stands, as it was typed.
const deskTwo = "Ground: Desk two at 4,4"

// asking reports whether the question about unsaved changes is up.
func (f *fixture) asking() bool {
	_, asked := f.state.Locate("ui:"+frame.GuardSave, f.ctx.Docs)

	return asked
}

// naming selects the Desk with Select, types " two" after its name and
// leaves the field with Escape: the name is typed and not saved, and the
// keyboard is off the field.
func (f *fixture) naming() {
	f.t.Helper()
	f.keys("S")
	f.click("cell:4,4")
	f.click("ui:anchor-name")
	f.typed(" two")
	f.keys("Escape")
	if f.state.Focused() != nil {
		f.t.Fatal("Escape takes the keyboard off the field")
	}
	f.stillNaming("Escape in the field leaves it")
}

// stillNaming sees the ground floor shown, with the Desk selected, its
// name typed and not saved, and nothing asked.
func (f *fixture) stillNaming(why string) {
	f.t.Helper()
	if f.asking() {
		f.t.Fatalf("%s: nothing is asked", why)
	}
	f.keptUnderIt(why)
}

// keptUnderIt sees the ground floor shown with the Desk selected and its
// name typed and not saved, as it is kept while the question is up too.
func (f *fixture) keptUnderIt(why string) {
	f.t.Helper()
	if f.state.Floor() != groundID || f.state.SelectedAnchor() != deskID || f.state.Unsaved(f.ctx.Docs) != 1 {
		f.t.Fatalf("%s: the ground floor is shown, with the Desk selected and its name typed and not saved; "+
			"floor %s, anchor %s, unsaved %d", why, f.state.Floor(), f.state.SelectedAnchor(),
			f.state.Unsaved(f.ctx.Docs))
	}
}

// renames lists the anchors the project was asked to save, each as "Ground:
// Desk two at 4,4": the floor asked, and the anchor's name and cell.
func (f *fixture) renames() []string {
	f.t.Helper()
	asked := []string{}
	for _, command := range f.requests.Of(tilefloor.UpdateAnchorEdit) {
		var args tilefloor.UpdateAnchorArgs
		if err := command.Decode(&args); err != nil {
			f.t.Fatal(err)
		}
		on := "another document"
		switch command.Command.Document {
		case groundID:
			on = "Ground"
		case upperID:
			on = "Upper"
		}
		asked = append(asked, fmt.Sprintf("%s: %s at %d,%d", on, args.Anchor.Name, args.Anchor.Col, args.Anchor.Row))
	}

	return asked
}

// savesTheName presses Save in the inspector and sees the name saved as it
// was typed: Cancel kept it.
func (f *fixture) savesTheName(why string) {
	f.t.Helper()
	f.click("ui:save")
	if got := f.renames(); !slices.Equal(got, []string{deskTwo}) {
		f.t.Fatalf("%s: Save then saves the name as it was typed: %q", why, got)
	}
}

// withLoft puts on the upper floor an anchor, Loft, at 6,6, and Ada Clerk
// at 8,8.
func withLoft(f *fixture) {
	f.t.Helper()
	withClerk(f)
	upper, err := tilefloor.NewDocument(12, 10, "grass")
	if err != nil {
		f.t.Fatal(err)
	}
	for _, err := range []error{
		upper.Floor.InsertAnchor(0, floor.Anchor{ID: loftID, Name: "Loft", Col: 6, Row: 6}),
		upper.Floor.InsertPlacement(0, floor.Placement{ID: aloftID, NPC: clerkID, Col: 8, Row: 8}),
	} {
		if err != nil {
			f.t.Fatal(err)
		}
	}
	f.docs.Put(upperID, "Upper", upper)
	f.keys()
}

// zoneOf gives the zone the floors named, bottom first, as another window's
// edit of it would.
func (f *fixture) zoneOf(floors ...ids.ULID) {
	f.t.Helper()
	zone := zoneplugin.NewDocument()
	for index, id := range floors {
		if err := zone.Zone.Insert(index, id); err != nil {
			f.t.Fatal(err)
		}
	}
	f.docs.Put(zoneID, "Town", zone)
	snapshot := zoneID
	f.state.Changed(client.Update{Snapshot: &snapshot}, f.ctx)
}

// show asks the Map to show a thing on a floor, as another tab asks it, and
// runs the frame after it.
func (f *fixture) show(prefix string, floorID, id ids.ULID) {
	f.state.Changed(client.Update{Attention: true, Item: prefix + floorID.String() + ":" + id.String()}, f.ctx)
	f.keys()
}

// leaving is one way of letting go of an anchor other than a press on the
// map.
type leaving struct {
	name string
	// ready sets up what the way needs, before the name is typed.
	ready func(f *fixture)
	// leave does what lets go of the anchor.
	leave func(f *fixture)
	// left reports whether what leave asked for has been carried out.
	left func(f *fixture) bool
	// picking is set where the way is taken while a place is picked for
	// another tab: the pick goes on whatever is answered.
	picking bool
}

func leavings() []leaving {
	upstairs := func(f *fixture) bool { return f.state.Floor() == upperID && f.state.SelectedAnchor().IsZero() }
	selects := mapview.ToolSelect

	return []leaving{
		{
			name: "Escape", ready: nil, picking: false,
			leave: func(f *fixture) { f.keys("Escape") },
			left:  func(f *fixture) bool { return f.state.Floor() == groundID && f.has("selected:none") },
		},
		{
			name: "Page Up", ready: nil, picking: false,
			leave: func(f *fixture) { f.keys("PageUp") }, left: upstairs,
		},
		{
			name: "Page Down", picking: false,
			ready: func(f *fixture) {
				f.zoneOf(upperID, groundID)
				f.keys()
			},
			leave: func(f *fixture) { f.keys("PageDown") }, left: upstairs,
		},
		{
			name: "a click in the list of floors", ready: nil, picking: false,
			leave: func(f *fixture) { f.click("floor:2") }, left: upstairs,
		},
		{
			name: "asked to show an anchor on another floor", ready: withLoft, picking: false,
			leave: func(f *fixture) { f.show(mapview.AnchorItem, upperID, loftID) },
			left: func(f *fixture) bool {
				return f.state.Floor() == upperID && f.state.SelectedAnchor() == loftID && f.state.Tool() == selects
			},
		},
		{
			name: "asked to show an NPC on another floor", ready: withLoft, picking: false,
			leave: func(f *fixture) { f.show(mapview.PlacementItem, upperID, aloftID) },
			left: func(f *fixture) bool {
				return f.state.Floor() == upperID && f.state.SelectedPlacement() == aloftID &&
					f.state.SelectedAnchor().IsZero() && f.state.Tool() == selects
			},
		},
		{
			name: "asked to show another anchor on this floor", ready: crowded, picking: false,
			leave: func(f *fixture) { f.show(mapview.AnchorItem, groundID, frametest.ID(80)) },
			left: func(f *fixture) bool {
				return f.state.Floor() == groundID && f.state.SelectedAnchor() == frametest.ID(80)
			},
		},
		{
			name: "asked to show an NPC on this floor", ready: crowded, picking: false,
			leave: func(f *fixture) { f.show(mapview.PlacementItem, groundID, placedID) },
			left: func(f *fixture) bool {
				return f.state.Floor() == groundID && f.state.SelectedPlacement() == placedID &&
					f.state.SelectedAnchor().IsZero()
			},
		},
		{
			name: "Page Up while a place is picked for another tab", ready: nil, picking: true,
			leave: func(f *fixture) {
				f.pickFor()
				f.keys("PageUp")
			},
			left: upstairs,
		},
		{
			name: "a click in the list of floors while a place is picked for another tab", ready: nil, picking: true,
			leave: func(f *fixture) {
				f.pickFor()
				f.click("floor:2")
			},
			left: upstairs,
		},
	}
}

// TestLeavingAnAnchorAsksAboutItsTypedName types an anchor's name, takes
// the keyboard off the field, and then lets go of the anchor each way
// there is other than a press on the map: Escape, Page Up, Page Down, a
// click in the list of floors, and being asked to show an anchor or an
// NPC, on another floor or on this one; and Page Up and the list of floors
// while a place is picked for another tab. Each asks whether to save the
// name, and until that is answered the floor shown, the anchor selected and
// the name typed stay as they were. Cancel leaves them so, and the name is
// then saved as it was typed. Don't save and Save carry on with what was
// asked for, Save with the name saved on the floor the anchor is on.
func TestLeavingAnAnchorAsksAboutItsTypedName(t *testing.T) {
	t.Parallel()
	for _, way := range leavings() {
		for _, answer := range []string{ui.DialogCancel, frame.GuardDiscard, frame.GuardSave} {
			t.Run(way.name+", "+answer, func(t *testing.T) {
				t.Parallel()
				f := newFixture(t)
				if way.ready != nil {
					way.ready(f)
				}
				f.naming()
				way.leave(f)
				if !f.asking() {
					t.Fatal("the name typed is asked about")
				}
				f.keptUnderIt("while the question is up")
				if way.left(f) {
					t.Fatal("nothing is let go of before the question is answered")
				}
				f.click("ui:" + answer)
				if f.asking() {
					t.Fatal("the answer closes the question")
				}
				if f.state.Picking() != way.picking {
					t.Fatalf("the pick for another tab goes on as it was: picking %v", f.state.Picking())
				}
				switch answer {
				case ui.DialogCancel:
					f.keptUnderIt("after Cancel")
					if way.left(f) || f.state.Tool() != mapview.ToolSelect {
						t.Fatal("Cancel changes nothing, the tool in hand neither")
					}
					if way.picking {
						f.keys("Escape")
						f.stillNaming("the pick cancelled")
					}
					f.savesTheName("after Cancel")
				case frame.GuardDiscard:
					if !way.left(f) || f.state.Unsaved(f.ctx.Docs) != 0 || len(f.renames()) != 0 {
						t.Fatalf("Don't save carries on, with nothing saved: left %v, unsaved %d, saved %q",
							way.left(f), f.state.Unsaved(f.ctx.Docs), f.renames())
					}
				case frame.GuardSave:
					if got := f.renames(); !slices.Equal(got, []string{deskTwo}) {
						t.Fatalf("Save saves the name on the anchor's floor: %q", got)
					}
					if !way.left(f) || f.state.Unsaved(f.ctx.Docs) != 0 {
						t.Fatalf("Save carries on: left %v, unsaved %d", way.left(f), f.state.Unsaved(f.ctx.Docs))
					}
					// The project's answer changes nothing more.
					f.requests.Of(tilefloor.UpdateAnchorEdit)[0].Succeed(ids.ULID{})
					f.keys()
					if !way.left(f) || f.asking() || f.state.Unsaved(f.ctx.Docs) != 0 {
						t.Fatal("the project's answer to the save leaves what was asked for as it is")
					}
				}
			})
		}
	}
}

// TestEscapeTwiceKeepsTheName presses Escape with an anchor's name typed
// and not saved, and Escape again at the question, which is Cancel's key:
// the anchor is selected as before, with its name as typed.
func TestEscapeTwiceKeepsTheName(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.naming()
	f.keys("Escape")
	if !f.asking() {
		t.Fatal("Escape asks about the name before it lets go of the anchor")
	}
	f.keys("Escape")
	f.stillNaming("Escape at the question")
	f.savesTheName("after Escape twice")
}

// TestShowingAThingCancelledLeavesTheToolInHand asks the Map to show
// another anchor, with a layer in hand and a name typed and not saved.
// Showing it would take Select in hand; cancelled, it changes nothing.
func TestShowingAThingCancelledLeavesTheToolInHand(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	crowded(f)
	f.naming()
	f.press("layer:"+floor.LayerGround, false)
	if f.state.Tool() != mapview.ToolPaint {
		t.Fatalf("a layer is in hand: %q", f.state.Tool())
	}
	f.keptUnderIt("with a layer in hand")
	f.show(mapview.AnchorItem, groundID, frametest.ID(80))
	if !f.asking() || f.state.Tool() != mapview.ToolPaint {
		t.Fatalf("the Map asks about the name, and takes nothing in hand yet: %q", f.state.Tool())
	}
	f.click("ui:cancel")
	if f.stillNaming("after Cancel"); f.state.Tool() != mapview.ToolPaint {
		t.Fatalf("Cancel leaves the layer in hand: %q", f.state.Tool())
	}
	f.show(mapview.AnchorItem, groundID, frametest.ID(80))
	f.click("ui:" + frame.GuardDiscard)
	if f.state.SelectedAnchor() != frametest.ID(80) || f.state.Tool() != mapview.ToolSelect {
		t.Fatalf("Don't save shows the anchor asked for, with Select in hand: %q", f.state.Tool())
	}
}

// TestShowingTheAnchorBeingNamedAsksNothing asks the Map to show the very
// anchor whose name is typed and not saved: it is selected already, so
// nothing is asked and the name stays as typed.
func TestShowingTheAnchorBeingNamedAsksNothing(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.naming()
	f.press("layer:"+floor.LayerGround, false)
	f.show(mapview.AnchorItem, groundID, deskID)
	if f.stillNaming("asked to show the anchor selected"); f.state.Tool() != mapview.ToolSelect {
		t.Fatalf("showing it takes Select in hand: %q", f.state.Tool())
	}
	f.savesTheName("after it is shown")
}

// TestAFloorGoneWhileAskedIsNotShown asks about a typed name before
// another floor is shown, by Page Up and by the Map being asked to show an
// anchor and an NPC there, and has another window take that floor out of
// the zone while the question is up. Answered with Don't save, the floor that
// is gone is not shown: the ground floor stays, with the Desk selected
// under its saved name.
func TestAFloorGoneWhileAskedIsNotShown(t *testing.T) {
	t.Parallel()
	for name, leave := range map[string]func(f *fixture){
		"Page Up":                 func(f *fixture) { f.keys("PageUp") },
		"asked to show an anchor": func(f *fixture) { f.show(mapview.AnchorItem, upperID, loftID) },
		"asked to show an NPC":    func(f *fixture) { f.show(mapview.PlacementItem, upperID, aloftID) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			withLoft(f)
			f.naming()
			leave(f)
			if !f.asking() {
				t.Fatal("the name typed is asked about")
			}
			f.zoneOf(groundID)
			f.keys()
			if !f.asking() {
				t.Fatal("the question stays up while the zone loses a floor")
			}
			f.click("ui:" + frame.GuardDiscard)
			if f.state.Floor() != groundID || f.state.SelectedAnchor() != deskID || f.state.Unsaved(f.ctx.Docs) != 0 ||
				!f.state.SelectedPlacement().IsZero() {
				t.Fatalf("a floor that has left the zone is not shown: floor %s, anchor %s, placement %s",
					f.state.Floor(), f.state.SelectedAnchor(), f.state.SelectedPlacement())
			}
		})
	}
}

// TestTheQuestionEndsWhatIsBeingDragged presses Page Up in the middle of a
// stroke of paint, with an anchor's name typed and not saved. The question
// comes, and the stroke ends in that frame: nothing is being dragged under
// the question, and nothing more is painted in the frame that asks, though
// the button is held in it and the pointer has moved on.
func TestTheQuestionEndsWhatIsBeingDragged(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.naming()
	f.press("layer:"+floor.LayerGround, false)
	f.keys("3")
	f.press("cell:8,8", false)
	f.hold("cell:9,8")
	if got := f.state.Drag(); got != "stroke 9,8" {
		t.Fatalf("a stroke is being painted: %q", got)
	}
	painted := len(paints(t, f.requests))
	f.holding("cell:11,8", "PageUp")
	if !f.asking() {
		t.Fatal("Page Up asks about the name in the middle of a stroke")
	}
	if got := f.state.Drag(); got != "" {
		t.Errorf("the question ends the stroke in the frame it is asked in: %q is still being dragged", got)
	}
	if got := len(paints(t, f.requests)); got != painted {
		t.Errorf("the frame that asks paints nothing more: %d cells more", got-painted)
	}
	f.click("ui:cancel")
	f.stillNaming("after Cancel")
}

// TestCancelLeavesOnlyTheAnchorSelected clicks, with an anchor's name typed
// and not saved, on an NPC, a portal, an ambient sound and the player's
// start, and chooses a portal from the menu of a cell that holds several
// things. Each asks about the name. After Cancel the anchor alone is
// selected, and not the thing clicked beside it, since one thing is
// selected at a time (increment 65); after Don't save the thing clicked is
// selected, alone.
func TestCancelLeavesOnlyTheAnchorSelected(t *testing.T) {
	t.Parallel()
	kinds := []string{"anchor", "npc", "portal", "sound", "start"}
	// alone names what is selected of the things at the cells named.
	alone := func(f *fixture, cells map[string]string) []string {
		var selected []string
		for _, kind := range kinds {
			if cell, held := cells[kind]; held && f.has("selected:"+kind+":"+cell) {
				selected = append(selected, kind+" at "+cell)
			}
		}

		return selected
	}
	for _, clicked := range []struct{ kind, cell, menu string }{
		{"npc", "9,8", ""}, {"portal", "10,5", ""}, {"sound", "10,7", ""}, {"start", "9,5", ""},
		{"portal", "10,3", "select:portal"}, {"sound", "10,3", "select:sound"},
	} {
		t.Run(clicked.kind+" at "+clicked.cell, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			crowded(f)
			f.naming()
			things := map[string]string{"anchor": "4,4", clicked.kind: clicked.cell}
			choose := func() {
				t.Helper()
				f.click("cell:" + clicked.cell)
				if clicked.menu != "" {
					f.click("menu:" + clicked.menu)
					// The choice is asked about in the frame after it.
					f.keys()
				}
				if !f.asking() {
					t.Fatal("what was clicked asks about the name")
				}
			}
			choose()
			f.click("ui:cancel")
			f.stillNaming("after Cancel")
			if got := alone(f, things); !slices.Equal(got, []string{"anchor at 4,4"}) {
				t.Fatalf("after Cancel the anchor alone is selected: %q", got)
			}
			if !f.state.SelectedPlacement().IsZero() {
				t.Fatal("after Cancel no NPC is selected beside the anchor")
			}
			choose()
			f.click("ui:" + frame.GuardDiscard)
			if got := alone(f, things); !slices.Equal(got, []string{clicked.kind + " at " + clicked.cell}) {
				t.Fatalf("after Don't save the thing clicked is selected, alone: %q", got)
			}
			if f.state.Unsaved(f.ctx.Docs) != 0 || len(f.renames()) != 0 {
				t.Fatal("Don't save saves nothing")
			}
		})
	}
}

// withStairs puts stairs up at 5,4 of the ground floor, and gives the upper
// floor grass to stand on and stairs down at 5,5.
func withStairs(f *fixture) {
	f.t.Helper()
	ground := groundFloor(f.t)
	upper, err := tilefloor.NewDocument(12, 10, "grass")
	if err != nil {
		f.t.Fatal(err)
	}
	if _, err := ground.Floor.SetTop(5, 4, "stairs.up"); err != nil {
		f.t.Fatal(err)
	}
	if _, err := upper.Floor.SetTop(5, 5, "stairs.down"); err != nil {
		f.t.Fatal(err)
	}
	f.docs.Put(groundID, "Ground", ground)
	f.docs.Put(upperID, "Upper", upper)
	f.keys()
}

// TestTheStairsOfAPreviewAskAboutATypedName walks the player of a preview
// up the stairs with an anchor's name typed and not saved. The Map would
// follow to the floor above, which lets go of the anchor, so it asks first,
// and the preview waits under the question. After Cancel the Map stays on
// its floor with the anchor and the name, and the preview runs on with the
// player upstairs, out of sight; the player coming back down to the floor
// shown asks nothing. Don't save and Save follow the player up.
func TestTheStairsOfAPreviewAskAboutATypedName(t *testing.T) {
	t.Parallel()
	for _, answer := range []string{ui.DialogCancel, frame.GuardDiscard, frame.GuardSave} {
		t.Run(answer, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			withStairs(f)
			f.naming()
			f.startPreview("cell:5,3")
			f.stillNaming("a preview started")
			f.walk(ui.KeyDown, 1)
			if !f.asking() {
				t.Fatalf("the stairs ask about the name before the Map follows: %q", f.status())
			}
			f.keptUnderIt("while the question is up")
			if got := f.status(); got != "Took the stairs to Upper" {
				t.Fatalf("the status bar says the stairs were taken: %q", got)
			}
			ticks, playerOn := f.state.PreviewAt()
			if playerOn != upperID {
				t.Fatal("the player is upstairs")
			}
			f.idle(3)
			if waited, _ := f.state.PreviewAt(); waited != ticks {
				t.Fatalf("the preview waits under the question: %d ticks more", waited-ticks)
			}
			f.click("ui:" + answer)
			// The player's step onto the stairs ends once the preview runs on.
			f.idle(play.StepTicks)
			if f.asking() || !f.has("previewing") {
				t.Fatal("the answer closes the question, and the preview runs on")
			}
			if ran, on := f.state.PreviewAt(); ran < ticks+play.StepTicks || on != upperID {
				t.Fatalf("the preview runs on with the player upstairs: %d ticks more", ran-ticks)
			}
			switch answer {
			case ui.DialogCancel:
				f.stillNaming("after Cancel")
				f.walk(ui.KeyDown, 1)
				if f.stillNaming("the player back down the stairs"); !f.has("player:5,5") {
					t.Fatalf("the player comes down to the floor shown: %q", f.status())
				}
				f.savesTheName("after Cancel")
			case frame.GuardDiscard:
				if f.state.Floor() != upperID || !f.has("player:5,4") || f.state.Unsaved(f.ctx.Docs) != 0 ||
					len(f.renames()) != 0 {
					t.Fatalf("Don't save follows the player up, with nothing saved: %q", f.renames())
				}
			case frame.GuardSave:
				if got := f.renames(); !slices.Equal(got, []string{deskTwo}) {
					t.Fatalf("Save saves the name on the anchor's floor: %q", got)
				}
				if f.state.Floor() != upperID || !f.has("player:5,4") || f.state.Unsaved(f.ctx.Docs) != 0 {
					t.Fatal("Save follows the player up")
				}
			}
		})
	}
}

// TestTheWatchedNPCsStairsAskAboutATypedName has the NPC watched in
// another view's preview climb to the floor above while an anchor's name is
// being typed, with the keyboard still in the field. The Map asks before it
// follows. After Cancel it stays, and the typing goes on where it was;
// the NPC staying upstairs does not ask again. Don't save follows the NPC.
func TestTheWatchedNPCsStairsAskAboutATypedName(t *testing.T) {
	t.Parallel()
	watched := frametest.ID(71)
	begin := func(t *testing.T) (*fixture, func(tick uint64, floorID ids.ULID)) {
		t.Helper()
		f := newFixture(t)
		f.keys("S")
		f.click("cell:4,4")
		f.click("ui:anchor-name")
		f.typed(" two")
		start := protocol.PreviewStart{Zone: zoneID, Run: runID, Window: upperID}
		f.state.Changed(client.Update{PreviewStart: &start}, f.ctx)
		at := func(tick uint64, floorID ids.ULID) {
			f.state.Changed(client.Update{PreviewState: &protocol.PreviewState{
				Run: runID, Tick: tick, Watched: watched, Entities: []protocol.PreviewEntity{
					{ID: protocol.EntityPlayer, Floor: groundID, X: 3, Y: 3, Face: [2]int{0, 1}},
					{ID: watched.String(), Floor: floorID, X: 4, Y: 4, Face: [2]int{0, 1}, NPC: frametest.ID(72)},
				},
			}}, f.ctx)
			f.frame(ui.NewInput(image.Pt(0, 0)))
		}
		at(1, groundID)
		if f.stillNaming("the NPC watched is on this floor"); f.state.Focused() == nil {
			t.Fatal("the keyboard is in the name's field")
		}
		at(2, upperID)
		if !f.asking() || !strings.Contains(f.status(), "took the stairs to Upper") {
			t.Fatalf("the NPC's stairs ask about the name before the Map follows: %q", f.status())
		}
		f.keptUnderIt("while the question is up")

		return f, at
	}
	t.Run("Cancel", func(t *testing.T) {
		t.Parallel()
		f, at := begin(t)
		f.click("ui:cancel")
		if f.stillNaming("after Cancel"); f.state.Focused() == nil {
			t.Fatal("after Cancel the keyboard is still in the name's field")
		}
		f.typed("!")
		at(3, upperID)
		f.stillNaming("the NPC stays upstairs")
		f.click("ui:save")
		if got := f.renames(); !slices.Equal(got, []string{"Ground: Desk two! at 4,4"}) {
			t.Fatalf("the typing went on after Cancel, and is saved: %q", got)
		}
	})
	t.Run("Don't save", func(t *testing.T) {
		t.Parallel()
		f, _ := begin(t)
		f.click("ui:" + frame.GuardDiscard)
		if f.state.Floor() != upperID || f.state.Unsaved(f.ctx.Docs) != 0 || len(f.renames()) != 0 {
			t.Fatalf("Don't save follows the NPC up, with nothing saved: %q", f.renames())
		}
	})
}
