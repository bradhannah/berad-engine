# Increment 75: A piece's shadow stays

**Status:** Built

The pale shape behind a wall's piece, which says about where its wall goes,
now stays once the piece is painted on, showing wherever no pixel is, and a
pixel painted outside it is plainly marked. Until now the shape was shown
only while a piece was empty, and went with the first pixel. It changes the
Pixel editor's canvas for a wall's pieces, of
[increment 73](0073-a-walls-four-pieces.md). It is held to the same strict
checks as [increment 1](0001-foundation.md).

## What it proves

1. **The shadow is there for as long as it is of use:** a piece half
   painted still shows where the rest goes.
2. **Going too far is seen at once:** what is painted past the shadow is
   outlined, counted and marked on the piece's card, and is painted all the
   same.
3. **A wall that fills its cell is not shouted at:** the shadow and its
   marks can be put away.

## Decisions

Asked for by its author on 2026-12-06: "don't get rid of the shadow tiles
we use as guides when drawing walls once a wall has a pixel drawn, keep it
visible on non assigned tiles, also find a way to make it more visually
obvious when we are past the shadow (went too far)".

Chosen while building, for its author to check:

- **It is called the shadow,** its author's word, for what
  [increment 73](0073-a-walls-four-pieces.md) called the guide to an empty
  piece. A template's guides keep their name.
- **The shadow is drawn pixel for pixel:** a middle half the tile across,
  with an arm to each side the piece joins, the shape a wall with no art
  has on a map. On a tile of 24 pixels the middle is pixels 6 to 17.
- **It goes under the piece's own pixels,** over the checkerboard, so it
  shows wherever nothing is painted. Every piece with a tile of its own has
  one: the four, and any of the twelve drawn by hand.
- **Past the shadow is marked, never refused.** Each pixel painted outside
  it is outlined in red, light inside the red so it shows on any colour;
  while any is, the shadow's edge is drawn in red too, so where it was
  crossed is plain. The piece's card has a red corner, and the line under
  the canvas counts them, as "15 pixels are past the shadow, outlined in
  red. A wall keeps to its shadow."
- **The pixel under the cursor is said to be outside the shadow,** before
  anything is painted there.
- **Shadow, in the toolbar beside Grid, puts all of it away:** the shadow,
  the outlines, the edge, the corner and the count. A wall drawn to fill
  its cell, as the sample's brick is, is past its shadow nearly everywhere.
  It is there only for a wall's pieces, and is on whenever a sprite is
  opened.
- **Nothing a map, a Preview or a game shows changes.**

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. The shadow stays | The shadow under a piece's own pixels, pixel for pixel | A real-window walk shows it beside the painted half of a piece | Built |
| 2. Past the shadow | The pixels painted outside it found, outlined, counted and marked on the card | View tests of each of the four, of a piece drawn by hand and of erasing | Built |
| 3. Shadow | The toolbar's switch | A view test that nothing is said with it off | Built |
| 4. The words | The features entry and the vocabulary | Read against the code | Built |
| 5. Checks | `make check`, and the real-window walks it touches | All pass | Built |

## Step results

Not in a pull request yet.

- **The shadow stays, and past the shadow:**
  `editor/views/pixelview/shadow.go`, with `drawPieceSheet` in its
  `pieces.go`, and `drawBoard` and `drawArt` in its `sheet.go`, which draw
  a tile's checkerboard and its pixels apart so the shadow goes between
  them. Verified by `TestAPiecesShadowStays` and
  `TestEachPieceHasItsOwnShadow`. No headless test reads the canvas's
  picture back; the real-window walk does, counting the red.
- **Shadow:** `shadowBox`, placed by `layoutToolbar`. Verified by
  `TestShadowPutsTheShadowAway`.
- **The words:** the entry under Maps in
  [the editor features](../EDITOR_FEATURES.md), and Shadow in
  [the vocabulary](../VOCABULARY.md).
- **Checks:** `make check` passes. In a real window,
  `TestAPiecesShadowStaysInAWindow` paints half of Straight across's shadow
  and finds nothing past it, with the other half still showing the shadow
  in its screenshot; a box painted above the shadow is painted, counted as
  15 pixels past it, and marked in red. `TestAWallsFourPieces` passes
  unchanged. The whole real-window suite waited for its author's word, and
  was run on 2026-12-07 on `87e468f`, which holds increments 75 to 83: all
  99 walks pass, with none skipped.

## Changed after its author tried it

- None yet.

## Not in this increment

- **The shadow under the art on the strip's cards.** A card shows it only
  while its piece is empty, as before.
- **Keeping Shadow off** from one opening of a sprite to the next.
- **A rule for doors and for water like the wall's.** Its author asked for
  both on 2026-12-06. Water's is [increment 77](0077-a-grounds-edge.md);
  doors are talked through with him first.
