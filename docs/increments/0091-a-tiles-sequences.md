# Increment 91: A tile's sequences

**Status:** Built

A tile's frames are in sequences. A tile starts with one, which shows
again when it ends, as before. Given a second, each says how often each of
them comes next when it ends, so a torch burns, now and then glints, and
burns on. In the Pixel editor's frames row + Sequence gives the tile in
hand another, a letter takes a sequence in hand, and under the cards a
number for each sequence says how often it comes next. A game follows the
numbers by its own clock, and so do the Play tab, a Map's Preview and the
Figure editor's stage. It builds on the frames of
[increment 90](0090-each-tiles-own-frames.md), and takes its numbers from
the tiles picked at random of [increment 70](0070-a-sprites-tiles.md). It
is held to the same strict checks as [increment 1](0001-foundation.md).

## What it proves

1. **A tile has sequences of frames.** A sprite saves, for each of its
   tiles, the sequences after the first and, for each sequence, how often
   each comes next when it ends. A sprite saved before reads as it was: its
   tiles have one sequence each, which starts again.
2. **What comes next is chosen by the numbers,** and is the same each time
   a game is played: a sequence with 9 comes nine times as often as one
   with 1, and one with none never comes.
3. **The frames row holds the sequence in hand:** + Sequence adds one, a
   letter takes one in hand, the numbers are changed in steps, and Remove
   takes a sequence away with its last frame.
4. **Play follows the numbers** on the canvas, and marks the sequence that
   is showing.
5. **A game follows them by its clock:** on the cells of a map together,
   or each cell from its own point; for a character, from the first frame
   of the first sequence when it begins to show a sprite.
6. **The editor shows it as the game does:** the Play tab, a Map's Preview
   and the Figure editor's stage.
7. **It fits a small window.**

## Decisions

Agreed by its author, before building:

- **A sprite animates as sequences.** On 2026-10-25: a sequence is frames
  in order, each shown for its own length; when it ends, weighted choices
  pick the sequence that plays next; sequences chain one into another; and
  the smallest sprite is one sequence of one frame.
- **Sequences are in the first build of frames,** not left for later. Asked
  on 2026-12-13 whether the runs and their chances wait, he chose "First
  build".
- **Each tile has its own,** as it has frames of its own: "Each its own".

Agreed by its author, after it was built:

- **A sequence is told from the others by a letter, for now.** Asked on
  2026-12-14, with the letters marked on a picture of the frames row,
  whether they are enough for now or sequences need names, he chose
  "Letters for now". A name for a sequence waits: see Not in this
  increment.

Chosen while building, for its author to check:

- **The letters go from A to H,** in the order the sequences were made.
- **A tile has at most eight sequences,** and each of their frames counts
  toward the 64 drawings a sprite can hold.
- **How often a sequence comes next is a number from none to 9,** as the
  tiles picked at random have, changed by − and + beside it. Something
  always comes next: the last number above none cannot be taken to none.
- **The numbers are under the cards,** where "WHEN IT ENDS it starts
  again" is for a tile of one sequence: "WHEN A ENDS, NEXT IS", then each
  of the tile's sequences by its letter with its number. They are the
  numbers of the sequence in hand.
- **+ Sequence adds a sequence of one frame, a copy of the frame in hand,
  and takes it in hand,** as + Frame does with a frame. It is offered once
  the tile in hand moves, after the heading.
- **A new sequence comes next after the one that was in hand, and that one
  after it,** each with the number 1, so that it shows when the frames
  play without any number being set. A tile's first split leaves its first
  sequence followed by itself and by the new one as often as each other.
- **The letters are joined buttons after the row's heading,** shown once a
  tile has more than one sequence. A letter takes its sequence in hand at
  its first frame. The cards, the count and the length of a turn are those
  of the sequence in hand.
- **Each tile keeps its own sequence in hand,** as it keeps its frame. It
  is not saved.
- **Remove takes a sequence away with its last frame.** While the sequence
  in hand has one frame and the tile has other sequences, the button reads
  "Remove sequence". Its numbers go from every other sequence; where that
  leaves nothing to come next, the tile's first sequence does. With a
  tile's first sequence gone, its second is the first, and its first frame
  is the tile itself.
- **+ Frame in every tile** gives each tile a frame in the sequence it has
  in hand.
- **Frame before stays within the sequence in hand:** before its first
  frame it shows its last.
- **Play shows the sequences as a game would.** A ring is on the card that
  shows while the sequence in hand is the one showing, and a mark under a
  letter says which sequence is showing.
- **A tile's sequences are played in an order worked out once,** from the
  numbers and from which tile it is: 512 showings, after which it goes
  back to the earliest showing of the sequence chosen to follow the last.
  So a game looks the same each time it is played, the editor and the game
  agree, and what a cell shows at a tick can be worked out without playing
  every tick before it.
- **Cells that each keep their own time are each at their own point of
  that order.**
- **A character starts at the first frame of the first sequence when it
  begins to show a sprite,** at a showing of it picked by the tick it
  began, so that it does not make the same choices at every step.
- **A frame's number, where one is said, counts through the sequences in
  order.**
- **A tile copied is copied with all its sequences.**
- **A sprite's file is version 5.** Versions 1 to 4 read unchanged.

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. Sequences in a sprite | In the engine, each tile's sequences and how often each comes next, the order they play in, and which drawing shows at a tick | Tests of the order, of cells apart, and of what a sprite refuses | Built |
| 2. The game follows them | The game's screen draws each cell and each character at the frame its order gives | A test that plays a game whose ground and whose walking player have sequences | Built |
| 3. The frames row | + Sequence, the letters, the numbers, Remove sequence, tiles copied with their sequences | View tests | Built |
| 4. Play | The sequences played on the canvas, with the mark under a letter | A view test and a look | Built |
| 5. The editor's other views | The Play tab, a Map's Preview and the Figure editor's stage follow sequences | A view test of the Preview | Built |
| 6. Checks | `make check`, the real-window walks it adds or touches, and a look at a copy of its author's project | All pass | Built |

## Step results

Not in a pull request yet.

- **Sequences in a sprite:**
  `TestATilesSequencesComeNextAsOftenAsTheirNumbersSay` reads a torch of
  two sequences, tick by tick, through more than its order holds: each
  sequence shows whole, its frames in order and each for its length; the
  glint comes after about one burn in ten; a sprite read without the
  remembered order shows the same; and a sprite whose numbers change is
  worked out again. `TestASequenceThatNeverComesNextNeverShows` gives a
  tile an opening that shows once and a sequence no number lets come.
  `TestCellsApartAreAtTheirOwnPointOfTheOrder` finds cells each on their
  own showing different sequences at one tick, and a character reading
  from a showing of the first sequence. `TestSequencesMustFitTheirTile`
  saves and reads a sprite with sequences, refuses thirteen that do not
  fit, among them a ninth sequence, a sequence with no frame, numbers that
  are not one for each sequence, a number past 9 and a sequence after
  which nothing comes, and allows eight. A sprite of versions 1 to 4 reads as it was.
- **The game follows them:** `TestSequencesFollowOneAnotherInAGame` plays
  a game whose grass has two sequences, the first always followed by the
  second, which follows itself: the game shows the first once through and
  the second from then on, on every cell together. Its player's walk east
  has two sequences of one frame, each followed by the other: a step
  starts at the first, whatever the clock says, shows the second after the
  first's length and the first again; and the next step starts at the
  first again. Cells each on their own are tested in the engine, not in a
  played game.
- **The frames row:** `TestATileGetsASecondSequence`,
  `TestTheFirstSequenceIsTakenAway` and
  `TestATileIsCopiedWithItsSequences`.
- **Play:** `TestSequencesPlayAsTheirNumbersSay` plays a tile whose two
  sequences always follow each other: each shows whole, for its frames'
  lengths, and a card is ringed only while its sequence shows.
- **The editor's other views:**
  `TestACellsSequencesFollowOneAnotherInAPreview` in the Map, where a map
  being edited stays at the first frame. The Play tab and the Figure
  editor's stage read sequences through the same code as the game and the
  Preview; no test of this increment plays sequences on the stage.
- **Checks:** `make check` passes. Four changes were seen to fail tests
  with the code broken on purpose: a sequence chosen without its numbers,
  a character reading at the game's clock and not from its own start, an
  order that went back to its first showing, and a new sequence that never
  came next. `TestATilesSequencesInAWindow`, a new real-window walk, gives
  a sprite's tile a second frame and then a second sequence, paints it,
  takes the first in hand by its letter, sets the first to be always
  followed by the second, plays and sees one and then the other, stops
  with a press on the canvas, undoes and redoes three steps, sets the
  sprite to show the player, launches the game, sees the player at each of
  its three frames in turn, twice, and reads the saved file.
  `TestSequencesFitASmallWindow` works in a small window with text at
  150%: a tile is given three sequences, numbers are changed where the
  strip has scrolled to them, the first is taken in hand, the frames play,
  and the third sequence is taken away. Their seven pictures were looked
  at, four of them as an earlier run of the same walks took them, before
  the letters in the line of numbers were given more room. With those two,
  the nineteen real-window walks of
  [increment 90](0090-each-tiles-own-frames.md) were run, and all
  twenty-one pass. Sequences were also looked at on a copy of its author's
  project, in five pictures: a character's walking sprite given a second
  frame and a second sequence, beside its figure's board, with the second
  in hand, with the first's numbers changed, and playing while the second
  shows; and a ground's one tile made a pattern of 2 × 2, each tile given
  a frame and one a second sequence, its cells each on their own, still
  and playing. The first try at those pictures ran on the wrong tabs: the
  copy opened the tabs its author had left open, which took the scripts.
  A game was not played on that copy. The whole real-window suite was not
  run while this was built.
- **The whole suite, after the pull request was opened:** at its author's
  word, on 2026-12-14, it was run on the branch as pushed, `ea2294f`, which
  holds increments 85 to 91. All 109 real-window walks pass, none skipped,
  in about 23 minutes: the 99 on `main` and the ten these increments add.

## Not in this increment

- A name for a sequence in place of its letter. Its author chose letters
  for now (2026-12-14). A name needs the Pixel editor's first field for
  words, and where it goes is his to say.
- A sequence that plays once and stops, or one a game asks for by name: a
  door that opens, a character that strikes.
- Changing the order of sequences, or moving a frame from one to another.
- The same frame's drawing used twice, in one sequence or in two.
- A picture of which sequence leads to which. The numbers of one sequence
  show at a time.
- Sequences that play on a map being edited, on a figure's board or in the
  Project window, which show a tile's first frame.
- A gust, or any other way for cells to keep time by where they are.
- Selecting part of a drawing to move it.
