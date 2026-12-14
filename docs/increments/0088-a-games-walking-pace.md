# Increment 88: A game's walking pace

**Status:** Built

A game says how fast its player and its NPCs walk. The Settings inspector
has a field for it, the walking pace, in cells a second; a project that
sets none walks at six, as every game did before. The Play tab, a Map's
Preview, a game's own program and the stage of the Figure editor all walk
at the pace the project sets. It builds on the walk of
[increment 2](0002-walk-the-map.md) and
[increment 67](0067-quick-taps.md), the game settings of
[increment 14](0014-launch.md) and the stage of
[increment 86](0086-a-characters-figure.md). It is held to the same strict
checks as [increment 1](0001-foundation.md).

## What it proves

1. **A game walks at the pace it sets:** at four cells a second a held
   direction takes a step every quarter of a second, the player's and an
   NPC's alike.
2. **A game that sets none walks as before:** six cells a second, and its
   saved settings are not changed.
3. **The pace is a field, and waits for Save.** A pace no game walks at is
   refused where it is typed.
4. **A game being played takes a new pace at once,** as it takes a new
   screen size.
5. **A figure walks on its stage as fast as in the game.**
6. **The field can be reached in a small window:** the Settings inspector
   scrolls what does not fit above its save bar.

## Decisions

Agreed by its author on 2026-12-13, before building:

- **The player walks slower than six cells a second.** After trying a
  figure's walk he said the movement was so fast that he did not really see
  it. Shown six, four and three cells a second side by side, he chose four
  for his game.
- **Each game sets its walking pace,** rather than the engine fixing one
  pace for every game. This settles what
  [the runtime directions](../EDITOR_FEATURES.md#runtime-directions) left
  open: whether a game chooses these timings or the engine fixes them.

Chosen while building, for its author to check:

- **The pace is a whole number of cells a second, from 1 to 6.** Each of
  those makes a step a whole number of ticks: 60, 30, 20, 15, 12 and 10.
  Six, the fastest, is the pace games walked at before.
- **A project that sets no pace walks at six,** so no game changes by
  itself, and its settings are saved as they were. The field shows the
  pace it walks at.
- **The slide keeps its share of the step,** four fifths, in whole ticks:
  at four cells a second a step lasts 15 ticks and its slide 12. The tick a
  key goes down then shows a little under a quarter of the step, where at
  six it shows a third.
- **NPCs walk at the same pace,** as they walked at the player's before.
- **How soon a second key joins a step into a diagonal is not changed,**
  four ticks at any pace, since it is about two keys pressed almost
  together and not about the walk.
- **The field is last in the Settings inspector,** under Player, headed
  Walking pace, with its unit beside it and a line under it saying what it
  sets.
- **The Figure editor's stage walks at the project's pace,** so a walk is
  judged there as it will look in the game.
- **The Settings inspector scrolls where it does not fit,** as a
  document's inspector does. In a small window with text at 150% the save
  bar already covered the buttons under Player; the walking pace, under
  them, could not be reached at all.

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. A run's pace | A run of the walk and an NPC walk at a pace; the default is six | Tests of every pace, the slide, and a pace changed during a step | Built |
| 2. The setting | Game settings hold a pace, version 3 of their format; the game runtime walks at it, and takes a new one while played | Tests of saving, refusing, earlier versions and a played game | Built |
| 3. The field | The edit that sets it, the field in the Settings inspector, and the Figure editor's stage | The undo contract and view tests | Built |
| 4. Checks | `make check`, and the real-window walks it adds or touches | All pass | Built |

## Step results

Not in a pull request yet.

- **A run's pace:** `play.StepTicksAt`, `play.SlideTicksAt`, `Run.Walk`
  and a pace on `npcrun.World`. `TestARunWalksAtItsPace`,
  `TestTheSlideLastsFourFifthsOfTheStep`,
  `TestWalkChangesThePaceOfAStepUnderWay` and
  `TestAnNPCWalksAtItsWorldsPace`.
- **The setting:** `TestSettingsHoldAWalkingPace`,
  `TestSettingsReadEarlierVersionsUnchanged` and
  `TestAGameWalksAtItsPace`, which walks the player and an NPC at four
  cells a second, then changes the pace of the game being played. Two
  were seen to fail with the code broken on purpose: a run that ignores the
  pace it is given, and NPCs left at the default pace.
- **The field:** the edit `game.settings.pace` in
  `TestEditsMeetUndoContract`; `TestWalkingPaceSetting` and
  `TestSettingsScrollInAShortWindow` in the Project window; and
  `TestTheFigureWalksAtTheGamesPace` in the Figure editor.
- **Checks:** `make check` passes. `TestAGamesWalkingPaceInAWindow`, a new
  real-window walk, types a pace of two into the Settings inspector of the
  sample, where it is not yet the project's, saves it and launches the
  game: a direction held for 35 frames walks two cells, where at six cells
  a second it walks four. `TestTheWalkingPaceFitsASmallWindow` saves the
  Settings inspector in a small window with text at 150%, at its top and
  scrolled to the pace by a click on the field, types a pace there and
  saves it; both pictures were looked at. With those two, the ten
  real-window walks that walk a character or open Settings were run, and
  all pass at the window's usual size: `TestADefinitionOfTheAuthorsOwn`,
  `TestBrowserMakesASpriteInAFolder`, `TestPreviewWalksAndClimbs`,
  `TestAFigureInAWindow`, `TestLaunchPlaysTheSample`,
  `TestPlayerPlaysTheSampleFromItsFolder`, `TestAPortalLeadsToAnotherZone`
  and `TestWatchOpensBesideItsMap`. The whole real-window suite was not
  run.

## Not in this increment

- A pace of an NPC's own, or one that changes with the ground walked on.
- A pace faster than six cells a second, or one that is not a whole number.
