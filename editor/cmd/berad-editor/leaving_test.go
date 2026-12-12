package main_test

import (
	"path/filepath"
	"testing"
)

// TestATypedNameIsAskedAbout adds an anchor on the sample building's upper
// floor and types a name for it without saving (increment 83). The Project
// window is waiting for the Map's tab to hold something that waits for
// Save, and then presses Show on map on the customer, who stands on the
// floor below. The Map asks whether to save the name before it goes there;
// after Cancel it shows the upper floor as before, with the anchor
// selected. A line in History is then clicked: the window keeps what is
// selected and says so, as it did before (increment 45). Escape asks too,
// and Escape again is Cancel. Page Down asks, and Save saves the name and
// goes to the floor below; the name is then found in the saved file.
func TestATypedNameIsAskedAbout(t *testing.T) {
	requireGUI(t)
	binary := buildEditor(t)
	project := filepath.Join(t.TempDir(), "project")
	asked := shotPath(t, "leaving-asked.png")
	browserScript := script(
		openZone(), must("state:tabs:2", 600),
		must("state:tab-unsaved:Sample zone — Upper floor", 1800), wait(60),
		click("row:Customer"), must("ui:show-on-map", 600), wait(10), click("ui:show-on-map"),
		quitWhenAlone(),
	)
	mapScript := script(
		must("state:loaded", 600), wait(10), keys("PageUp"), must("state:floor:2", 120), must("state:loaded", 300),
		click("layer:things"), click("tile:Anchor"), wait(5),
		click("cell:2,0"), must("state:selected:anchor:2,0", 300), wait(10), typed("Loft"), wait(5),
		keys("Escape"), wait(5),
		// The Project window asks the Map to show the customer, on the floor below.
		must("ui:save-changes", 1800), wait(10), shoot(asked), click("ui:cancel"),
		must("state:floor:2", 120), must("state:selected:anchor:2,0", 5), wait(5),
		// A line in History is not passed on while the name waits for Save.
		click("ui:history"), must("history:at 2, 0 on Upper floor", 120), wait(5),
		click("history:at 2, 0 on Upper floor"),
		must("state:said:Kept what is selected in this tab: it has changes waiting for Save", 120),
		must("state:floor:2", 5), must("state:selected:anchor:2,0", 5), wait(5),
		keys("Escape"), must("ui:save-changes", 120), wait(5), keys("Escape"),
		must("state:selected:anchor:2,0", 120), wait(5),
		keys("PageDown"), must("ui:save-changes", 120), wait(5), click("ui:save-changes"),
		must("state:floor:1", 300), must("state:loaded", 300), must("state:selected:none", 60), wait(30), quit(),
	)
	runEditor(t, binary, project, scripts{"browser": {browserScript}, "map": {mapScript}})
	noCrashes(t, project)
	upper, _ := readFloor(t, project, "upper-floor")
	if loft, found := upper.AnchorAt(2, 0); !found || loft.Name != "Loft" {
		t.Fatalf("Save, at the question, saved the name typed: %+v %v", loft, found)
	}
	t.Logf("screenshot: %s", asked)
}
