# Increment 70: A sprite's tiles, as a pattern or picked at random

**Status:** Built

A sprite can hold several tiles, and says how a cell of a map chooses among
them: one tile, as before; a repeating pattern, laid in a grid; or one
picked at random for each cell. So one grass can have variety, in the Map
and in a game alike, with nothing set on any cell. Until now a sprite was
one tile, the same in every cell. The Pixel editor arranges the tiles in a
strip under its canvas, and paints a pattern as one picture. It builds on
the Pixel editor of [increment 11](0011-drawing-tiles.md), the sprites that
show stand-ins from [increment 14](0014-launch.md) and the game runtime of
[increment 62](0062-a-game-runs-on-its-own.md). It is held to the same strict
checks as [increment 1](0001-foundation.md).

## What it proves

1. **A pattern repeats from the zone's origin:** the cell at a column and
   row shows the tile at that column and row within the grid, to the left
   of and above the origin as to the right and below.
2. **A random pick never changes by itself:** each cell's tile comes from
   its position and the arrangement's number, the answers are held by a
   test, and painting a cell again never moves it. Shuffle moves them all.
3. **The Map and a game show the same tile on the same cell,** from one
   rule in the engine.
4. **A pattern is painted as one picture:** a stroke across two of its
   tiles paints each in its own document and undoes as one step.
5. **Changing how the tiles are arranged keeps them,** and making a tile,
   giving it to the sprite and taking one away are one step of undo each.
6. **A sprite saved before opens unchanged.**

## Decisions

Asked for by its author on 2026-11-28, in his words: "Multiple grass types
(ground types?) to show variety". The agreed features already had a sprite
listing alternatives with weights, each cell picking one from its position.

Proposed by its author on 2026-11-29, on seeing a first wireframe of those
alternatives: "I imagine I can either give it a grid and then it will
automatically mod % to make the pattern repeat, and allow a 'random option'
too, which is mutually exclusive to the mod% option". The row was redrawn to
that and he accepted it the same day: "yup looks good".

Agreed by its author on 2026-11-29, before building, as redrawn:

- **A sprite's tiles are one tile, a repeating pattern, or one picked at
  random; only one of the three at a time.** (Rejected by him: a pattern
  and random together.)
- **A pattern is a grid up to 8 by 8, counted from the zone's 0,0,** so two
  strokes far apart still line up, and it is painted as one picture with
  its repeats shown faintly round it.
- **Each tile picked at random has a number, how often it is picked beside
  the others. Shuffle gives a new arrangement, for every map that uses the
  sprite; painting never reshuffles.**
- **Changing between the three keeps the tiles.** From a pattern to random,
  every tile gets the number 1; from random to a pattern, the tiles are
  laid in one row. Making a pattern smaller takes tiles away, the status
  bar names them, and undo brings them back.
- **Left out:** choosing the tile of one cell by hand; tiles that move;
  characters and other things placed one at a time, which show the first
  tile.

Chosen while building, for its author to check:

- **The first tile is the sprite's own,** what a character shows and what
  one tile means; the others follow it in order.
- **At most 12 tiles can be picked at random,** as many as the strip lists;
  a tile's number is from 1 to 9. A pattern can be 64 tiles.
- **The strip's three choices read "One tile", "A pattern" and "At
  random",** under "Tiles in this sprite · A cell of a map shows".
- **A sprite showing one tile keeps its others,** listed as cards, so going
  back to a pattern or to random has them.
- **+ Tile adds a clear tile; Copy this one adds a copy of the tile in
  hand.** Either is taken in hand.
- **A fill stays on the tile pressed.** It does not run from one tile of a
  pattern into the next; the Pencil and the shapes do cross.
- **A tile picked at random is drawn alone,** with the tiles its eight
  neighbours pick shown faintly round it.
- **Behind a wall, a ground's pattern carries on:** the wall's cell chooses
  the tile, as any cell does.
- **Tiles are named Tile 1, Tile 2 and so on within their sprite.**

Found while building:

- **A window lost touch with a document that was deleted and made again.**
  The orchestrator drops a deleted document's subscribers, and a window
  that had subscribed never asked again, so after undo and redo of making a
  tile the Pixel editor painted on it and saw nothing. The Pixel editor and
  the Map now forget a subscription to art that has gone, and ask afresh
  when it is back. Other views that subscribe to documents which can be
  deleted and restored were not changed.

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. The sprite | Further tiles, the three arrangements, the rule for which tile a cell shows, the saved format's version 3 | Tests of a pattern at and beyond the origin, of random picks held to known answers, of what the tiles must satisfy, and of a sprite saved before | Built |
| 2. Both painters | A game loads every tile of a sprite and draws the one each cell chooses; the Map does the same | The loading and drawing tests pass; a real-window walk counts both tiles' colours on the Map and in a launched game | Built |
| 3. The edit | One kind of edit sets a sprite's tiles and how they are arranged | The shared test that applying and undoing restores the same data | Built |
| 4. The canvas | A sheet of tiles: a pattern's grid painted as one picture, strokes and shapes split by tile, the tiles beside it shown faintly | Tests that a stroke across two tiles paints each in one gesture, and the Pixel editor's earlier tests unchanged | Built |
| 5. The strip | The three choices, a pattern's size, the cards of tiles picked at random with their numbers, add, copy, remove, shuffle, and the field | Tests of each, of what is said, and of the tiles made and deleted with the sprite's change in one gesture | Built |
| 6. The words | The features entry and the vocabulary | Read against the code | Built |
| 7. Checks | `make check`, and the real-window suite | All pass | Built |

## Step results

Not in a pull request yet.

- **The sprite:** `Sprite.More`, `Arrange`, `Across`, `Weights`, `Shuffle`,
  `IndexAt` and `TileAt` in `engine/art/sprite.go`. Verified by
  `TestAPatternRepeatsFromTheOrigin`, `TestRandomPicksAreFixed` and
  `TestSpriteTilesMustFitHowTheyAreArranged`.
- **Both painters:** `Loaded.Sprites` in `engine/gameload`, `Art.ImageAt`
  in `engine/player/art.go` and `spriteArt.imageAt` in
  `editor/views/mapview/sprites.go`. No headless test reads a picture back;
  the real-window walk does, in screenshots.
- **The edit:** `art.sprite.arrange` in `editor/plugins/art/edits.go`,
  verified by `TestOtherEditsMeetUndoContract`.
- **The canvas:** `editor/views/pixelview/sheet.go`, and `State.changes`,
  which now splits a stroke's pixels by tile. Verified by
  `TestASpriteBecomesAPatternPaintedAsOnePicture`.
- **The strip:** `editor/views/pixelview/tilestrip.go`. Verified by
  `TestASpriteBecomesAPatternPaintedAsOnePicture`, `TestTilesPickedAtRandom`
  and `TestChangingHowTilesAreArrangedKeepsThem`.
- **The words:** the entries under Tiles and sprites in
  [the editor features](../EDITOR_FEATURES.md), and Pattern and Arrangement
  in [the vocabulary](../VOCABULARY.md).
- **Checks:** `make check` passes. In a real window,
  `TestASpritesTilesAsAPattern` makes a pattern of two tiles, undoes and
  redoes its widening, paints across both tiles and undoes that, and finds
  both tiles' colours, about as much of each, on the Map and in a launched
  game. The whole real-window suite passes: all 93 tests on `0b0d9c3`, run from a frozen copy with an empty screenshot folder in under 20 minutes.
  Tiles picked at random were not walked in a real window, only in the
  view's own tests.

## Changed after its author tried it

- **The Pixel editor's tab closed when a sprite stopped picking its tiles at
  random** (2026-11-29). A frame lays the strip out and then draws it, and
  read the sprite from the window's copy both times; an edit arriving
  between the two left cards laid out for tiles picked at random to be
  drawn for a sprite that no longer had their numbers. The strip is now
  drawn, and takes input, for the sprite it was laid out for. Verified by
  `TestTheSpriteChangesWhileItIsDrawn`, which changes the sprite after each
  view of it in a frame and fails on the code as it was. The view tests'
  documents never change part-way through a frame, and the real-window
  walk of this increment arranges a pattern, not tiles picked at random,
  so neither met it. Other views were not checked for the same fault.

## Not in this increment

- **Choosing the tile of one cell by hand,** which the agreed alternatives
  call pinning.
- **A pattern and random together,** such as a random pick among whole
  patterns.
- **Tiles that move.** Animation is its own agreed feature.
- **A sprite bigger than a cell,** whose tiles would also be a grid, drawn
  once rather than repeated.
