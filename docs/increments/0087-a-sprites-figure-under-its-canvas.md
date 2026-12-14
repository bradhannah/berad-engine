# Increment 87: A sprite's figure under its canvas

**Status:** Built

While a sprite that sits in a figure is drawn, the Pixel editor shows its
figure under the canvas: a small board of the figure's eight slots, laid
out as the figure's own tab lays them. A click on another slot brings its
sprite forward in a tab of its own, and an empty slot offers a new sprite,
so the drawings of one character are a click apart. Used by names the
figure and the slot, with a button that shows the figure. A sprite in no
figure shows nothing new. The board is a way to move about and to fill
empty slots; which sprite a slot holds is still set in the figure's tab. It
builds on the figure of [increment 86](0086-a-characters-figure.md) and the
strip under the canvas of [increment 70](0070-a-sprites-tiles.md). It is
held to the same strict checks as [increment 1](0001-foundation.md).

## What it proves

1. **Every other slot is a click away:** a click on a slot of the board
   opens the sprite it holds, in a tab of its own, and changes nothing.
2. **An empty slot is filled where it is seen:** a click on one offers New
   sprite here, which makes a sprite named for the slot, puts it in the
   figure and opens it, as one step of undo.
3. **A sprite says where it sits:** Used by lists the figure and the slot,
   and Show the figure opens the figure.
4. **A sprite in no figure shows nothing new.**
5. **It fits the window:** the board is beside the strip's first line where
   there is room and under the strip's controls where there is not, and the
   tile is fitted to its canvas again when the board comes or goes.

## Decisions

Agreed by its author on 2026-12-13, before building, from the wireframes of
[increment 86](0086-a-characters-figure.md): with the figure in a tab of
its own, the Pixel editor shows a sprite's figure under the canvas. As
drawn for him: a click on a slot brings its sprite forward; an empty slot
offers New sprite here; a sprite used by two figures says which one it is
showing, its heading becoming a small list; it is not a second place to set
the figure; and a sprite in no figure shows nothing new.

Chosen while building, for its author to check:

- **The board is two rows of four,** Stand and Walk by south, west, north
  and east, as the figure's tab has them and smaller. It is at the right of
  the strip's first line where the window is wide enough, and under the
  strip's own controls where it is not.
- **Its heading is Its figure and the figure's name.** The words "click a
  slot to go to it" drawn beside it are a tip under the pointer instead,
  which says for each slot what it holds and what a click does.
- **The sentence "This sprite is Walk · Facing east of Hero." is not
  built,** nor the muted line saying what uses the figure. Used by lists
  "Hero · Walk · Facing east" first, before what the sprite itself shows,
  and the slot the sprite sits in has the selection's outline on the board.
- **A click on an empty slot opens a menu of one item, New sprite here,**
  under the slot, rather than making a sprite at once.
- **A click on the slot the sprite itself sits in** only says so in the
  status bar.
- **A slot whose sprite was deleted** says so, in its tip and when
  clicked, and goes nowhere.
- **Show the figure opens the figure's tab** and leaves its slot in hand as
  it was.
- **A sprite in several figures** shows the first, in the order of the
  Project window, until another is chosen from the list in its heading.
  The choice lasts while the tab is open and is not saved.
- **New sprite here is undone from the tab it was chosen in,** the Pixel
  editor's. It makes the same sprite, by the same name, as the figure's tab
  does.
- **The tile is fitted to its canvas again when the board comes, goes or
  moves,** since the strip is then of another height, as it is fitted when
  a sprite's tiles are arranged another way
  ([increment 77](0077-a-grounds-edge.md)).
- **The readout's sentence is cut short** where it would run into the
  tile's size beside it. Found in a small window, where the two overlapped.
- **Used by still does not list NPCs,** as increment 85 found.
- **What the two tabs share is one package,** `editor/views/figureart`: the
  slots' pictures, what a slot holds and shows, and New sprite here.

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. What both tabs share | The slots' pictures, what a slot holds and shows, the making of a sprite for a slot, in a package of their own | The figure's tab passes its tests unchanged | Built |
| 2. The board | The board under the canvas: its place, its slots, a click, the menu of an empty slot, the list of figures and the tips | View tests of each | Built |
| 3. Used by | The figure and the slot first in Used by, and Show the figure | A view test | Built |
| 4. Checks | `make check`, and the real-window walks it adds or touches | All pass | Built |

## Step results

Not in a pull request yet.

- **What both tabs share:** `figureart.SlotArt`, `figureart.Holding`,
  `figureart.SetSlot` and `figureart.MakeSprite`. The figure's tab keeps
  its eight tests, unchanged.
- **The board:** `TestASpriteInNoFigureShowsNothingNew`,
  `TestASpritesFigureIsUnderTheCanvas`, `TestAnEmptySlotOffersANewSprite`,
  `TestASpriteInTwoFiguresChoosesWhichToShow`,
  `TestTheFiguresBoardFitsTheStrip`,
  `TestTheTileIsFittedAgainWhenTheBoardComes` and
  `TestASlotSaysWhatAClickDoes`. Two of them were seen to fail with the
  code broken on purpose: a click that opens nothing, and a board that is
  never beside the strip.
- **Used by:** in `TestASpritesFigureIsUnderTheCanvas` and
  `TestASpriteInTwoFiguresChoosesWhichToShow`.
- **Checks:** `make check` passes. `TestAFigureInAWindow`, a new
  real-window walk for the two increments, makes a figure in the sample
  from New ▾, makes a sprite for standing south with New sprite here and
  paints a mark on its left, then makes one for standing east, pastes the
  first there and flips it. Under that sprite's canvas it finds the
  figure's board, makes a sprite for walking north from the empty slot's
  menu and goes back to the first sprite by a click on its slot. The
  figure's board and its stage then show east's sprite turned over for
  west, and so does a game launched with the figure set to show the player.
  `TestAFigureFitsASmallWindow` saves the figure's tab and the Pixel
  editor's board in a small window with text at 150%, to be looked at.
  With those two, 49 of the real-window walks were run, the ones that touch
  what the two increments changed: the Pixel editor, the Project window,
  NPCs on a Map and in a workflow, a Preview and a launched game. All 49
  pass at the window's usual size. In the small
  window with text at 150%, 38 of them pass. The other 11 are walks written
  for the usual window, which fail there on `main` in the same way, as
  [increment 61](0061-views-fit-a-small-window.md) found of such walks:
  `TestThePondIsMendedInAWindow`, `TestAGroundsEdgeInAWindow`,
  `TestWorkflowRandomWalk`, `TestNPCFollowsItsWorkflow`,
  `TestFindingByWords`, `TestAWallsFourPieces`,
  `TestAPiecesShadowStaysInAWindow`, `TestViewsOpenAsTabs`,
  `TestQuickOpenFromAMap`, `TestTextAndControlsScale` and
  `TestShopkeeperServesACustomer`. The whole real-window suite has not been
  run on these increments.
- **On its author's project:** on the throwaway copy of his project that
  [increment 86](0086-a-characters-figure.md) describes, opened as he had
  left its window, with text at 110%, the Pixel editor showed the board
  under the strip's controls, his four drawings in its Stand slots and the
  same, pale, in its Walk slots. A click on the slot of the sprite being
  drawn said so, and Used by named the figure and the slot.

## Not in this increment

- **Setting a slot from the Pixel editor,** which stays in the figure's
  tab.
- **Listing the NPCs a sprite shows** in the Pixel editor's Used by.
- **Frames and their timing,** as [increment 86](0086-a-characters-figure.md)
  leaves them.
