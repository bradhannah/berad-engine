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
  `syncCells`, `drawCellsSelected` and, since the review below, `outline`
  and `joinSides`; `selectBox`,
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
  waited for its author's word, and was run on 2026-12-07 on `87e468f`,
  which holds increments 75 to 83: all 99 walks pass, with none skipped.

## Put right after a review of the build

The build was reviewed on 2026-12-06, before its author had tried it. Four
readers each took a part of it, a second reader tried to refute what each
had found, and a last one looked for what the four had left unread. They
found no fault in what a press does to a floor. They found a drag that
could be carried out long after it was left, sentences that were untrue
in some case, tests that would have passed with their fault put back, and
two slips in the documents. Where these differ from what is said above,
these hold.

- **A drag that is broken off selects nothing and moves nothing.** With a
  box half dragged, P began the start of a preview and left the box
  waiting. Escape from the preview then selected its cells and said
  "Selected 6 cells", of a box its author had left. A right-click and
  the sheet of keys did the same, and a thing half dragged was moved to
  where the pointer was by then. This was so of the box for walls from
  the Map's first build, and of a move since
  [increment 65](0065-select-then-inspect.md); increment 82 made the box
  select cells and say so. A box or a move now lasts only while Select
  has every frame of it. Moving the map about with the space bar in the
  middle of one is no break: the drag is as it was when the bar is let
  go, where the button is still held then. For a button let go while the
  bar is held, see the third review, below.
- **A box follows the pointer and stops at the floor's edge.** A box
  ended at the last cell of the floor the pointer was seen over, so one
  dragged quickly past the edge fell short of it. It now reaches the
  edge, also when the pointer goes on over the left panel or the cards.
  Where it goes on over a part of the window that keeps the pointer for
  itself, the box ends there and then: see the review of these fixes,
  below. This was chosen while the findings were put right, for its
  author to check.
- **Move to… counts the cells that are in the way.** Its refusal said
  "Ground 2 already holds something in 2 of those cells" and counted the
  cells both layers hold something in, so it could name fewer cells than
  Ground 2 holds something in. It now says what it counts: "Ground 2
  already holds something in 2 of the 16 cells to be moved"; "in all 9
  cells to be moved"; "in the cell to be moved"; and of one cell
  selected, "in that cell". The cells to be moved are those the layer
  itself holds something in. What the other layer holds in the rest of
  the cells selected is in no one's way.
- **The inspector names every narrowing,** the first first: "Narrowed to
  the cells where Ground 2 held Water and Things held an NPC." It named
  the last alone, as though that had made the selection.
- **A choice made while the window does not hold the floor says so:**
  "The floor has not loaded yet. Try again in a moment". It did nothing
  and said nothing.
- **A word wider than a card is cut,** with an ellipsis. A ground whose
  name is one long word ran out over the card's edge.
- **The outline of narrowed cells is worked out once,** and again when
  cells leave the selection, with the sides that follow one another
  joined into one line. It was worked out cell by cell on every frame,
  which for tens of thousands of scattered cells took longer than a frame
  should. What it takes now was measured again in the review of these
  fixes, below.
- **A move is sent in parts above 2048 cells,** not 4096 as is said
  above: it makes two changes for each cell, and a part holds 4096
  changes.
- **The record of [increment 80](0080-other-layers-full-subdued-or-hidden.md)**
  still listed `selectBox` among what does not act on a hidden layer. It
  is corrected there.
- **In the code:** `dragHeld` and `endFrame` in
  `editor/views/mapview/mapview.go`, set in `updateGrid`; `nearestOn` and
  `updateSelect` in `select.go`; `takenSaid`, `onShown`, `viewFloor` and
  `fillCells` in `cells_edit.go`; `narrowing`, `narrowedSaid`, `listSaid`,
  `placeText`, `outline` and `joinSides` in `cells.go`, where a card's
  lines and its tag are now laid out before they are drawn, so that a
  test reads where they are.
- **Verified by** `TestADragBrokenOffSelectsNothing`, which also breaks a
  box off by Escape, by a tool's key and by another floor, none of which
  had a test; `TestAPanLeavesABoxBeingDragged`;
  `TestABoxFollowsThePointerToTheFloorsEdge`, with a floor made smaller
  under a box; `TestMoveToIsRefusedWhereTheOtherLayerHoldsSomething`,
  where the two counts now differ; `TestSelectThoseNarrowsTheCells`,
  narrowed twice and three times;
  `TestSelectThoseIsAskedAgainWhenItIsChosen`, for a kind the cells no
  longer hold, hold everywhere, or hold nothing of, which had no test;
  `TestACardsMenuIsAskedAgainWhenItIsChosen`, for the floor that is away
  and for a fill with no paint, which is refused and never taken for
  Clear; `TestABigPressIsSentInPartsAsOneStep`, which now sees that
  nothing is said of a press until its every part is answered;
  `TestTheCardsFitTheInspector`, which now reads where each line of a
  card and the tag of a hidden layer are drawn, and would not have
  noticed a card's text laid over its buttons;
  `TestACardCutsAWordWiderThanItself`;
  `TestANarrowedSelectionIsOutlinedByItsShape`; and a press let go in the
  frame it was made in, in
  `TestAnUnsavedNameIsAskedAboutBeforeCellsAreSelected`. Each test of a
  fault was seen to fail with its fix taken out, but for four the review
  of these fixes found, below. The walk of the pond passes with the new
  words.
- **Found and left as it is, for its author to say:** where a menu has
  nothing to offer it shows one line that cannot be chosen, "No other
  ground layer" under Move to… and "Nothing to fill Things with yet"
  under Fill…. Each says what is missing and not where it is added.
- **Found and left as it is:** a press of more cells than one part holds
  is one step of undo because its parts share a gesture, as the commands
  of a stroke do ([increment 51](0051-views-say-their-changes.md)). A
  change from another view of the same map that reached the project
  between two parts would split it into two steps, as it would split a
  stroke. And where the project refuses a part, the status bar says that
  only part was carried out, but History and the name of the step to
  undo keep the sentence of the whole press. Neither was made to happen:
  the parts leave a window together, in one frame.

## Put right after a review of those fixes

The fixes above were reviewed in their turn on 2026-12-06, again before
their author had tried them, by readers set to work as before. They found
one way round the rule for a drag that is broken off, the same fault in
two other drags from before this increment, four tests that would still
have passed with their fault put back, and sentences above that said more
than was so. Where these differ from what is said above, these hold, and
the sentences above that were untrue are corrected where they stand.

- **The rule holds while the map is moved about.** With the space bar
  held, P began the start of a preview and the box was kept, since a
  frame that moves the map about was counted as Select's own. Escape and
  letting go then selected the box, "Selected 9 cells". A frame that
  moves the map about now keeps a drag only while no click is awaited for
  where a preview starts.
- **A stroke of paint and an edge of the floor are let go as a box is.**
  Both are from before this increment and had the fault the box had. A
  stroke broken off by P, a right-click or the sheet of keys, with the
  button still held, was carried on afterwards in a straight line to
  where the pointer by then was, over cells it was never taken over. An
  edge of the floor half dragged with Resize floor did more: with the
  button let go while the preview waited for its click, Escape from the
  preview resized the floor. And an edge being dragged when Page Up went
  to another floor resized that floor, where the two were of a size.
  What is being dragged with any tool now lasts only while that tool has
  every frame of it, and another floor lets go of all of it. That the
  rule now covers these two was chosen while the findings were put right,
  for its author to check.
- **A box ends where the button is let go.** The place the pointer was at
  in the frame the button was let go in was not looked at, so a box let
  go on the move could fall a cell short. A move already looked there.
- **What the inspector says of a narrowing is cut** with an ellipsis
  where one word is wider than the inspector, as a card's line is. It ran
  out over the inspector's edge.
- **A narrowing names its layer as it is now called,** and a layer that
  has since left the project as it was last called. One that had left was
  named by the ID floors keep it under: "ground-2 held Water".
- **Four tests now fail with their fault put back.** A box's far corner
  is kept on the floor while it is dragged, so that the box drawn is the
  box that will be selected; no test read the box being dragged, and the
  cells selected are cut to the floor in any case. The outline's test
  passed with sides joined across a gap, and across two rows; it is now
  compared, for 400 shapes made at random and for those chosen to catch a
  wrong join, with an outline worked out side by side. And nothing
  noticed a card that left no room for the tag of a hidden layer, or no
  gap between a layer's name and what the layer holds.
- **Sentences corrected above.** A box does not follow the pointer over
  every panel: see what is left, below. `drawCellEdges` had gone from the
  code and is no longer named. And the outline's measure said too little
  of what was measured. Measured again, in a test without a window, on a
  floor of 256 by 256 cells that fits the window: the Map's part of
  drawing a frame takes about 4 ms with a box of all 65,536 cells
  selected; the same with the 32,768 that touch only at their corners,
  which join into 1,022 lines, after one frame of about 21 ms in which
  the outline is worked out; and about 5 ms with the 16,384 that touch
  nowhere, which make 65,536 lines, about as many as cells selected can
  make, after one frame of about 13 ms. What the graphics card then does
  with them was not measured.
- **In the code:** `dropDrags`, `endFrame`, `updateGrid` and
  `switchFloor` in `editor/views/mapview/mapview.go`; `updateSelect` in
  `select.go`; `narrowing`, `narrowedSaid` and `placeCards` in
  `cells.go`; `narrowCells` in `cells_edit.go`.
- **Verified by** `TestAStrokeBrokenOffIsNotCarriedOn` and
  `TestAnEdgeBrokenOffResizesNothing`, each of which also moves the map
  about in the middle of a drag that is then finished;
  `TestAPreviewBreaksADragOffWhileTheMapIsMovedAbout`;
  `TestABoxEndsWhereTheButtonIsLetGo`;
  `TestABoxFollowsThePointerToTheFloorsEdge`, which now reads the box
  being dragged; `TestAnUnsavedNameIsAskedAboutBeforeCellsAreSelected`,
  which now sees that no box and no move is left under the question;
  `TestTheOutlineOfAnyShape`;
  `TestWhatACardHoldsKeepsClearOfItsLayersName`, which gives a layer 150
  names of growing width, shown and hidden;
  `TestTheNarrowingIsCutWhereAWordIsWiderThanTheInspector`; and
  `TestANarrowingNamesItsLayerAsItIsNowCalled`. Each of 29 faults was put
  back in the code in turn, and a test failed with each.
- **Found and left as it is, for its author to say:** Escape lets go of a
  box or a move being dragged. It does nothing to a stroke of paint,
  which has already painted the cells it passed over, or to an edge of
  the floor being dragged, which is resized when the button is let go.
- **Found and left as it is, for its author to say:** some parts of the
  window keep the pointer for themselves while it is over them: the bar
  of tabs, the inspector's heading and its foot, where Clock, Watch and
  Keys are, and the strip of an inspector that is folded away. And a Map
  is given no pointer at all from the frame after a key has brought
  another tab, or quick open, in front of it in the middle of a drag.
  The Map then sees the button as let go. A box dragged on over one of
  them is selected there and then, as it was, a stroke ends, a thing
  being moved stays where it was, and an edge of the floor is resized to
  where it had been dragged, which after a key for another tab is in a
  tab its author has just left. Each ends early and does nothing its
  author had not begun. This was so of every drag in the Map before this
  increment.
- **Found and left as it is:** "The floor has not loaded yet. Try again
  in a moment" is said whatever the reason the window does not hold the
  floor, also of a floor that was deleted. And of the four presses that
  can say it, a test makes one happen, the choice from a menu left open.
  The other three are a card's own buttons, which are there to press only
  while the window holds the floor.

## Put right after a third review

The fixes of the second review were reviewed on 2026-12-07, still before
their author had tried them: three readers, a second reader to refute
each, and one more for what they had left unread. They found one more way
for a drag to outlive its button, a narrowing that took the name of
another layer and one that named what its layer held by an ID, tests that
would have passed with a fault put back, and sentences that said more
than was so. The last of them suspected, and did not try, the box whose
first cell has left the floor. Two more faults were found while these
were put right: a stroke that outlived its button, which is put right,
and an anchor's unsaved name let go of with no question, which is left.
Where these differ from what is said above, these hold, and the sentences
above that were untrue are corrected where they stand.

- **The button let go ends a drag while the map is moved about too.**
  With the space bar or the middle button held, the frame the button was
  let go in went to moving the map about, and the tool in hand never saw
  it. The drag was left as it was. A thing being dragged was then moved
  to wherever the pointer had got to by the time the bar was let go. And
  with the button pressed again while the bar was still held, then the
  bar let go, a stroke was carried on over cells the pointer never
  painted over, a box grew again from its old corner, and an edge was
  dragged on. A frame in which the button is up in the middle of a drag
  is now the tool's, so the drag ends there as it does with the map
  still: a stroke is over, a box is selected, a thing is moved to the
  cell it is over and an edge resizes the floor. This was so of every
  drag in the Map before this increment. That the drag is ended there,
  and not let go with nothing done, was chosen while the findings were
  put right, for its author to check.
- **A stroke ends with its button.** Found while that was put right, and
  from [increment 79](0079-the-layers-are-the-maps-tools.md). With the
  layer of things in hand, the anchor's number pressed in the middle of a
  stroke of pickups left the stroke marked as going on after the button
  was let go, since an anchor is not painted by a stroke. A press that
  began beyond the floor, with a pickup taken in hand again while it was
  held, then painted when the pointer came onto the floor, as a press
  that begins there never does. What is being dragged now lasts only
  while the button is held, whatever the tool in hand does with the
  frame.
- **A box whose first cell has left the floor is let go.** A box's far
  corner is kept on the floor, since the first review. So where another
  window made the floor smaller under a box and the cell the box began in
  was gone, the box reached back from beyond the floor to its edge, and
  the cells along the edge were selected, which the box was never dragged
  over. It now selects nothing.
- **A narrowing is not given the name of a layer made since.** A ground
  layer that is added takes the first free ID, which may be that of a
  layer deleted before ([increment 81](0081-layers-a-place-in-the-project-window.md)).
  Cells narrowed by Ground 2, once that layer was emptied and deleted,
  were said to be narrowed by whatever layer was made next: "Narrowed to
  the cells where Lava held Water". A narrowing now stops following its
  layer once the Map has seen that the layer has left, as the layer's eye
  and its paint go then. The Map sees it when it next lays itself out,
  which it does on every frame, also while its tab is behind another. A
  layer deleted and another made in its place between one frame and the
  next, which takes two changes that reach the window together, is taken
  for the same layer, by the narrowing as by the eye and the paint. For a
  layer that comes back, see the fourth review, below.
- **A narrowing names what its layer held as it is now called,** and a
  ground, a wall or a pickup that has since left the project as it was
  last called. It was named by the ID floors keep it under: "Ground 1
  held marsh (unknown)". The card of the layer still says what the cells
  hold now, in the words the Map has for a cell whose definition is gone.
- **Tests that now fail with their fault put back.** Nothing noticed
  another floor, the key of another tool or the key that steps the layer
  in hand no longer ending a stroke, or another floor no longer ending
  the move of a thing. Nothing tried a pick for another tab in the middle
  of a drag, or a question: the one about an earlier resize, which comes
  when the project has answered where an anchor is used. An edge dragged
  while another window resizes the floor resizes nothing, and has from
  before this increment, with no test. The card's test looked only at
  what a card holds where it was beside the name, so one that was put
  under the name with room to spare, as when the tag's room was counted
  twice, passed; it now looks both ways, and gives the layer names made
  to the width that just leaves the gap and to one point more. And the
  name a narrowing keeps was read only after the Map had looked at the
  layers again, which hid whether it was kept at all.
- **Sentences corrected above.** Placing an NPC does not say "The floor
  has not loaded yet": it says the like of an NPC that has not arrived,
  and the comparison is gone. The entry in the list of features said that
  a box follows the pointer, with nothing of the parts of the window
  where it ends early; it now says so. And a drag that the map is moved
  about in the middle of is as it was when the bar is let go only where
  the button is still held then.
- **In the code:** `dragging`, `updateGrid` and `endFrame` in
  `editor/views/mapview/mapview.go`; `updateSelect` in `select.go`;
  `narrowing`, `narrowedSaid` and `cellsSay` in `cells.go`; `narrowCells`
  in `cells_edit.go`; `useLayers` in `layers.go`.
- **Verified by**
  `TestTheButtonLetGoWhileTheMapIsMovedAboutEndsTheDrag`, for each of the
  four drags and for the middle button; `TestAStrokeEndsWithItsButton`;
  `TestAStrokeBrokenOffIsNotCarriedOn`, now also by the key of another
  tool, the key that steps the layer in hand, another floor and a pick;
  `TestAnEdgeBrokenOffResizesNothing`, now also by a pick and with a
  floor that another window resizes; `TestAQuestionEndsTheDragOfAnEdge`;
  `TestADragBrokenOffSelectsNothing`, now also by a pick, and by another
  floor for a thing being moved;
  `TestABoxFollowsThePointerToTheFloorsEdge`, with a floor made smaller
  under the cell a box began in;
  `TestANarrowingNamesItsLayerAsItIsNowCalled`, which now makes a layer
  after the one that left and renames it;
  `TestANarrowingKeepsTheNameItsLayerHadWhenItLeft`;
  `TestANarrowingNamesWhatItsLayerHeldAsItIsNowCalled`; and
  `TestWhatACardHoldsKeepsClearOfItsLayersName`. Each of 61 faults was
  put back in the code in turn, the 29 of the review before among them,
  and a test failed with each. Two changes more left every test
  passing. One still does, since something else lets go as well: a pick
  ends a stroke itself as it starts, and the end of the frame would. The
  other was the end of the frame not letting go while the question about
  an unsaved name is up. A press of Select's that brings that question
  lets go of its own box or move. But the question also comes where the
  tab is closed, in the middle of any drag, and that had no test: see the
  fourth review, below.
- **Found and left as it is, for its author to say:** a box and a move
  end where the button is let go. An edge of the floor and a stroke of
  paint end where the pointer was last seen with the button held, as
  they did before this increment. In a window the two differ by what the
  pointer travels in a sixtieth of a second.
- **Found and left as it is:** Escape, and going to another floor, let go
  of an anchor whose name is typed and not saved without asking about
  it, and what was typed is lost. The question about an unsaved name is
  asked where something else comes to be selected, as by a press on the
  map, a choice from a cell's menu or a line in History, and where the
  Map's tab is closed. This is so before these increments.
  ([Increment 83](0083-a-typed-name-is-asked-about.md) asks at Escape
  and at another floor as well.)

## Put right after a fourth review

The fixes of the third review were reviewed on 2026-12-07, still before
their author had tried them: four readers, a second reader to refute
each, and one more for what they had left unread. They found no fault in
how a drag ends. They found one thing a narrowing says that is out of
date, tests that would have passed with a fault put back, and sentences
that were untrue. Nothing an author meets is changed by what follows:
tests, three comments and this document are. Where these differ from
what is said above, these hold, and the sentences above that were untrue
are corrected where they stand.

- **A layer that comes back is not followed by a narrowing.** Recorded,
  and left as it is. Since the third review a narrowing stops following
  its layer once the Map has seen the layer leave. So where the layer's
  delete is undone and the layer is then renamed, the inspector goes on
  saying "Narrowed to the cells where Ground 2 held Water." of a layer
  that is now called something else. That is the layer's own name as it
  was last called before it left, and not another layer's. The Map goes
  by a layer's ID, and reads the list as it stands, not how it came to
  be so. A layer that came back by an undo and one made anew in its
  place have the same ID, and may have the same name too: in a project
  of two ground layers, Ground 2 deleted and a ground layer added is
  Ground 2 again. So to follow the one would be to take the name of the
  other again, which is what the third review found. The layer's eye and
  its paint do as the narrowing does: they start anew when a layer comes
  back.
- **Tests that now fail with their fault put back.** The tests of a drag
  that the map is moved about in the middle of never moved the map: the
  pointer stayed where it was, and that moves nothing. They now move it
  two cells across and one down, see that it has gone, and see that each
  drag ends on the cell it was over, which the pointer has brought
  along. The middle button also moves the map in the very frame the main
  button is let go in: a stroke ends in such a frame, and a thing is
  moved to the cell under the pointer, where a place worked out before
  the map moved would be two cells across and one down off. For a box in
  such a frame, and for what the other cases can show, see the fifth
  review, below. Nothing noticed a frame with the button up and nothing
  being dragged no longer going to moving the map about: a right-click
  with the space bar or the middle button held opens no menu, and has a
  test now, as has the space bar alone, which moves no map. A box whose
  first cell has left the floor was always let go, in its test, by a frame
  with the button still held, and never in the frame the button is let go
  in. Nothing noticed the key of another tool no longer ending the move of
  a thing. Nothing looked at how much of a layer's long name its card
  keeps, so a name that ran three points past its room, or a hidden
  layer's name cut the width of its tag too short, passed; the test now
  cuts the name itself to what fits before an ellipsis and compares, and
  measures the tag and what the card holds in the face they are drawn in.
  And the question about an unsaved name was only ever brought, in a test,
  by a press of Select's: it now comes where the tab is closed in the
  middle of a stroke and of the drag of an edge, and nothing is being
  dragged under it. With the end of the frame not letting go there, the
  stroke and the edge were still being dragged under the question until it
  was closed.
- **Sentences corrected above.** A Map whose tab is behind another lays
  itself out on every frame as one in front does, so that is not when a
  layer can be deleted and another made unseen. The question about an
  unsaved name does not come only with a press of Select's: a line in
  History that shows something else brings it, and so does closing the
  Map's tab. The third review's opening now says which two faults were
  found while its findings were put right, and names the two things it
  left out of what the review found. In the code, the comment
  on `clearSelection` said that an unsaved name is asked about before the
  inspector leaves it, which is not so of Escape or of another floor, and
  the comment on `syncAnchorField` said the like; and the comment on
  `endFrame` said that a tool ends its own drag, where the end of the
  frame ends what no tool did.
- **In the code:** comments alone, on `endFrame` and `syncAnchorField` in
  `editor/views/mapview/mapview.go` and on `clearSelection` in
  `select.go`.
- **Verified by**
  `TestTheButtonLetGoWhileTheMapIsMovedAboutEndsTheDrag`,
  `TestAStrokeBrokenOffIsNotCarriedOn` and
  `TestAnEdgeBrokenOffResizesNothing`, each of which now moves the map;
  `TestADragBrokenOffSelectsNothing`, now also with the key of another
  tool in the middle of a move;
  `TestABoxFollowsThePointerToTheFloorsEdge`, now also with the floor
  made smaller just before the button is let go;
  `TestWhatACardHoldsKeepsClearOfItsLayersName`, now also with names too
  long for their card;
  `TestANarrowingKeepsTheNameItsLayerHadWhenItLeft`, now also with the
  layer come back and renamed; and
  `TestClosingInTheMiddleOfADragAsksAndEndsIt`. Each of 78 faults was put
  back in the code in turn, the 61 of the review before among them, and a
  test failed with each. One change still leaves every test passing: a
  pick not ending a stroke itself, since the end of the frame does.

## Put right after a fifth review

The fixes of the fourth review were reviewed on 2026-12-07, still before
their author had tried them, and the whole increment with them: a reader
for the new tests, one for the words, one who drove with tests what an
author can do in the middle of a drag (carry the pointer out of the Map,
undo and redo by key, change the zoom, press each key the Map takes, or
have another window change the floor) and around a card's menu and a
press still being carried out, and one who tried the increment against
this document sentence by sentence, as its author will; a second reader
to refute what each had found, and one more for what they had left
unread. They found no fault in what the increment does. One of them
pressed Fill…, Clear and Move to… at random on 150 floors made at random
and compared every cell of the two ground layers with a second working
out of the same presses, in a test that was not kept. They found
sentences that said more than was so, two tests that reach less far than
was said of them, and things older than this increment, which are left.
Nothing an author meets is changed by what follows: tests, comments and
these documents are. Where these differ from what is said above, these
hold, and the sentences above that were untrue are corrected where they
stand.

- **A box let go in a frame that moves the map.** The tests of a drag
  that the map is moved about in the middle of were said to end each
  drag on the cell the pointer has brought along, "where a place worked
  out before the map moved would be two cells off". The map follows the
  pointer, so the cell under the pointer is the same before and after,
  and a test tells the two apart in a frame that both moves the map and
  is the tool's, as the one is that the main button is let go in while
  the middle button still moves the map. A thing was let go in such a
  frame. A box now is too, and reaches to the cell under the pointer,
  where a place worked out before the map moved gives twelve cells for
  six. A stroke and an edge are not placed by that frame: they end where
  the pointer was last seen with the button held.
- **Moving the map about begins over the map.** From before this
  increment, and with no test, though the tests of a drag lean on it:
  moving the map about does not begin while the pointer is over the left
  panel; it begins where the pointer comes onto the map, and the map is
  not thrown across by the way the pointer came; and once begun over the
  map it goes on while the pointer is over the left panel. The middle
  button and the space bar with the main button are each tried.
- **What the test of a tab closed in the middle of a drag sees.** With
  the end of the frame not letting go while the question about an
  unsaved name is up, the stroke and the edge were still being dragged
  under the question, and the frame that closed it let go of them. So
  the test fails with that fault by what is being dragged under the
  question, and its last two checks, that nothing more is painted and
  the floor is not resized, do not: they would fail with a drag that
  outlived the question. Its comment now says so.
- **Sentences corrected above.** A narrowing whose layer has left names
  it as it was last called before it left, which is the name it had when
  the cells were narrowed only where it was not renamed between. The Map
  is given a layer's name and what it holds as well as its ID, and goes
  by the ID: it reads the list as it stands and does not look at how it
  came to be so, and a layer made anew in the place of one deleted may
  have its name as well as its ID. The question about an unsaved name is
  asked where something else comes to be selected: a press on the map and
  a line in History were two ways of that and not the only ones, and a
  choice from a cell's menu is a third. The parts of the window that take
  the pointer from a drag were not all listed: a key that brings another
  tab or quick open in front takes the pointer from the Map altogether.
  That was read from the window's code and tried on a Map given a frame
  with no pointer in it; no window was opened for it. The entry in [the
  editor features](../EDITOR_FEATURES.md) is corrected too. The fourth
  review's fixes changed one document, not several. In the code, the
  comments on `clearSelection` and `syncAnchorField` named a press and a
  line in History as though they were the only ways.
- **Found and left as it is, for its author to say:** with a thing held
  in the middle of its move, H pressed twice takes Other layers from Full
  to Hidden, and where the layer in hand is not Things the thing is then
  not drawn. Letting go still moves it. A press could no longer select
  it, since what is not drawn is not there to act on ([increment
  80](0080-other-layers-full-subdued-or-hidden.md)); this move was begun
  while it was drawn.
- **Found and left as it is,** each from before this increment. Undo
  pressed in the middle of a stroke, with the button held, takes back
  the cells painted so far, and the rest of the stroke is then a step of
  its own whose line in History counts the cells taken back as well:
  "Painted 4 cells" where two were painted. Nothing is painted twice or
  lost. With an anchor's name typed and not saved, a click on an NPC, a
  portal, an ambient sound or the player's start brings the question,
  and Cancel then leaves that thing selected beside the anchor, where
  one thing is selected at a time
  ([increment 65](0065-select-then-inspect.md)); cells are let go
  there, by this increment. And a line in History that shows an anchor
  on another floor goes to that floor first: the question still comes,
  but what was typed is lost by then, and Cancel leaves nothing
  selected. ([Increment 83](0083-a-typed-name-is-asked-about.md) puts
  the three right. It also finds that a window does not pass a line in
  History on to a Map while a name waits for Save: what reached the Map
  was another tab asking it to show something.)
- **In the code:** comments alone, on `clearSelection` in
  `editor/views/mapview/select.go` and on `syncAnchorField` in
  `mapview.go`.
- **Verified by**
  `TestTheButtonLetGoWhileTheMapIsMovedAboutEndsTheDrag`, now also with
  a box let go in a frame that moves the map; and
  `TestMovingTheMapAboutBeginsOverTheMap`. Six faults were put back in
  the code in turn and a test failed with each: the cell worked out
  before the map is moved, which now fails for the box and for the
  thing; moving the map about begun wherever the pointer is, stopped
  where the pointer leaves the map, thrown across as the pointer comes
  onto the map, and never begun; and the end of the frame not letting go
  under the question.

## Put right after a sixth review

The fixes of the fifth review were checked on 2026-12-07, still before
their author had tried them, by three readers: one for the two tests,
one for the words, and one who drove with tests each thing the section
above says the editor does; a second reader tried to refute what was
found. The tests held: each of the six faults put back failed its test
again, and of twenty more that the reader put back a test noticed
eighteen, the other two changing nothing an author could see. What the
section above says the editor does was driven and is as said, but for
its words about the clock's panel: in the Map's tests, in the
orchestrator's too for an undo in the middle of a stroke, and for the
keys that bring another tab or quick open in front with stand-ins for
the views, by calling in turn what the window calls in a frame, no
window being opened. Three things were found, none of them in what the
increment does. Nothing an author meets is changed by what follows:
these two documents alone are. Where these differ from what is said
above, these hold, and the sentences above that were untrue are
corrected where they stand.

- **The clock's panel does not end a drag.** The fifth review's fixes
  had added it to the parts of the window that take the pointer from a
  drag. The reader found those words looser than the code: the panel
  keeps the pointer that is over it in a frame no key is pressed in, and
  every frame while its time field has the keyboard. Read further, it is
  not open in the middle of a drag at all. A press outside it and the
  bar closes it, as the window's `TestKeysStayWithTheTabInFront` sees,
  so the press that begins a drag on the map closes it; and it is opened
  again by a press, on the bar's clock or on a Clock button, which a
  hand holding the button down cannot make. It is taken out of that list
  again: in the second review's section, in the section above and in
  [the editor features](../EDITOR_FEATURES.md). That it cannot be open
  then was read from the window's code and that test, and not driven.
- **From which frame a key takes the pointer.** In the frame of the key
  that brings another tab or quick open in front, the Map still has the
  pointer, with the button held; it has none from the frame after. The
  second review's section now says so. The key itself the window has
  taken, and the Map does nothing with it.
- **A sentence this record did not back.** The section above said that
  its third reader "drove with tests what the review before had listed
  as tried by nobody". No such list is in this record. The sentence now
  says what was driven.
- **Found and left as it is,** from before this increment: with a thing
  held in the middle of its move, Backspace removes an NPC, an ambient
  sound or a portal at once. Where the button is then let go before the
  project's answer to that has reached the window, the Map asks for the
  thing it has just removed to be moved. The project refuses, and
  nothing is left wrong on the floor: the removal is one step of undo,
  which puts the thing back where it was. That was driven in the
  orchestrator's tests, for an NPC. By the code, the status bar then
  shows the refusal in the project's own words, with the thing's ID
  among them, which is no sentence for an author; that was read, and not
  driven. An anchor is not removed until the project has said where it
  is used, so it is moved first; its removal, which is asked about where
  something leads to it, is then a step of its own.
  ([Increment 83](0083-a-typed-name-is-asked-about.md) has Backspace
  let go of the move.)
- **Verified by** reading: no test and no line of the code is changed.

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
