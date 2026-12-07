# Increment 81: Layers, a place in the Project window

**Status:** Built

The project's layers are named, ordered, added and deleted in one place:
Layers, in the Project window beside Settings. It lists them top first,
each with what it holds and how much is on it across every floor. The
layer selected is named in the inspector, moved among the grounds, and
deleted once nothing is on it. Edit layers… under the Map's list opens the
place with the layer in hand selected. It builds on the layers of
[increment 78](0078-a-floors-cells-in-layers.md), the Map's list of
[increment 79](0079-the-layers-are-the-maps-tools.md) and its switch of
[increment 80](0080-other-layers-full-subdued-or-hidden.md). It is held to
the same strict checks as [increment 1](0001-foundation.md).

## What it proves

1. **Its author can call a layer what it is for,** as "Water", and every
   floor and every Map follows.
2. **A project can have as many ground layers as its floors need,** in the
   order its author puts them.
3. **No layer a floor holds something on is ever taken out,** by Delete,
   by Undo or by Redo.
4. **One list serves every floor.** A change is made once and is on all of
   them.

## Decisions

Asked by its author on 2026-12-06: "for A, where do we define where the
Layers", and then: "okay, but are layers universal, or zone based or tile
based? I would think universal right>".

Agreed by its author on 2026-12-06, before building:

- **Layers is a place in the Project window, beside Settings.**
- **Its list shows the layers top first,** each with what it holds and how
  much is on it, as "12 cells on 1 floor".
- **The inspector for the layer selected has its name, which waits for
  Save; Move up and Move down, which act at once; and Delete.**
- **+ Ground layer adds one above the layer selected.**
- **Every change sets the whole list as one edit,** undone by the list
  before.
- **Edit layers… in the Map opens this place.**
- **Only ground layers are added, moved and deleted.** Things and Walls
  and doors keep their places above the grounds. Any layer can be renamed.
  One ground layer must remain.
- **Delete is always offered and says why when it is refused,** as a
  definition's is. A layer a floor holds something on is not deleted.
- **"Show where" is not built.**

Chosen while building, for its author to check:

- **Layers is a place of its own,** under Settings in the places column,
  not a part of Settings.
- **A row says what the layer holds and how much:** "Holds grounds · 885
  cells on 2 floors", "Holds grounds · nothing on it yet". Things counts
  its pickups alone, "2 pickups on 1 floor", since NPCs and anchors are
  not kept by layer.
- **The counts are asked of the project** when the place is shown, after
  each change to the list, and about once a second while it shows, so
  cells painted in a Map beside it are counted without a click.
- **+ Ground layer is in the inspector,** under the layer selected, and
  under the place's own words when no layer is. With a ground layer
  selected the new one goes above it; with Things, Walls and doors or
  nothing selected it goes above the highest ground.
- **The layer added is called "Ground" and the next number,** as "Ground
  3", and is selected so it can be named at once. It says: "Added Ground 3
  above Ground 2, on every floor".
- **Move up and Move down are pale at the ends of the grounds,** and are
  not offered for Things or Walls and doors, whose inspector says "It
  keeps its place above the grounds." A move says: "Water is now below
  Ground 2, on every floor".
- **A name is saved with Save, Cmd+S or Enter,** and says "Renamed to
  “Water”, on every floor". A name another layer has is refused, whatever
  its capitals: "Another layer is already called “Water”". An empty one:
  "A layer needs a name".
- **Delete says why it does nothing:** "Every project has Things, so it
  cannot be deleted"; "Ground 1 is the first ground layer, which every
  project keeps. It can be renamed and moved"; "Water has 3 cells on 1
  floor. Clear them in a map before deleting it". The project is asked at
  the press, so the count is true then. A layer with nothing on it goes
  at once: "Deleted the layer Ground 3. Undo brings it back".
- **A layer's row has no right-click menu,** and neither has the empty
  part of the list. Everything is in the inspector.
- **Edit layers… is a quiet button under the Map's list of layers.** It
  brings the Project window forward on Layers with the layer in hand
  selected, and the Map says "Showing Water among the layers in the
  Project window". The Project window says "The project's layers. A
  change here is on every floor".
- **The Map's inspector says where layers are set,** under what the layer
  in hand holds: "The same layers are on every floor. Their names and
  order are set in the Project window."
- **History says each change in its own words:** "Added the layer Ground
  3", "Renamed the layer Ground 3 to Water", "Moved the layer Water down",
  "Deleted the layer Ground 3".
- **A Map that is open follows the list as it changes:** its rows, their
  order and their names. The layer in hand stays in hand by its ID, and if
  it is deleted the first ground layer is taken.

Found while building:

- **The first ground layer is never deleted,** whatever else is. Increment
  78 keeps its ID for floors and edits recorded before layers, and a list
  without it is refused. The plan said only that one ground layer must
  remain. It can be renamed and moved, and need not be the lowest.
- **A layer's ID is not its name.** A layer added takes the first free
  "ground-" and a number, and keeps it when renamed, so a floor's cells
  follow it.
- **An undo is refused as a delete is.** Adding a layer, painting on it
  and then undoing the add in the Project window would take the layer from
  under its cells. The project refuses the undo, and a redo of a delete,
  naming the floors: "still in use: used by Ground floor". This check
  comes before the list's own, so a list that is wrong in two ways names
  the floors first.
- **A floor says which layers it holds cells on,** as increment 78 built,
  so the counts and the refusals need no new record.

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. The list's changes | In the engine, a list with a ground layer added, renamed, moved or taken out | Tests of each, and of each refusal | Built |
| 2. The edit | One edit that sets the whole list, undone by the list before, refused while a floor uses a layer it leaves out | Tests of the edit, its undo and redo, and of a delete and an undo refused | Built |
| 3. The place | Layers beside Settings, its rows and their counts | A view test of the place, its rows and what they say | Built |
| 4. The inspector | The name, Move up and Move down, + Ground layer, Delete | View tests of each, of the name waiting for Save, and of each refusal | Built |
| 5. Edit layers… | The Map's button, the place opened on the layer in hand, and the Map following the list | View tests in the Map and in the Project window | Built |
| 6. The words | The features entry and the vocabulary | Read against the code | Built |
| 7. Checks | `make check`, and the real-window walks it touches | All pass | Built |

## Step results

Not in a pull request yet.

- **The list's changes:** `engine/tilefloor/layeredits.go`: `NewGround`,
  `Added`, `Renamed`, `Moved` and `Without`, each returning a new list.
  Verified by `TestAGroundLayerIsAddedAboveAnother`, `TestALayerIsRenamed`,
  `TestAGroundLayerIsMovedAmongTheGrounds` and
  `TestAGroundLayerIsTakenOut`.
- **The edit:** `SetLayers` in `editor/plugins/tilefloor/layers.go`, the
  edit `floor-layer.set`, with `Removes` naming the layers a new list
  leaves out; its sentence in `editor/orchestrator/sentences.go`. Verified
  by `TestTheListOfLayersIsSetWhole` and
  `TestUndoNeverTakesOutALayerInUse`.
- **The place:** `editor/views/browser/layers.go`: `layerRows`,
  `layerDetail`, `usedWords`, `countLayerUses` and `syncLayers`; the row
  in `placeRows` in `places.go` and its rows in `contentRows` in
  `content.go`. Verified by `TestTheLayersPlace`.
- **The inspector:** `layoutLayers`, `updateLayers`, `drawLayers`,
  `setLayers`, `addLayer`, `moveLayer`, `renameLayer` and `deleteLayer` in
  `layers.go`; `syncName`, `commitName`, `layoutRow` and `drawRow` in
  `inspector.go`; `deleteSelected` in `browser.go`. Verified by
  `TestALayersNameWaitsForSave`, `TestAGroundLayerIsMovedAndAdded` and
  `TestALayerIsDeletedOnceNothingIsOnIt`.
- **Edit layers…:** `showLayers`, `layoutLayers` and `layerLinesOf` in
  `editor/views/mapview/layers.go`; `showLayer` in the Project window's
  `layers.go`, reached from `Changed` in `browser.go`. Verified by
  `TestEditLayersOpensTheProjectWindow`,
  `TestTheMapFollowsTheProjectsLayers` and
  `TestTheMapAsksForTheLayersPlace`.
- **The words:** the entry under Maps in
  [the editor features](../EDITOR_FEATURES.md), and Layers (the place) in
  [the vocabulary](../VOCABULARY.md), with Layer and Ground layer
  brought up to date.
- **Checks:** `make check` passes. In a real window,
  `TestTheLayersPlaceInAWindow` opens the sample project on Layers, adds a
  ground layer above Ground 2, names it Water and moves it down. The Map
  beside it lists the layers in the new order; Water is taken in hand
  there and three cells are painted on it. The Project window then says
  "Holds grounds · 3 cells on 1 floor" of it, Delete leaves the list as it
  was, and Move up puts it back above Ground 2. Edit layers… in the Map
  brings the place forward. The saved list holds the five layers in that
  order, and the floor's cells are on the new layer's ID. The whole
  real-window suite has not been run: it waits for its author's word.

## Not in this increment

- "Show where": going from a layer to the floors that hold something on
  it.
- Moving what a layer holds to another layer, so it can be deleted
  without clearing by hand: the board of what cells hold, in the next
  increment.
- Adding, moving or deleting a layer that is not a ground layer, and a
  ground layer above the walls.
- Layers that differ by zone or by floor.
- Dragging a row to order it.
