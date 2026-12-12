# Increment 78: A floor's cells in layers

**Status:** Built

A cell of a floor holds a ground on each of a project's ground layers, what
stands on it, and a pickup, each apart from the others; and a project holds
one list of its layers. So water can lie over grass, a pickup in a doorway,
and nothing is worked out under a ground's edge: what shows there is what
its author painted on the layer below. Until now a cell held one ground and
one thing on top, and a map worked out the rest. This increment is the
floor, the files and both painters; the Map keeps the tools it had, which
paint on the first ground layer. The layers become the Map's tools in the
increment after. It builds on a ground's edge of
[increment 77](0077-a-grounds-edge.md), the ground behind a wall of
[increment 68](0068-the-ground-behind-a-wall.md) and definitions of
[increment 71](0071-definitions.md). It is held to the same strict checks
as [increment 1](0001-foundation.md).

## What it proves

1. **Its author says what lies under something,** by painting it on the
   layer below. Nothing is worked out under a ground's edge.
2. **A project made before opens as it was,** but for the two changes he
   chose: nothing under an edge, and the floor stopping at a door.
3. **A floor looks the same in the Map, in a Preview and in a game,** which
   all draw a cell's layers in the engine's one order.
4. **Walking goes by the ground on top:** water over grass blocks, and a
   bridge over water is walked on.
5. **Nothing recorded before has to be rewritten:** a floor of the format
   before reads as it is, and edits journalled before still replay.

## Decisions

Raised by its author on 2026-12-06, on his own pond: "Note the road move
over to the water. I want grass underneath - BUT if I put grass down then
it gets rid of the water. Have we accounted for this?" and "I wonder if it
is as simple as two layers of ground?". And of his door: "don't forget what
is happening to the door where the floor tile is bleeding into the outside
- this is incorrect too." He set the direction: "I would like to stop
inferring when possible and give control - except where we have inside and
outside like on walls".

He was shown five ways to lay layers out, and then a second pass. Of the
first: "I see more of a riff of 2 and 3.. A list top to bottom, but easily
accessible." and "I do want painting of the layers to still be easy." Of
the second he chose the first sample: "Yes, go with A".

Agreed by its author on 2026-12-06, before building:

- **One list of layers, top to bottom, holds everything:** things, walls
  and doors, and the grounds.
- **Layers are the project's,** the same on every floor of every zone. He
  asked: "are layers universal, or zone based or tile based? I would think
  universal right".
- **Pickups are on the layer of things,** with NPCs and anchors, so one can
  lie in a doorway or on stairs.
- **Nothing shows under an edge that has nothing painted below it.** Asked
  what a ground's edge shows where the layer below is empty, he chose
  "Nothing" over working it out as before. Water painted before this
  increment therefore shows the empty backdrop at its edge until something
  is painted under it.
- **Behind a wall the ground is still worked out, and a door follows the
  same rule,** so a room's floor stops at its door. This is the one place
  he kept: "except where we have inside and outside like on walls".
- **The Map's tools, the switch that subdues or hides the other layers, the
  place where layers are named and ordered, and the board of what cells
  hold** are the four increments after this one.

Chosen while building, for its author to check:

- **A project starts with four layers:** Things, Walls and doors, Ground 2
  and Ground 1, top first. An empty layer costs nothing, and his pond needs
  two.
- **The first ground layer keeps the ID `ground` and the layer of walls
  `top`,** the names floors and the journal of edits already used, and the
  layer of things is `things`. A layer's ID is permanent and its name is
  not, so renaming a layer or moving it touches no floor.
- **A floor's saved format is 7.** It keeps the rows `ground` and `top` as
  they were and adds two, written only when they hold something: `over`,
  the cells of every other ground layer, and `pickups`. A floor of format 6
  is read unchanged. An editor or a game built before this increment cannot
  read a floor saved by this one.
- **A project's layers are a record every project holds,** as its game
  settings are: one document with a fixed ID, called Layers, of a format of
  its own. A project without one gets the four when it opens, and a game
  reading such a project goes by the four.
- **The ground that counts is the highest a cell holds.** Walking, an NPC's
  path, a workflow's wait for a ground, and the small pictures of a floor
  go by it.
- **Grounds are drawn lowest first, and a layer draws only its own
  drawing.** A ground drawn as pieces no longer has its own flat colour
  laid under it, in either painter, so what is below shows wherever a piece
  is clear, in the middle as at the edge. Middle not yet drawn still shows
  the middle of Cross.
- **More of the same is counted within one layer,** so water on Ground 2
  has its edge against a cell with no water on Ground 2, whatever Ground 1
  holds there.
- **In the Map a sprite's white backing is laid once,** under the lowest
  ground a cell holds, so a higher ground's clear pixels show the ground
  below and not white.
- **A cell that holds no ground on any layer shows the dot** an unassigned
  cell has always shown.
- **A door is drawn by quarter, as a wall is,** and no longer counts as
  open ground to the walls beside it.
- **A pickup blocks from the layer of things** if its definition blocks, as
  it did where walls stand.
- **Pickups are moved when a project opens,** by a step of the plug-in for
  definitions, since a floor cannot tell a pickup from a wall without them.
  It runs after the project's first definitions are made, keeps no record
  of having run, and changes nothing where no pickup is left to move. A
  game reading a project the step has not run on does the same in memory,
  and writes nothing.
- **A floor names the layers its cells are on,** as it names the
  definitions they use, so the place for layers can say how many cells on
  how many floors a layer holds.
- **A floor holds at most fourteen ground layers,** sixteen layers less the
  two that are not grounds, and a layer's ID is at most 64 bytes. An edit
  that would pass either is refused whole.
- **Resize and its undo carry every layer.** What a smaller floor loses on
  any layer comes back when it is undone. The fill of new cells goes on the
  first ground layer.
- **Until the layers are the Map's tools,** the Ground tool paints on the
  first ground layer; the Doors, stairs and pickups tool puts a pickup on
  the layer of things and the rest where walls stand; Erase clears what
  stands on a cell and its pickup together; a right-click offers to remove
  either by name; and Alt-click on a cell with a pickup takes the pickup.
  The line under the pointer names a cell's pickup apart from what stands
  on it.
- **The small pictures of a floor** show a cell's pickup, else what stands
  on it, else the ground that counts.

Found while building:

- **The sample project holds no water,** so the plan's step of putting the
  sample's water on Ground 2 had nothing to do. The sample's pickups are
  made on the layer of things. The real-window walk gets water over grass
  by rewriting the saved floor between two runs; painting on Ground 2 in a
  window arrives with the Map's tools.
- **An edit journalled by an editor built before, and not yet saved, that
  put a pickup where walls stand** replays after the step that moves
  pickups, so that pickup is moved at the next open and not this one. Put
  right after a review of the build: see below.

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. The list of layers | In the engine's `tilefloor`: a project's layers, what each holds, the four a project starts with, and what makes a list allowed | Tests of the four, of every list refused and of the order of the grounds | Built |
| 2. A floor's cells | Format 7: a ground on each ground layer, what stands, and a pickup; the ground that counts; reading format 6 | Tests of the ground that counts, of saving, resizing and reading a floor saved before | Built |
| 3. Under an edge, behind a door | A ground's edge and the ground behind a wall asked of one layer; nothing worked out under an edge; a door by quarter | Tests of an edge with and without a layer below, and of a door | Built |
| 4. Walking | Walking by the ground on top, and a pickup that blocks | Tests of water over grass and a bridge over water | Built |
| 5. Pickups move | The step when a project opens, and the same in a game's memory | Tests that pickups move, that walls and doors stay, and that a second run changes nothing | Built |
| 6. Both painters | A game and the Map draw grounds lowest first, then what stands, then the pickup | A view test reads each layer on the Map; a real-window walk shows the Map and a launched game | Built |
| 7. The editor's edits | Painting names a layer by ID; Resize and its undo carry every layer; a floor names the layers it uses | Tests of each edit's undo over five layers, of what is refused and of the references | Built |
| 8. The Map's old tools | The tools as they were, on the first ground layer and the layer of things | View tests of a pickup painted, taken, erased and lying in a doorway | Built |
| 9. The words | The features entry and the vocabulary | Read against the code | Built |
| 10. Checks | `make check`, and the real-window walks it touches | All pass | Built |

## Step results

Not in a pull request yet.

- **The list of layers:** `engine/tilefloor/layers.go`: `Layers`, `Layer`,
  `Holds`, `StartingLayers`, `Grounds`, `Find`, `Validate` and
  `LayersFormat`, with `LayersID` for the record's fixed ID. Verified by
  `TestTheLayersAProjectStartsWith`, `TestAListOfLayersThatIsNotAllowed`
  and `TestALayerByName`.
- **A floor's cells:** `engine/tilefloor/floor.go`: `Ground`, `GroundOn`,
  `SetGroundOn`, `GroundLayerOf`, `Shown`, `Pickup`, `SetPickup`, `On`,
  `SetOn`, `UseLayers`, `GroundLayers`, `Rows`, `CellsOn` and
  `SettlePickups`. Verified by `TestTheGroundThatCounts`,
  `TestTheOrderOfAFloorsGroundLayers`, `TestLayersAreSavedAndResized`,
  `TestAFloorSavedBeforeLayers` and `TestPickupsMoveToTheirOwnLayer`.
- **Under an edge, behind a door:** `GroundJoins`, `GroundBehind` and
  `GroundParts` in `engine/tilefloor/edge.go` and `behind.go` take a layer;
  `GroundUnder` and `UnderParts` are gone. Verified by
  `TestAGroundHasItsEdgeOnItsOwnLayer`,
  `TestWhichNeighboursAreMoreOfAGround`,
  `TestAGroundRunsUpToAWallThatShowsIt` and `TestGroundBehindAWall`, whose
  door now shows the room's floor on its inner half and the grass outside
  on its outer half.
- **Walking:** `Standable` in `engine/play/play.go`. Verified by
  `TestTheGroundOnTopIsTheOneWalkedOn`.
- **Pickups move:** `settlePickups` in
  `editor/plugins/definition/pickups.go`, and the loader's `layers` in
  `engine/gameload/gameload.go` for a game. Verified by
  `TestPickupsMoveToTheLayerOfThings` and `TestLoadReadsTheProjectsLayers`.
- **Both painters:** `drawCell`, `drawGround` and `drawEdged` in
  `engine/player/screen.go`, and `drawGrounds`, `drawGroundOn`,
  `drawStanding` and `drawEdged` in `editor/views/mapview/draw.go`.
  Verified in the Map by `TestAGroundShowsItsEdge` and
  `TestWaterOverGrassHasItsEdge`. No headless test reads either painter's
  picture back; the real-window walk does, in its screenshots.
- **The editor's edits:** `Paint` and `Resize` in
  `editor/plugins/tilefloor/tilefloor.go`, the Layers record in its
  `layers.go`, and the references in its `placements.go`. Verified by
  `TestPaintMeetsUndoContract`, `TestResizeMeetsUndoContract`,
  `TestResizeRestoresWhatItRemoved`, `TestPaintIsAllOrNothing` and
  `TestAFloorRefersToTheDefinitionsItsCellsName`. A view reads the
  project's layers with `Layers` in `editor/views/kinds/kinds.go`, verified
  by `TestAViewReadsTheProjectsLayers`.
- **The Map's old tools:** `paint` and `paintValue` in
  `editor/views/mapview/mapview.go`, with its `hand.go`, `kindlist.go` and
  `cellmenu.go`. Verified by `TestAPickupIsPaintedOnTheLayerOfThings` and
  `TestAPickupInADoorway`.
- **The words:** the entry under Maps in
  [the editor features](../EDITOR_FEATURES.md), and Layer, Ground layer and
  The ground that counts in [the vocabulary](../VOCABULARY.md).
- **Checks:** `make check` passes. In a real window,
  `TestAGroundsEdgeInAWindow` paints its pond of nine cells as before and
  finds water on the first ground layer and nothing on Ground 2; then the
  saved floor is rewritten so the pond is water on Ground 2 over grass on
  Ground 1, the project is opened again, and the Map and a launched game
  both show the pond's blue with more green than before, the grass under
  its edge. `TestTheGroundBehindAWall` finds the door's cell showing the
  room's floor on its inner half and grass on its outer half. The fifteen
  other walks this touches pass: `TestSpriteShowsOnTheMap`,
  `TestDefinitionsInTheMap`, `TestADefinitionOfTheAuthorsOwn`,
  `TestMapPaintsDrawsAndUndoes`, `TestWallFamiliesForARoomAndARun`,
  `TestSelectThenInspect`, `TestPreviewWalksAndClimbs`,
  `TestLaunchPlaysTheSample`, `TestPlayFromHere`,
  `TestPlayerPlaysTheSampleFromItsFolder`, `TestAPortalLeadsToAnotherZone`,
  `TestAWallsFourPieces`, `TestHeadlessOpenCreatesAndSavesSample`,
  `TestViewsShareUndo` and `TestNPCPlacedWithBehaviour`. One run of
  `make check` while building failed `TestRecordingIsSentInParts`, a test
  of sending a recording that this increment does not touch, on its
  deadline; it passed three times alone and in the next whole run. This may
  be the failure increment 77 could not name. The whole real-window suite
  waited for its author's word, and was run on 2026-12-07 on `87e468f`,
  which holds increments 75 to 83: all 99 walks pass, with none skipped.

## Put right after a review of the build

Increments 78 to 81 were reviewed together on 2026-12-06, once the four
were built and before their author had tried them: the code was read
against these documents, and each fault found was confirmed before it was
put right. Three were this increment's. Where these differ from what is
said above, these hold.

- **An older journal is replayed as its editor meant it.** A project that
  an editor from before layers left without saving keeps its edits in the
  journal, and that editor kept a pickup where walls stand. Replayed as
  they were, after the step that had already moved the pickups away, a
  pickup rubbed out or a wall painted over one left the pickup lying
  there, and a pickup painted then stayed where walls stand until the
  next open. Now each entry of the journal says which editor wrote it:
  this build writes version 2. A paint of version 1 that puts something
  where walls stand clears the cell's pickup first, as it did then, and
  the step that moves pickups runs again once the older entries are
  replayed and before any newer one. So what claim 5 says of edits
  journalled before holds for a pickup too.
- **An editor from before this increment refuses a journal this one
  wrote,** as it cannot read a floor this one saved. The builds of
  increments 78 to 80 wrote version 1 for the few hours before this, and
  were handed to no one: a journal one of them left unsaved is read as
  from before layers, and would lose a pickup from a cell where a wall, a
  door or stairs was painted after it.
- **A project with no definitions has its pickups told by the built-in
  stand-ins,** in the step that moves them, as a game and the editor's
  views tell them. The step knew of no pickup in such a project, so the
  editor left its pickups where walls stand while a game moved them.
- **A list that may not take one more layer is handed back as it was,**
  with why. It had been handed back with the new layer in it.
- **In the code:** `journalVersion` in `editor/orchestrator/journal.go`;
  `settleOlder` and the upgrade in `replayOne` in `orchestrator.go`;
  `Upgrader` in `editor/model/model.go`; `Upgrade`, `journalledPaint` and
  `singled` in `editor/plugins/tilefloor/tilefloor.go`; `settlePickups` in
  `editor/plugins/definition/pickups.go`; `Added` in
  `engine/tilefloor/layeredits.go`.
- **Verified by** `TestAnOlderJournalIsReplayedAsItsEditorMeant`,
  `TestAPaintFromBeforeLayersTakesThePickup`,
  `TestPickupsMoveByTheBuiltInsWithNoDefinitions` and
  `TestAGroundLayerIsAddedAboveAnother`. The first three were each seen to
  fail with their fix taken out.
- **Found and left as it is:** a floor's file edited by hand may name more
  ground layers than a project may have, or a layer by an ID longer than
  64 bytes, and is still read; nothing breaks, and painting on one layer
  more of such a floor is refused. The line under the pointer says
  whether what shows in a cell can be walked on, so a pickup that can be,
  lying on water, reads as passable though the cell is not. And both
  painters ask which neighbours are more of the same for every ground on
  every frame, one drawn flat too, which makes no use of the answer.

## Put right after a review of those fixes

The fixes above were reviewed in their turn on 2026-12-06, again before
their author had tried them. Most of what that found is in
[increment 81](0081-layers-a-place-in-the-project-window.md). Two things
were this increment's.

- **The test of a list handed back as it was now reaches it.**
  `TestAGroundLayerIsAddedAboveAnother` filled a list to its sixteen
  layers, which was refused before the fix as after. It now also adds to
  a list that was not allowed before, one without the first ground
  layer, and was seen to fail with the fix taken out.
- **A paint marked as from before layers is carried out as one, whoever
  sends it.** The code said only the journal's upgrade marks a paint so.
  A window could mark one too: each cell it paints where walls stand
  would lose its pickup, which a window can clear anyway. The code's
  words now say what is so, and nothing else changed.

## Not in this increment

- The layers as the Map's tools, the switch that subdues or hides the other
  layers, the place where layers are named, ordered, added and deleted, and
  the board of what cells hold with Move to layer: the four increments that
  follow.
- Painting a ground by quarters; layers that differ by zone; a ground layer
  above the walls.
- Doors on half a tile with drawings of their own, and the width of a
  ground's edge: asked of its author and not answered.
