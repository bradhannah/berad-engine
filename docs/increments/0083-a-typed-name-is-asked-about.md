# Increment 83: A typed name is asked about

**Status:** Built

In a Map, an anchor's name that is typed and not saved is now asked about
before whatever lets go of the anchor. Until now only a press on the map, a
choice from a cell's menu and the closing of the tab asked
`Save changes to “Desk”?`. Escape, another floor, another tab asking the
Map to show something, and the stairs a Preview takes all let go of the
anchor with no question, and what was typed was lost. Three smaller faults
beside these are put right: what stays selected after Cancel, the count a
stroke says after an undo in the middle of it, and Backspace on a thing
held in the middle of a move. Six of these were found while
[increment 82](0082-what-the-cells-hold.md) was reviewed, and recorded
there as found and left; the stairs of a Preview and Show on map were
found while the code was read for this increment. All are older than
increment 82. It builds on the Select of
[increment 65](0065-select-then-inspect.md) and on "fields wait for Save"
in [the editor features](../EDITOR_FEATURES.md#principles), and is held
to the same strict checks as [increment 1](0001-foundation.md).

## What it proves

1. **Escape asks:** with an anchor's name typed and not saved, and the
   keyboard off the field, Escape brings `Save changes to “Desk”?` before
   it selects nothing. Cancel, or Escape again, leaves the anchor selected
   with its name as typed.
2. **Another floor asks:** Page Up, Page Down and a click in the list of
   floors, also while a place is picked for another tab. After Cancel the
   floor shown stays.
3. **Being asked to show something asks:** Show on map on an NPC in the
   Project window, and Open on a portal, ask the Map to show an NPC or an
   anchor. The Map now asks about the name before it goes anywhere, where
   it went to the other floor first and lost the name. After Cancel
   nothing is changed: not the floor, not what is selected, not the tool in
   hand.
4. **The stairs of a Preview ask:** when the player, or the NPC watched in
   another view's preview, takes stairs and the Map would follow. The
   Preview waits under the question. After Cancel the Map stays where it
   is and the Preview runs on.
5. **Save and Don't save carry on** with what was pressed or asked for.
   Save saves the name first, on the floor the anchor is on.
6. **After Cancel only the anchor is selected:** a click on an NPC, a
   portal, an ambient sound or the player's start, and a choice from the
   menu of a cell that holds several things, no longer leave that thing
   selected beside the anchor.
7. **A stroke counts its own cells after an undo:** what is painted after
   Cmd+Z or Cmd+Shift+Z in the middle of a stroke, with the button held,
   says "Painted 2 cells" where two were painted.
8. **Backspace in the middle of a move removes and moves nothing:** the
   thing held is removed where it stood, and the button let go next asks
   the project for nothing.
9. **Nothing else behaves differently:** `make check` passes, and so do
   the real-window walks the change touches.

## Decisions

Agreed by its author on 2026-12-07, before building:

- **Ask, as elsewhere.** For Escape, another floor and a thing the Map is
  asked to show: the question the Map already asks when another thing is
  clicked, `Save changes to “Desk”?`, with Save, Don't save and Cancel.
  Save and Don't save carry on with what was pressed. Cancel changes
  nothing: the same floor, the anchor still selected, the name as typed.
  (Not chosen: the key or click doing nothing while the name is unsaved,
  with the status bar saying why.)
- **The count after an undo is put right now.** What is painted after an
  undo or a redo in the middle of a stroke counts only its own cells.
  (Not chosen: leaving it recorded as found and left.)
- **Backspace in a move is put right now.** Backspace lets go of the move
  as it removes the thing. An anchor, which was moved first and then
  removed, is removed where it stood. (Not chosen: leaving it.)
- **A Preview's stairs ask too.** This way of losing the name was not among
  those the reviews found; it was put to its author with the others. The
  question comes as the stairs are taken, and the Preview waits under it.
  Save and Don't save follow to the other floor. Cancel keeps this floor,
  the anchor and the typed name, and the Preview runs on with the player
  out of sight until its author goes to their floor. (Not chosen, though
  recommended: leaving it for a later increment.)
- **Built now, on top of increments 75 to 82,** which were not merged yet.

Chosen while building, for its author to check:

- **Esc in a field is as it was.** It leaves the field and keeps what was
  typed ([increment 59](0059-keys-in-a-field.md)). It is the Escape after
  it, which selects nothing, that asks.
- **Show on map asks as Open on a portal does,** though the reviews named
  only an anchor. Both come to the Map the same way, and both went to the
  other floor first.
- **A thing on the floor shown is asked about before it is selected,**
  where the question came after. Cancelled, the Map takes no tool in
  hand: before, Select was taken in hand even so.
- **Asked to show the very anchor whose name is typed, the Map asks
  nothing.** It is selected already, and stays so with its name as typed;
  Select is taken in hand.
- **While a place is picked for another tab,** Page Up, Page Down and the
  list of floors ask the same way. After Cancel the pick goes on, on the
  floor shown.
- **At the stairs the status bar says they were taken at once,** whatever
  is then answered. After Cancel the Map does not ask again while the
  player or the NPC stays on that floor, and their coming back to the
  floor shown asks nothing. It asks again when stairs next lead to a floor
  that is not shown.
- **The keyboard stays in the name's field** when the question comes while
  the name is being typed, as it can at the stairs of another view's
  preview. After Cancel the typing goes on where it was.
- **What is being dragged ends when the question is asked,** in that
  frame: a stroke, a box, a move or an edge of the floor, as when any
  question comes ([increment 82](0082-what-the-cells-hold.md)).
- **A floor that has left the zone while the question was up is not
  shown.** After Save or Don't save the Map stays where it is.
- **The key alone begins the stroke's new step.** Cmd+Z or Cmd+Shift+Z in
  the middle of a stroke makes what is painted after it a step and a line
  of its own, with its own count, also where the project had nothing to
  undo or redo.
- **Backspace lets go of a move only where it removes something.** The
  player's start, which Backspace does not remove, is still moved when the
  button is let go. Delete does as Backspace does.

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. Asking before the anchor is let go of | `leaveAnchor` and `showFloor`, and Escape, the floors, a thing to show and a Preview's stairs going by them | Tests of each way with each of the three answers | Built |
| 2. Only the anchor after Cancel | The question after a press lets go of what the press selected, and selects it again after Save or Don't save | A test of each kind of thing, and of a choice from a cell's menu | Built |
| 3. The stroke's count | An undo or a redo by key in the middle of a stroke begins a new step | A test of the sentences and the gestures | Built |
| 4. Backspace in a move | Backspace lets go of the move of what it removes | A test of each kind of thing, and of the player's start | Built |
| 5. The faults put back | Each fault put back in the code in turn | A new test fails with each | Built |
| 6. The words | The features entry and the README | Read against the code | Built |
| 7. Checks | `make check`, and the real-window walks the change touches | All pass | Built |

## Step results

Not in a pull request yet.

- **Asking before the anchor is let go of:** in
  `editor/views/mapview/mapview.go`, `leaveAnchor` asks before, where
  `guardAnchor` asks after a press; `showFloor` shows another floor by it,
  and `switchFloor` is left for what asks nothing. In
  `editor/views/mapview/leaving_test.go`:
  - `TestLeavingAnAnchorAsksAboutItsTypedName` types a name, takes the
    keyboard off the field and lets go of the anchor ten ways: Escape,
    Page Up, Page Down, a click in the list of floors, being asked to show
    an anchor or an NPC on another floor or on this one, and Page Up and
    the list of floors while a place is picked. Each is answered with
    Cancel, Don't save and Save. The question comes; until it is answered
    the floor, the anchor and the name stay; Cancel leaves them, and the
    name is then saved as typed; Don't save and Save carry on, Save with
    the name saved on the anchor's floor.
  - `TestEscapeTwiceKeepsTheName`,
    `TestShowingAThingCancelledLeavesTheToolInHand`,
    `TestShowingTheAnchorBeingNamedAsksNothing`,
    `TestAFloorGoneWhileAskedIsNotShown` and
    `TestTheQuestionEndsWhatIsBeingDragged`.
  - `TestTheStairsOfAPreviewAskAboutATypedName` walks the player up the
    stairs with each answer; after Cancel the preview runs on with the
    player upstairs, and the player coming back down asks nothing.
    `TestTheWatchedNPCsStairsAskAboutATypedName` has the NPC watched climb
    while the name is being typed; after Cancel the typing goes on.
- **Only the anchor after Cancel:**
  `TestCancelLeavesOnlyTheAnchorSelected` clicks an NPC, a portal, an
  ambient sound and the player's start, and chooses a portal and a sound
  from the menu of a cell that holds several things.
- **The stroke's count:** `commonKeys`;
  `TestAStrokeCountsItsOwnCellsAfterAnUndo` in `sentences_test.go`, with
  a stroke that begins under a wall and is carried on in the open.
- **Backspace in a move:** `deleteSelection`;
  `TestBackspaceInAMoveRemovesAndMovesNothing` in `select_test.go`.
- **The faults put back:** each of 21 faults was put back in the code in
  turn, the six that were found and what was chosen while building, and a
  new test failed with each.
- **A line in History was never one of the ways.** The reviews of
  increment 82 recorded that a line in History for an anchor on another
  floor lost the name. That is what the Map's code did when it was handed
  such a line. In a window the line does not reach it: a line in History,
  and Back, are not passed on to a tab while something in it waits for
  Save, and the status bar says "Kept what is selected in this tab: it
  has changes waiting for Save"
  ([increment 45](0045-history-lines-select.md)). What did reach the Map
  with a name unsaved was another tab: Show on map on an NPC, and Open on
  a portal. Those are what now ask. The real-window walk drives the line
  in History and Show on map. Back, and Open on a portal in another tab,
  were read in the code and not driven in a window; the view's tests ask
  the Map to show an anchor as Open does.
- **In the real window:** `TestATypedNameIsAskedAbout` adds an anchor on
  the sample's upper floor and types a name. The Project window then
  presses Show on map on the customer, who stands on the floor below: the
  question comes, and after Cancel the upper floor is shown with the
  anchor selected. A click on a line in History is kept from the Map, and
  says so. Escape asks, and Escape again is Cancel. Page Down asks, Save
  goes to the floor below, and the name is in the saved file.
- **Checks:** on 2026-12-07 `make check` passes: the formatting check,
  lint with nothing found, vet, and every test of both modules with the
  race detector. In real windows the new walk passes, and so do the 22
  walks that press what this increment changes, run together:
  `TestMapPaintsDrawsAndUndoes`, `TestWallFamiliesForARoomAndARun`,
  `TestQuitAsksThenClosesEveryTab`, `TestViewsShareUndo`,
  `TestPreviewWalksAndClimbs`, `TestNPCFollowsItsWorkflow`,
  `TestPickingACallsPlace`, `TestUndoSaysWhatItTookBack`,
  `TestMovingThePlayer`, `TestTheCustomerTakesTheStairs`,
  `TestAPortalLeadsToAnotherZone`, `TestSelectThenInspect`,
  `TestShowingThePlayer`, `TestTheBellInterruptsTheClerk`,
  `TestWatchOpensBesideItsMap`, `TestASpritesTilesAsAPattern`,
  `TestASampleZoneLoop`, `TestTheCalmerEditor`,
  `TestThePondIsMendedInAWindow`, `TestConstants`,
  `TestDefinitionsInTheMap` and `TestAGroundsEdgeInAWindow`. The new
  walk then passes ten times more, one after another. The whole
  real-window suite was then run on the increment as committed: all 99
  walks pass, with none skipped.

## Found and left as it is

Each is from before this increment, and for its author to say.

- **A wall or a cell clicked is not selected after the answer.** With a
  name unsaved, a click on a wall's run or on a cell with nothing to select
  asks; after Save or Don't save nothing is selected, where an NPC, a
  portal, a sound or the start that was clicked is.
- **Save, at the question, can be refused after the Map has moved on.**
  The project refuses a name that is blank or that another anchor of the
  floor has. The Map has by then let go of the anchor, so the name typed
  is gone and the status bar shows the refusal.
- **A line in History and Back keep what is selected and say so,** where
  another tab's asking now brings the question. The two differ.
- **A Preview's view follows a player who is on a floor that is not
  shown,** as it did when Page Up was pressed in the middle of a preview,
  and does now after Cancel at the stairs.
- **An undo by key that takes back the placing of a thing held in the
  middle of a move** leaves the move to ask for a thing that is gone, as
  Backspace did.
- **The floor shown leaving the zone lets go of the anchor unasked,** as
  another window may make it do. The name typed is lost.

## Not in this increment

- Asking, rather than keeping what is selected, at a line in History and
  at Back.
- Selecting the wall or the cell that was clicked once the question is
  answered.
- What a Preview shows while its player is on a floor that is not shown.
