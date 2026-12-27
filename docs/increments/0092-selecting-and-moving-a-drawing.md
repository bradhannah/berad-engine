# Increment 92: Selecting and moving a drawing

**Status:** Judged by its author on 2026-12-22

The Pixel editor has a Select tool. A click on a drawing selects all of it,
every painted pixel that touches; a drag selects what is painted in a box.
What is selected moves as one, a pixel at a time by the arrow keys or freely
by dragging it, past the tile's edge and back too, so a character is given
a second frame and lifted a pixel there in four presses, where it took
painting each pixel that changes. Cut joins Copy, Paste and the two flips
in the left panel, each button shows its key, and all five act on what is
selected. It builds on the frames of
[increment 90](0090-each-tiles-own-frames.md) and on Copy, Paste and the
flips of [increment 85](0085-a-characters-facings.md). It is held to the
same strict checks as [increment 1](0001-foundation.md).

## What it proves

1. **A click selects a whole thing** and a drag a box, and selecting paints
   nothing.
2. **What is selected moves as one,** and stays selected. What it passes
   over comes back when it moves on.
3. **Nothing is lost at the edge until it is let go.** Pixels moved past it
   show faintly, are counted, and come back when they are moved back.
4. **Each press or drag is one step of undo,** and what is selected follows
   an undo and a redo.
5. **Cut, Copy, Paste and the flips act on what is selected.** What is
   pasted lands where it was cut or copied from, in another frame or
   another sprite, and is selected.
6. **It works across a pattern's tiles** as on one, and keeps to what a
   sprite's template allows.
7. **It fits a small window.**

## Decisions

Agreed by its author, before building:

- **A drawing is selected and moved whole.** On 2026-12-13 its author asked
  for "a rectangle select and a solid thing select (magic) tool", to
  "easily select my hero sprite and move it upward in a second cell so I
  can animate the movement up and down".
- **One Select tool: a click for a thing, a drag for a box,** as the Map's
  Select works. On 2026-12-22 its author was shown two tools, one tool
  with a choice of two under it, and this, and chose "C, click or drag".
- **What is selected can go past the tile's edge.** Asked the same day
  whether it stops there, its author chose "Go past": the part past the
  edge shows faintly, comes back if it is moved back, and is lost on
  letting go, which undo takes back.
- **Cut, Copy and Paste have the keys every program gives them,** and Cut
  is new: "copy and paste should ue ctrl(cmd)+c and v - and add a cut too".
  Copy and Paste had the keys since increment 85, and no button showed
  them. The keys are Cmd+X, Cmd+C and Cmd+V, with Ctrl in place of Cmd away
  from a Mac.

Chosen while building, for its author to check:

- **A thing is every painted pixel that touches the one clicked, and those
  that touch them,** whatever their colours, corner to corner as well as
  side by side. On a tile painted all over that is the whole tile. A click
  on a clear pixel selects nothing and lets go of what was selected.
- **A press on what is selected drags it; a press anywhere else begins a
  new box or a click.** So a drawing is clicked first and then dragged. A
  box is dragged by any of it, a clear pixel too.
- **An arrow key moves what is selected one pixel.** The repeats of a key
  held down are one step of undo together.
- **It is painted where it is as it moves,** so the frames' cards, a map
  and a figure's board show it at once, and what lies under it is kept
  apart until it is let go. What it covers when it is let go is gone, and
  undo brings it back.
- **A box stays a box as it moves.** Its clear pixels move nothing and
  cover nothing.
- **Escape, a click on a clear pixel, another tool or another frame lets
  go.** Escape in the middle of a drag puts back what was dragged, by
  undoing the drag, and leaves it selected. Where letting go loses pixels,
  the status bar says how many, together with what was selected or pasted
  next.
- **What is selected follows undo and redo:** it is wherever the drawing
  now has it. Undone past where it was selected, or painted over in another
  window, it is let go, after a sixth of a second in case the rest of an
  undo is still on its way.
- **A pattern is one picture,** as it is to paint on: a thing is selected
  and moved across its tiles, and the edge is the pattern's own.
- **Pixels moved where a template allows no painting** are treated as those
  past the edge are: painted nowhere, shown faintly, counted, and back when
  they are moved back.
- **What is pasted lands where it was cut or copied from,** over what is
  there, selected, with Select in hand. Copied from another tile of a
  pattern than a sprite has, it lands at the same place on the tile the
  sprite shows.
- **With nothing selected, Cut, Copy, Paste and the flips act on the tile
  in hand as a whole,** as they did. Cut then copies the tile and clears
  it, as one step of undo.
- **A flip turns what is selected over within the box round it,** so it
  stays where it is.
- **Select is first in the list of tools, under a heading of its own, with
  the key S,** as in the Map.
- **The five buttons stand one under another, each with its key,** under a
  heading that says what they act on: "WHAT IS SELECTED" or "THE TILE IN
  HAND". Copy and Paste were side by side, with no room for a key. In a
  short window the buttons close up and are less high.
- **The outline is blue with a white edge,** so it shows on any colour. It
  runs round the thing's own pixels, or round the box.
- **While the frames play, nothing shows as selected,** since the frame it
  is on is not the one showing. It is still selected when they stop; an
  arrow key stops them, as a press on the canvas does, and moves nothing.

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. Selecting | The tool, the click and the box, and letting go | View tests | Built |
| 2. Moving | The arrow keys and the drag, what lies under, the edge, templates and patterns, undo and redo | View tests | Built |
| 3. Cut, Copy, Paste and the flips | Each on what is selected, the clipboard with its place, Cut of a whole tile | View tests | Built |
| 4. What it looks like | The outline, the faint pixels, the five buttons, the lines under the canvas and in the status bar | A layout test and a look | Built |
| 5. Checks | `make check`, the real-window walks it adds or touches, and a look at a copy of its author's project | All pass | Built |

## Step results

In [pull request 65](https://github.com/bradhannah/berad-engine/pull/65).

- **Selecting:** `TestAClickSelectsAWholeThingAndTheArrowsMoveIt` clicks a
  drawing of two colours, part of it touching only at a corner, and has all
  of it, with nothing painted. `TestADragBeginningElsewhereSelectsABox` has
  what is painted in a box and nothing else.
  `TestAPiecePutTogetherIsNotSelectedFrom` finds nothing to select on a
  wall's piece that is put together from the others, and is told so.
- **Moving:** by the arrow keys in the first of those tests and in
  `TestAHeldArrowKeyIsOneStep`, and by dragging in
  `TestADragMovesWhatIsSelectedAsOneStep`.
  `TestWhatIsPassedOverComesBack`, `TestPastTheEdgeAndBack`,
  `TestWhatTheTemplateDoesNotAllowIsNotPainted` and
  `TestSelectAcrossAPattern` move a drawing over another, past the edge,
  where a template allows no painting, and over a pattern's tiles.
  `TestUndoKeepsWhatIsSelectedWhereItIs` undoes, redoes and paints over it
  from elsewhere, and `TestEscapePutsBackWhatIsBeingDragged` gives up a
  drag. `TestAnArrowStopsTheFramesAndMovesNothing` presses an arrow key
  while the frames play.
- **Cut, Copy, Paste and the flips:** `TestCutCopyAndPaste`,
  `TestPasteLandsInTheSamePlaceInAnotherFrame`,
  `TestAFlipTurnsOverWhatIsSelected` and
  `TestCutWithNothingSelectedTakesTheWholeTile`. The tests of increment 85
  for a whole tile pass, one with the words of its refusal changed, which
  now name Cut.
- **What it looks like:** `TestThePanelsButtonsFitAShortWindow` finds the
  five buttons clear of each other and of the status bar with a rectangle's
  choice above them, in the space a window of 1200 × 832 leaves with text
  at 150%. The first look at that window found the last button under the
  status bar, which the test had missed: it gave the view more height than
  the window does. The buttons now get less high there, and the test uses
  the window's own height.
- **A review before the pull request** found five faults, each now with a
  test that failed first.
  - An undo of a drag, or of a step across a pattern's tiles, reaches the
    window a paint at a time, and a frame between two of them could let go
    of what was selected
    (`TestAnUndoThatArrivesInPartsKeepsWhatIsSelected`).
  - Escape in the middle of a drag that had painted nothing, all of it being
    past the edge, undid the step before the drag
    (`TestEscapeUndoesOnlyTheDrag`).
  - What was lost by letting go was said, and at once covered by what was
    selected or pasted next (`TestWhatIsLostIsSaidWithWhatFollows`).
  - Cut, Paste and the flips worked by their keys while a box was being
    dragged out (`TestNothingIsCutWhileABoxIsDraggedOut`).
  - An arrow key held down through an undo went on with the step undone
    (`TestAnArrowKeyHeldThroughAnUndoStartsAStep`).
- **Checks:** `make check` passes. Twelve changes were seen to fail tests
  with the code broken on purpose, among them pixels that touch at a corner
  left out, a drawing that leaves a trail, an undo that what is selected
  does not follow, every move of a drag a step of its own, and pixels lost
  past the edge without a word. `TestSelectMovesADrawingInAWindow`, a new
  real-window walk, draws a figure of two colours, gives it a second frame,
  selects it there with a click and moves it by an arrow key and by a drag
  past the tile's edge, undoes and redoes, lets go and undoes that, selects
  the head with a box, cuts it, pastes it in the first frame, and reads the
  two saved frames. `TestSelectFitsASmallWindow` works in a small window
  with text at 150%. Their six pictures were looked at, as earlier runs of
  the same walks took them, before the last changes to the lines under the
  canvas. With those two, all twenty real-window walks that open the Pixel
  editor were run, and all pass. Select was also looked at on a copy of its
  author's project: a character of 165 pixels selected with one click,
  moved up a pixel in a second frame, past the edge and back, and played,
  and at 150% dragged off two edges, cut, pasted and flipped. The whole
  real-window suite was not run while this was built.
- **The whole suite, twice:** at its author's
  word, on 2026-12-22, it was run on `20c051b`, the last commit that changes
  code. `TestSelectMovesADrawingInAWindow` was first run ten times over, and
  passed each time. Of all 111 real-window walks 110 passed, and none was
  skipped. `TestLanesRunTogether` failed: Watch did not show a lane at work
  in the ten seconds the walk gives it. That walk opens no sprite, and this
  increment changes nothing outside the Pixel editor. Run again it passed
  each time, 8 times on this branch and 26 on `main`, with 24 fixed seeds
  between them. The whole suite was then run a second time on the same
  commit, and all 111 passed, none skipped, in about 22 minutes. So the
  failure was not made to happen again, and its cause is not known. Select
  was looked at once more on the copy after the review's fixes.

## Changed after its author tried it

Tried by its author on 2026-12-22, on a copy of its author's project, in an
editor built from the branch that was merged. Asked whether Select works the
way its author wants, its author answered "yes it does". Nothing was
changed. What was chosen while building, listed above, was not gone through
point by point.

## Not in this increment

- Moving the same thing in several frames at once.
- Turning what is selected by a quarter, or making it larger or smaller.
- Selecting by colour, adding to what is selected, or selecting everything
  with a key.
- Removing what is selected with Backspace. Cut takes it off, and keeps it
  on the clipboard.
- **Paste linked,** which shares one tile between two places, agreed on
  2026-10-25, stays for later.
