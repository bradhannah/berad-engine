# Increment 89: A sprite's arrangement, chosen when it is made

**Status:** Built

How a cell of a map chooses among a sprite's tiles is chosen when the
sprite is made, and then stays: one tile, a pattern, one picked at random,
a wall's pieces or a ground's. New in the Project window asks which. In the
Pixel editor the row of five choices is gone: the first line of the strip
under the canvas says what the sprite is and holds the controls of its
arrangement, and only a sprite of one tile has Make it…, which makes it one
of the other four, once. It builds on the tiles of
[increment 70](0070-a-sprites-tiles.md), a wall's pieces of
[increment 73](0073-a-walls-pieces.md), a ground's of
[increment 77](0077-a-grounds-edge.md) and the strip as
[increment 87](0087-a-sprites-figure-under-its-canvas.md) left it. It is
held to the same strict checks as [increment 1](0001-foundation.md).

## What it proves

1. **A sprite is made arranged.** New ▾ › Sprite, New sprite in a
   right-click menu and the Sprites' [+] each list the five, and the sprite
   is made with the tiles it starts with, as one step of undo.
2. **The strip says what a sprite is,** and has no row of choices.
3. **A sprite of one tile grows once.** Make it… lists the other four. Its
   tile becomes the first of a pattern, the first of those picked at
   random, or the piece Alone, and undo takes it back.
4. **After that an arrangement stays,** with one exception: a wall's pieces
   that a ground shows can still be made a ground's.
5. **Tiles left behind can be taken away.** A sprite of one tile that
   carries others says which, and Take the others away deletes them.
6. **It fits a small window.**

## Decisions

Agreed by its author on 2026-12-13, before building:

- **A sprite's arrangement is fixed when the sprite is made, and a sprite
  of one tile can grow once.** He wrote: "when I am bouncing between One
  tile, a pattern etc - it gets messy because artifacts from stick from the
  other. I wonder if we select up front when we create a sprite and don't
  let it change?" Shown three ways weighed, changing it freely as before,
  fixing it outright, and fixing it but for a sprite of one tile, he chose
  the third. It takes back what he agreed on 2026-11-29 for
  [increment 70](0070-a-sprites-tiles.md), that changing between the three
  keeps the tiles.
- **The strip under the canvas has two rows:** the top one says what the
  sprite is and holds its tiles, and the one under it is for the frames of
  the tile in hand. He chose it from three samples, having said the strip
  "may need an overall redesign to fit in animation, but also becuase it's
  a bit ugly". This increment builds the top row. Frames are not built.

Chosen while building, for its author to check:

- **New lists the five beside Sprite,** by name: One tile, A pattern,
  Picked at random, A wall's pieces, A ground's pieces. They were drawn for
  him with a line of words and a small picture each, which a menu here does
  not have. The Sprites' [+] opens the same five where it was pressed.
- **A pattern's size is not asked.** It was drawn as "A pattern…". A
  pattern starts as one tile and is sized in the strip, as before.
- **A sprite made picked at random starts with one tile,** picked every
  time, and others are added in the strip.
- **A wall's pieces are made with four empty tiles and a ground's with
  five,** as Open its pieces already makes a wall's.
- **A sprite drawn to a template is made one tile,** and so is New sprite
  here in a figure.
- **A wall's pieces that a ground shows can still be made a ground's
  pieces,** by a button of its own on the strip's first line, which keeps
  the four and adds Middle. He was told only that a ground's pieces can no
  longer become a wall's. A project made before
  [increment 77](0077-a-grounds-edge.md) can hold a ground shown by a
  wall's pieces, and without the button such a ground could get its Middle
  only from a new sprite.
- **A sprite left a pattern of one tile, or one tile picked at random,
  before this increment stays so.** It draws and shows as one tile does,
  but its strip says what it is, and nothing here takes it back to one
  tile.
- **A sprite of one tile that carries others keeps them until its author
  takes them away.** Before this increment, setting a sprite back to one
  tile kept its others. The strip lists them, says which no cell of a map
  shows, and offers Take the others away, with undo. Made a pattern or
  picked at random instead, such a sprite keeps them: they are the
  pattern's one row, or are picked with the first. It is refused pieces
  until they are taken away, as before.
- **+ Tile adds a copy of the tile in hand,** and Copy this one is gone, as
  drawn for him. A clear tile is a copy rubbed out.
- **Shuffle and the arrangement's number stand beside the field** they
  reshuffle, as drawn for him.
- **The first line's words:** what the sprite is in capitals, as "One
  tile", and quieter words after it: "the same tile in every cell", how
  many tiles are picked among, "four you draw, twelve put together", "five
  you draw". The heading "Tiles in this sprite · a cell of a map shows" is
  gone.
- **Where the first line breaks in a narrow window,** a pattern's count
  stays between its two buttons, and + Tile beside Remove.
- **The menu of Make it… opens over the button** where the window ends too
  soon under it.
- **The rule is the Pixel editor's and the Project window's.** The edit
  that sets a sprite's tiles still takes any arrangement, as its undo
  needs.
- **What a wall's or a ground's pieces are refused for is said in the new
  names,** as "a wall's pieces are for walls", and a sprite refused to a
  wall is no longer told to set it to Wall pieces.

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. A sprite as it is made | In the engine, a sprite of each arrangement from the tiles it starts with | A test of the five, saved and read back | Built |
| 2. New asks | The five in New ▾, the right-click menus and the Sprites' [+]; the sprite made with its tiles in one gesture | View tests of each, and of a refused sprite | Built |
| 3. The strip's first line | What the sprite is, Make it…, Take the others away, the one change kept for a ground's wall pieces; the row of five gone | View tests | Built |
| 4. Checks | `make check`, the real-window walks it adds or touches, and a look at a copy of its author's project | All pass | Built |

## Step results

Not in a pull request yet.

- **A sprite as it is made:** `art.Start` and `art.StartTiles`.
  `TestASpriteStartsArrangedAWay`.
- **New asks:** `TestNewAsksHowASpriteIsArranged` makes each of the other
  four from New ▾ and refuses each; `TestNewSpriteMakesItsTile` and
  `TestRightClickBelowOffersWhatThePlaceHolds` now ask first.
- **The strip's first line:** `TestAnArrangementStays`,
  `TestASpriteOfOneTileCarryingOthers`,
  `TestAWallsPiecesAGroundShowsBecomeAGrounds` and
  `TestPiecesStartFromOneTile`; `TestTilesPickedAtRandom`,
  `TestASpriteBecomesAPatternPaintedAsOnePicture`,
  `TestPiecesAreForTheirKind`, `TestTheSpriteChangesWhileItIsDrawn`,
  `TestATileIsCopiedPastedAndFlipped` and `TestTheFiguresBoardFitsTheStrip`
  were rewritten for it. `TestChangingHowTilesAreArrangedKeepsThem` and
  `TestAWallsPiecesBecomeAGrounds` tested what is taken back, and are gone.
- **Checks:** `make check` passes. Two tests were seen to fail with the
  code broken on purpose: Make it… offered on a pattern, and a ground's
  pieces started with a wall's four. `TestASpriteIsArrangedWhenItIsMade`, a
  new real-window walk, makes a sprite picked at random from New ▾, adds a
  tile to it, weighs and shuffles, makes a second sprite from the Sprites'
  [+] as one tile, makes that a wall's pieces from Make it…, takes it back
  and does it again, and reads the saved files.
  `TestTheStripsFirstLineFitsASmallWindow` works in a small window with
  text at 150%: a pattern from New grown to 2 × 2, and a sprite of one tile
  made picked at random, with its menu open over the button. Its three
  pictures were looked at; the first line breaks there, a pattern's counts
  each between their buttons. With those two, the fifteen real-window walks
  that make a sprite or open the Pixel editor were run, and all pass at the
  window's usual size: `TestAGroundsEdgeInAWindow`,
  `TestBrowserMakesASpriteInAFolder`, `TestPixelEditorPaintsAndUndoes`,
  `TestSpriteShowsOnTheMap`, `TestAFigureInAWindow`,
  `TestAFigureFitsASmallWindow`, `TestAWallsFourPieces`,
  `TestAPiecesShadowStaysInAWindow`, `TestPixelEditorDrawsShapes`,
  `TestViewsFitASmallWindow`, `TestSpriteOpensAsATab`,
  `TestPixelEditorDrawsToATemplate` and `TestASpritesTilesAsAPattern`. The
  strip was also looked at on a copy of its author's project: a sprite of
  one tile beside its figure's board, with Make it… open; a wall's pieces
  that a ground shows, before and after Make it a ground's pieces; a
  ground's pieces; and a ground's one tile made picked at random and given
  two more. The whole real-window suite was not run.

## Not in this increment

- Frames: the strip's second row, Play and the frame before shown faintly.
- A way back to one tile from a pattern or from tiles picked at random.
- Asking a pattern's size when it is made, and the small copy of a pattern
  that takes a tile in hand in the strip.
- Words or a picture beside each of the five in New's menu.
