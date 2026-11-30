# Increment 67: Quick taps are all taken

**Status:** Built

A key pressed while the player is still taking a step now takes its own step
at once, so quick taps are never lost. Until now a step held the player for
its ten ticks and one press was remembered during it, so taps that came
faster than a step, about six a second, were dropped: its author found that
hitting left and up over and over, which Ultima V Redux picks up every time,
was ignored here. It changes the walking rules of
[increment 2](0002-walk-the-map.md) and [increment 14](0014-launch.md), in
the engine's `play` package, which the Map's Preview, the Play tab and a
game's own program all walk through. It is held to the same strict checks as
[increment 1](0001-foundation.md).

## What it proves

1. **Every quick tap moves one cell:** twelve taps, left and up in turn with
   each key down for 50 ms, end six cells left and six up whether a tap comes
   every 150, 125, 100 or 80 ms. Before, those lost 1, 2, 4 and 5 taps.
2. **Rolled taps too:** the same taps with each key still down for 30 ms
   after the next goes down end in the same cell.
3. **Holding keeps its pace:** a held key still steps every `StepTicks`, so
   tapping one key can outrun holding it.
4. **The slide does not jump:** a step cut short is drawn carrying on from
   where the player was, and ends in the new cell.

## Decisions

Reported by its author on 2026-11-28, in his words: "the movement isn't as
good as ultima v redux - in redux I can quickly hit left and up over and
over and it will pick those movements up, but here is seems to ignore them."

Found the same day by reading both and playing the same taps through each
rule. Here a step held the player for `StepTicks`, 10 ticks or 167 ms, and a
press during it was kept in one place that a second press replaced, then
taken when the step ended. Ultima V Redux accepts a key that differs from
the last one, or any key pressed after a moment with none held, at once, and
makes only a key held down wait, 165 ms.

Agreed by its author on 2026-11-28, before building:

- **A changed direction is taken at once, as Ultima V Redux does.**
  (Rejected: keeping the fixed step and remembering every tap, which loses
  none but plays them out at six a second, so the player walks on after the
  tapping stops.)
- **The same key tapped again is taken at once too,** so every press moves
  at once whichever key it is, and holding stays at a step every 10 ticks.
  Tapping can then outrun holding, as in Ultima V Redux. (Rejected: only a
  different direction at once, with taps of one key kept to the held pace,
  which still loses some.)
- **A step cut short is drawn carrying on from where the player is,**
  towards the new cell, so quick taps look like one run with its corners
  rounded. (Rejected: finishing the old step in an instant and then sliding,
  which keeps every step on the grid but looks jerky.)
- **The key pressed decides its step alone,** whatever is still held, so
  left then up with the fingers rolling ends one cell left and one up.
  Two keys held still walk diagonally once that step ends, and two keys
  pressed almost together still make one diagonal step. (Rejected: the press
  joining the key still down, which carries the player further than was
  tapped.) Ultima V Redux has no diagonals, so this was asked separately.

Chosen while building, for its author to check:

- **Only a press turns a step into a diagonal.** A second direction within
  `JoinTicks` of a step joins it when it is pressed then, with the first
  still held. A key merely still down from an earlier step no longer bends a
  later one; before this increment that could not arise, since every step
  took all the keys held.
- **A press that cannot step leaves the step under way alone.** Pressed into
  a wall, the player turns to face it and finishes the step they were
  taking.
- **Nothing is remembered any more.** With every press taken on its own
  tick, the one remembered tap has nothing left to do and is gone.
- **The slide starts from a point, not a cell.** The player now holds where
  they were drawn when the step was taken (`SlideX`, `SlideY`), which is the
  cell the step left unless it cut another short. `From` is still the cell
  the step left.
- **Nothing else keeps time by the player's step.** NPCs walk at
  `StepTicks` by their own count and are unchanged, so a tapping player can
  outpace them. A step onto a portal or stairs is taken the same way as
  before.

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. The rule | A press during a step takes its own at once, by the keys pressed alone; a join needs a press; the remembered tap goes | Tests of quick and rolled taps at four rates, one key tapped, a key still held, and a press into a wall; the walking tests of increments 2 and 14 pass unchanged | Built |
| 2. The slide | A step cut short is drawn from where the player was | A test that the slide starts there, never jumps and ends in the new cell | Built |
| 3. The words | The features entry and the package's own description | Read against the code | Built |
| 4. Checks | `make check` and the real-window suite | All pass | Built |

## Step results

Not in a pull request yet.

- **The rule:** `play.Run.walk` tries a join, then a step by `Input.Pressed`
  alone, before it counts the step under way on; `join` needs a press on its
  tick; the `queued` field is gone. Verified by `engine/play/taps_test.go`:
  `TestQuickTapsAreAllTaken`, `TestRolledTapsAreAllTaken`,
  `TestTheSameKeyTappedQuicklyOutrunsHolding`, `TestAPressCutsAStepShort`,
  `TestAKeyStillHeldDoesNotBendALaterStep` and
  `TestAPressIntoAWallLeavesTheStep`. The tests read the keys once a tick as
  the player's window does, `Pressed` being the keys newly down. Every test
  in `engine/play/play_test.go` passes as it was written.
- **The slide:** `Player.At` slides from `SlideX`, `SlideY`, which `begin`
  sets to where the player is drawn as the step is taken. Verified by
  `TestTheSlideCarriesOnFromWhereItWas`, and by `TestSlideIntoTheCell`
  unchanged.
- **The words:** the walking entry in
  [the editor features](../EDITOR_FEATURES.md) and the comment at the head
  of `engine/play/play.go`.
- **Checks:** `make check` passes: formatting, the strict lint with no
  findings, vet, and every test of both modules with the race detector. The
  whole real-window suite passes: all 93 tests on `0b0d9c3`, run from a
  frozen copy with an empty screenshot folder in under 20 minutes. The
  tests play taps by the clock, not by a finger; its author tried the
  change by hand on 2026-11-28 and said it "works well".

## Changed after its author tried it

- None yet.

## Not in this increment

- **A game choosing its own timings,** which stays open in the editor
  features.
- **A longer wait before a held key first repeats.** A key held just past
  one step, 167 ms, takes a second step, as before.
- **NPCs or anything else moving faster.** Only the player's keys changed.
