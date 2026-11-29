# Increment 72: Definitions in the Map

**Status:** Planned

The Map's list of what a tool paints with becomes a list an author can live
in once a project has many grounds and walls: every definition under its
folder's name, each showing its sprite, found by typing, put in the order
its author wants, and made on the spot. A cell's ground is taken in hand by
Alt-clicking it, and what is in hand is described in the inspector, with a
way to its page in the Project window. It builds on the definitions of
[increment 71](0071-definitions.md) and the Map's left panel of
[increment 66](0066-a-calmer-editor.md). It is held to the same strict
checks as [increment 1](0001-foundation.md).

## What it proves

1. **A list of many definitions stays quick to use:** folders name its
   groups, Find narrows it, and the first nine keep their number keys.
2. **The order is the author's and the project's:** Move up and Move down
   are edits, undone like any other, and every Map lists the same order.
3. **A definition can be made without leaving the Map,** and is in hand
   once made.
4. **What a cell holds can be taken in hand from the cell.**

## Decisions

Said by its author on 2026-11-29, of definitions: "it should be clean and
easy to select them in the map editor". The row was redrawn and he accepted
it the same day: "looks good".

Agreed by its author on 2026-11-29, before building, as redrawn:

- **The list at the left holds every definition the tool in hand paints
  with,** under its folder's name. Each shows its sprite, or its flat
  colour.
- **Find appears once there are more than nine.**
- **+ New ground… makes one in place:** its name, its flat colour and
  whether it can be walked on, then Make or Cancel. Make puts it in hand,
  ready to paint with; its sprite and the rest are set in the Project
  window.
- **Right-click one: Show in Project, Move up, Move down.** The order is
  the author's and is the same on every map.
- **The inspector says what is in hand:** its name, what it does, its
  sprite, and Show in Project.
- **Alt-click a cell takes its ground in hand,** said in the status bar,
  as "Took Dry grass from 5, 3 in hand".
- **1 to 9 take the first nine in the list.**
- **Walls and the rest get the same list under their own tools.**

Chosen while planning, for its author to check:

- **The number keys keep to the whole list's first nine while Find narrows
  it,** so a key always takes the same definition.
- **Move up and Move down move a definition among those of its folder,**
  which is the group it is listed in.
- **The order is one edit to one document every project holds,** the one
  that already records that the first definitions were made.
- **Under Doors, stairs, pickups, + New… asks which of the three,** then
  shows the same few fields.
- **Alt-click takes what the tool in hand paints with:** a ground with
  Ground, a wall with Walls, a door, stairs or a pickup with the third
  tool. A cell with nothing of that sort says so and changes nothing.
- **A definition in hand that is deleted gives way to the first in the
  list.**
- **Show in Project brings the Project window forward with the definition
  selected.**

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. The shared list | A grid of chips takes headings between its lines, and a chip can show a picture | Tests of where chips and headings fall, and that a grid with no headings is laid out as before | Planned |
| 2. The order | An edit that sets the order definitions are listed in | The shared test that applying and undoing restores the same data | Planned |
| 3. The list in the Map | Folders' names, sprites on chips, Find past nine, the number keys, and what is in hand when a definition goes | View tests of each | Planned |
| 4. Made in place | + New ground… and its few fields, for each tool that paints with definitions | View tests that Make sends one definition and takes it in hand, and Cancel sends nothing | Planned |
| 5. In hand | The inspector's part for what is in hand, Show in Project, the list's right-click menu with Move up and Move down, and Alt-click | View tests of each, and of the Project window selecting what it is asked to show | Planned |
| 6. The words | The features entries and the vocabulary | Read against the code | Planned |
| 7. Checks | `make check`, and the real-window suite | All pass | Planned |

## Step results

Nothing is built yet.

## Changed after its author tried it

- None yet.

## Not in this increment

- **Dragging a chip to reorder it,** or into a folder. Folders are set in
  the Project window.
- **Setting a definition's sprite from the Map.**
- **A wall's pieces,** which is [increment 73](0073-a-walls-four-pieces.md).
