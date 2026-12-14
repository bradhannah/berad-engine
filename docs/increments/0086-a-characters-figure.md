# Increment 86: A character's figure

**Status:** Built

A character's drawings are tied together by a figure: a thing of the
project, beside its sprites, that holds a sprite for each action, Stand and
Walk, and each way a character faces. The player and an NPC are shown by a
figure or, as before, by one sprite. Each facing is a sprite of its own, so
that each can later be animated on its own. A figure opens in a tab of its
own: a board of its eight slots, the slot in hand set in the inspector, and
a stage where the arrow keys walk the figure as a game shows it. An empty
west or east slot shows its opposite turned over, by itself, so a character
drawn facing one side already faces the other. It takes the place of the
Facings arrangement of [increment 85](0085-a-characters-facings.md), which
was taken out before it was merged; the turning of that increment stays,
and so do Copy, Paste and the two flips. It builds on a sprite's tiles of
[increment 70](0070-a-sprites-tiles.md) and the sprites that show the player
and an NPC of [increment 71](0071-definitions.md). It is held to the same
strict checks as [increment 1](0001-foundation.md).

## What it proves

1. **A sprite for each facing turns a character:** the player and an NPC
   shown by a figure show the sprite of the slot for what they are doing
   and the way they face, in a game, in a Preview and on the Map.
2. **A figure works from its first sprite:** an empty slot shows another by
   one rule, the same in a game and in the editor, and the board says which
   and whether it is turned over.
3. **A figure is made and filled where it is seen:** New ▾ and the Figures
   place make one; New sprite here makes a sprite for the slot in hand,
   names it and opens it, as one step of undo; Choose… puts in a sprite the
   project already has.
4. **One list says what shows a character:** a figure or a sprite is chosen
   in the same place, for an NPC, for the player and for a workflow's sprite
   value, and a project saved before reads as it did.
5. **A sprite knows nothing of facing:** the Facings arrangement is gone
   from the engine, the Pixel editor and the Project window, and a
   character one sprite shows looks the same every way.

## Decisions

Having tried increment 85 on 2026-12-13, its author wondered "if I should
have split these into separate sprites, which I can animate and then tie
them together through a different construct", and asked for "wireframes of
how we can stitch them together", adding "Perhaps, the stiching UI helps us
easily access them".

Agreed by its author on 2026-12-13, before building, from those wireframes:

- **Each facing is a sprite of its own,** rather than a sprite for each
  action holding its four facings.
- **A figure opens in a tab of its own,** the first of the samples drawn,
  with the figure also shown under the Pixel editor's canvas, which is
  [increment 87](0087-a-sprites-figure-under-its-canvas.md).
- **It takes the Facings arrangement's place now,** before anything is
  merged, so that no project is saved with a sprite arranged as Facings.
- **It is called a figure.**
- **An empty west or east slot shows its opposite, flipped, by itself,** and
  a sprite of its own in that slot takes the flipped one's place. Asked
  whether a slot should be able to show another flipped, he said "both
  modes perhaps - one that allows inferred flip, and the other that lets you
  override?", and then chose this, with no setting.

Drawn for him and not yet answered. Each is built as drawn, for him to
check:

- **Where no flip serves, an empty Walk slot shows what Stand shows** for
  the same facing, and **an empty Stand slot shows Stand, Facing south,** so
  a figure with that one sprite already works.
- **Stand and Walk are the only actions.**
- **A sprite made new in a slot is empty and named for its slot.**
- **A sprite is taken out of a slot by the first row of the list** it was
  chosen from, No sprite.
- **The words slot, Stand and Walk.**

Chosen while building, for its author to check.

What is saved, and the rule:

- **A figure is a document of its own,** of the format `figure`, saved
  under `figures/`. An empty slot is left out of what is saved.
- **What shows a character is still one field.** An NPC's details and the
  game's settings held a sprite's ID; the same field now holds a sprite's
  or a figure's, and a reader tells which by the document it names. No
  format's version changed.
- **The order a slot is filled in:** its own sprite; for west and east, its
  opposite's, turned over; for Walk, whatever Stand shows for the same
  facing, by the same two; then Stand, Facing south. A figure with nothing
  drawn shows nothing, and the character is drawn as one with no sprite is.
- **A slot counts as empty while its sprite has nothing to show:** its
  first tile is not painted on yet, the sprite was deleted or has not
  arrived, or it is of another tile size. So a sprite made new in a slot
  does not blank the character while it is being drawn.
- **A sprite in a slot shows its first tile,** however its tiles are
  arranged.
- **A character is walking while a step of its is under way,** through one
  step into the next, and standing otherwise.
- **A character one sprite shows still faces a way,** though it looks the
  same every way. Scripts of a walk are told so, as `faces:east:sprite`.
- **A sprite saved as Facings is refused,** as any arrangement the engine
  does not know is. Only a build of increment 85, never merged, wrote one,
  and nothing reads it back. See "On its author's project" for the one copy
  that held such a sprite.

The figure's tab:

- **The tab is called the Figure editor,** as a sprite's is the Pixel
  editor: the Project window's button reads Open in Figure editor.
- **The board is two rows, Stand and Walk, of four columns,** south, west,
  north and east, as drawn. A slot with a drawn sprite of its own is white;
  an empty one, or one whose sprite is not drawn yet, is dashed and shows,
  pale, what it shows in its place, with a mark when that is turned over.
- **A click takes a slot in hand,** and the inspector, headed Slot in hand,
  says what it holds and what it shows, with New sprite here, Choose… and
  Open. A double-click on a slot that holds a sprite opens it; on an empty
  one it only takes it in hand.
- **New sprite here** makes a sprite at the top of Sprites named for the
  figure and the slot, such as "Hero walk east", numbered from 2 when the
  name is taken. Its tile, the sprite and the slot's change are one step of
  undo, on the figure's own list, and what was made is deleted again when a
  later part is refused. It opens in the Pixel editor.
- **Choose… lists every sprite of the project,** with No sprite first.
- **The stage** is a plain floor of three rows and an odd number of columns,
  three to eleven, at a whole-number zoom up to four, and is left out where
  the window is too short for it. What the figure shows is on a tag above
  the floor, and beside it "Try it · The arrow keys walk the figure here, as
  a game shows it.", which is left out where there is no room for all of
  it.
- **The cards show no counts of frames,** and Walk's line reads "while it
  takes a step". The readout drawn for the status bar is not built.
- **Used by, in the tab's heading,** reads the game's settings and every
  NPC's details.
- **In a narrow window** the heading drops " · a slot for each action and
  facing" where it and Used by do not both fit, what a facing looks like
  wraps onto a second line, and the lines about the slot in hand wrap
  rather than being cut.

The Project window and the rest of the editor:

- **Figures is a place after Sprites,** and its folders, and before
  Palettes, with its own [+] and New ▾ › Figure and Figure folder. A new
  figure is named Figure 1, and so on, and starts with every slot empty.
- **A figure's picture is what it shows standing and facing south,** or its
  icon while nothing is drawn for that.
- **Deleting a figure leaves its sprites.**
- **The list that chooses what shows an NPC or the player** has No sprite
  first, then the figures under a heading, then the sprites under another.
- **The NPC's inspector says Shown by,** where it said Sprite: "Figure:
  Hero", "Sprite: Lantern", "Its token", or "Broken: what showed it was
  deleted". The game's settings say the same of the player, and the button
  beside it is Open figure or Open sprite.
- **A workflow's sprite value may hold a figure.** Its list has the two
  headings, and asks "Which figure or sprite?", only in a project that has
  figures.
- **The Used by column of Figures counts NPCs.**
- **History says** "Changed what shows" of an NPC and "Changed what shows
  the player in" of the settings.

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. The figure | In the engine's `art`: the actions, the slots, a figure, and what a slot shows when it holds nothing | Tests of every slot, of an empty one, of a sprite not drawn yet, and of saving and reading | Built |
| 2. In a project | The figure's document, the edit that puts a sprite in a slot or empties it, and a game reading figures from a folder or from the editor | The undo contract, and tests of what is refused and of loading | Built |
| 3. In a game | The player and an NPC shown by a figure: the slot for what it does and the way it faces | Tests of the player each way, standing and walking, and of when a character is walking | Built |
| 4. On the Map | An NPC shown by a figure, where it is placed and in a Preview | A view test | Built |
| 5. The figure's tab | The board, the slot in hand, New sprite here, Choose…, Open and the stage | View tests | Built |
| 6. The Project window | The Figures place, New ▾, a figure's picture, and choosing what shows an NPC, the player or a workflow's value | View tests | Built |
| 7. Facings taken out | The Facings arrangement, its strip and its refusals removed; the turning, and Copy, Paste and the flips, kept | Tests that a sprite knows nothing of facing and that one sprite shows a character every way | Built |
| 8. The words | The features entry and the vocabulary | Read against the code | Built |
| 9. Checks | `make check`, and the real-window walks it adds or touches | All pass | Built |

## Step results

Not in a pull request yet.

- **The figure:** `art.Action`, `art.Slot`, `art.Figure` and `art.Shown`,
  with `Figure.Shows`, which holds the rule.
  `TestAFigureShowsTheSpriteOfItsSlot`, `TestAnEmptySlot`,
  `TestASpriteNotYetDrawn`, `TestAFiguresSlots` and
  `TestAFigureIsSavedAndRead`.
- **In a project:** `FigureDocument` and the edit `art.figure.slot` in the
  editor's art plug-in. `TestAFiguresSlotMeetsTheUndoContract`,
  `TestAFigureSaysWhereItsSpritesSit`, `TestAFigureDocumentIsSavedAndRead`
  and `TestARefusedSlotLeavesTheFigureAlone`; in the engine's `gameload`,
  `TestLoadGathersTheFigureThatShowsACharacter`,
  `TestLoadWaitsForAFiguresSprites` and
  `TestLoadGathersAFigureAWorkflowSwitchesTo`.
- **In a game:** `player.Art.Pose`, which says what shows a character
  doing something and facing a way, and `Walking` on `game.Character`.
  `TestAFigureShowsThePlayer` and
  `TestACharacterIsWalkingWhileItTakesAStep`.
- **On the Map:** `TestAnNPCShowsTheSlotOfItsFigure`.
- **The figure's tab:** the view `figure`, in `editor/views/figureview`.
  `TestOpensTheFigure`, `TestAnUndrawnSlotBecomesItsOwnOnceDrawn`,
  `TestAClickTakesASlotInHand`, `TestChooseSetsTheSlotAtOnce`,
  `TestNewSpriteHereMakesASpriteForItsSlot`,
  `TestARefusedSpriteLeavesNoTile`, `TestTheArrowKeysWalkTheFigure` and
  `TestAShortWindowLeavesTheStageOut`.
- **The Project window:** `TestTheFiguresPlaceMakesAndOpensFigures`,
  `TestNewOffersAFigureAndItsFolder`, `TestAFigureShowsAnNPC`,
  `TestAFigureShowsThePlayer`, `TestAFigureIsPicturedStandingFacingSouth`
  and `TestAnNPCsCardShowsItsFigure`; a workflow's value in the Workflow
  view's `TestSettingAFigure`.
- **Facings taken out:** `art.ArrangeFacings`, `Sprite.Faced`,
  `Sprite.FacingTile` and `Sprite.FacingsDrawn` are gone, with the Pixel
  editor's Facings choice and the Project window's refusal. `art.Facing`
  stays, as the way a character faces. `TestTheFourFacings`,
  `TestASpriteKnowsNothingOfFacing`, `TestOneSpriteShowsThePlayerEveryWay`
  and `TestAnNPCOneSpriteShowsTurns`; Copy, Paste and the flips keep
  `TestATileIsCopiedPastedAndFlipped`, `TestPasteRefusesWhatDoesNotFit` and
  `TestAFlipLeavesOutWhatTheTemplateDoesNotAllow`.
- **Checks:** see [increment 87](0087-a-sprites-figure-under-its-canvas.md),
  whose checks were run on the two together.
- **On its author's project:** a copy of his project held the one sprite a
  build of increment 85 had saved as Facings, with his four drawings of his
  player. Of that copy this build says that the project cannot open as it
  is, names the sprite and `sprite arranged "facings"`, and offers to open
  without it. A one-off script, not part of the engine and kept nowhere,
  made a second copy in which the four tiles are four sprites of one tile
  each, a figure holds them in its Stand slots and the game's settings name
  the figure. On a throwaway copy of that one, opened as he had left its
  window: the Figures place showed the figure by his drawing; the figure's
  tab showed the four, with each Walk slot showing Stand's for the same
  facing; the settings said Figure, with Open figure; and the list that
  chooses what shows the player had the figure under its own heading. The
  game launched from the editor and the game played from the folder both
  showed his drawings turn south, east, west and north.

## Not in this increment

- **Frames and their timing.** A slot's sprite shows its first tile; the
  animation agreed in [the features](../EDITOR_FEATURES.md#animation) is
  not drawn for a figure yet.
- **Any action but Stand and Walk,** and **a game's own number of
  facings,** such as eight.
- **Which way a placed NPC faces to begin with,** and **a workflow node
  that turns an NPC** without moving it, as increment 85 left them.
- **Reading a sprite saved as Facings.**
- **The readout in the status bar** drawn on the wireframe.
