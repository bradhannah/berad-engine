# Increment 73: A wall's four pieces

**Status:** Planned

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

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. The rule | In the engine's `art`: a sprite arranged as pieces, which tile and which part of it each quarter of a cell shows, and a tile put together from the quarters of others | Tests of every one of the sixteen, of the fallbacks, and of a piece drawn by hand | Planned |
| 2. Both painters | A game and the Map draw a wall's cell from its pieces by what it joins | The loading and drawing tests pass; a real-window walk reads the pieces on the Map and in a launched game | Planned |
| 3. The edit | The edit that sets a sprite's tiles carries what each piece joins | The shared test that applying and undoing restores the same data | Planned |
| 4. The Pixel editor | The four and the twelve in a strip, a piece drawn with its cuts and itself beside it, Draw it by hand and Put together again | View tests of each | Planned |
| 5. The wall | The wall's inspector and the Map's say how many pieces are drawn, and Open its pieces makes or opens them | View tests | Planned |
| 6. The words | The features entries and the vocabulary | Read against the code | Planned |
| 7. Checks | `make check`, and the real-window suite | All pass | Planned |

## Step results

Nothing is built yet.

## Changed after its author tried it

- None yet.

## Not in this increment

- **Mirrored pieces,** and **walls set to one side of their cell.**
- **A check that the four meet at the cuts.** The strip shows every piece
  as it will look.
- **Choosing the piece of one cell by hand,** and **blending where two
  kinds of wall meet.**
- **Sprites taller than a cell,** and drawing by base row.
