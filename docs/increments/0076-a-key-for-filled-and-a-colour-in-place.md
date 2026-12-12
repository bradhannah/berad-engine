# Increment 76: A key for a tool's choice, and a colour added in place

**Status:** Built

Two small ways in. In the Pixel editor, F switches the tool in hand to the
other of its two: a rectangle or an ellipse between outline and filled, the
Eraser between a pixel and a box. In the Palette editor, the place after a
ramp's last colour adds one more. Until now the first needed a click under
the tools, and a colour was added only by duplicating another or with a
whole ramp or gradient. It builds on the shapes of
[increment 69](0069-shapes-and-a-tool-rail.md) and the Palette editor of
[increment 12](0012-palettes.md). It is held to the same strict checks as
[increment 1](0001-foundation.md).

## What it proves

1. **A choice of two is one key away,** whether or not the left panel
   shows.
2. **A colour is added where it will sit,** one at a time.

## Decisions

Asked for by its author on 2026-12-06: "for rectange their should be a
hotkey to change between fill and outline", and "In palette - I don't see a
clear way to add simple colours one by one - even better would be helping
to select VGA colours as well to add to palette".

Chosen while building, for its author to check:

- **The key is F,** for filled. It was free, and is shown as a cap beside
  "The rectangle is".
- **F switches whatever choice of two the tool in hand has:** the Ellipse's
  outline or filled, and the Eraser's pixel or box, as well as the
  Rectangle's. Each tool keeps its own. With any other tool in hand it does
  nothing.
- **It says which in the status bar,** as "The Rectangle is filled", since
  the panel that shows the choice may be folded. Each tool's line of help
  names the key.
- **A square with a plus follows each ramp's last colour.** Pressed, it
  adds one colour at the ramp's end, at once, as one step of undo, and
  chooses it, so its colour is set in the inspector. Default, which cannot
  be changed, has none, and neither has a ramp that is full.
- **The colour added is a mid grey,** as a new ramp's first is: plainly new
  and plainly not yet set. Duplicate colour still copies the one chosen.

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. The key | F, its cap and its words | A view test of each tool with a choice, and of one without | Built |
| 2. The colour | The place after a ramp's last colour | A view test that it adds one mid grey and chooses it, and that Default has none | Built |
| 3. The words | The features entries | Read against the code | Built |
| 4. Checks | `make check`, and the real-window walks it touches | All pass | Built |

## Step results

Not in a pull request yet.

- **The key:** `choiceKey` and `switchChoice` in
  `editor/views/pixelview/tools.go`. Verified by
  `TestFSwitchesAToolsChoice`.
- **The colour:** `rampRow.add`, `pressAdd` and `drawAdd` in
  `editor/views/paletteview/rows.go`, and `addColor` in its `inspector.go`.
  Verified by `TestAColourIsAddedAtARampsEnd`.
- **The words:** the entries under Drawing and under Palettes and
  transparency in [the editor features](../EDITOR_FEATURES.md).
- **Checks:** `make check` passes. In a real window,
  `TestAPiecesShadowStaysInAWindow` fills the Rectangle with F, and
  `TestPaletteEditorEditsAPalette` adds a colour at a ramp's end and finds
  it in the saved palette. `TestPixelEditorDrawsShapes` passes unchanged.
  The whole real-window suite waited for its author's word, and was run on
  2026-12-07 on `87e468f`, which holds increments 75 to 83: all 99 walks
  pass, with none skipped.

## Changed after its author tried it

- None yet.

## Not in this increment

- **VGA colours to choose from.** Which colours, and where they are
  offered, are asked of its author and not answered.
- **A key sheet for the Pixel editor,** as the Map has.
