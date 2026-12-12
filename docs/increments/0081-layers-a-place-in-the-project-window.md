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
3. **A layer and what is on it never part.** No layer a floor holds
   something on is taken out, by Delete layer, by Undo or by Redo; and
   nothing is put on a layer that is gone. The second half was put right
   after a review of the build: see below.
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
  Save; Move up and Move down, which act at once; and Delete layer.**
- **+ Ground layer adds one above the layer selected.**
- **Every change sets the whole list as one edit,** undone by the list
  before.
- **Edit layers… in the Map opens this place.**
- **Only ground layers are added, moved and deleted.** Things and Walls
  and doors keep their places above the grounds. Any layer can be renamed.
  One ground layer must remain.
- **Delete layer is always offered and says why when it is refused,** as
  a definition's Delete is. A layer a floor holds something on is not
  deleted.
- **"Show where" is not built.**

Chosen while building, for its author to check:

- **Layers is a place of its own,** under Settings in the places column,
  not a part of Settings.
- **A row says what the layer holds and how much:** "Holds grounds · 885
  cells on 2 floors", "Holds grounds · nothing on it yet". Things counts
  its pickups alone, "2 pickups on 1 floor", since NPCs and anchors are
  not kept by layer. The Map's line for the layer in hand counts a
  floor's pickups, NPCs and anchors together
  ([increment 79](0079-the-layers-are-the-maps-tools.md)), so the two
  give different numbers for Things; it is for its author to say whether
  they should agree.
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
- **Delete layer says why it does nothing:** "Every project has Things,
  so it cannot be deleted"; "Ground 1 is the first ground layer, which every
  project keeps. It can be renamed and moved"; "Water has 3 cells on 1
  floor. Clear them in a map before deleting it". The project is asked at
  the press, so the count is true then. A layer with nothing on it goes
  at once: "Deleted the layer Ground 3. Undo brings it back". (Changed in
  [increment 82](0082-what-the-cells-hold.md): the refusal ends "In a
  map, clear them or move them to another layer before deleting it",
  since a Map's cards now do both.)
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
| 4. The inspector | The name, Move up and Move down, + Ground layer, Delete layer | View tests of each, of the name waiting for Save, and of each refusal | Built |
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
  "Holds grounds · 3 cells on 1 floor" of it, Delete layer leaves the list
  as it was, and Move up puts it back above Ground 2. Edit layers… in the Map
  brings the place forward. The saved list holds the five layers in that
  order, and the floor's cells are on the new layer's ID. The whole
  real-window suite waited for its author's word, and was run on 2026-12-07
  on `87e468f`, which holds increments 75 to 83: all 99 walks pass, with
  none skipped.

## Put right after a review of the build

Increments 78 to 81 were reviewed together on 2026-12-06, once the four
were built and before their author had tried them: see
[increment 78](0078-a-floors-cells-in-layers.md). Seven faults were this
increment's, and the button this document called Delete is Delete layer.
Where these differ from what is said above, these hold.

- **Nothing is put on a layer that is gone.** A layer was kept while a
  floor held something on it, but nothing kept cells from coming back
  once it was deleted: paint on Ground 3, undo the stroke, delete Ground
  3, and Redo put the floor's cells on a layer the project no longer
  listed. So could the undo of a stroke that rubbed its cells out, the
  undo of a resize that had cut them off, and a stroke that another
  window's delete overtook. Each is now refused, and the step stays where
  it was, to be tried again once the layer is back: "no longer there: the
  layer ground-3 of Layers". A cell that is cleared needs no layer, so
  what a layer still holds can always be rubbed out.
- **The same holds for a layer no list has.** A floor's file edited by
  hand may hold cells on a layer the project does not list. Its cells are
  drawn, and are cleared as any are, but the undo of clearing them is
  refused, since it would put them back on a layer that is not there.
- **A change names the list it was made from.** Two windows, or two quick
  presses in one, each sent the whole list as they last saw it, and the
  second wrote over the first. A change made from a list that is no
  longer the project's is now refused, and its window says: "The layers
  changed meanwhile, so nothing was done. Try again". An undo names no
  list: one that another window has written over was refused already.
- **A name that is refused says why in its own words.** Any refusal but
  an empty name was said as "Another layer is already called …". One too
  long now says: "That name is too long for a layer. Shorten it and save
  again", and anything else: "That name cannot be used:" and why.
- **A delete that answers late leaves the selection where it is.** The
  project is asked what the layer holds before it is deleted, and both
  answers come after the press. The selection is moved to Layers only if
  it is still on the layer deleted, a second press on a layer already
  gone says nothing, and a name typed for that layer goes with it. A name
  saved for a layer that another window deleted meanwhile is refused:
  "That layer was deleted, so its name was not saved".
- **The small pictures of a floor follow the order of the grounds.** A
  zone's card in the Project window and its look in the zone picker show
  the ground that counts in each cell, and were drawn again only when the
  floor changed. Moving a ground layer above another left them as they
  were. They are now drawn again when that order changes too.
- **A Map keeps the list it had while it cannot read the project's.** For
  the moment a window reads its documents again the Map took the four
  layers every project starts with, and a layer in hand that was none of
  them was dropped for Ground 1 and did not come back.
- **A stroke ends when its layer is deleted.** A drag begun on a layer
  that another window then deleted carried on, on the first ground layer
  and with that layer's paint.
- **What a Map remembers of a layer goes with it,** its shut eye and its
  paint: see [increment 80](0080-other-layers-full-subdued-or-hidden.md).
- **In the code:** `Needer` and `Holder` in `editor/model/model.go`;
  `checkNeeds`, `refuses` and `refusedStep` in
  `editor/orchestrator/required.go`; `Needs` of `Paint` and of `Resize`
  in `editor/plugins/tilefloor/tilefloor.go`, and `Holds`, `Was` and
  `ErrLayersChanged` in its `layers.go`; `setLayers`, `whyNotNamed` and
  `deleteLayer` in `editor/views/browser/layers.go`, `commitName` in its
  `inspector.go` and `floorMap` in its `cards.go`; `Grounds` of a `Zone`
  in `editor/views/zonepicker/zones.go` and `look.go`; `LayersHeld` in
  `editor/views/kinds/kinds.go`; `useLayers` and `keepLayer` in
  `editor/views/mapview/layers.go`.
- **Verified by** `TestNothingIsPutOnALayerThatIsGone`,
  `TestAResizeUndoneNeverRestoresALayerThatIsGone`,
  `TestRedoNeverTakesOutALayerInUse`, which the build had left untested,
  `TestLayersChangedFromAStaleListAreRefused`,
  `TestPaintAndResizeNameTheLayersTheyNeed`,
  `TestTheListOfLayersSaysWhatItHolds`,
  `TestLayersSetFromAStaleListAreRefused`,
  `TestALayersChangeNamesTheListItWasMadeFrom`,
  `TestALayersNameIsRefusedInItsOwnWords`,
  `TestADeleteThatAnswersLateLeavesTheSelection`,
  `TestANameTypedForADeletedLayerGoesWithIt`,
  `TestAFloorsSmallMapFollowsTheLayersOrder`,
  `TestTheLookFollowsTheLayersOrder`,
  `TestWhatTheMapKeepsOfALayerGoesWithIt` and
  `TestAStrokeEndsWhenItsLayerIsDeleted`. Each test of a fault was seen
  to fail with its fix taken out.
- **Found and left as it is:** a folder's Delete also sets the selection
  when its answer comes, whatever was selected since, and leaves a name
  typed for the folder. The small pictures of a floor are not drawn again
  when a definition's colour changes, only when the floor or the order of
  the grounds does. And Edit layers… arriving while a name is half typed
  in the Project window asks about the name as Show in Project does, and
  if that is cancelled the middle shows Layers beside the inspector of
  what was selected. The first two were so before layers, and the third
  is as Show in Project has been.

## Put right after a review of those fixes

The fixes above were reviewed in their turn on 2026-12-06, again before
their author had tried them. Where these differ from what is said above,
these hold, and the sentences quoted above are as they are now.

- **A floor does not come back on a layer that is gone.** Delete a floor
  that holds water on Ground 3, then Ground 3, which nothing is on any
  more, and the undo of the floor's deletion brought its cells back on a
  layer the project no longer listed. That undo is now refused as the
  others are, "no longer there: the layer ground-3 of Layers", brings
  nothing back, and goes through once the layer is back.
- **The words of a refused change blame no one.** They said the layers
  "were changed in another window", which was untrue of a second quick
  press in the same window, made before the first had come back. They say
  what is so of both.
- **A second press on Delete layer before the project answers the first
  does nothing,** since the first is still being carried out. It had been
  sent as a delete of its own, made from the list as it was, and was
  refused in the words above just after the layer was deleted.
- **A list that cannot be read is not taken for a delete.** For the
  moment a window reads its documents again it holds no list of layers.
  A name saved then was dropped with "That layer was deleted", and a
  delete answered then did nothing and said nothing. A name is now kept,
  with "The project's layers cannot be read just now, so the name was not
  saved. Try again", and a delete says the same of the layer.
- **The small pictures of a floor are kept through that moment,** as a
  Map keeps its list. They were drawn again by the four layers every
  project starts with, and once more when the list came back.
- **In the code:** `Dependent` in `editor/model/model.go`; `checkMade`
  and `refuseGone` in `editor/orchestrator/required.go`; `Needs` of a
  floor's document in `editor/plugins/tilefloor/placements.go`;
  `layersChanged`, `layersUnread`, `commitLayerName` and `deleteLayer` in
  `editor/views/browser/layers.go`, and `floorMap` in its `cards.go`;
  `gatherFloor` in `editor/views/zonepicker/zones.go` and `ground` in its
  `look.go`.
- **Verified by** `TestAFloorIsNotBroughtBackOntoALayerThatIsGone`;
  `TestCellsOnALayerTheProjectNeverListedAreClearedForGood`, for the
  layer no list has, which had no test; a move that is now really sent in
  `TestALayersChangeNamesTheListItWasMadeFrom`;
  `TestADeleteThatAnswersLateLeavesTheSelection`;
  `TestADeleteAnsweredUnderTheUnsavedQuestion`, for a name typed and not
  saved when the delete answers;
  `TestALayersListThatCannotBeReadIsNotTakenForADelete`; and the two
  tests of the small pictures, which now take the list away and bring it
  back. Each test of a fault was seen to fail with its fix taken out.
- **Found and left as it is, for its author to say:** an undo that is
  refused stays the newest step of its window, so the undos made before
  it cannot be reached until it goes through. That was so of every
  refused undo before layers. Where another window deleted the layer,
  undoing that delete frees it. Where the layer was never in the
  project's list, as in a floor's file changed by hand, nothing does:
  cells cleared from such a layer stay cleared, a floor with such cells
  that is deleted stays deleted, and the undos before either stay out of
  reach. The other choice is to let those through and leave the cells on
  a layer no list has.
- **Found and left as it is:** a step of several actions is checked,
  before it is undone or redone, against the documents as they stand and
  not as the actions before it in the step would leave them. No step the
  editor makes holds a change to the layers together with a paint, so
  nothing is refused wrongly by it; a remove that is still in use has
  been checked the same way since before layers.

## Not in this increment

- "Show where": going from a layer to the floors that hold something on
  it.
- Moving what a layer holds to another layer, so it can be deleted
  without clearing by hand: the board of what cells hold, in
  [increment 82](0082-what-the-cells-hold.md).
- Adding, moving or deleting a layer that is not a ground layer, and a
  ground layer above the walls.
- Layers that differ by zone or by floor.
- Dragging a row to order it.
