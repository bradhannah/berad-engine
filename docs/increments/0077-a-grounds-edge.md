# Increment 77: A ground's edge

**Status:** Built

A ground such as water is drawn as five pieces, and a map shows each cell
of it by which of its neighbours hold more of the same ground, so a pool, a
stream and a lake have an edge with the ground beside them showing under
it. Until now a ground showed one tile in every cell, whatever lay beside
it. It builds on a wall's pieces of
[increment 73](0073-a-walls-four-pieces.md), the ground behind a wall of
[increment 68](0068-the-ground-behind-a-wall.md), a sprite's tiles of
[increment 70](0070-a-sprites-tiles.md) and a piece's shadow of
[increment 75](0075-a-pieces-shadow-stays.md). It is held to the same
strict checks as [increment 1](0001-foundation.md).

## What it proves

1. **Five drawings make a body of any shape:** a pool of one cell, a
   stream one cell wide and a lake come from the same five.
2. **The ground beside shows under the edge,** as behind a wall, so the
   same water lies in grass, in sand or in a floor without being drawn
   again.
3. **A ground looks the same in the Map, in a Preview and in a game,**
   which all ask the engine which piece a cell shows and what is under it.
4. **A sprite is kept to what it fits,** also when it is changed after it
   was chosen.

## Decisions

Asked for by its author on 2026-12-06: "water needs to have angles like
walls -we can talk through it, but Imagine water would have something
underneath it for the parts that don't take the whole tile.. but perhaps we
follow same rule as walls - but we need to determine if that will cause
issues. I imagine water could be part of a fountain, or a stream or river
etc - so ...". The same day he made his water's sprite a wall's pieces and
found a square in every cell: "I made water into wall like corners but it
shows up like this".

He was shown three pictures of his own pond: as it was, by the wall's rule,
which leaves a hole at every corner where four cells meet, and by a rule
for areas. Asked whether water should follow the third, he answered on
2026-12-06: "Yes, build it".

Agreed by its author on 2026-12-06, before building, as pictured:

- **There are five pieces:** the wall's four, Alone, Straight across,
  Straight down and Cross, and a fifth, Middle, with more of the same
  ground all round.
- **The neighbour at a corner is counted.** Each quarter of a cell looks at
  the cell above or below it, the cell beside it and the cell at its
  corner. Neither side: from Alone. Sideways only: from Straight across. Up
  or down only: from Straight down. Both, without the corner: from Cross.
  Both, with the corner: from Middle.
- **Water stays a ground.** It is painted with the Ground tool and walked
  on, or not, as its definition says.
- **The ground beside shows underneath,** where a piece is clear.

Chosen while building, for its author to check:

- **Ground pieces is a fifth choice in the Pixel editor's strip,** beside
  Wall pieces. A sprite arranged so holds the five, its first tile Alone.
- **A ground has only the five.** None is put together from the others for
  the author to see, and none is drawn by hand: a cell's quarters are
  always taken from the five.
- **Before all five are drawn:** Middle not yet drawn, or still empty, is
  taken from Cross; any other from Alone. Changed for Middle after its
  author tried it: see below.
- **What counts as more of the same ground:** a cell holding the same
  ground; a cell with a wall on it, since a wall hides its own ground, so a
  ground runs up to a wall with no edge; and the floor's edge, so a river
  runs off a map. Unassigned ground is another ground, and gets an edge.
  Changed for a wall after its author tried it: see below.
- **What shows under the edge** is the ground of the nearest neighbour
  that is not more of the same: above or below, then beside, then at the
  corner. Under a quarter with more of the same at all three, the ground's
  own flat colour, so a lake whose Middle is not drawn has no holes. Beside
  unassigned ground nothing shows, as in an unassigned cell. (Changed in
  [increment 78](0078-a-floors-cells-in-layers.md): nothing is worked out
  under an edge, and a ground's flat colour is not laid under its pieces;
  what shows is what is painted on the layer below.)
- **Drawn plain, a ground's pieces show Middle:** under a wall, and under
  another ground's edge, where there are no neighbours to go by. Until
  Middle is drawn they show the first tile there. Changed after its author
  tried it: see below.
- **A cell with a wall on it shows no edge,** only the ground behind the
  wall as before.
- **A chip in the Map's list shows the first tile,** Alone, as a wall's
  does.
- **The shadow of each of the four is the wall's,** so an edge drawn to it
  is a quarter of the tile wide, and Middle's is its whole tile. Past the
  shadow is marked as for a wall and never refused, and the line under the
  canvas ends "The shadow is a guide to the ground's edge." Whether an edge
  is held to that width is asked of its author and not answered.
- **A sprite of one tile becomes a ground's pieces** with that tile as
  Alone and the other four made empty beside it. **A wall's pieces become
  a ground's** keeping the four and what is painted on them, with Middle
  added empty; one with a piece drawn by hand is refused until that piece
  is put together again. **A ground's pieces become a wall's** keeping the
  four, and Middle is taken away, which undo brings back.
- **A wall's pieces are for walls and a ground's for grounds.** Wall
  pieces is refused in the Pixel editor while anything that is not a wall
  shows the sprite, and Ground pieces while anything that is not a ground
  does, each with a sentence that names it. This is what let its author's
  water become a wall's pieces: the check was made only when a sprite was
  chosen. In the Project window a ground's pieces are offered to a ground
  among its other sprites, and listed apart, greyed and refused for
  anything else. The player is not counted: a character shows a sprite's
  first tile.
- **The strip shows the five with their names,** what to draw in the one
  in hand, and at its right a small patch as a map would show it: a lake
  with a corner of land in it, a stream that leaves it, bends and ends, and
  a pool of one cell. The words say "edge" and "more of it", never water.
- **The saved sprite stays version 3.** The arrangement is saved as
  `ground-pieces` and Middle as joining 255, all eight neighbours. An
  editor or a game built before this increment cannot read such a sprite.
- **The inspectors say how many are drawn,** as "Sprite: Water · 3 of the
  five drawn", in the Project window and in the Map.

Found while building:

- **A tile could run off the canvas when its sprite's arrangement
  changed.** The strip under the canvas grows when a sprite becomes pieces,
  the canvas shrinks, and the magnification stayed as fitted before, so the
  top and bottom rows of the tile were out of reach until Fit was pressed.
  The canvas is now fitted again when the arrangement changes, as it
  already was when a pattern changed size. Found by the real-window walk.

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. The rule | In the engine's `art`: a sprite arranged as a ground's pieces, and which tile and which part of it each quarter of a cell shows | Tests of every case of a quarter, of the fallbacks and of what is refused | Built |
| 2. The floor | In the engine's `tilefloor`: which of the neighbours of each quarter of a cell are more of its ground, and which ground shows under each quarter | Tests on a pond with a wall, the floor's edge and unassigned ground beside it | Built |
| 3. Both painters | A game and the Map draw a ground's cell from its pieces, over what shows under its edge | A view test reads the pieces and what is under them on the Map; a real-window walk shows the Map and a launched game | Built |
| 4. The Pixel editor | Ground pieces in the strip, the five cards, the patch, Middle's shadow, and the changes to and from a wall's pieces | View tests of each | Built |
| 5. What a sprite fits | The refusals in the Pixel editor, and the Project window's list and line | View tests | Built |
| 6. The words | The features entry and the vocabulary | Read against the code | Built |
| 7. Checks | `make check`, and the real-window walks it touches | All pass | Built |

## Step results

Not in a pull request yet.

- **The rule:** `engine/art/groundpieces.go`: `ArrangeGroundPieces`,
  `PieceMiddle`, `TheFive`, `GroundPieceParts`, `GroundSources`,
  `PlainParts` and `GroundPiecesDrawn`, with the corner neighbours in
  `engine/tiles/tiles.go`. Verified by
  `TestEveryQuarterOfAGroundComesFromTheFive`,
  `TestAGroundsPiecesNotYetDrawn`, `TestAGroundDrawnPlain` and
  `TestAGroundsPiecesMustBeOfTheFive`.
- **The floor:** `engine/tilefloor/edge.go`: `GroundJoins`, `GroundUnder`,
  `UnderParts` and `Open`. Verified by
  `TestWhichNeighboursAreMoreOfAGround` and `TestTheGroundUnderAnEdge`.
- **Both painters:** `Art.GroundPieces` and `Art.GroundPlain` in
  `engine/player/art.go` with `drawEdged` in `engine/player/screen.go`,
  and `spriteArt.groundPieces` and `groundPlain` in
  `editor/views/mapview/sprites.go` with `drawEdged` in its `draw.go`.
  Verified in the Map by `TestAGroundShowsItsEdge`. No headless test reads
  the game's picture back; the real-window walk does, in a screenshot.
- **The edit:** no new kind of edit. The edit that sets a sprite's tiles
  carries the new arrangement, and `TestOtherEditsMeetUndoContract` now
  makes a wall's pieces a ground's and back.
- **The Pixel editor:** `editor/views/pixelview/groundpieces.go`, with the
  shadow of Middle in its `shadow.go` and the canvas fitted again in its
  `sheet.go`. Verified by `TestAGroundsFivePieces`,
  `TestAWallsPiecesBecomeAGrounds` and `TestPiecesAreForTheirKind`. No
  headless test reads the patch's picture back; the real-window walk shows
  it in its screenshot.
- **What a sprite fits:** `misfit` in the same file, and `spriteFits` and
  `shownLine` in `editor/views/browser/pieces.go`. Verified by
  `TestPiecesAreForTheirKind` and `TestAGroundsPiecesAreForGrounds`.
- **The words:** the entry under Maps in
  [the editor features](../EDITOR_FEATURES.md), and Piece of a ground and
  Edge in [the vocabulary](../VOCABULARY.md).
- **Checks:** `make check` passes. In a real window,
  `TestAGroundsEdgeInAWindow` makes a sprite, has the sample's Water show
  it, is refused Wall pieces, makes it Ground pieces and paints the five
  blue, then paints a pond of nine cells on the Map beside the building and
  finds Middle in its middle cell, Straight across and Middle along its top,
  Straight across, Alone, Middle and Straight down in its corner, no edge
  against the building's wall and grass under its top edge; a launched game
  shows the blue too, and the saved sprite holds the five. The eight other walks this touches pass:
  `TestAWallsFourPieces`, `TestAPiecesShadowStaysInAWindow`,
  `TestTheGroundBehindAWall`, `TestASpritesTilesAsAPattern`,
  `TestSpriteShowsOnTheMap`, `TestDefinitionsInTheMap`,
  `TestADefinitionOfTheAuthorsOwn` and `TestPixelEditorPaintsAndUndoes`.
  One run of `make check` while building printed a failure in a package
  whose name was not kept; it did not come back in the next runs, nor in
  three runs of every test of both modules with the race detector and no
  cached results. It is not explained. The whole real-window suite waited
  for its author's word, and was run on 2026-12-07 on `87e468f`, which
  holds increments 75 to 83: all 99 walks pass, with none skipped.

## Changed after its author tried it

Its author ran it on a copy of his project on 2026-12-06 and said: "I just
ran it but water still looks wrong". Two things were. His water's sprite
was still a wall's pieces, as he had made it before this increment, so his
pond showed its square in every cell as before: nothing changed until
Ground pieces was pressed on the sprite, which he had been told and the
editor did not show. And once it was pressed, the lake showed a dot of the
water's flat colour wherever four of its cells met, since Middle was not
drawn and a corner of Cross was used there. The picture he agreed to showed
the lake whole from his four drawings. Changed the same day, for him to
try, and not yet confirmed by him. Where these differ from what is chosen
above, these hold.

- **Middle not yet drawn shows the middle of Cross.** A quarter with more
  of the same on both its sides and at its corner shows the half of Cross
  at its centre, in place of a corner of Cross; while Cross is not drawn
  either, the middle of Alone. The centre of those pieces is the ground
  itself whatever its edge, so a lake is whole from the four, as pictured.
  Middle is still its author's to draw, for water that is not one flat
  colour, and its words say what a map shows until then.
- **A ground shown by a wall's pieces is read as a ground's with no
  Middle,** by a game and by the Map. A project made before this increment
  may hold one, as his does. Its pond has its edge when the project is
  opened, and nothing in the project is changed. The Pixel editor still
  shows such a sprite as Wall pieces, with a line under the canvas:
  "“Water” is a ground: a map takes its edge from these four. Ground pieces
  shows them so, with a Middle to draw." Wall pieces is still refused for
  a ground's sprite that is not one already.
- **Drawn plain, a ground's pieces show what a cell with more of the same
  all round does,** behind a wall and under another ground's edge: Middle
  once it is drawn, and until then the middle of Cross, over the ground's
  flat colour. They no longer show the first tile there.
- **A part of a cell says where in its tile it is taken from,** which until
  now was always the same place: `PiecePart.From` in `engine/art/pieces.go`,
  with `PartsWithin` and `PlainParts`, and `GroundPlain` in each painter in
  place of the plain tile.
- **Verified by** `TestAGroundsPiecesNotYetDrawn`,
  `TestAWallsPiecesShownByAGround`, `TestAGroundDrawnPlain`,
  `TestAGroundShowsItsEdge`, `TestAGroundShownByAWallsPieces` and
  `TestAWallsPiecesAGroundShows`. Seen in a real window on a copy of his
  project, with nothing pressed: the Map and a launched game show his pond
  whole, with its banks and the grass and the road under them. No kept walk
  draws a ground shown by a wall's pieces, since the editor can no longer
  make one. `make check` passes, and so do the nine real-window walks
  named under Checks, run again. The whole real-window suite still waited
  for its author's word then: its result is under Checks, above.

He tried that the same day, with his pond beside a road, and sent two
pictures of a launched game, one with a wall on the road beside the pond
and one without: "Close - looks like when next to a wall it is incorrect, i
have a screen with and without a wall". With the wall, his pond's cell ran
flat up to the wall's cell and lost its bank, though the road still showed
behind the wall; without it, the cell kept its bank with the road under
it. The cause was the choice above that any cell with a wall on it counts
as more of the same ground. Changed the same day, for him to try.

- **Beside a wall, a ground goes by the ground that shows behind the
  wall.** A wall's cell shows, in each of its quarters, the ground of a
  cell beside it ([increment 68](0068-the-ground-behind-a-wall.md)). A
  neighbour with a wall on it is more of the same ground only where the
  quarter of it that touches shows that ground. So a pond keeps its bank
  beside a wall that shows road or grass behind it, and looks as it does
  with no wall there; and it runs up to a run of wall that shows water on
  its side, with no edge, as the grass does on the wall's other side.
- **Each quarter of a cell has its own neighbours.** A wall's cell may
  show one ground in its upper quarter and another in its lower, at the
  end of a run or at a corner, so the neighbour beside is asked once for
  each quarter that touches it. A bank may then end half way down a cell,
  where the ground behind the wall changes.
- **Under an edge beside a wall,** the ground that shows behind the wall
  there shows, as it does in the wall's own cell.
- **The floor's edge still counts as more of the same,** and a cell with a
  wall on it still shows no edge of its own.
- **In the code:** `GroundJoins` in `engine/tilefloor/edge.go` answers for
  each quarter, and `GroundQuarterParts` in `engine/art/groundpieces.go`
  takes a quarter's neighbours each; `GroundPieceParts` is the same with
  one answer for all four, as the Pixel editor's patch uses.
- **Verified by** `TestWhichNeighboursAreMoreOfAGround`,
  `TestAGroundRunsUpToAWallThatShowsIt`, `TestTheGroundUnderAnEdge`,
  `TestAGroundsQuartersToldApart` and `TestAGroundShowsItsEdge`. Seen in a
  real window on two copies of his project, one as he left it and one with
  a wall put on the road beside his pond: on the Map and in a launched
  game the pond's cell is the same in both, with its bank and the road
  under it. `make check` passes, and so do the nine real-window walks named
  under Checks, run again: the pond of `TestAGroundsEdgeInAWindow` still
  runs up to the building's wall, which shows the water behind it on that
  side. The whole real-window suite still waited for its author's word
  then: its result is under Checks, above.

## Not in this increment

- **Holding an edge to a width.** The shadow suggests a quarter of the
  tile; nothing enforces it. Asked of its author.
- **Two grounds with edges side by side** each draw their own edge, with
  the other plain under it. Nothing blends them.
- **Edges cut at a slant,** mirrored pieces, and water that moves.
- **Choosing one cell's piece by hand.**
- **The ground beside a piece in the Pixel editor.** The canvas shows the
  piece over its checkerboard, as a wall's.
- **A check that a saved project's sprites fit what they show.** A ground
  already shown by a wall's pieces, as its author's water is, is read as a
  ground's; nothing says so but the line in the Pixel editor.
- **Doors drawn to half a cell,** which its author asked for the same day
  and which waits for his answers.
