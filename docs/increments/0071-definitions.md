# Increment 71: Definitions the author makes

**Status:** Planned

The grounds, walls, doors, stairs and pickups a map is made of become the
project's own: its author makes them, names them, says what each does and
chooses the sprite that shows it, in a new section of the Project window.
Until now they were a fixed list built into the engine, the stand-ins, and a
sprite was tied to one of them from the Pixel editor's Shows menu. A project
made before opens with the same things it had, now its own to change. It
builds on the two layers of a cell from [increment 1](0001-foundation.md),
the sprites that show stand-ins from [increment 14](0014-launch.md) and the
Project window of [increment 32](0032-the-project-window.md). It is held to
the same strict checks as [increment 1](0001-foundation.md).

## What it proves

1. **No cell of any map changes:** a floor saved before reads the same, and
   each thing it names is found among the project's definitions.
2. **A project made before keeps what it had:** the built-in things as
   definitions of its own, each with the sprite that showed it, and the
   player's sprite in the game's settings.
3. **A definition made, changed or deleted behaves so everywhere:** in the
   Map, in a Preview and in a game, which all read the project's
   definitions and nothing built in.
4. **The step that makes the first definitions runs once:** a definition
   deleted afterwards stays deleted.

## Decisions

Asked for by its author on 2026-11-28, in his words: "we want to be able to
dynamicaly describe create different wall types, ground types etc." A
definition editor, separate from drawing art, was already agreed, with
stand-ins built in until it arrived.

Said by its author on 2026-11-29, of a first wireframe: "right idea but need
to see more UX. I imagine that this is a new project resource type where we
have specific menus for configuring them, and then it should be clean and
easy to select them in the map editor". The row was redrawn and he accepted
it the same day: "looks good". Asked what the section should be called, he
chose Definitions.

Agreed by its author on 2026-11-29, before building, as redrawn:

- **A new section of the Project window, Definitions,** lists Grounds,
  Walls, Doors, Stairs and Pickups. These five kinds are fixed.
- **Each is set in the inspector, with only the settings that fit it:** a
  ground can be walked on or not and can block sight; a wall always blocks
  walking and can block sight; a door is walked through and walls join it;
  stairs lead up or down; a pickup is small or medium. Each has a name, a
  flat colour for while it has no sprite, and the sprite that shows it.
- **A project made before opens with the built-in ten as things of its
  own,** each keeping the ID its floors already hold. Wall families A, B and
  C come across only where a floor uses them. A sprite that showed one of
  them becomes its sprite, and the sprite that showed the player goes to
  Settings. A new project starts with the same ten.
- **The Pixel editor's Shows menu goes.** A sprite is chosen from the thing
  it shows, and the Pixel editor says what uses a sprite.
- **Delete is offered once no map uses a definition.**

Chosen while planning, for its author to check:

- **A floor carries the definitions its cells are read by.** Whoever loads a
  floor gives it the project's; a floor given none reads the built-in ten,
  so a project that has never been opened in this editor still plays.
- **A definition is a document of its own,** with a name, a folder, tags
  and notes like any other. One the author makes is known to floors by its
  document's ID; the ten keep their old names for it, such as "grass".
- **The step that makes the first definitions is the orchestrator's,** run
  when a project opens and marked done in a document every project holds,
  which also keeps the order the Map lists definitions in.
- **The Shows menu, the player's sprite and "used by" are in this
  increment,** not the next as first planned, because the step that makes
  the first definitions moves the record the Shows menu wrote.
- **A wall still shows one sprite in every cell** until
  [increment 73](0073-a-walls-four-pieces.md).

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. A set of definitions | In the engine's `tiles`: a set that answers what the fixed list answered; a floor carries one; walking, stairs, joins, the ground behind a wall and both painters ask the floor's | Every existing test passes unchanged; tests of a floor given a set of its own | Planned |
| 2. A definition as a document | Its saved format, version 1; a plug-in with the edit that sets it; a game and the editor's views build the set from the project's definitions, and a definition's sprite shows it | Tests of the format, of the edit's undo, of a game loading a project's own definitions, and of one that has none | Planned |
| 3. The first definitions | The orchestrator's once-only step for a project made before and for a new one; the player's sprite in the game's settings, saved as version 2 | Tests that no cell changes, sprites are carried, families come only where used, and a deleted definition is not made again | Planned |
| 4. The Project window | The Definitions section, five lines in New ▾, an inspector for each kind, where it is used, and Delete once nothing uses it | View tests of the section and of each inspector | Planned |
| 5. Shows goes | The Pixel editor says what uses a sprite; Settings chooses the player's sprite | View tests | Planned |
| 6. The words | The features entries and the vocabulary | Read against the code | Planned |
| 7. Checks | `make check`, and the real-window suite | All pass | Planned |

## Step results

Nothing is built yet.

## Changed after its author tried it

- None yet.

## Not in this increment

- **Choosing a definition in the Map** from a list that is found in, added
  to and put in order, which is [increment 72](0072-definitions-in-the-map.md).
- **A wall's pieces,** which is [increment 73](0073-a-walls-four-pieces.md).
- **A sixth kind of thing,** such as furniture that covers several cells.
- **Doors that open and close,** which stays later, as already agreed.
