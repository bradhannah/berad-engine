# Increment 74: A right-click offers what the place holds

**Status:** Built

A right-click in the empty part of the Project window's list now offers
only what belongs to the place in hand: in Templates, a template and a
template folder, and nothing else. Until now it offered everything New ▾
makes, whatever place was shown, twenty lines of it in a project with
definitions. It changes the Project window's right-click menu, in the
places of [increment 32](0032-project-by-folders.md). It is held to the
same strict checks as [increment 1](0001-foundation.md).

## What it proves

1. **The menu follows the place:** what a right-click below the rows makes
   is of the kind the place lists, made in the folder in hand.
2. **Nothing is lost:** New ▾ still makes anything from anywhere.

## Decisions

Asked for by its author on 2026-11-29, of a screenshot of the menu opened in
Templates: "when i right click in the project resources - it let's you
create anything. I would prefer it is context sensitive to our project
resource selection." Shown what each place would offer, he said: "Yes,
build it".

Agreed by its author on 2026-11-29, before building:

- **A place that lists one kind of thing offers that kind and its
  folder:** Zones a zone; Workflows an NPC behaviour and a zone loop; NPCs
  an NPC; Sprites a sprite, and one drawn to each template; Palettes a
  palette; Templates a template; Definitions a ground, a wall, a door,
  stairs and a pickup. Sounds offers a sound, which has no folders.
- **A folder offers what its kind does,** made inside it.
- **Home keeps the whole list,** and so do search results.
- **World state and Settings offer nothing.**
- **New ▾ stays as it is.**

Chosen while building, for its author to check:

- **The lines keep the words New ▾ has for them,** as "Template folder",
  with a rule above the folder.
- **Floors in no zone offers what Zones does.**

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. The menu | A right-click below the rows lists what the place in hand holds | View tests of each place, of a folder, of Home, and of World state and Settings | Built |
| 2. The words | The features entry | Read against the code | Built |
| 3. Checks | `make check`, and the real-window suite | All pass | Built |

## Step results

Not in a pull request yet.

- **The menu:** `belowItems` and `itemSection` in
  `editor/views/browser/contextmenu.go`. Verified by
  `TestRightClickBelowOffersWhatThePlaceHolds`, and as before by
  `TestRightClickBelowTheRows`, which is on Home.
- **The words:** the entry under the Project window in
  [the editor features](../EDITOR_FEATURES.md).
- **Checks:** `make check` passes. The real-window walk of the right-click
  menu, `TestBrowserRightClickMenu`, right-clicks a place's heading and a
  folder, not the empty list, and passes unchanged. The whole real-window suite passes: all 93 tests on `0b0d9c3`, run from a frozen copy with an empty screenshot folder in under 20 minutes.

## Changed after its author tried it

- None yet.

## Not in this increment

- **New ▾ following the place.** It lists everything, as before.
- **A right-click on a place in the column at the left,** which already
  offered only that place's kind.
