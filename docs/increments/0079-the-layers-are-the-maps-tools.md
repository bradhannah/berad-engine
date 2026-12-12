# Increment 79: The layers are the Map's tools

**Status:** Built

The Map's left panel lists the project's layers, top first, and the layer
in hand is the brush: a drag paints on that layer with the paint it last
had, and Erase rubs out that layer alone. So water is painted on Ground 2
and grass under it on Ground 1, each without touching the other. The
Ground, Walls, Doors, Anchors and NPC tools are gone, with their keys;
Select, Erase and Resize floor stay. It is the first sample of the second
pass on layers, which its author chose. It builds on the layers of
[increment 78](0078-a-floors-cells-in-layers.md), the list of definitions
of [increment 72](0072-definitions-in-the-map.md) and the calmer panel of
[increment 66](0066-a-calmer-editor.md). It is held to the same strict
checks as [increment 1](0001-foundation.md).

## What it proves

1. **Its author says which layer he paints on,** by taking it in hand, and
   the panel always shows which that is.
2. **Painting stays as easy as it was:** one click or one key takes a layer
   with the paint it last had, and a drag paints.
3. **Nothing on another layer is changed** by painting or by Erase.
4. **Everything the old tools did is still reached:** walls, doors and
   stairs on Walls and doors; pickups, anchors and NPCs on Things.

## Decisions

Asked for by its author on 2026-12-06. Shown five ways to lay layers out,
he said: "I see more of a riff of 2 and 3.. A list top to bottom, but
easily accessible." and "I do want painting of the layers to still be
easy." Shown a second pass, he chose its first sample: "Yes, go with A".

Agreed by its author on 2026-12-06, before building:

- **The layers are listed in the Map's left panel, top first,** under the
  heading LAYERS (TOP FIRST), each row with the layer's name and the paint
  it last had.
- **A layer in hand is the brush,** and each layer remembers its own paint.
- **Select, Erase and Resize floor stay as tools.** The Ground, Walls,
  Doors, Anchors and NPC tools go, with their keys G, W, O, A and N.
- **Under the layers the panel lists what the layer in hand is painted
  with,** under PAINTING ON GROUND 2 WITH, with Find, the keys 1 to 9 and
  + New… as before.
- **A ground layer offers the grounds; Walls and doors offers walls, doors
  and stairs; Things offers pickups, NPCs and the anchor.**
- **Erase rubs out the layer in hand only.**
- **[ and ] step the layer in hand.**
- **The status bar, the lines under the pointer and Alt-click speak of
  layers.** Alt-click takes what a cell holds on its top layer that holds
  something, with that layer.
- **Edit layers… waits** for the place it opens, two increments on.

Chosen while building, for its author to check:

- **The three tools are under one heading, TOOLS,** in place of the
  headings that grouped the old tools by job.
- **A zone opens with Ground 1 in hand, painting Grass.** A layer not yet
  painted on starts with the first of its list, and Things with its first
  pickup, or the anchor where a project has no pickups.
- **The layer in hand is filled blue while it is the brush, and washed
  with a thin ring while a tool is in hand,** since Erase rubs out that
  layer and painting comes back to it. A click on a layer's row always
  goes back to painting on it.
- **[ steps to the layer below and ] to the layer above,** and both stop at
  the ends of the list. Either puts the Map into painting on the layer
  stepped to, whatever tool was in hand, and the status bar says it:
  "Painting on Ground 2 with Water".
- **The paints' heading runs over two lines where the panel is too narrow
  for it:** PAINTING ON, then the layer's name and WITH. In a panel as
  wide as it starts no layer's heading fits on one line; dragged wider, it
  is one line, as the sample drew it.
- **Things lists its pickups, then the anchor under the heading Anchors,
  then the project's NPCs under where each lives,** all as chips. The keys
  1 to 9 run through the pickups, the anchor and the NPCs that can be
  placed here; an NPC that lives in another zone shows that zone and has
  no key. With the anchor in hand a click adds an anchor, and with an NPC
  in hand a click places it, as their tools did.
- **Walls and doors lists walls, doors and stairs together,** and + New
  there asks which of the three to make. A ground layer's list still ends
  with Unassigned.
- **Erase lists no paints.** Its help line names the layer it will rub
  out. With Things in hand it rubs out pickups only; an NPC or an anchor
  is removed by selecting it, as before.
- **Alt-click takes a definition only:** a cell's pickup, else what stands
  on it, else its highest ground. It does not take an NPC or an anchor.
  It says what it took and for which layer: "Took Water from 8, 0 in hand,
  to paint on Ground 2".
- **A stroke's sentence names the layer of a ground,** as "Painted 3 cells
  of Water on Ground 2 of Ground floor", and of anything cleared, as
  "Cleared 1 cell of Ground 1 on Ground floor". A wall, a door, stairs or
  a pickup painted says its floor alone, as before.
- **The status bar says the floor, the layer and its paint,** as "Ground
  floor · Ground 2 · Water"; with Erase, "Ground floor · Erase · Ground
  2"; with Select or Resize floor, the tool alone.
- **The line under the pointer says what the cell holds on each layer, top
  first,** as "Ground 2: Water" and "Ground 1: Grass", and "nothing" where
  a layer holds nothing. Things names the cell's pickup, the NPC placed
  there and its anchor.
- **While a layer is the brush the inspector shows LAYER IN HAND,** with
  the layer's name, what it holds and, on a line of its own, how many
  cells of this floor are on it; and under it PAINT IN HAND, as before.
  For Things that line counts the floor's pickups, NPCs and anchors
  together and names none of them, as "4 on this floor". With a tool in
  hand the inspector shows the tool in its place, and Erase's help line
  and the status bar name the layer it rubs out. The sample drew the two
  as one line, which is wider than the inspector for Things and for Walls
  and doors. The line that says where layers are named and ordered waits
  for that place.
- **The folded panel's rail** shows the three tools and the two keys that
  step the layer.
- **The right-click menu's Place NPC here** places the NPC last chosen on
  Things.
- **The layer in hand and each layer's paint are not kept between
  sessions,** as Show floor below is not.

Found while building:

- **The sample's heading does not fit the panel.** PAINTING ON GROUND 1
  WITH is 179 points wide in the heading's letters, and the panel has 162
  for it at the width it starts with; PAINTING ON WALLS AND DOORS WITH is
  230. Hence the two lines.
- **A ground made in the Project window is named Ground 1 until its author
  names it,** the name the first ground layer starts with, so its stroke
  reads "Painted 1 cell of Ground 1 on Ground 1 of Ground floor". Neither
  name is changed here; it is for its author to say whether one should be.
- **Grass painted on Ground 1 under water that covers it changes nothing
  that can be seen,** and the sentence does not say so, as it does of
  ground painted under a wall. The switch that subdues or hides the other
  layers, in the next increment, is how it is seen.
- **The real-window walk of a ground's edge now paints its pond on Ground
  2 and the grass under it in the Map,** in place of rewriting the saved
  floor between its two runs, as increment 78 had to.

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. The list of layers | The rows under the tools, the layer in hand as the brush, and each layer's own paint | A view test of the rows, of taking a layer in hand and of the paint each keeps | Built |
| 2. What a layer offers | The grounds; walls, doors and stairs; pickups, the anchor and NPCs; Find, the number keys and + New for each | View tests of each list as chips, of + New on Walls and doors, and of placing an NPC and adding an anchor from Things | Built |
| 3. Painting and Erase | A stroke on the layer in hand alone, and Erase on it alone, each one step of undo | View tests of a stroke and of Erase on Ground 2, and of Erase with a pickup in a doorway | Built |
| 4. The keys | [ and ], the rail's two keys, the key sheet; G, W, O, A and N gone | View tests of the steps and their ends, of the rail and of the key sheet | Built |
| 5. What the Map says | The status bar, the sentences, the lines under the pointer, the inspector and Alt-click | View tests of each | Built |
| 6. The words | The features entry and the vocabulary | Read against the code | Built |
| 7. Checks | `make check`, and the real-window walks it touches | All pass | Built |

## Step results

Not in a pull request yet.

- **The list of layers:** `editor/views/mapview/layers.go`: `layoutLayers`,
  `updateLayers`, `drawLayers`, `takeLayer` and `keepLayer`, with the
  state's `layer` and `paints`. `DrawSwatch` in `editor/ui/widgets.go`
  draws a row's paint as a chip draws its own. Verified by
  `TestTheLayersAreTheMapsTools`.
- **What a layer offers:** `kindsOn`, `listedKinds`, `thingRows` and
  `brush` in `layers.go`, and `offeredOn`, `keepPaint`, `kindRows` and
  `newNoun` in `kindlist.go`. Verified by
  `TestWhatALayerIsPaintedWithIsChips`,
  `TestTheListGroupsDefinitionsByFolder`,
  `TestWallsAndDoorsAsksWhichToMake`, `TestPlacingAnNPC` and
  `TestTheAddToolsOnlyAdd`.
- **Painting and Erase:** `updateBrush`, `paintValue`, `paint` and
  `paintSentence` in `mapview.go`. Verified by
  `TestAStrokeGoesOnTheLayerInHand`,
  `TestAPickupIsPaintedOnTheLayerOfThings` and `TestAPickupInADoorway`.
- **The keys:** `stepLayer` in `layers.go`, `toolAndTileKeys` and `tools`
  in `mapview.go`, `keyRows` in `draw.go` and the rail in `fold.go`.
  Verified by `TestBracketsStepThroughTheLayers`, `TestKeySheet` and
  `TestTheMapsPanelFoldsToARail`.
- **What the Map says:** `handParts` in `hand.go`; `heldLines`, `takeTop`,
  `layerLines`, `paintingHeading` and `toolHelp` in `layers.go`. Verified
  by `TestTheStatusBarNamesWhatIsInHand`,
  `TestGroundPaintedUnderAWallIsSaid`, `TestAltClickTakesWhatACellHolds`
  and `TestTheLinesUnderThePointerNameEachLayer`.
- **The words:** the entry under Maps in
  [the editor features](../EDITOR_FEATURES.md), and Layer in hand and
  Paint in [the vocabulary](../VOCABULARY.md).
- **Checks:** `make check` passes. In a real window,
  `TestAGroundsEdgeInAWindow` opens the project with its pond on Ground 1,
  takes Ground 2 in hand with ], paints the pond's water there, goes back
  with [ and paints grass under it; Erase with Ground 1 in hand rubs out
  the grass of one cell and leaves its water, undo puts it back, and
  Alt-click on the cell takes Water with Ground 2. The Map and a launched
  game both show the pond's blue with more green than before, the grass
  under its edge, and the saved floor holds water on Ground 2 over grass
  on Ground 1 in all nine cells. `TestTheCalmerEditor` photographs the
  panel with Select, Ground 1, Walls and doors and Things in hand, and
  with Erase. `TestMapPaintsDrawsAndUndoes` draws walls of a family with
  Walls and doors in hand, and `TestQuitAsksThenClosesEveryTab` and
  `TestTheCustomerTakesTheStairs` add an anchor from Things. The twelve
  other walks this touches pass: `TestTheGroundBehindAWall`,
  `TestDefinitionsInTheMap`, `TestADefinitionOfTheAuthorsOwn`,
  `TestUndoSaysWhatItTookBack`, `TestNPCPlacedWithBehaviour`,
  `TestNPCFollowsItsWorkflow`, `TestSoundsInWorkflows`,
  `TestShopkeeperServesACustomer`, `TestWallFamiliesForARoomAndARun`,
  `TestSelectThenInspect`, `TestSpriteShowsOnTheMap` and
  `TestAWallsFourPieces`. One run of `make check` while building failed
  `TestFSwitchesAToolsChoice` and `TestAddFromARowsMenu`, in the Pixel
  editor and the World state, which this increment does not touch: each
  found the status bar back at Ready where it expected a message, while
  the machine was busy with other work. Both passed alone and in the three
  whole runs after. The whole real-window suite waited for its author's
  word, and was run on 2026-12-07 on `87e468f`, which holds increments 75
  to 83: all 99 walks pass, with none skipped.

## Put right after a review of the build

Increments 78 to 81 were reviewed together on 2026-12-06, once the four
were built and before their author had tried them: see
[increment 78](0078-a-floors-cells-in-layers.md). Three faults were this
increment's, and what is said above of LAYER IN HAND was loose and is
said exactly now. Where these differ from what is said above, these
hold.

- **A pickup or an NPC that is deleted leaves the hand.** Things kept one
  as its paint after it was deleted in the Project window and took it for
  an NPC, so every click was refused with "has not loaded yet". An NPC is
  now told by the project's own list of them, and a paint that is neither
  on that list nor a definition gives way to the first of the layer's
  list, as a layer not yet painted on starts.
- **Ground rubbed out under a wall is not said to be hidden.** A stroke
  that cleared a ground from cells with walls on them ended "hidden under
  a wall", which is said of a ground painted there. What is rubbed out is
  gone, and its sentence says that alone.
- **A press on a layer that has no paint yet is refused.** In the moment
  before a project's definitions come, Ground 2 and Things have no paint,
  and a press there would have rubbed the cell out, which is Erase's
  work. It says: "Ground 2 has nothing to paint with yet. Choose a paint
  on the left, or make one with + New…". No ground at all, the last of a
  ground layer's list, is still a paint.
- **In the code:** `isNPC` in `editor/views/mapview/layers.go`, which
  reads the project's list as `refreshNPCs` keeps it; `paint` and
  `updateBrush` in `mapview.go`; `pressesUnpainted` in `others.go`.
- **Verified by** `TestAThingThatIsDeletedLeavesTheHand`,
  `TestGroundRubbedOutUnderAWallIsNotSaidToBeHidden` and
  `TestAPressWithNoPaintIsRefused`, each seen to fail with its fix taken
  out.
- **Found and left as it is:** Erase with Things in hand says "Cleared 1
  cell of Things" though it rubs out pickups alone, as chosen above. And
  the Map's count for Things and the Project window's differ, as
  [increment 81](0081-layers-a-place-in-the-project-window.md) says: it
  is for its author to say whether they should agree.

## Put right after a review of those fixes

The fixes above were reviewed in their turn on 2026-12-06, again before
their author had tried them. Two things were this increment's.

- **The first press after an NPC is deleted paints the pickup.** The Map
  settled what each layer has in hand before it read the project's list
  again, so for one frame Things still held the deleted NPC, and a press
  in that frame painted the NPC's ID into the cell as if it were a
  pickup. The Map now reads the list first.
- **A deleted pickup has a test of its own.** The fix above is headed "A
  pickup or an NPC", and only the NPC was tested. A pickup the project
  made is now taken in hand: it stays while the project has it, though
  floors know it by its document's ID as they do an NPC, and gives way to
  the first of the list once it is deleted.
- **In the code:** `layoutWidgets` in `editor/views/mapview/mapview.go`.
- **Verified by** `TestAThingThatIsDeletedLeavesTheHand`, which now
  presses in the frame the NPC goes, and
  `TestAPickupOfItsAuthorsOwnThatIsDeletedLeavesTheHand`, each seen to
  fail with its fix taken out.

## Not in this increment

- The switch that subdues or hides the other layers, and the eye on each
  row: the next increment.
- Edit layers…, and naming, ordering, adding and deleting layers: the
  increment after.
- The board of what cells hold, with Fill, Clear and Move to layer:
  [increment 82](0082-what-the-cells-hold.md). Until it, water painted
  before layers is moved to Ground 2 by painting it there and painting
  the ground under it.
- Saying that ground was painted under a ground that hides it.
- Keeping the layer in hand and each layer's paint between sessions.
- Doors on half a tile with drawings of their own, and the width of a
  ground's edge: asked of its author and not answered.
