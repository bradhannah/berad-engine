# Increment 68: The ground behind a wall

**Status:** Built

Behind a wall, each quarter of its cell now shows the ground of the cell
beside it, so a room's wall has the outside's ground in the half that faces
out and the room's floor in the half that faces in, with nothing for its
author to set. Until now a wall's cell showed its own ground on both sides,
so a wall whose art has clear pixels, or no art at all, could put grass
indoors. A wall with no art is also drawn the same in a game as on the Map,
and the Map says how much of a stroke of ground went under a wall, where it
does not show. It builds on the two layers of a cell from
[increment 1](0001-foundation.md) and on the runtime that draws a game from
[increment 62](0062-a-game-runs-on-its-own.md). It is held to the same strict
checks as [increment 1](0001-foundation.md).

## What it proves

1. **A room has its floor inside its walls and the outside's ground
   outside them:** a wall along the top of a room shows the ground above in
   its two upper quarters and the floor below in its two lower ones; a
   corner shows the room's floor in its one inner quarter; a wall dividing a
   room shows floor all through.
2. **The Map and a game draw the same,** from one plan made in the engine,
   and a wall with no art has the same shape in both.
3. **Ground painted under a wall is kept and said:** it is in the saved
   file, it does not show, and the status bar counts it.

## Decisions

Reported by its author on 2026-11-28, in his words: "when I draw a grass on
top of wall, it doesn't work, but does work on road". The ground was being
painted, under the wall, where nothing showed it. Asked whether such ground
should replace the wall, be refused, or stay under it, he chose that it
stays under and the editor says so.

Raised by its author on 2026-11-29, on seeing a wall's pieces drawn with
clear pixels: "this shows an interesting problem with walls that show
transparent tiles... you could have grass indoors", and: "Should we have a
quadrant notion where it picks up the tile quarters in each direction to
ensure the interior and exterior tiles match?" Five ideas were drawn, each
of the same room. He chose two, "2 and 4 yes"; this increment is the first
of them and [increment 73](0073-a-walls-four-pieces.md) the second.

Agreed by its author on 2026-11-29, before building:

- **Each quarter of a wall's cell shows the ground of the cell beside it.**
  The open cell above or below it; failing that, the one beside it; failing
  that, the one at its corner; failing all three, the wall's own ground.
  (Rejected: walls that must fill their cell, which stays possible for any
  wall by drawing it with no clear pixels; and a wall told which side of
  its cell it favours, which needs a fact saved for every wall cell and art
  for every side.)
- **Ground painted under a wall stays there, and the editor says so.** It
  shows again if the wall is erased. (Rejected: painting ground replacing
  the wall, and refusing the stroke.)

Chosen while planning, shown to its author on 2026-11-29 and not yet
answered:

- **A wall with no art is drawn the same in a game as on the Map:** a core
  half a cell wide with an arm towards each neighbour it joins. A game
  filled the whole cell before, which left no room for the ground behind it
  to show.
- **A door keeps its own ground,** since it is walked on, and lends it to
  the walls beside it. (Changed in
  [increment 78](0078-a-floors-cells-in-layers.md): its author found the
  room's floor showing outside his door, and a door is drawn by quarter as
  a wall is.)
- **Ground left unassigned counts as a ground:** a quarter beside it shows
  nothing, as that cell does.
- **A tile with an odd number of pixels is cut at half, rounded down.**

Chosen while building, for its author to check:

- **The status bar says "· 1 hidden under a wall".** The wireframe had "1
  of them is under a wall and does not show", which a narrow status bar cut
  off before its last word. For a stroke of one cell it says "· hidden
  under a wall".
- **Only ground that shows nowhere is counted.** A wall with walls all
  round one of its quarters shows its own ground there, so ground painted
  under it is not called hidden.
- **Any other thing on a cell leaves the cell its own ground:** only a wall
  takes its ground from beside it.

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. The rule | In the engine's `tilefloor`: the cell whose ground shows in each quarter, the grounds themselves, and the plan a painter draws a cell's ground from | A table of tests: a room's corners and sides, a wall dividing it, its door, walls all round, the floor's edge, an odd tile | Built |
| 2. Both painters | The Map and the game runtime draw a wall cell's ground from the plan, a quarter of each ground's art at a time; a wall with no art has one shape, in the engine's `tiles` | A test of the shape; a real-window walk of the Map that asks what four cells show, with a screenshot; the launch walk, looked at | Built |
| 3. The status bar | A stroke of ground counts the cells that went under a wall and show nowhere | Tests of a stroke across a wall, of one cell under a wall, and of open ground | Built |
| 4. The words | The features entry and the vocabulary | Read against the code | Built |
| 5. Checks | `make check`, and the real-window suite | All pass | Built |

## Step results

Not in a pull request yet.

- **The rule:** `Floor.Behind`, `Floor.GroundBehind`, `Floor.ShowsOwnGround`
  and `Floor.GroundParts` in `engine/tilefloor/behind.go`. Verified by
  `TestGroundBehindAWall`, `TestGroundBehindAWallAtTheEdgeAndAllRound`,
  `TestOneGround`, `TestQuarterRect` and `TestGroundParts`.
- **Both painters:** `drawGround` in `engine/player/screen.go` and in
  `editor/views/mapview/draw.go` each draw the parts `GroundParts` gives;
  `tiles.StandInWall` is the one shape of a wall with no art, verified by
  `TestStandInWall`. In a real window, `TestTheGroundBehindAWall` asks the
  Map what the sample building's corner, top wall, side wall and door show,
  and what a wall with no art shows between road and grass. A picture
  cannot be read back in a headless test, so the game's painter is covered
  by the shared plan's tests and by looking: the launch walk's screenshot
  of the upper floor shows its walls, which have no art, half a cell wide
  with floor inside them and nothing outside.
- **The status bar:** `underWall` in `editor/views/mapview/mapview.go`,
  verified by `TestGroundPaintedUnderAWallIsSaid` and
  `TestWallsAreNotSaidToHideAnything`, and in the real-window walk.
- **The words:** the entries under Maps and tiles in
  [the editor features](../EDITOR_FEATURES.md), and Quarter in
  [the vocabulary](../VOCABULARY.md).
- **Checks:** `make check` passes. `TestTheGroundBehindAWall` and
  `TestLaunchPlaysTheSample` pass in a real window. The whole real-window suite passes: all 93 tests on `0b0d9c3`, run from a frozen copy with an empty screenshot folder in under 20 minutes.

## Changed after its author tried it

- None yet.

## Not in this increment

- **A wall's pieces chosen by its neighbours,** which is
  [increment 73](0073-a-walls-four-pieces.md).
- **Ground meeting ground with an edge of its own,** which stays later, as
  blending does.
- **The Project window's and the zone picker's small pictures of a floor,**
  which still draw each cell in one flat colour.
