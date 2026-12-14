# Increment 90: Each tile's own frames

**Status:** Built

A sprite's tiles can move. Each tile has frames of its own, each shown for
its own length, and when the last has shown the first shows again. In the
Pixel editor the strip under the canvas has a second row, for the frames of
the tile in hand: + Frame adds a copy of the frame in hand, a card takes
its frame in hand and holds how long it shows, Play turns the frames on the
canvas, and Frame before shows the frame before the one in hand faintly
over it. A game turns the frames by its own clock, and so do the Play tab,
a Map's Preview and the Figure editor's stage. It builds on the strip's
first row of [increment 89](0089-a-sprites-arrangement-chosen-when-made.md),
the tiles of [increment 70](0070-a-sprites-tiles.md), the pieces of
increments [73](0073-a-walls-four-pieces.md) and [77](0077-a-grounds-edge.md),
and the figure of [increment 86](0086-a-characters-figure.md). It is held to the same
strict checks as [increment 1](0001-foundation.md).

## What it proves

1. **A tile has frames of its own.** A sprite saves, for each of its tiles,
   the frames after the first and how long each shows. A sprite saved
   before reads as it was, and nothing of it moves.
2. **The strip has a second row,** for the frames of the tile in hand:
   adding, taking away, how long each shows, and which is in hand.
3. **Every tile can be given a frame at once,** and a tile copied or taken
   away goes with its frames.
4. **Play turns the frames** on the canvas and on the strip's small maps,
   at their real lengths; **Frame before** shows the frame before faintly.
5. **A game turns the frames by its clock:** on the cells of a map
   together, or each cell from its own point; for a character, from the
   first frame when it begins to show a sprite.
6. **The editor shows it as the game does:** the Play tab, a Map's Preview
   and the Figure editor's stage.
7. **It fits a small window:** a strip higher than the room it may take
   scrolls, and the canvas keeps room to paint on.

## Decisions

Agreed by its author on 2026-12-13, before building:

- **The strip's second row is for the frames of the tile in hand,** as in
  the sample he chose for [increment 89](0089-a-sprites-arrangement-chosen-when-made.md).
- **Each tile has its own frames.** Asked whether a sprite's tiles move
  together, frame for frame, or each has frames of its own, he chose "Each
  its own", having written of "a 2x2 pattern of grass, plus it needs to be
  animated individually".
- **The cells of a map keep time together, or each on its own.** Of the
  second he wrote: "'each on it's own' sounds good". A third way drawn for
  him, a gust that crosses the map, is not built: "We haven't defined
  'gusts' as an idea officially, it was just an illustration".
- **A game turns frames by its clock,** each frame for the length its
  author gave it, whatever else happens: "By the clock".

Chosen while building, for its author to check:

- **A frame is a drawing of its own,** as a tile is. A tile's first frame
  is the tile itself, so a sprite that does not move is saved as before.
  Every frame of every tile counts toward the 64 drawings a sprite can
  hold.
- **A frame's length is a number of the game's ticks,** sixty to a second,
  from 1 to 600, which is ten seconds. The strip says it in seconds, as
  "0.25 s", and changes it in steps: a twentieth of a second up to a
  second, a quarter of a second beyond.
- **A new frame shows for as long as the one it was copied from.** A tile's
  first two frames start at a quarter of a second each.
- **+ Frame adds a copy of the frame in hand, after it, and takes it in
  hand,** as drawn for him. A clear frame is a copy rubbed out.
- **Remove takes the frame in hand away,** and deletes its drawing, with
  undo. A tile's last frame stays. With a tile's first frame gone, its
  second is the tile itself.
- **A sprite none of whose tiles moves has only the row's first line:**
  whose frames they are, "1, so it does not move", and + Frame. He was
  shown the row only with several frames.
- **Once any tile moves, the row is as high whichever tile is in hand,** so
  the canvas does not change size from one tile to the next: a tile of one
  frame has its one card, with no length under it, and a piece put
  together has an empty line of that height. The canvas is fitted again
  when a sprite's first tile begins to move, and when its last stops.
- **What comes after the last frame is said, and cannot be changed:** "WHEN
  IT ENDS it starts again". The + Sequence drawn beside it is not built.
- **+ Frame in every tile,** and for a wall's or a ground's pieces + Frame
  in every piece, gives each a copy of the frame it has in hand, after it.
  A piece put together from others has no frames of its own, and shows
  those of the pieces it is put together from.
- **Each tile keeps its own frame in hand.** Taking another tile in hand
  and coming back finds the frame that was left. It is not saved.
- **A pattern has a small copy of itself in the frames row,** where a
  press takes a tile in hand without painting on it, as drawn for him. The
  words drawn beside it, "Tile 2 of 4 in hand", are left out: the row's
  heading says "Frames of tile 2".
- **How cells keep time is two joined buttons in the frames row,** Together
  and Each on its own, shown once any tile moves. They were drawn under AS
  A FIELD, which a sprite of one tile and a wall's pieces do not have.
- **Each on its own means each cell starts at its own point in the turn,**
  fixed by where the cell is, so a map looks the same each time it is
  played. For a pattern or tiles picked at random, each cell counts for
  the tile it shows. For pieces, a cell's parts keep the cell's time.
- **A character's frames turn from the first when it begins to show a
  sprite:** as it starts to walk, stops, or turns to a way whose slot
  holds another sprite. Where a figure's empty slot shows another slot's
  sprite, turned over or not, the frames go on.
- **Play is a button of the frames row,** which reads Stop while it plays,
  there once any tile of the sprite moves, whichever is in hand. It turns
  every tile on the canvas, the faint tiles beside them and the
  strip's small maps, with cells keeping time as the sprite says. A press
  on the canvas stops it and paints nothing; so does any change to the
  sprite's tiles or frames, but for a frame's length and how cells keep
  time. Played, a tile shown alone on the canvas keeps the clock's time.
- **Frame before is a tick in the toolbar, by Grid,** shown while a tile of
  the sprite moves. The frame before is drawn faintly over the one in
  hand, not under it, so that it shows on a tile painted all over. Before
  the first frame it shows the last, since the frames start again. It is
  not shown while the frames play.
- **A strip higher than the room it may take scrolls,** by the wheel over
  it, with a thumb at its right edge, as an inspector's fields do. The
  strip leaves the canvas 220 points of height, or half of what the two
  share where that is less. Found in a small window with text at 150%,
  where a pattern's strip with its frames row left no canvas at all; a
  wall's pieces left none there before this increment.
- **A map being edited shows each tile's first frame.** Only a Preview
  turns them, and a Preview watched from another window turns them by the
  ticks it is sent.
- **The board of a figure, a definition's chip and a sprite's picture in
  the Project window show a tile's first frame.** So does the figure's
  board on the Pixel editor's strip.
- **A wall's or a ground's piece counts as drawn by its first frame,** and
  what is painted past a piece's shadow is marked on the frame in hand.
- **Copy, Paste over and the two flips work on the frame in hand,** and say
  so, as "Tile 2, frame 3".
- **A new frame's drawing is named "Frame 2", "Frame 3" and so on,** the
  first no other drawing of the sprite has. The name stays if frames
  before it are taken away.
- **A sprite's file is version 4.** Versions 1 to 3 read unchanged.

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. Frames in a sprite | In the engine, each tile's frames and their lengths, how cells keep time, and which drawing shows at a tick | Tests of the turn, of cells apart, and of what a sprite refuses | Built |
| 2. The game turns them | The game's screen draws each cell and each character at the frame its clock gives | A test that plays a game whose ground and whose walking player have frames | Built |
| 3. The frames row | + Frame, Remove, lengths, a card in hand, + Frame in every tile, how cells keep time, tiles copied and taken away with their frames | View tests | Built |
| 4. Play and Frame before | Frames turned on the canvas and the strip; the frame before over the one in hand | A view test and a look | Built |
| 5. The editor's other views | The Play tab, a Map's Preview and the Figure editor's stage turn frames | View tests | Built |
| 6. Checks | `make check`, the real-window walks it adds or touches, and a look at a copy of its author's project | All pass | Built |

## Step results

Not in a pull request yet.

- **Frames in a sprite:** `TestATilesFramesTurnByTheClock` turns a tile of
  three frames of different lengths through two turns, tick by tick;
  `TestCellsKeepTimeTogetherOrEachOnItsOwn` finds cells apart at
  different points of the turn and the same ones each time;
  `TestMovesMustFitTheTiles` refuses motions that are not one for each
  tile, lengths out of range, a frame with no drawing, a drawing held
  twice and a sixty-fifth drawing. A sprite of versions 1 to 3 reads as it
  was.
- **The game turns them:** `TestFramesTurnByTheClock` plays a game whose
  grass has two frames and whose player a figure shows, its walk east of
  two frames: every cell of the grass shows the same frame, turned by the
  clock; the walk starts at its first frame when a step begins, whatever
  the clock says, shows its second after the first's length and its first
  again; and the next step starts at the first again. Cells each on their
  own are tested in the engine and in a Map's Preview, not in a played
  game.
- **The frames row:** `TestATileGetsFramesOfItsOwn`,
  `TestAFramesLengthStepsToTenSeconds`,
  `TestEveryTileOfAPatternGetsAFrame`, `TestATileIsCopiedWithItsFrames`,
  `TestAPieceHasFramesOfItsOwn` and `TestASpriteHoldsNoMoreThanItsMost`.
- **Play and Frame before:** `TestPlayTurnsTheFrames` plays a tile of two
  frames by the clock, stops on a press on the canvas, which paints
  nothing, and stops when a frame is added.
- **A strip that scrolls:** `TestAStripTooHighScrolls` gives a pattern's
  tiles frames in a window too small for the strip: the canvas is painted
  on, a button scrolled out of sight is scrolled to and pressed, a press
  on the canvas where a button is scrolled to changes nothing, and the
  wheel scrolls back.
- **The editor's other views:** `TestACellsFramesTurnInAPreview` and
  `TestAnNPCsFramesTurnFromWhenItStartsToWalk` in the Map, where a map
  being edited stays at first frames, and
  `TestTheFiguresFramesTurnOnTheStage`.
- **Checks:** `make check` passes. Three tests were seen to fail with the
  code broken on purpose: a character's frames kept the game's clock and
  not their own start, a press on the canvas did not stop Play, and a
  button scrolled out of the strip took a press through the canvas.
  `TestATilesFramesInAWindow`, a new real-window walk, gives a sprite's
  tile a second frame, paints each, takes the first in hand by its card,
  sets Frame before, lengthens a frame, plays and stops with a press on
  the canvas, undoes and redoes three steps, sets the sprite to show the
  player, launches the game, sees the player at its second frame and its
  first again, and reads the saved file. `TestTheFramesRowFitsASmallWindow`
  works in a small window with text at 150%: a pattern grown to 2 × 2 is
  given a frame in every tile, a tile is taken in hand from the small copy
  and given a third, the cells are set each on their own, and the frames
  play; a wall's piece is given a frame, and a piece put together is taken
  in hand. Their ten pictures were looked at, seven of them as an earlier
  run of the same walks took them. The first run of the second
  walk failed: the strip left no canvas at all in that window, which is
  how the scrolling came about. With those two, seventeen real-window
  walks that make a sprite, open the Pixel editor, show sprites on a map or
  play a game were run, and all nineteen pass:
  `TestASpriteIsArrangedWhenItIsMade`,
  `TestTheStripsFirstLineFitsASmallWindow`, `TestAGroundsEdgeInAWindow`,
  `TestBrowserMakesASpriteInAFolder`, `TestPixelEditorPaintsAndUndoes`,
  `TestSpriteShowsOnTheMap`, `TestAFigureInAWindow`,
  `TestAFigureFitsASmallWindow`, `TestAWallsFourPieces`,
  `TestAPiecesShadowStaysInAWindow`, `TestPixelEditorDrawsShapes`,
  `TestViewsFitASmallWindow`, `TestSpriteOpensAsATab`,
  `TestPixelEditorDrawsToATemplate`, `TestASpritesTilesAsAPattern`,
  `TestAGamesWalkingPaceInAWindow` and `TestPreviewWalksAndClimbs`. The
  frames row was also looked at on a copy of its author's project: a
  character's walking sprite given a second frame, beside its figure's
  board, with Frame before set and with the frames playing; a ground's one
  tile made a pattern of 2 × 2, each tile given a frame, its cells each on
  their own, playing; and a wall's pieces each given a frame, with a piece
  put together in hand. A game was not played on that copy. The whole
  real-window suite was not run.

## Not in this increment

- Sequences: a tile with more than one run of frames, and which comes next
  when one ends.
- The same frame's drawing used twice in a turn, and changing the order of
  frames.
- A small map for a sprite of one tile, to see its cells keep their own
  time in the Pixel editor.
- Frames that turn on a map being edited, on a figure's board or in the
  Project window.
- A gust, or any other way for cells to keep time by where they are.
- Selecting part of a drawing to move it, which he asked for with frames
  in mind.
- A wall's or a ground's pieces laid out for a narrow window: their cards
  fall one to a line there and their line of words runs past the edge, as
  before; the strip now scrolls.
