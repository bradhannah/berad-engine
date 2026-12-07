# Increment 82: What the cells hold

**Status:** Built

With Select, a click on a cell with nothing on it to select, or a box
dragged from one, selects cells. The inspector then says, top first, what
each of the project's layers holds in them, on a card for each layer:
"Water in 12", "nothing". A card's buttons act on that layer in those
cells and on nothing else. Fill… paints it with one of its paints, Clear
rubs it out, Move to… lifts a ground layer's cells onto another ground
layer, and Select those narrows the cells to the ones the layer holds
something in. So a pond painted before floors had layers, whose water lies
in the grass's place, is mended with a box and three choices: its water is
picked out, moved up to Ground 2, and grass is filled in under it. It is
the last of the four increments that follow the layers of
[increment 78](0078-a-floors-cells-in-layers.md). It builds on the Map's
list of [increment 79](0079-the-layers-are-the-maps-tools.md), its switch
of [increment 80](0080-other-layers-full-subdued-or-hidden.md), the Layers
place of [increment 81](0081-layers-a-place-in-the-project-window.md) and
the Select of [increment 65](0065-select-then-inspect.md). It is held to
the same strict checks as [increment 1](0001-foundation.md).

## What it proves

1. **Its author can see everything a place holds,** layer by layer, and
   not only what shows on top.
2. **One layer is changed in a place without touching another,** by
   Fill…, Clear and Move to…, each one step of undo however many cells it
   changes.
3. **Water painted before layers is put right without painting it again:**
   a box round the pond, Select those, Move to… and Fill….
4. **Nothing is lost by a move.** Move to… is refused, and says in how
   many cells, where the other layer already holds something.
5. **Select, then inspect is whole.** A click on a thing still selects the
   thing, a wall its run and a double-click a room's walls. The walls in a
   box are one press further away than they were.

## Decisions

Raised by its author on 2026-12-06, on his own pond: "Note the road move
over to the water. I want grass underneath - BUT if I put grass down then
it gets rid of the water. Have we accounted for this?" He set the
direction: "I would like to stop inferring when possible and give control
- except where we have inside and outside like on walls". Shown a drawing
of the inspector saying what the cells selected hold, and asked whether it
should be built too, he chose "Yes, after A".

Agreed by its author on 2026-12-06, before building:

- **A click on a thing still selects the thing. A box, or a click on a
  cell with nothing to select, selects cells.**
- **The inspector lists, top first, what each layer holds in them,** as
  "Water in 12" and "nothing", on a card for each layer.
- **Each layer has Fill…, which offers that layer's paints, and Clear. A
  ground layer has Move to…, which names another ground layer.** Each
  acts at once, as one step of undo.
- **Move to… is refused, with the reason, where the other layer already
  holds something in those cells.**
- **Select those narrows the selection to the cells a layer holds
  something in.** With it, changing the walls in a box, which a box with
  Select did before, is two presses.
- **The words of the drawing:** over the cards, how many cells are
  selected and IN THEM, TOP FIRST; under them, "Fill… offers that layer's
  paints. Each button acts at once, as one step of undo." and "A click on
  a layer's name takes it in hand."; and in the left panel while Select is
  in hand, "Click a cell, or drag a box round several."

Chosen while building, for its author to check. The first four are where
the build differs from what was agreed or drawn:

- **Select those narrows by what the layer holds, not only by whether it
  holds anything.** A pond painted before layers lies on Ground 1 with the
  grass, so Ground 1 holds something in every cell of a box round it, and
  "the cells it holds something in" would be all of them. Where the layer
  holds one kind in some of the cells, Select those narrows to them at
  once. Where it holds several, the button is Select those… and a menu
  under it lists each kind with how many cells hold it, the most first:
  "Grass in 16", "Water in 9"; and, under a rule, "Anything in 5" where
  the layer holds something in some of the cells and not in all. The
  button is left out where there is nothing to narrow to: the layer holds
  one kind in every cell.
- **Walls and doors has Select walls in its place.** It selects the walls
  among the cells, in the cells' place and with Select in hand, as a box
  did before; a family clicked on the left then changes them all. Doors
  and stairs are not walls and are left out, and it says so: "Selected 17
  walls. 1 cell that holds a door or stairs is left out". So the walls in
  a box are a box, Select walls and a family. The cells are not narrowed
  by what Walls and doors holds.
- **Fill… is on every card,** also one whose layer holds nothing in the
  cells, since that is the layer to fill; the drawing gave such a card no
  buttons. Clear, Move to… and Select those are on a card only where its
  layer holds something in the cells.
- **The drawing's note about Alt-click is not shown.** Under the list, with
  Select in hand, it said that Alt-click on a cell takes the top layer
  that holds something there in hand, with its paint. Alt-click does that
  only while a layer is the brush
  ([increment 79](0079-the-layers-are-the-maps-tools.md)), so with Select
  in hand the note would be untrue. Whether Alt-click should work with
  Select in hand too is for its author to say.
- **Cells are a selection of their own,** never with a thing or with
  walls. Selecting a thing or walls lets the cells go, and selecting cells
  lets the thing or the walls go.
- **What a click selects.** A cell that holds a thing still selects the
  thing, and a wall its run. Any other cell selects that cell: one with a
  door, stairs or a pickup on it too, which have nothing to set, and one
  whose things are hidden. A double-click inside a room still selects its
  walls; its first click has selected the cell. The status bar says
  "Selected 1 cell" or "Selected 56 cells".
- **Cells stay selected while tools and layers are taken in hand,** as a
  thing does, so a layer can be painted by hand with its card still
  counting. Escape, selecting a thing or walls, and another floor let them
  go, and so does a resize or an undo that takes their cells off the
  floor. Backspace does nothing to them, as it does nothing to walls.
- **A box of more than 65,536 cells is refused when it is let go,** and
  none of it is selected: "That box holds 65792 cells. At most 65536 are
  selected at once". A floor can be 1024 cells a side. The press that
  began the box has by then let go of what was selected before, as a
  press on a cell with nothing to select always has.
- **While cells are selected the inspector shows their cards** in place of
  the cell under the pointer, the zone's palettes and what is in hand, as
  it shows a thing selected in their place.
- **On the map a box is outlined by its edge, and narrowed cells by the
  edge of their shape.**
- **What a card says.** For one cell it names what the layer holds there,
  as the lines under the pointer do: "Ada Clerk, Desk". For several it
  says each kind and in how many of them it is, the most first, names
  three and counts the rest: "Anchor in 2, NPC in 2, Small pickup in 2
  and 1 more kind". An NPC and an anchor are kinds of what Things holds,
  and a door and stairs of what Walls and doors holds. Over one cell the
  heading is IN IT, TOP FIRST. What a layer holds is written beside its
  name, and under it where the two do not fit on a line.
- **A click on a layer's name on its card takes the layer in hand,** as a
  click on its row in the list does, and says "Painting on Ground 2 with
  Grass". The cells stay selected. The name is washed under the pointer.
- **A hidden layer's card still counts what it holds, and says "(hidden)"
  after its name.** Its buttons stay and refuse, as a definition's Delete
  is always offered ([increment 71](0071-definitions.md)), and say which
  way the layer is hidden and how to show it: "Ground 1 is hidden.
  Open its eye in the list of layers to change it", or "Things is hidden
  while Other layers is Hidden. Take it in hand, or set Other layers to
  Full or Subdued, to change it". Nothing is moved onto a hidden layer
  either. A subdued layer is acted on as one in full. This is increment
  80's rule: what is not drawn is not there to act on.
- **Narrowed cells stay as they were narrowed,** whatever is then done to
  them. Once Move to… has emptied Ground 1 in the pond's cells they are
  still the cells selected, so Fill… puts grass in just those. The
  inspector says how they were narrowed: "Narrowed to the cells where
  Ground 1 held Water." A narrowed selection can be narrowed again.
- **Fill… leaves the paint in hand as it is.** Its menu lists the layer's
  paints in the order of its list. It does not offer "no ground", since
  Clear is that. On Things it offers the pickups, since an NPC and an
  anchor are placed one at a time; on Walls and doors, the walls, doors
  and stairs.
- **Clear on Things rubs out its pickups alone,** as Erase does. Where the
  cells hold only NPCs and anchors it says: "Things holds no pickups in
  those cells. NPCs and anchors are not kept by cell: select one to remove
  it". Clear on Walls and doors takes doors and stairs with the walls.
- **What each press says:** "Painted 9 cells of Grass on Ground 1 of
  Ground floor"; "Cleared 4 cells of Ground 2 on Ground floor"; "Moved 9
  cells from Ground 1 to Ground 2 on Ground floor"; "Narrowed to the 9
  cells where Ground 1 holds Water". A ground filled in under a wall says
  so, as a stroke does
  ([increment 68](0068-the-ground-behind-a-wall.md)): "Painted 56 cells of
  Road on Ground 1 of Ground floor · 18 hidden under a wall".
- **A press that would change nothing says why and changes nothing:**
  "Ground 1 already holds Grass in all of those cells"; "Ground 1 cannot
  move to Ground 2: Ground 2 already holds something in 2 of those cells";
  "Ground 1 holds nothing in those cells, so there is nothing to move".
- **A press waits for the one before it.** Until the project has answered
  a press, another says "Still carrying out the last change" and does
  nothing.
- **A press of more than 4096 cells is sent in parts that are one step of
  undo,** and says one sentence for the whole. Where the project refuses a
  part of it, it says so in place of the sentence: "Only part of that was
  carried out; the rest was refused:", why, and "Undo takes back the part
  that was carried out".
- **A choice from a card's menu is asked again as it is carried out,**
  since another window may have changed the floor or the layers while the
  menu was open: "That is no longer one of the paints of Ground 1", "That
  layer is no longer in the project".
- **The inspector stays scrolled where it was** when the cells are
  narrowed and when a card's name is clicked, since it still shows the
  same cells.
- **Select says what it does in new words,** cells first: "Click a cell,
  or drag a box round several, to see what each layer holds there. Click a
  thing to select it; drag it to move it. A wall selects its run." A
  family clicked with no walls selected says: "Select walls first: click a
  wall, double-click a room, or drag a box and press Select walls". One
  wall is "1 wall selected" and "Selected a run of 1 wall".
- **Delete layer, in the Layers place, names Move to:** "Water has 3 cells
  on 1 floor. In a map, clear them or move them to another layer before
  deleting it".

Found while building:

- **Selecting cells takes nothing from increment 65.** Two things
  changed, and both had done little: a click on a cell with nothing to
  select selected nothing, and a box selected the walls in it. What a
  click does on a thing, on a wall and on a cell that holds several things
  is as it was, and so are the menu that asks which, dragging a thing to
  move it, and the double-click on a room.
- **A move needs no edit of its own.** Each cell is painted on the other
  layer and cleared on its own in the same paint command, so the undo is
  the paint's own, and a journal of edits gains no new kind.
- **The project tells a window of a change before it answers the press
  that made it,** so once a press is answered the window holds the floor
  as the press left it. That is what makes waiting for the answer enough.
- **A tool's help ran past the inspector's edge as one line.** Select's
  longer words showed it. What a tool does is now as many lines as the
  inspector's width makes of it.
- **A menu does not scroll.** A layer with more paints than the window has
  room for under the button would run its Fill… menu past the window's
  edge. No project has so many yet.
- **Four cards with every button are a little taller than the inspector
  of a window 800 points high,** which then scrolls. A button scrolled
  away is brought into view to be pressed.
- **A refusal stays in the status bar until Dismiss is pressed,** as it
  has since [increment 39](0039-readable-history.md). So after a Move to…
  that was refused, Dismiss is still there beside what the next presses
  say.

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. Selecting cells | A click on a cell with nothing to select, a box, their outline on the map, what lets them go, the limit | Tests: a cell and a box; never with a thing; kept while tools change; cells that leave the floor; a box too large | Built |
| 2. The cards | What each layer holds in the cells, a card for each layer in the inspector, the line in the left panel | Tests of the counts, of one cell, of the layout at two sizes, and of the cards following the floor and the layers | Built |
| 3. Fill… and Clear | A layer painted or rubbed out in the cells, as one step of undo | Tests of each, of what it says and of a press that changes nothing | Built |
| 4. Move to… | A ground layer's cells lifted onto another | Tests of the move, of its one step of undo and redo, and of each refusal | Built |
| 5. Select those and Select walls | The cells narrowed by what a layer holds; the walls among them handed to Select | Tests of each, and of a family then changing the walls | Built |
| 6. What can go wrong | A hidden layer, a menu chosen late, a press on a press, a press in parts | Tests of each, and of what it says | Built |
| 7. The words | The features entry, the vocabulary and the README | Read against the code | Built |
| 8. Checks | `make check`, and the real-window walks it touches | All pass | Built |

## Step results

Not in a pull request yet.

- **Selecting cells:** `cellSel` in `editor/views/mapview/cells.go`, with
  `syncCells`, `drawCellsSelected` and `drawCellEdges`; `selectBox`,
  `clearSelection`, `anySelected` and `hasSelected` in `select.go`;
  `guardAnchor` and `inspecting` in `mapview.go`. Verified by
  `TestSelectSelectsCells`, `TestCellsAreNeverSelectedWithAThing`,
  `TestCellsStayWhileTheToolChanges`,
  `TestAnUnsavedNameIsAskedAboutBeforeCellsAreSelected`,
  `TestCellsThatLeaveTheFloorLeaveTheSelection` and
  `TestABoxOfTooManyCellsIsRefused`; `TestSelectSelectsOneThing` and
  `TestWhatIsHiddenIsNotThereToActOn` say what a click on a cell and a box
  now do.
- **The cards:** `layoutCards`, `countCells`, `countMarks`, `placeCards`,
  `placeCard`, `cardButtons`, `narrowChoices`, `holdsText`,
  `drawCellCards` and `drawCard` in `cells.go`; `heldNames`,
  `layoutLayers` and `selectHintLines` in `layers.go`; `drawSelected` in
  `draw.go`. Verified by `TestTheCardsSayWhatEachLayerHolds`,
  `TestACellNamesWhatItHolds`, `TestTheCardsFollowTheFloorAndTheLayers`,
  `TestTheCardsFitTheInspector` and `TestTheCardPressedStaysWhereItIs`.
- **Fill… and Clear:** `updateCards`, `pressCard`, `cardReady`,
  `openCardMenu`, `fillItems`, `chooseCard`, `fillCells`, `clearCells`
  and `paintCells` in `editor/views/mapview/cells_edit.go`; `newMenu` and
  `updateMenu` in `cellmenu.go`. Verified by
  `TestFillPaintsALayerInTheCells`, `TestAGroundFilledUnderAWallSaysSo`
  and `TestClearRubsALayerOutInTheCells`.
- **Move to…:** `moveItems` and `moveCells` in `cells_edit.go`. Verified
  by `TestMoveToLiftsAGroundLayersCellsOntoAnother` and
  `TestMoveToIsRefusedWhereTheOtherLayerHoldsSomething` in the Map;
  `TestAMoveBetweenLayersIsOneUndoStep` in the orchestrator, where a
  move sent as two commands is undone and redone as one step, apart from
  a fill made after it; and `TestAMoveMeetsUndoContract` in the floor's
  plug-in.
- **Select those and Select walls:** `pressThose`, `thoseItems`,
  `holdsKind`, `narrowCells` and `selectWalls` in `cells_edit.go`.
  Verified by `TestSelectThoseNarrowsTheCells`,
  `TestSelectWallsHandsTheWallsToSelect` and
  `TestAClickOnACardsNameTakesItsLayerInHand`.
- **What can go wrong:** `cardReady`, `hiddenWhy`, `chooseCard` and
  `answered` in `cells_edit.go`; `refusesHidden` in `others.go`, which
  says the same of the layer in hand. Verified by
  `TestACardOfAHiddenLayerSaysSoAndRefuses`,
  `TestACardsMenuIsAskedAgainWhenItIsChosen`,
  `TestAPressWaitsForTheLastToBeCarriedOut` and
  `TestABigPressIsSentInPartsAsOneStep`.
- **The words:** the entry under Maps in
  [the editor features](../EDITOR_FEATURES.md); Cells selected, Card,
  Narrowed, and Fill…, Clear, Move to… and Select walls in
  [the vocabulary](../VOCABULARY.md); the Map's paragraph of the README,
  which still listed the tools that increment 79 took away; `deleteLayer`
  in `editor/views/browser/layers.go`, verified by
  `TestALayerIsDeletedOnceNothingIsOnIt`.
- **Checks:** `make check` passes. In a real window,
  `TestThePondIsMendedInAWindow` opens the sample project, which has no
  pond, and paints one of nine cells of water on Ground 1, where water
  painted before layers lies. With Select it drags a box of 25 cells
  round it: the cards say "nothing" of Things, Walls and doors and
  Ground 2, and "Grass in 16, Water in 9" of Ground 1. Select those…,
  Water narrows the cells to the nine; Move to…, Ground 2 lifts the water
  and leaves Ground 1 empty under it; Fill…, Grass puts grass there. Move
  to… back onto Ground 1 is then refused, since Ground 1 holds something
  in all nine. Two undos take back the fill and then the whole move, and
  two redos put them back. A second box, over a corner of the building,
  holds five walls: Select walls selects them, and a family clicked on
  the left changes those five and no other. The saved floor holds the
  water on Ground 2 over grass on Ground 1. The whole real-window suite
  has not been run: it waits for its author's word.

## Not in this increment

- Narrowing the cells by what Walls and doors holds, as to its doors
  alone or to one family, and narrowing to the cells a layer holds
  nothing in.
- Moving what Things or Walls and doors holds, and a move onto cells that
  hold something, by swapping the two or by replacing.
- Cells selected that are not a box or a part of one: adding to them,
  taking from them, and every cell of a kind across a floor.
- Copying, cutting and pasting cells, and dragging the cells selected to
  another place.
- Cells of more than one floor at once.
- Alt-click with Select in hand.
- A menu that scrolls.
- "Show where", from a layer to the floors that hold something on it.
- Doors on half a tile with drawings of their own, and the width of a
  ground's edge: asked of its author and not answered.
