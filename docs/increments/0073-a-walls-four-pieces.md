# Increment 73: A wall's four pieces

**Status:** Built

A wall is drawn as four pieces, and the editor puts the other twelve
together from their quarters, so a room's corners, ends and tees look right
without sixteen drawings. Until now a wall showed one sprite in every cell,
whatever it joined. It builds on what a wall joins from
[increment 1](0001-foundation.md), the ground behind a wall of
[increment 68](0068-the-ground-behind-a-wall.md), a sprite's tiles of
[increment 70](0070-a-sprites-tiles.md) and the definitions of
[increment 71](0071-definitions.md). It is held to the same strict checks
as [increment 1](0001-foundation.md).

## What it proves

1. **Four drawings make sixteen pieces:** each quarter of a wall's cell
   comes from the one of the four that joins as that quarter does.
2. **A wall looks the same in the Map, in a Preview and in a game,** which
   all ask the engine which piece a cell shows.
3. **A wall made before looks as it did,** its one tile in every cell,
   until more pieces are drawn.
4. **Any piece can be drawn by hand,** and then is used as drawn.

## Decisions

Chosen by its author on 2026-11-29, of five ideas drawn for walls: "2 and 4
yes". Idea 2 is the ground behind a wall, built in
[increment 68](0068-the-ground-behind-a-wall.md). Idea 4 is this one: draw
four pieces, and the other twelve are put together from their quarters.

Agreed by its author on 2026-11-29, before building, as redrawn:

- **The four are Alone, Straight across, Straight down and Cross:** the
  wall that joins nothing, the one that joins east and west, the one that
  joins north and south, and the one that joins all four.
- **Each quarter of a piece comes from one of the four,** by what the wall
  joins on that quarter's two sides, the cell above or below it and the
  cell beside it: neither, from Alone; sideways only, from Straight across;
  up or down only, from Straight down; both, from Cross. A quarter always
  comes from the same corner of its source. Diagonals are not counted.
- **Before all four are drawn:** with none, the wall is its flat colour;
  with only Alone, it goes in every cell; a straight or the cross still
  missing takes its quarters from Alone.
- **Any of the twelve can be drawn by hand,** starting from the picture put
  together, and is then used as drawn. Put together again drops the hand
  drawing.
- **The Pixel editor draws a piece** with its cuts shown, itself faintly on
  the sides it joins, and the ground behind it, and lists the four and the
  twelve as each will look.
- **A wall's inspector says how many pieces are drawn,** with Open its
  pieces.
- **Left out:** mirrored pieces, walls set to one side of their cell, a
  check that the four meet at the cuts, choosing one cell's piece by hand,
  and blending where two kinds of wall meet.

Chosen while planning, for its author to check:

- **A wall's pieces are the tiles of the sprite that shows it,** arranged
  as pieces: a fourth way a sprite's tiles are arranged, beside one tile, a
  pattern and at random. So a wall made before, shown by a sprite of one
  tile, is a wall with only Alone drawn, and nothing of it changes. The
  sprite is made with the wall's name when its pieces are first opened.
- **A sprite's first tile is Alone.** Each further tile says what it
  joins.
- **A wall has no Choose… for a sprite,** as drawn: Open its pieces makes
  or opens its own.
- **The saved sprite stays version 3.** Pieces add to what
  [increment 70](0070-a-sprites-tiles.md) wrote, and nothing saved by that
  increment is read differently.
- **A cell is drawn from the tiles themselves, quarter by quarter,** not
  from sixteen pictures kept for each wall, so a piece painted shows at
  once everywhere.

Chosen while building, for its author to check:

- **Wall pieces is a fourth choice in the Pixel editor's strip,** beside
  One tile, A pattern and At random. A sprite of one tile becomes pieces
  with that tile as Alone; one of several tiles is refused until the
  others are taken away. Going back to one tile keeps the tiles.
- **Open its pieces, on a wall shown by a sprite of one tile, makes that
  sprite pieces** as it opens it, which undo takes back. On a wall with no
  sprite it makes one named as the wall, of one clear tile.
- **Drawing one of the four starts it as Alone looks,** and drawing one of
  the twelve by hand starts it as it was put together, so no map changes
  until the new piece is painted on. The button reads Draw it for the four
  and Draw it by hand for the twelve.
- **Taking one of the four away is offered too,** as Take it away: its
  quarters come from Alone again. Alone cannot be taken away.
- **A piece only put together cannot be painted on,** and says so. It is
  shown fainter on the canvas.
- **The strip names the piece in hand,** as "Corner, joins east and south
  · put together from the four". One of the four not yet drawn is fainter
  in the strip, and a piece drawn by hand has a dot.
- **The pieces are listed ends, corners, then tees.**
- **In the Map, Open its pieces is beside Show in Project** for a wall
  that has a sprite; one with none is given its pieces from the Project
  window.
- **A character shown by a sprite of pieces shows Alone.**

Not built, though planned:

- **The ground behind a piece in the Pixel editor,** with the two grounds
  chosen. The canvas shows the piece over its checkerboard.
- **Copy from… and Clear this piece,** which the wireframe drew beside the
  piece.

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. The rule | In the engine's `art`: a sprite arranged as pieces, which tile and which part of it each quarter of a cell shows, and a tile put together from the quarters of others | Tests of every one of the sixteen, of the fallbacks, and of a piece drawn by hand | Built |
| 2. Both painters | A game and the Map draw a wall's cell from its pieces by what it joins | The loading and drawing tests pass; a real-window walk reads the pieces on the Map and in a launched game | Built |
| 3. The edit | The edit that sets a sprite's tiles carries what each piece joins | The shared test that applying and undoing restores the same data | Built |
| 4. The Pixel editor | The four and the twelve in a strip, a piece drawn with its cuts and itself beside it, Draw it by hand and Put together again | View tests of each | Built, without the ground behind |
| 5. The wall | The wall's inspector and the Map's say how many pieces are drawn, and Open its pieces makes or opens them | View tests | Built |
| 6. The words | The features entries and the vocabulary | Read against the code | Built |
| 7. Checks | `make check`, and the real-window suite | All pass | Built |

## Step results

Not in a pull request yet.

- **The rule:** `engine/art/pieces.go`: `ArrangePieces`, `Sprite.Pieces`,
  `PieceTile`, `QuarterSource`, `PieceParts` and `PutTogether`. Verified by
  `TestEveryPieceComesFromTheFour`, which names all sixteen,
  `TestPiecesNotYetDrawnComeFromAlone`,
  `TestAPieceIsPutTogetherPixelForPixel` and
  `TestPiecesMustFitTheSpritesTiles`.
- **Both painters:** `Art.Pieces` in `engine/player/art.go` with `drawTop`
  in `engine/player/screen.go`, and `spriteArt.pieces` in
  `editor/views/mapview/sprites.go` with `drawTop` in its `draw.go`.
  Verified in the Map by `TestAWallShowsThePieceForWhatItJoins`. No
  headless test reads the game's picture back; the real-window walk does,
  in a screenshot.
- **The edit:** `ArrangeArgs.Pieces` in `editor/plugins/art/edits.go`.
  Verified by `TestOtherEditsMeetUndoContract`, which gives a sprite its
  pieces, changes them and takes them away.
- **The Pixel editor:** `editor/views/pixelview/pieces.go`. Verified by
  `TestAWallsPiecesAreDrawnOneAtATime` and `TestPiecesStartFromOneTile`.
- **The wall:** `editor/views/browser/pieces.go`, and the part for what is
  in hand in `editor/views/mapview/kindlist.go`. Verified in the Project
  window by `TestAWallsPieces`. The Map's Open its pieces has no test.
- **The words:** the entry under Maps in
  [the editor features](../EDITOR_FEATURES.md), and Piece in
  [the vocabulary](../VOCABULARY.md).
- **Checks:** `make check` passes. In a real window, `TestAWallsFourPieces`
  opens the pieces of the sample's wall from its inspector, draws Straight
  across red, Straight down green and Cross white, and finds on the Map a
  run across showing Straight across, a run down showing Straight down and
  the building's corner put together from all four; a launched game shows
  the red and the green too, and the saved sprite holds the four. The whole real-window suite passes: all 93 tests on `0b0d9c3`, run from a frozen copy with an empty screenshot folder in under 20 minutes. A piece
  drawn by hand, and Put together again, were not walked in a real window,
  only in the view's own tests.

## Changed after its author tried it

Its author tried it on 2026-11-29 and said: "I think we need better guides
to show us what we should be drawing in each of the boxes", "it says I
can't draw on the part I am supposed to draw on", "I think tiles 1-4 should
not be generated from each other should they?" and "I want to only draw 4,
but I need to understand WHAT 4 I am drawing". He had also made a sprite of
his own for a wall and found no way to give it to one: "How do I assign a
sprite to be of the Defintion type? How do we enforce the defintion type
when assigning?" Changed the same day, for him to try, and not yet
confirmed by him. Where these differ from what is chosen above, these hold.

- **A wall's sprite holds a tile for each of the four from the start,**
  each empty until painted on. Becoming Wall pieces makes the other three
  beside the sprite's tile in one step, and Open its pieces makes all four.
- **None of the four is made from another.** Draw it, which copied Alone
  into a piece, is gone for the four, and so is Take it away. Each is
  painted straight away.
- **An empty piece counts as not drawn.** A map shows Alone where a piece
  is still empty, as agreed for one not yet drawn, so a wall is never
  missing; nothing is copied into the piece. Whether a map should show the
  wall's flat colour there instead is asked of its author and not answered.
- **The four have their names under them,** and one still empty shows a
  guide to what goes in it, on its card and on the canvas: about where the
  wall goes, with the edges it joins across in blue. The line beside them
  says what to draw, as "Joins left and right. Draw the wall from the left
  edge to the right edge." Sides are said as up, right, down and left.
- **The twelve are headed "The editor makes these twelve from their
  quarters".** Draw it by hand and Put together again stay for them.
- **A wall has Choose… again,** beside Open its pieces. Choosing a sprite
  for any definition lists the project's sprites by whether they fit: a
  wall takes one arranged as Wall pieces, or of one tile; anything else
  takes any but a wall's pieces. One that does not fit is listed apart,
  greyed, and refused with a sentence. The check is the Project window's,
  when a sprite is chosen: a saved project is not checked.
- **Verified by** `TestAnEmptyPieceCountsAsNotDrawn`,
  `TestTheFourPiecesAreYoursToDraw`, `TestPiecesStartFromOneTile`,
  `TestAWallsPieces` and `TestASpriteIsChosenOnlyForWhatItFits`, and in a
  real window by `TestAWallsFourPieces`, which now paints each of the three
  straight away. `make check` passes. At its author's word the whole real-window suite waited until he had tried these changes; it then passed, all 93 tests on `0b0d9c3`.
- **A wall's pieces made before that day are given what they lack.** Its
  author asked of one, "Why doesn't 'Straight Across' not let me edit it?"
  Its sprite held only Alone and Cross, and the editor still waited for a
  button, Start it, before it could be painted. Taking one of the four in
  hand now gives it its tile, empty, in one step, and there is no button.
  Verified by `TestAWallMadeBeforeIsGivenTheFour`.
- **The strip shows the pieces as a small room.** Its author found his
  corners stuck out: "they stick out too far, I think there is something
  wrong with corners". They were put together as the rule says. His Alone
  was 16 pixels across and his straights 12, and the outside quarter of a
  corner comes from Alone, so it stood 2 pixels proud. The words for Alone
  had called it a post that need match nothing, which was wrong: its
  corners are the outside of every corner and the end of every wall. The
  words now say so, and the strip draws a building of four rooms, a stub
  and a post from the pieces as a map would, beside the four, so a corner
  that does not meet shows as it is drawn. No test reads the room's picture
  back; the real-window walk shows it in its screenshot.
- **Not built:** the wireframe's small plan of where the piece in hand
  goes, and a switch for the guide.

## Not in this increment

- **Mirrored pieces,** and **walls set to one side of their cell.**
- **A check that the four meet at the cuts.** The strip shows every piece
  as it will look.
- **Choosing the piece of one cell by hand,** and **blending where two
  kinds of wall meet.**
- **Sprites taller than a cell,** and drawing by base row.
