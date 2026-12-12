# Increment 80: Other layers, Full, Subdued or Hidden

**Status:** Built

The Map can draw the layers that are not in hand pale, or leave them out,
so its author sees what is on the layer he is working on and what is
under it. A switch at the head of the list of layers has three settings,
Full, Subdued and Hidden, and H steps through them. An eye on each row
hides that one layer whatever the switch says. Both are the Map's alone: a
Preview and a game always show every layer. It builds on the list of
layers of [increment 79](0079-the-layers-are-the-maps-tools.md) and the
layers of [increment 78](0078-a-floors-cells-in-layers.md). It is held to
the same strict checks as [increment 1](0001-foundation.md).

## What it proves

1. **Its author can see one layer by itself,** and the others pale behind
   it, without changing a cell.
2. **Grass painted under water that covers it can be seen,** which
   increment 79 left unseen.
3. **What a game shows is never changed by it.**
4. **The Map always says when it is not showing every layer in full.**

## Decisions

Asked for by its author on 2026-12-06: "could we have a layer filter in
map mode where it subdues or hides the unselected layers? then it would be
easier to see what is where".

Agreed by its author on 2026-12-06, before building:

- **A switch at the head of the list of layers,** under the heading OTHER
  LAYERS, with Full, Subdued and Hidden as one control. H steps it.
- **Full draws every layer as a game shows it. Subdued draws the layer in
  hand at full strength and the others pale. Hidden draws the layer in
  hand alone.**
- **An eye on each row** hides that one layer, whatever the switch says.
- **On the Map only.** A Preview and a game show every layer. The status
  bar says so while the switch is not Full.
- **Things covers pickups, NPCs, anchors, sounds, portals and the player's
  start.**
- **Subdued and Hidden change what is seen, not what a cell holds.** A
  thing that is not drawn cannot be clicked; a subdued one can.
- **The switch and the eyes are not kept between sessions,** as Show floor
  below is not. A zone opens showing every layer.

Chosen while building, for its author to check:

- **A subdued layer is drawn at about a third of its strength,** a little
  stronger than the floor below, which stays as faint as it was.
- **H steps Full, Subdued, Hidden and back to Full,** and each says what
  it did: "Other layers: Subdued. All but Ground 1 are drawn pale", "Other
  layers: Hidden. Ground 1 is drawn alone", "Other layers: Full. Every
  layer is drawn as a game shows it".
- **The eye is at the left of its row.** A click on it shuts or opens it
  and does not take the layer in hand; a click on the rest of the row
  takes the layer, as before. A shut eye is pale with a stroke through it,
  and it says: "Things is hidden on the Map. A Preview and a game still
  show it".
- **With Select, Erase or Resize floor in hand the layer in hand is still
  the one at full strength,** since Erase rubs it out and painting comes
  back to it.
- **A layer that is not drawn is not there to act on.** Select does not
  select a thing on it, by a click, by a box or by a double-click on a
  room, and a box that would have taken walls says "Walls and doors is
  hidden, so its walls are not selected". Alt-click passes over it to the
  next layer down that is drawn. The right-click menu offers nothing that
  adds to it or removes from it. A subdued layer is acted on as a full one
  is. (Changed in [increment 82](0082-what-the-cells-hold.md): a box
  selects cells, whatever is hidden, so it is the double-click on a room
  that says "Walls and doors is hidden, so its walls are not selected".
  The card of a hidden layer still counts what it holds, and its buttons
  refuse and say how to show it.)
- **Preview from here, Play from here and the player's start stay in the
  right-click menu** whatever is hidden, since they are not Things'
  alone to give.
- **The layer in hand with its eye shut is not painted on or rubbed out.**
  The press is refused: "Ground 1 is hidden. Open its eye in the list of
  layers to change it".
- **What is selected stays selected when its layer is then hidden,** and
  its outline is still drawn. Its keys and the buttons of its inspector
  still act on it, since the outline shows what they act on.
- **Every layer is shown in a Preview, while the Map follows a game, and
  while a place is picked on it for a workflow,** and the Map is as it was
  set when that ends.
- **A hidden layer is hidden on the floor below too.** A subdued one is
  drawn there as faintly as the floor below always is, no fainter.
- **With the walls hidden a ground is still drawn as it shows behind a
  wall,** by quarter, since that is how a game draws that layer. The lines
  under the pointer say what the cell holds.
- **While the switch is not Full the status bar adds "other layers
  subdued" or "other layers hidden",** and it names each layer whose eye
  is shut, as "Things hidden". The lines under the pointer mark a layer
  that is not drawn: "Walls and doors: Wall family A (hidden)".
- **A layer taken in hand by a click now says so,** as [ and ] did:
  "Painting on Walls and doors with Wall". Without it, a line the switch
  said of the layer in hand before was left standing and was wrong.
- **Each of the switch's three buttons is as wide as its word and an
  equal share of the room left,** so Subdued, the longest, is not the
  tightest.
- **The folded panel's rail is unchanged.** H works while the panel is
  folded and the status bar says the setting.

Found while building:

- **Things' marks have no strength of their own.** Anchors, sounds,
  portals, the player's start and NPCs are drawn on a clear picture the
  size of the Map and laid over it at Things' strength, so all of them go
  pale together.
- **No test without a window can read a picture back.** The view tests ask
  how each layer is drawn, and the real-window walk counts the grass at
  full strength and pale in a picture of each setting.
- **The switch makes the left panel 50 points taller.** In the smallest
  window the sample's list for Walls and doors, six paints and + New, no
  longer fits, and the lists scroll as they do whenever they are too
  long.

## Steps

| Step | Builds | Done when | Status |
| --- | --- | --- | --- |
| 1. The switch | Full, Subdued and Hidden at the head of the list, H, and what each says | A view test of the three settings by button and by key, with a ground layer, Walls and doors and Things in hand | Built |
| 2. The eyes | An eye on each row that hides its layer whatever the switch says | A view test of an eye shut and opened, under each setting | Built |
| 3. Drawing | Grounds, walls and doors, pickups and Things' marks at their layer's strength; a Preview and a game untouched | A view test that a Preview shows every layer and the setting returns; the walk's pictures | Built |
| 4. What is hidden is not acted on | Select, Alt-click, the right-click menu, and the refusal on the layer in hand | View tests of each, and of a subdued thing still selected | Built |
| 5. What the Map says | The status bar, the lines under the pointer and the key sheet | View tests of each line | Built |
| 6. The words | The features entry and the vocabulary | Read against the code | Built |
| 7. Checks | `make check`, and the real-window walks it touches | All pass | Built |

## Step results

Not in a pull request yet.

- **The switch:** `editor/views/mapview/others.go`: `showing`,
  `newOtherButtons`, `layoutOthers`, `updateOthers`, `drawOthers` and
  `setOthers`, with the state's `others`; H in `toolAndTileKeys` in
  `mapview.go`. Verified by `TestOtherLayersFullSubduedOrHidden`.
- **The eyes:** `toggleEye`, `drawEye` and `locateEye` in `others.go`,
  and the eye of each row in `layoutLayers`, `updateLayers` and
  `drawLayer` in `layers.go`, with the state's `unseen`. Verified by
  `TestAnEyeHidesItsLayer`.
- **Drawing:** `layerAlpha`, `belowAlphaOf`, `everything`, `veil` and
  `drawThings` in `others.go`; `drawGrounds`, `drawStanding`, `drawCell`
  and `drawFaintCell` in `draw.go` take each layer's strength. Verified by
  `TestAPreviewShowsEveryLayer` and by the walk's pictures.
- **What is hidden is not acted on:** `thingsAt`, `marksAt`, `selectBox`
  and `wallsHidden` in `select.go`; `menuItems` and `placedItems` in
  `cellmenu.go`; `takeTop` in `layers.go`; `refusesHidden` and
  `pressesHidden` in `others.go`. Verified by
  `TestWhatIsHiddenIsNotThereToActOn` and `TestAnEyeHidesItsLayer`.
  (Changed in [increment 82](0082-what-the-cells-hold.md): `selectBox` is
  no longer one of these. A box selects cells whatever is hidden, and it
  is the buttons of a hidden layer's card that refuse, in `cardReady`.)
- **What the Map says:** `othersParts` in `others.go`, joined to the
  status bar's line in `hand.go`; `heldLines` and `saysLayer` in
  `layers.go`; `keyRows` in `draw.go`. Verified by
  `TestOtherLayersFullSubduedOrHidden`, `TestAnEyeHidesItsLayer` and
  `TestWhatIsHiddenIsNotThereToActOn`.
- **The words:** the entry under Maps in
  [the editor features](../EDITOR_FEATURES.md), and Other layers, Subdued
  and Eye in [the vocabulary](../VOCABULARY.md).
- **Checks:** `make check` passes. In a real window,
  `TestOtherLayersInAWindow` opens the sample zone with Ground 1 in hand
  and photographs Full, Subdued and Hidden: no less grass shows at full
  strength in either than at Full. With Walls and doors in hand Hidden
  shows next to no grass, and Subdued shows next to none at full strength
  and at least half as much pale as Full showed in full. The eye of Things
  is shut and photographed. A Preview started with the others hidden shows
  the grass again, the Map is hidden as it was set when the Preview
  stops, and a launched game shows the grass. The walks that take a layer
  in hand by a click pass with the line it now says. The whole real-window
  suite waited for its author's word, and was run on 2026-12-07 on
  `87e468f`, which holds increments 75 to 83: all 99 walks pass, with none
  skipped.

## Put right after a review of the build

Increments 78 to 81 were reviewed together on 2026-12-06, once the four
were built and before their author had tried them: see
[increment 78](0078-a-floors-cells-in-layers.md). Two faults were this
increment's. Where these differ from what is said above, these hold.

- **What the Map remembers of a layer goes with the layer.** An eye that
  is shut and a layer's paint are kept by the layer's ID, and a layer
  added later takes the first free ID
  ([increment 81](0081-layers-a-place-in-the-project-window.md)). So a
  layer deleted with its eye shut left the next layer made hidden from
  the start, with the paint of the one before. Both now go when the layer
  leaves the project's list.
- **The switch says when it waits.** In a Preview and while the Map
  follows a preview in another view, every layer is drawn in full
  whatever the switch says. H and the switch's buttons said then that
  the others were drawn pale or left out, which they were not. They now
  say, as: "Other layers: Subdued. Every layer is drawn in full until the
  Preview ends; then all but the layer in hand are drawn pale", and for
  Hidden "…; then the layer in hand is drawn alone". The other wait reads
  "until the preview in another view ends". Full says what it always did.
- **In the code:** `useLayers` in `editor/views/mapview/layers.go`;
  `everythingUntil` and `setOthers` in `others.go`.
- **Verified by** `TestWhatTheMapKeepsOfALayerGoesWithIt` and
  `TestTheSwitchSaysWhenItWaits`, each seen to fail with its fix taken
  out.
- **Found and left as it is, for its author to say:** a thing or a wall
  that stays selected when its layer is hidden can still be deleted,
  moved and changed, as chosen above. The review asked whether a layer
  that is not drawn should refuse those too. And a press on the layer in
  hand whose eye is shut is not refused during a Preview, when every
  layer is drawn; that follows from the rule and has no test of its own.

## Put right after a review of those fixes

The fixes above were reviewed in their turn on 2026-12-06, again before
their author had tried them. Two things were this increment's, and the
sentences quoted above are as they are now.

- **Where the switch waits it speaks of the layer in hand without naming
  it.** "…; then all but Ground 1 are drawn pale" named the layer in hand
  at the press, and `[` or `]` during the Preview made that untrue by the
  time it ended. It reads "…; then all but the layer in hand are drawn
  pale", and for Hidden "…; then the layer in hand is drawn alone".
- **While a place is picked on the Map the switch is not pressed.** The
  tools rest then, H and the switch's buttons with them, so a wait "until
  picking ends" could never be said. It is gone from the code and from
  what is said above.
- **Verified by** `TestTheSwitchSaysWhenItWaits`, which now steps the
  layer in hand during the wait and tries H while a place is picked.

## Not in this increment

- Keeping the switch and the eyes between sessions.
- A strength its author sets, or a setting for each layer other than its
  eye.
- Hiding a layer in a Preview or a game.
- The Layers place in the Project window, where layers are named and
  ordered: the next increment.
