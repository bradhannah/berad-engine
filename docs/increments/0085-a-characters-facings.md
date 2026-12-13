# Increment 85: A character's facings

**Status:** Built

**Changed before it was merged:** the Facings arrangement described here, a
sprite of four tiles, was taken out by
[increment 86](0086-a-characters-figure.md), where a figure holds a sprite
for each facing. What is left of this increment is that a character faces
one of four ways, and Copy, Paste and the two flips of the tile in hand.
See [Changed after its author tried it](#changed-after-its-author-tried-it).
The rest of this record is as it was built.

A character that turns is drawn as four tiles, one for each way it faces,
and a game shows the one for the way it last stepped. Until now a character
showed one tile whichever way it went. A sprite is set to Facings in the
Pixel editor, as a ground is set to Ground pieces, and its four tiles are
named by the way the character is facing: south, west, north and east. So
that one drawing can become the next, the tile in hand can be copied,
pasted over another and flipped, left to right or top to bottom. It builds
on a sprite's tiles of [increment 70](0070-a-sprites-tiles.md), a wall's
and a ground's pieces of [increment 73](0073-a-walls-four-pieces.md) and
[increment 77](0077-a-grounds-edge.md), and the sprites that show the
player and an NPC of [increment 71](0071-definitions.md). It is
held to the same strict checks as [increment 1](0001-foundation.md).

## What it proves

1. **Four drawings turn a character:** the player and an NPC show the tile
   of the way they face, in a game, in a Preview and on the Map.
2. **A character is never missing:** a facing not drawn yet shows the
   first, Facing south, and a sprite that is not Facings shows as it did.
3. **A tile is drawn once and reused:** copied, pasted over another and
   flipped, each as one step of undo, in any sprite.
4. **A sprite is kept to what it fits:** Facings are refused to a
   definition, in the Pixel editor and in the Project window.

## Decisions

Asked for by its author on 2026-12-13: "we need to add a title sprite
pattern similar to ground pieces - but for npc directions, there will be
four cardinal directions. We would describe the direction they are FACING".
And, the same day: "also, I will want to be able to easily select one of
those images, copy it and paste it, then flip it horiz or vertical".

He was asked three things before building, who turns, what the four are
called and what a diagonal step shows, and sent the second request in place
of an answer. Each was built as recommended and is listed below for him to
check.

Chosen while building, for its author to check:

- **Facings is a sixth choice in the Pixel editor's strip,** beside Ground
  pieces. A sprite arranged so holds exactly four tiles.
- **The four are Facing south, Facing west, Facing north and Facing east,**
  after his word "cardinal". South is down the screen, towards whoever
  plays; north is up the screen, the character's back turned.
- **They are held in that order, and the first is Facing south,** the way a
  character starts, so it is what shows wherever nothing says which way a
  character faces.
- **NPCs and the player both turn,** when the sprite that shows them is
  arranged as Facings. Nothing else about either changes.
- **A character faces the way it last stepped,** also when the step was
  blocked: walking into a wall turns it. It starts facing south.
- **A diagonal step** keeps the way already faced when that is up or down
  and is one of the step's two; otherwise it faces left or right, the
  step's sideways part.
- **A facing not drawn yet shows Facing south.** Each of the four has a
  tile of its own from the start, empty until painted on; none is made from
  another.
- **Where it is placed on the Map an NPC shows Facing south.** In a Preview
  it shows the way it faces.
- **Becoming Facings:** a sprite of one tile keeps it as Facing south and is
  given the other three, empty. A sprite of four tiles that are not pieces
  keeps them, in their order. Any other number is refused, and so are a
  wall's and a ground's pieces, each with a sentence. Changing from Facings
  to another arrangement keeps the four tiles.
- **Facings are for characters.** The Pixel editor refuses Facings while a
  definition shows the sprite, and the Project window lists a sprite
  arranged so apart, greyed, when a definition chooses one, and refuses it
  with a sentence.
- **The strip shows the four cards,** each with its drawing, or while it is
  empty an arrow the way it looks, and its name; a sentence under them says
  what goes in the one in hand; and at the right the four as they turn,
  round an empty middle.
- **Copy, Paste and the two flips act on the tile in hand,** whatever the
  sprite's arrangement: a facing, a piece, a tile of a pattern. They are in
  the left panel, under the tools, headed The tile in hand, and by key:
  Cmd+C, Cmd+V, H for Flip horizontal and V for Flip vertical. The keys
  work while the panel is folded.
- **Copy puts the tile on the system's clipboard,** as the Workflow canvas
  does with nodes, so it can be pasted into another sprite or another
  window. Paste paints what was copied over the tile in hand; a tile of
  another size, and anything that is not a tile, is refused and paints
  nothing.
- **Each of Paste and a flip is one paint and one step of undo,** and says
  what it did. A pixel the sprite's template does not allow is left as it
  is, and counted in what is said. A piece put together from the four has
  no tile of its own and is refused.
- **Flip horizontal turns the tile over left to right,** and Flip vertical
  top to bottom. Neither turns it a quarter.
- **The saved sprite's format is still version 3,** with a new value,
  `facings`, for how its tiles are arranged. A build made before this
  increment does not read a sprite arranged so.
- **What an earlier agreement said** (2026-10-25, in
  [the features](../EDITOR_FEATURES.md#objects-and-definitions)): a sprite
  for each facing and action, and each game setting how many facings it
  uses. This increment holds the four standing tiles in one sprite, and
  four is fixed. Walking and a game's own number of facings are not built.

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. The rule | In the engine's `art`: a sprite arranged as facings, the four, and which tile a facing shows | Tests of each facing, of one not drawn and of what is refused | Built |
| 2. Who faces which way | In the engine's `play`, `npcrun` and `game`: the player and an NPC face one of four, by the rule for a diagonal | Tests of every step and of the player and an NPC as they move | Built |
| 3. The painters | A game, a Preview and the Map show a character's tile for the way it faces | A view test on the Map and in a Preview; a real-window walk in a launched game | Built |
| 4. The Pixel editor | Facings in the strip, the four cards and the four as they turn, and the changes to and from it | View tests | Built |
| 5. The tile in hand | Copy, Paste, Flip horizontal and Flip vertical, by button and key | View tests of each, of what is refused and of a template's pixels | Built |
| 6. What a sprite fits | The refusals in the Pixel editor and the Project window | View tests | Built |
| 7. The words | The features entry and the vocabulary | Read against the code | Built |
| 8. Checks | `make check`, and the real-window walk it adds | All pass | Built |

## Step results

Not in a pull request yet.

- **The rule:** `art.Facing`, `art.TheFacings`, `art.FacingOf`,
  `Sprite.Faced`, `Sprite.FacingTile` and `Sprite.FacingsDrawn`, and
  `ArrangeFacings`, which is valid only with four tiles.
  `TestACharacterShowsTheTileOfItsFacing`, `TestAFacingNotYetDrawn` and
  `TestFacingsAreExactlyFour`.
- **Who faces which way:** `play.Turn`, and `Faces` on `play.Player`,
  `npcrun.NPC` and `game.Character`, beside `Facing`, which stays the raw
  step. `TestTheFourWaysACharacterFaces`, `TestThePlayerFacesOneOfFour` and
  `TestMoveThenWait`.
- **The painters:** `player.Art.Facing` for a game; the Map's
  `spriteArt.facing`, and `Faces` on the Preview's entities.
  `TestAnNPCShowsTheTileOfItsFacing` reads on the Map which tile shows for
  the clerk where it is placed, in a Preview after it steps right, and
  while that facing's tile is empty.
- **The Pixel editor:** `TestACharactersFourFacings`.
- **The tile in hand:** `TestATileIsCopiedPastedAndFlipped`,
  `TestPasteRefusesWhatDoesNotFit` and
  `TestAFlipLeavesOutWhatTheTemplateDoesNotAllow`.
- **What a sprite fits:** `TestFacingsAreForCharacters` in the Pixel editor
  and `TestACharactersFacingsAreForCharacters` in the Project window.
- **Checks:** `make check` passes. `TestACharactersFacingsInAWindow`, a new
  real-window walk, sets the sample's Hero to Facings, paints a mark on its
  left, copies the tile, pastes it over Facing east and flips it so the
  mark is on the right, pastes it over the other two by key and by button,
  flips one top to bottom, then launches the game and turns the player
  east, north, west and south, each showing its own tile. It passes at the
  window's usual size and at the small window with text at 150%, where the
  sentence under the four wraps. The whole real-window suite has not been
  run on this increment.
- **On its author's project:** on a throwaway copy, the sprite that shows
  his player was set to Facings, copied, pasted and flipped as above, and
  the launched game showed it turn each way.

## Changed after its author tried it

Its author tried it on 2026-12-13, on a copy of his project, and said:
"yes, it works! at some point I will want to be able to animate them too.
I wonder if I should have split these into separate sprites, which I can
animate and then tie them together through a different construct".

Settled by its author on 2026-12-13, after trying it:

- **Each facing becomes a sprite of its own,** tied to the others by a
  figure, so that each can be animated on its own. The figure is recorded
  in [the features](../EDITOR_FEATURES.md#tiles-and-sprites).
- **The Facings arrangement goes before this increment is merged,** and
  the figure takes its place, so that no project is ever saved with a
  sprite arranged as Facings. The turning in a game, in a Preview and on
  the Map stays, and so do Copy, Paste and the two flips.

Both are built, on the same branch, as
[increment 86](0086-a-characters-figure.md) and
[increment 87](0087-a-sprites-figure-under-its-canvas.md). Of what this
record lists:

- **Gone:** Facings as a choice in the Pixel editor's strip, its four
  cards and the four as they turn; becoming Facings and what it refused;
  the refusal of a sprite arranged so to a definition; `ArrangeFacings`,
  `Sprite.Faced`, `Sprite.FacingTile` and `Sprite.FacingsDrawn`; and the
  tests that held them, `TestACharacterShowsTheTileOfItsFacing`,
  `TestAFacingNotYetDrawn`, `TestFacingsAreExactlyFour`,
  `TestACharactersFourFacings`, `TestFacingsAreForCharacters`,
  `TestACharactersFacingsAreForCharacters`,
  `TestAnNPCShowsTheTileOfItsFacing` and the real-window walk
  `TestACharactersFacingsInAWindow`. A sprite saved as Facings is refused,
  as any arrangement the engine does not know is.
- **Stays:** the four facings and their names; that the player and an NPC
  face the way they last stepped, with the rule for a diagonal step, in a
  game, in a Preview and on the Map; and Copy, Paste and the two flips of
  the tile in hand, with their buttons, their keys and their tests.

He has not said whether the player should turn as well as NPCs, what the
four are called or what a diagonal step shows; those stay as chosen above,
for him to check.

## Not in this increment

- **Which way a placed NPC faces to begin with.** It starts facing south.
- **A workflow node that turns an NPC** without moving it.
- **Walking:** frames for a step, and any action but standing.
- **A game's own number of facings,** such as eight.
- **Turning a tile a quarter,** and copying part of a tile.
- **Used by, in the Pixel editor, does not list NPCs.** It lists the
  definitions and the player a sprite shows, as before; found while
  building, and left.
