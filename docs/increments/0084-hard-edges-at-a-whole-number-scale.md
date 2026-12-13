# Increment 84: Hard edges at a whole-number scale

**Status:** Judged by its author on 2026-12-12

A game drawn at a whole number of times its screen now shows every pixel
as a block of one colour. Until now it was smoothed there, so a game looked
fuzzy at exactly the size its own window opens at, and less so at a size in
between. The rule was settled already: [increment 14](0014-launch.md) says
"a whole-number scale is drawn as it is". The code kept it only at the
screen's own size. A game's own window, which
[increment 62](0062-a-game-runs-on-its-own.md) opens at a whole number of
times the screen, showed the fault every time it opened.
Its author found it on 2026-12-12: "the game looks low quality and fuzzy
when I play". It is held to the same strict checks as
[increment 1](0001-foundation.md).

## What it proves

1. **A whole number of times has hard edges:** where the room is a whole
   number of times the game's screen, each of the game's pixels is a block
   of one colour. A game's own window is such a room when it opens.
2. **A size in between is as it was:** the screen is enlarged by the next
   whole number with hard edges and then shrunk to fit smoothly, so only
   the pixels' edges soften. The picture there is the same as before, to
   the pixel.
3. **Nothing else behaves differently:** `make check` passes, and so do
   the real-window walks that draw a game.

## Decisions

Agreed by its author on 2026-12-12, before building:

- **The rule of increment 14 stands, and the code is brought to it.** The
  fault was shown to its author in a picture of a game as it was beside
  the same game with hard edges. Asked whether to fix it, its author
  answered "Yes, fix it".

Chosen while building, for its author to check:

- **A size in between is left alone.** A window dragged to another size,
  or made as large as the display, is seldom a whole number of times the
  screen. It keeps the softened edges settled on 2026-10-31.
- **The Play tab gets the same,** since it draws through the same code. A
  tab is seldom a whole number of times the screen, so it will rarely show.
- **What is said is not part of this.** A line in a bubble and the box are
  drawn over the game's screen in the window's own pixels, as before, so
  their letters are finer than the game's pixels.
- **How a scale is reached is worked out in one place,** `fitting`: the
  whole number the screen is enlarged by, and what that is then shrunk by.
  A whole-number scale is shrunk by nothing, and only a shrinking is ever
  smooth. Before, one condition stood for both "enlarged" and "shrunk".

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. The fit | `fitting`, and `present` drawing by it | A test of whole-number scales and of scales in between | Built |
| 2. A game's own window | The walk of the sample in its own window looks at its pixels | It finds every pixel of the game a block of one colour | Built |
| 3. The fault put back | The smoothing put back in the code | The test and the walk each fail | Built |
| 4. The words | The features entry and the README | Read against the code | Built |
| 5. Checks | `make check`, and the real-window walks that draw a game | All pass | Built |

## Step results

Not in a pull request yet.

- **The fit:** `fitting` and `present` in `engine/player/screen.go`.
  `TestAWholeNumberScaleIsNotSmoothed` in `engine/player/screen_test.go`
  asks for scales of 1, 2, 3, 4, 8 and 16, which are enlarged by
  themselves and shrunk by nothing; for 0.7, 1.5, 3.289, 4.013 and 5.038,
  which are enlarged by the next whole number and shrunk by less than 1 to
  the scale asked for; and for a room with no size, a scale of 0, where
  nothing is divided by nothing.
- **A game's own window:** `TestPlayerPlaysTheSampleFromItsFolder` in
  `editor/cmd/berad-editor/player_test.go` now reads its picture of the
  sample upstairs, where nobody speaks. The window is a whole number of
  times the screen of 456 by 264, and none of the game's 120,384 pixels is
  shown as anything but a block of one colour. It passed on a display of
  one pixel to a point, where the window opened at 4 times the screen,
  and on one of two pixels to a point, where it opened at 6 times in the
  display's pixels.
- **The fault put back:** with `present` smoothing whatever is not drawn
  at its own size, as before, the walk fails: 2,643 of the 120,384 pixels
  are not one colour. With `fitting` answering a whole-number scale as
  the screen grown in one smooth step, the test fails for each whole
  number but 1; with its whole-number case taken out, it fails for the
  room with no size. The test holds the sums and only the walk sees the
  picture, so each guards its own half.
- **A size in between, to the pixel:** a throwaway program, not kept,
  opened the sample in windows of three sizes with the engine as it was
  and with this change, and photographed it upstairs. At 6.579 and 10.076
  times the screen the two pictures are the same file, byte for byte. At 8
  times, 2,643 pixels were not one colour before and none are after.
- **Nowhere else:** every other place that fits a picture, in the editor's
  own widgets, the Project window, the Map and the Pixel editor, already
  smooths only what it makes smaller. The Workflow canvas smooths its zoom
  except at a whole number of times, where it already keeps hard edges.
- **The words:** the entry on Launch under Preview, testing and validation
  in [the editor features](../EDITOR_FEATURES.md).
- **Checks:** `make check` passes. In a real window the nine walks that
  draw a game pass: `TestPlayerPlaysTheSampleFromItsFolder` in a window of
  its own, and in the Play tab `TestLaunchPlaysTheSample`,
  `TestPlayFromHere`, `TestMovingThePlayer`,
  `TestAPortalLeadsToAnotherZone`, `TestAGroundsEdgeInAWindow`,
  `TestOtherLayersInAWindow`, `TestAWallsFourPieces` and
  `TestASpritesTilesAsAPattern`, on a display of two pixels to a point.
  The whole real-window suite waited for its author's word, and was run
  on 2026-12-12 on `415b431`, the commit that holds the change, on the
  same display: all 99 walks pass, with none skipped, in about 22
  minutes.

## Changed after its author tried it

Tried by its author on 2026-12-12, after it merged. Asked how the game
looked, its author answered "Looks sharp". Nothing was changed.

What was tried was a game in a window of its own, which opens at 6 times
the screen on the display it was tried on, one of two pixels to a point.
That display was set to show more than its panel holds: the system draws
it at two pixels to a point and then shrinks the whole picture to 0.84 of
its size, whatever the engine draws. It is a display of the kind in the
note below on a display whose own scale is not a whole number. A walk
reads a window's pixels before the system shrinks them, so only an eye
can judge there, and to its author's eye the game was sharp.

## Not in this increment

- **A window kept to whole numbers of times the screen.** At a size in
  between, the edges soften as settled on 2026-10-31. Whether a game's
  window should instead hold to whole numbers, with bars around, is for
  its author.
- **A display whose own scale is not a whole number.** There a window
  that opens at a whole number of times the screen may not be one in the
  display's pixels, and its edges would soften as at any size in between.
  Not looked at: the walk ran only on displays of one and of two pixels
  to a point.
