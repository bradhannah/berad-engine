package mapview_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/bradhannah/berad-engine/editor/client"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/views/frame/frametest"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// TestOtherLayersFullSubduedOrHidden steps the switch at the head of the
// list of layers (increment 80): a zone opens showing every layer; Subdued
// draws the layer in hand at full strength and the others pale; Hidden
// draws it alone. The switch follows the layer in hand, whichever kind it
// is, and a tool in hand leaves that layer the one in hand. The status bar
// says so while the switch is not Full.
func TestOtherLayersFullSubduedOrHidden(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	if got := f.state.Strengths(); got != "things=full top=full ground-2=full ground=full" || !f.has("others=full") {
		t.Fatalf("a zone opens showing every layer: %q", got)
	}
	f.click("ui:others-subdued")
	if got := f.state.Strengths(); got != "things=subdued top=subdued ground-2=subdued ground=full" ||
		!f.has("others=subdued") {
		t.Fatalf("Subdued draws the layers not in hand pale: %q", got)
	}
	if got := f.status(); got != "Other layers: Subdued. All but Ground 1 are drawn pale" {
		t.Fatalf("the switch says what it did: %q", got)
	}
	if line := f.state.HandLine(f.docs); line != "Ground · Ground 1 · Grass · other layers subdued" {
		t.Fatalf("the status bar says the others are subdued: %q", line)
	}
	f.keys("H")
	if got := f.state.Strengths(); got != "things=hidden top=hidden ground-2=hidden ground=full" ||
		f.status() != "Other layers: Hidden. Ground 1 is drawn alone" {
		t.Fatalf("H steps to Hidden, which draws the layer in hand alone: %q %q", got, f.status())
	}
	f.press("layer:top", false)
	if got := f.state.Strengths(); got != "things=hidden top=full ground-2=hidden ground=hidden" {
		t.Fatalf("the switch follows the layer in hand: %q", got)
	}
	if got := f.status(); got != "Painting on Walls and doors with Wall (no family)" {
		t.Fatalf("a layer taken by a click is said, so the switch's line is not left standing: %q", got)
	}
	f.press("layer:things", false)
	f.keys("S")
	if got := f.state.Strengths(); got != "things=full top=hidden ground-2=hidden ground=hidden" {
		t.Fatalf("with a tool in hand the layer stays the one in hand: %q", got)
	}
	if line := f.state.HandLine(f.docs); line != "Ground · Select · other layers hidden" {
		t.Fatalf("the status bar says the others are hidden: %q", line)
	}
	f.keys("H")
	if got := f.state.Strengths(); got != "things=full top=full ground-2=full ground=full" ||
		strings.Contains(f.state.HandLine(f.docs), "other layers") {
		t.Fatalf("H steps back to Full: %q", got)
	}
}

// TestAnEyeHidesItsLayer shuts a layer's eye, which hides that layer
// whatever the switch says and leaves the layer in hand as it was, and
// opens it again. The layer in hand with its eye shut is not painted on or
// rubbed out, since nothing of it would be seen.
func TestAnEyeHidesItsLayer(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.click("eye:top")
	if !f.has("drawn=top:hidden") || !f.has("layer=ground") ||
		f.status() != "Walls and doors is hidden on the Map. A Preview and a game still show it" {
		t.Fatalf("a click on an eye hides its layer and takes nothing in hand: %q", f.status())
	}
	if line := f.state.HandLine(f.docs); line != "Ground · Ground 1 · Grass · Walls and doors hidden" {
		t.Fatalf("the status bar names the layer whose eye is shut: %q", line)
	}
	f.keys("H")
	if got := f.state.Strengths(); got != "things=subdued top=hidden ground-2=subdued ground=full" {
		t.Fatalf("a shut eye hides its layer whatever the switch says: %q", got)
	}
	f.click("eye:Walls and doors")
	if !f.has("drawn=top:subdued") || f.status() != "Walls and doors is shown" {
		t.Fatalf("a second click opens the eye: %q", f.status())
	}
	f.click("eye:ground")
	f.press("cell:9,8", false)
	f.release("cell:9,8")
	if got := f.status(); len(f.requests.Of(tilefloor.PaintEdit)) != 0 ||
		got != "Refused: Ground 1 is hidden. Open its eye in the list of layers to change it" {
		t.Fatalf("the layer in hand is not painted on while its eye is shut: %q", got)
	}
	f.keys("E")
	f.press("cell:9,8", false)
	f.release("cell:9,8")
	if len(f.requests.Of(tilefloor.PaintEdit)) != 0 {
		t.Fatal("nor rubbed out")
	}
	f.click("eye:ground")
	f.press("layer:ground", false)
	f.keys("3")
	f.press("cell:9,8", false)
	f.release("cell:9,8")
	if cells := paints(t, f.requests); len(cells) != 1 || cells[0].Tile != "road" {
		t.Fatalf("with its eye open it is painted on again: %+v", cells)
	}
}

// TestWhatIsHiddenIsNotThereToActOn hides every layer but the ground in
// hand: Select selects nothing on the hidden layers. A click where a hidden
// thing is selects the cell, as a click on a cell with nothing to select
// does, and a box selects cells (increment 82), whose card for the hidden
// walls refuses to select them and says how to show them; a double-click
// selects no room's walls and says why. Alt-click passes over a wall to the
// ground under it; the right-click
// menu offers nothing that adds to them or removes from them; and the lines
// under the pointer say which layers are hidden. A subdued thing is still
// selected by a click, and stays selected when its layer is then hidden.
func TestWhatIsHiddenIsNotThereToActOn(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("H")
	f.keys("H")
	f.keys("S")
	for _, cell := range []string{"4,4", "2,3"} {
		f.click("cell:" + cell)
		if !f.has("selected:cells:"+cell) || !f.has("cells=1") || len(f.state.Selected()) != 0 ||
			f.has("selected:anchor:4,4") {
			t.Fatalf("a click at %s selects the cell, and nothing of a hidden layer", cell)
		}
	}
	f.press("cell:5,4", true)
	f.release("cell:5,4")
	if got := f.status(); len(f.state.Selected()) != 0 ||
		got != "Walls and doors is hidden, so its walls are not selected" {
		t.Fatalf("a double-click selects no room's walls while they are hidden, and says why: %q", got)
	}
	f.drag("cell:1,1", "cell:8,7")
	if got := f.status(); !f.has("cells=56") || len(f.state.Selected()) != 0 || got != "Selected 56 cells" {
		t.Fatalf("a box selects cells, and no walls: %q", got)
	}
	if !f.has("card-hidden=top") || !f.has("card=top:fill,clear,those") {
		t.Fatalf("the card of the hidden walls says so, and still offers its buttons: %q", f.state.CardLines())
	}
	f.click("ui:those:top")
	if got := f.status(); len(f.state.Selected()) != 0 || !f.has("cells=56") ||
		got != "Refused: Walls and doors is hidden while Other layers is Hidden. Take it in hand, or set Other "+
			"layers to Full or Subdued, to select its walls" {
		t.Fatalf("Select walls is refused while they are hidden, and says how to show them: %q", got)
	}
	f.keys("Escape")
	if !f.has("selected:none") {
		t.Fatal("Escape lets the cells go")
	}
	f.press("layer:ground", false)
	f.altClick("cell:2,3")
	if got := f.status(); got != "Took Grass from 2, 3 in hand, to paint on Ground 1" {
		t.Fatalf("Alt-click passes over the hidden wall to the ground under it: %q", got)
	}
	f.rightClick("cell:4,4")
	items := f.state.MenuItems()
	for _, gone := range []string{"add-anchor", "delete-anchor", "place-npc", "clear-top"} {
		if slices.Contains(items, gone) || slices.Contains(items, gone+" (disabled)") {
			t.Fatalf("the menu offers %q on a hidden layer: %v", gone, items)
		}
	}
	if !slices.Contains(items, "preview-here") {
		t.Fatalf("the menu still tries the game from the cell: %v", items)
	}
	f.keys("Escape")
	want := []string{
		"Things: nothing (hidden)", "Walls and doors: Wall family A (hidden)", "Ground 2: nothing (hidden)",
		"Ground 1: Grass",
	}
	if got := f.state.HeldLines(f.docs, 2, 3); !slices.Equal(got, want) {
		t.Fatalf("the lines under the pointer say which layers are hidden: %q", got)
	}
	f.keys("H")
	f.keys("H")
	f.keys("S")
	f.click("cell:4,4")
	if !f.has("selected:anchor:4,4") {
		t.Fatal("a subdued anchor is still selected by a click")
	}
	f.keys("H")
	if !f.has("drawn=things:hidden") || !f.has("selected:anchor:4,4") {
		t.Fatal("what is selected stays selected when its layer is hidden")
	}
}

// TestAPreviewShowsEveryLayer starts a Preview with the other layers hidden
// and an eye shut: while it runs every layer is drawn in full and the
// status bar says nothing of the switch, and when it stops the Map is as
// it was set.
func TestAPreviewShowsEveryLayer(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.keys("H")
	f.keys("H")
	f.click("eye:ground")
	hidden := f.state.Strengths()
	if hidden != "things=hidden top=hidden ground-2=hidden ground=hidden" {
		t.Fatalf("every layer is hidden before the Preview: %q", hidden)
	}
	f.startPreview("cell:3,3")
	if got := f.state.Strengths(); got != "things=full top=full ground-2=full ground=full" ||
		strings.Contains(f.state.HandLine(f.docs), "hidden") {
		t.Fatalf("a Preview shows every layer: %q %q", got, f.state.HandLine(f.docs))
	}
	f.keys("P")
	if got := f.state.Strengths(); f.has("previewing") || got != hidden {
		t.Fatalf("after the Preview the Map is as it was set: %q", got)
	}
}

// TestTheSwitchSaysWhenItWaits sets the switch while the Map shows every
// layer whatever it says: in a Preview, and while another view's preview
// runs in the zone. It says the setting waits, and for what, since nothing
// on the Map changes yet; once that ends the Map draws as it was set. It
// speaks of the layer in hand without naming it, since that may be another
// by then. While a place is picked on the Map the switch is not pressed
// at all.
func TestTheSwitchSaysWhenItWaits(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.startPreview("cell:3,3")
	f.click("ui:others-subdued")
	want := "Other layers: Subdued. Every layer is drawn in full until the Preview ends; " +
		"then all but the layer in hand are drawn pale"
	if got := f.status(); got != want || f.state.Strengths() != "things=full top=full ground-2=full ground=full" {
		t.Fatalf("in a Preview the switch says it waits: %q", got)
	}
	f.click("ui:others-full")
	if got := f.status(); got != "Other layers: Full. Every layer is drawn as a game shows it" {
		t.Fatalf("Full is true as it stands: %q", got)
	}
	f.keys("P")
	f.state.Changed(client.Update{PreviewStart: &protocol.PreviewStart{Zone: zoneID, Run: runID, Window: upperID}}, f.ctx)
	f.click("ui:others-hidden")
	want = "Other layers: Hidden. Every layer is drawn in full until the preview in another view ends; " +
		"then the layer in hand is drawn alone"
	if got := f.status(); got != want {
		t.Fatalf("while another view's preview runs the switch says it waits: %q", got)
	}
	f.keys("]")
	f.state.Changed(client.Update{PreviewStop: &protocol.PreviewStop{Run: runID, Reason: "stopped"}}, f.ctx)
	if got := f.state.Strengths(); got != "things=hidden top=hidden ground-2=full ground=hidden" {
		t.Fatalf("once it ends the Map draws as it was set, by the layer in hand then: %q", got)
	}
	start := protocol.PickStart{
		Pick: "p1", What: protocol.PickAnchor, Label: "the input place", Window: ids.ULID{}, Zone: ids.ULID{},
		From: frametest.ID(7), Now: protocol.PickNow{Floor: groundID, Item: deskID.String(), Name: "Desk"},
	}
	f.state.Changed(client.Update{PickStart: &start}, f.ctx)
	said := f.status()
	f.keys("H")
	if !f.has("others=hidden") || f.status() != said {
		t.Fatalf("while a place is picked the switch is not pressed: %q", f.status())
	}
}
