# Increment 69: Shapes in the Pixel editor, and its tools down the left

**Status:** Built

The Pixel editor draws a line, a rectangle and an ellipse, each dragged out
and painted on letting go, and lists its tools down the left, grouped by
job, as the Map does. Until now it had four tools in a row above the canvas
and a shape had to be drawn a pixel at a time. It builds on the Pixel editor
of [increment 11](0011-drawing-tiles.md), the templates of
[increment 16](0016-templates.md), the folding left panel of
[increment 43](0043-panels-fold.md) and the grouped tools of
[increment 66](0066-a-calmer-editor.md). It is held to the same strict checks
as [increment 1](0001-foundation.md).

## What it proves

1. **A shape is one step:** a rectangle dragged out paints nothing until the
   button is let go, then its outline as one command, said as "Drew a
   rectangle of 22 pixels in Default / grey 3 on Sprite 1", and one undo
   takes it back and nothing else.
2. **A shape is pixel art:** an ellipse fits its box, is one pixel thick
   and the same on every side; a rectangle and an ellipse can be filled;
   Shift keeps a shape regular.
3. **The rules already there still hold:** pixels a template does not allow
   are left out and counted, a shape in clear cuts out, and no shape is
   drawn before a colour is chosen.
4. **The tools are down the left:** by job, each with its key, in a panel
   that folds to a rail and is as wide as it is dragged, like the Map's.

## Decisions

Asked for by its author on 2026-11-28, in his words: "I want to improve
sprite editor with line tool, box tool, circle tool too". Line, rectangle,
circle and ellipse were already on the agreed list of basic tools. Two
wireframes were drawn on 2026-11-28, the tools in a row above the canvas and
the tools in a rail down the left.

Agreed by its author on 2026-11-29, before building:

- **The tools go in a rail down the left, grouped by job,** as the Map's
  are: his choice of the two wireframes, "1b", and of the rail as redrawn,
  "yup looks good on left". (Rejected: three more buttons in the row above
  the canvas.)
- **As redrawn and accepted that day:** Draw holds Pencil and Eraser,
  Shapes holds Line, Rectangle and Ellipse, Fill and pick holds Fill and
  Eyedropper; the keys are L, R and O; a shape shows as it is dragged and
  is one step of undo; Escape while dragging drops it; Shift keeps it
  regular; a shape is one pixel thick; the Rectangle and the Ellipse are
  drawn in outline or filled, each its own; the chosen colour paints and
  clear cuts out; a template's refused pixels are left out and the status
  bar says how many.

Chosen while building, for its author to check:

- **The circle of the agreed list is the Ellipse with Shift held,** not a
  tool of its own.
- **Outline or filled is kept while the tab is open.** A newly opened Pixel
  editor starts both in outline. Keeping it between sessions, as the last
  colour is kept, was left out.
- **A line kept regular is flat or upright once it is twice as far one way
  as the other,** and at 45 degrees nearer the diagonal than that.
- **An ellipse is every pixel whose middle is inside it.** Its outline is
  those of them with a pixel outside it above, below or beside them, so it
  is one pixel thick and joined at its corners. A 3 by 3 ellipse is
  therefore a full square, and a 4 by 4 one loses its corners.
- **A shape in clear is said as cut out:** "Cut an ellipse of 3 pixels out
  of Lantern".
- **The rows have no icons,** only names and keys; the Map's tools have
  both.
- **The fold button and the rail are now the frame's,** shared by the Map
  and the Pixel editor; the Map's behave as they did.

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. The shapes | The pixels of a line, a rectangle and an ellipse, in outline and filled, and where a drag ends when kept regular | Tests of each shape's pixels and of Shift | Built |
| 2. Drawing one | A shape dragged out, shown as it will be painted, painted on letting go as one command and dropped by Escape | Tests that a drag paints nothing until let go, is one command and one gesture, that Escape paints nothing, that clear cuts out and that a template's pixels are left out | Built |
| 3. The left panel | The tools by job with their keys, Outline and Filled under them, the fold and the rail shared with the Map, the panel's width dragged | Tests of the panel, the keys, the fold and the rail, and that nothing overlaps at 800 × 555 | Built |
| 4. The words | The features entry | Read against the code | Built |
| 5. Checks | `make check`, and the real-window suite | All pass | Built |

## Step results

Not in a pull request yet.

- **The shapes:** `shapePixels`, `rectanglePixels`, `ellipsePixels` and
  `regular` in `editor/views/pixelview/shapes.go`. Verified by
  `TestShapePixels` and `TestShiftKeepsAShapeRegular`.
- **Drawing one:** `updateShape`, `paintShape` and `drawPending` in the
  same file; a shape is one `art.tile.paint` command, so no new kind of
  edit and no change to the protocol. `State.changes` now gives the Pencil
  and the shapes the same pixels to paint. Verified by
  `TestARectangleIsDrawnOnLettingGo`, `TestEscapeDropsAShape`,
  `TestShiftAndTheLine`, `TestAShapeInClearCutsOut` and
  `TestAShapeLeavesOutWhatTheTemplateDoesNotAllow`.
- **The left panel:** `editor/views/pixelview/left.go`, and `frame.Rail` in
  `editor/views/frame/rail.go`, which the Map's `fold.go` now uses.
  Verified by `TestTheLeftPanelListsTheToolsAndFolds` and
  `TestTheToolsFitASmallWindow`, and by the Map's own fold tests, which
  pass as they were written.
- **The words:** the Pixel editor's entries in
  [the editor features](../EDITOR_FEATURES.md).
- **Checks:** `make check` passes. In a real window,
  `TestPixelEditorDrawsShapes` draws a rectangle, a filled ellipse and a
  line, undoes the line, folds the panel and takes the Pencil from the
  rail; `TestPixelEditorPaintsAndUndoes` and
  `TestPixelEditorDrawsToATemplate` pass as they were written. The whole real-window suite passes: all 93 tests on `0b0d9c3`, run from a frozen copy with an empty screenshot folder in under 20 minutes. The preview of a
  shape while it is dragged was not looked at in a window: a screenshot is
  taken only after letting go.

## Changed after its author tried it

- **The Eraser takes a pixel or a box** (2026-11-29). Its author said:
  "erase has no selection option, I would like to select single pixel, or
  box of pixels". Under the tools, with the Eraser in hand, a choice of two
  reads "The Eraser takes: A pixel, A box", as Outline and Filled do for a
  shape. A box is dragged from corner to corner and every pixel in it is
  cleared on letting go, as one step, said as "Erased a box of 56 pixels
  from Hedge"; Escape drops it and Shift keeps it square. Verified by
  `TestTheEraserTakesAPixelOrABox`. Whether he meant this or a Select tool
  is asked of him and not answered. The two buttons keep the IDs they have
  for a shape.

## Not in this increment

- **Select,** the last tool on the agreed list: moving and copying part of
  a tile.
- **Lines and outlines thicker than one pixel,** and a shape drawn from its
  middle outwards.
- **Gradients,** which the agreed list already puts later.
