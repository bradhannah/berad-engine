# Increment 72: Definitions in the Map

**Status:** Built

The Map's list of what a tool paints with becomes a list an author can live
in once a project has many grounds and walls: every definition under its
folder's name, each showing its sprite, found by typing, put in the order
its author wants, and made on the spot. A cell's ground is taken in hand by
Alt-clicking it, and what is in hand is described in the inspector, with a
way to its page in the Project window. It builds on the definitions of
[increment 71](0071-definitions.md) and the Map's left panel of
[increment 66](0066-a-calmer-editor.md). It is held to the same strict
checks as [increment 1](0001-foundation.md).

## What it proves

1. **A list of many definitions stays quick to use:** folders name its
   groups, Find narrows it, and the first nine keep their number keys.
2. **The order is the author's and the project's:** Move up and Move down
   are edits, undone like any other, and every Map lists the same order.
3. **A definition can be made without leaving the Map,** and is in hand
   once made.
4. **What a cell holds can be taken in hand from the cell.**

## Decisions

Said by its author on 2026-11-29, of definitions: "it should be clean and
easy to select them in the map editor". The row was redrawn and he accepted
it the same day: "looks good".

Agreed by its author on 2026-11-29, before building, as redrawn:

- **The list at the left holds every definition the tool in hand paints
  with,** under its folder's name. Each shows its sprite, or its flat
  colour.
- **Find appears once there are more than nine.**
- **+ New ground… makes one in place:** its name, its flat colour and
  whether it can be walked on, then Make or Cancel. Make puts it in hand,
  ready to paint with; its sprite and the rest are set in the Project
  window.
- **Right-click one: Show in Project, Move up, Move down.** The order is
  the author's and is the same on every map.
- **The inspector says what is in hand:** its name, what it does, its
  sprite, and Show in Project.
- **Alt-click a cell takes its ground in hand,** said in the status bar,
  as "Took Dry grass from 5, 3 in hand".
- **1 to 9 take the first nine in the list.**
- **Walls and the rest get the same list under their own tools.**

Chosen while planning, for its author to check:

- **The number keys keep to the whole list's first nine while Find narrows
  it,** so a key always takes the same definition.
- **Move up and Move down move a definition among those of its folder,**
  which is the group it is listed in.
- **The order is one edit to one document every project holds,** the one
  that already records that the first definitions were made.
- **Under Doors, stairs, pickups, + New… asks which of the three,** then
  shows the same few fields.
- **Alt-click takes what the tool in hand paints with:** a ground with
  Ground, a wall with Walls, a door, stairs or a pickup with the third
  tool. A cell with nothing of that sort says so and changes nothing.
- **A definition in hand that is deleted gives way to the first in the
  list.**
- **Show in Project brings the Project window forward with the definition
  selected.**

Chosen while building, for its author to check:

- **The list is as long as it needs to be, and the left panel scrolls.**
  With many definitions + New and the floors move down below the list.
  Find is how a long list is kept short.
- **Find narrows by name only,** to the names that hold what is typed.
  Enter leaves it narrowed and gives the keys back to the Map; Escape
  clears it. Changing tool clears it.
- **Move up and Move down wait while Find narrows the list,** since a
  definition would move past ones not shown.
- **A definition made in place goes to the top of the definitions,** in no
  folder, and is listed after those already in order. Its name starts as
  Ground 1 and so on, and its colour as the first no definition has.
- **Enter in a field of a new definition makes it.** Cancel puts the
  fields away; so does changing tool.
- **Unassigned stays in the Ground tool's list,** after the grounds in no
  folder. It has no menu, since it is not a definition.
- **The inspector says of what is in hand:** its name, what it does in a
  line, and its sprite with how its tiles are arranged, as "Sprite: Grass,
  at random, 3 tiles", or "No sprite yet: its flat colour".
- **A chip shows its sprite's first tile.**
- **A project no editor has opened,** which has no definitions of its own,
  has no + New and no menus; its list is the built-in ten.
- **In the Project window, one cell is said as "1 cell on 1 floor",** and
  the column that says what a definition does is wide enough for its
  words.

Found while building:

- **What was just made could be dropped from hand.** The answer to Make can
  reach a window before the project's list of what it holds does, and a
  tool whose definition is missing takes the first in its list. The Map
  now keeps what it has just made in hand until it arrives.
- **Asking the Project window to show a thing reached it only now and
  then.** The editor window's own connection names the project browser as
  its view, as the browser's tab does, and the orchestrator chose between
  the two by chance; the editor window's own showed nothing. Nothing had
  asked the browser to show a thing before. The orchestrator now asks the
  tab. Found by the real-window walk, which failed nine times in eleven;
  verified by `TestTheProjectBrowserIsAskedNotTheEditorWindow`.

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. The shared list | A grid of chips takes headings between its lines, and a chip can show a picture | Tests of where chips and headings fall, and that a grid with no headings is laid out as before | Built |
| 2. The order | An edit that sets the order definitions are listed in | The shared test that applying and undoing restores the same data | Built |
| 3. The list in the Map | Folders' names, sprites on chips, Find past nine, the number keys, and what is in hand when a definition goes | View tests of each | Built |
| 4. Made in place | + New ground… and its few fields, for each tool that paints with definitions | View tests that Make sends one definition and takes it in hand, and Cancel sends nothing | Built |
| 5. In hand | The inspector's part for what is in hand, Show in Project, the list's right-click menu with Move up and Move down, and Alt-click | View tests of each, and of the Project window selecting what it is asked to show | Built |
| 6. The words | The features entries and the vocabulary | Read against the code | Built |
| 7. Checks | `make check`, and the real-window suite | All pass | Built |

## Step results

Not in a pull request yet.

- **The shared list:** `List.gridRects`, `Row.Picture` and `drawFitted` in
  `editor/ui/widgets.go`. Verified by `TestAGridTakesHeadings` and, as
  before, `TestAGridLaysRowsOutAsChips`. No headless test reads a chip's
  picture back.
- **The order:** `definition.order.set` and `Moved` in
  `editor/plugins/definition/order.go`; `kinds.All` reads definitions in
  that order. Verified by `TestSettingTheOrderMeetsTheUndoContract` and
  `TestDefinitionsComeInTheirAuthorsOrder`.
- **The list in the Map:** `editor/views/mapview/kindlist.go`. Verified by
  `TestTheListGroupsDefinitionsByFolder`, `TestFindNarrowsALongList`,
  `TestADefinitionGoneGivesWayToTheFirst` and
  `TestTheListsPartsFollowOneAnother`.
- **Made in place:** `openForm` and `makeDefinition` in the same file.
  Verified by `TestADefinitionMadeInPlace` and
  `TestTheThirdToolAsksWhichToMake`.
- **In hand:** `layoutHand`, `drawHand`, `openChipMenu`, `moveDefinition`
  and `takeFrom` in the same file, and the Project window's `Changed` in
  `editor/views/browser/browser.go`. Verified by
  `TestMovingADefinitionInTheList`, `TestAltClickTakesWhatACellHolds` and
  `TestTheProjectWindowShowsWhatItIsAsked`.
- **The words:** the entry under Maps in
  [the editor features](../EDITOR_FEATURES.md), and In hand in
  [the vocabulary](../VOCABULARY.md).
- **Checks:** `make check` passes. In a real window,
  `TestDefinitionsInTheMap` makes Dry grass with + New ground…, paints a
  cell with it, moves it above Water and undoes that, takes it in hand
  again with Alt-click, and with Show in Project finds the Project window
  showing it, used by one cell. The whole real-window suite passes: all 93 tests on `0b0d9c3`, run from a frozen copy with an empty screenshot folder in under 20 minutes. Folders' headings, Find and a chip's sprite were
  not walked in a real window, only in the view's own tests; nor was the
  list in a window too short for it.

## Changed after its author tried it

- None yet.

## Not in this increment

- **Dragging a chip to reorder it,** or into a folder. Folders are set in
  the Project window.
- **Setting a definition's sprite from the Map.**
- **A wall's pieces,** which is [increment 73](0073-a-walls-four-pieces.md).
