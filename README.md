# berad-engine

A Go/Ebitengine engine and shared editor for top-down tile RPGs.

**Experimental and early.** The editor is one window with a tab for each view
open: a project browser, Map, Text, Workflow, Audio, a Pixel editor, a
Palette Editor, a Template editor and a Figure editor, and a preview that
walks a player through a zone. The
engine has floors, zones, stand-in tiles, walking, NPCs that follow
workflows, and a player that plays a project in a window of its own,
outside the editor. There are no game features beyond that, and no stable
API yet.

## Layout

The repository holds two independently versioned Go modules:

| Module | Path | Holds |
| --- | --- | --- |
| Engine | [`engine/`](engine/README.md) | What a game runs: the world model, object characteristics, the workflow runner, NPC schedules, the game loop and mode switching, and drawing the world |
| Editor | [`editor/`](editor/README.md) | One shared editor program: an orchestrator and the editor window, one Ebitengine window, in one process |

Games depend on the engine module and on [berad-sdk](https://github.com/bradhannah/berad-sdk),
never on the editor module. The engine module never imports the editor module.
Pieces that any Ebitengine game could use unchanged belong in berad-sdk instead.

## Scope

berad-engine targets top-down tile RPGs, not every genre. Functionality is added
when a consuming game needs it, not in anticipation of hypothetical needs.
Each game keeps its own content, settings and unique game modes (such as intros)
in its own repository.

## Try it

```sh
make blank    # build the editor and open a new, empty project, fresh every time
make demo     # open the sample project, kept between runs in .cache/demo
make game     # open your game's project: put GAME_PROJECT = <path> in local.mk
make play-demo  # play the sample in a window of its own, without the editor
make play-game  # play your game's project the same way
```

`make play-demo` and `make play-game` run `berad-play --project DIR`, the
engine's player and nothing else ([increment
62](docs/increments/0062-a-game-runs-on-its-own.md)): it reads the project's
folder, never writes to it, and plays from the player start. The arrow keys
walk; Enter, Space or a click closes a message box.

The editor window opens with the project browser's tab; double-click the
sample zone, which has two floors, to open it in a Map tab. Every view opens
as a tab of the same window ([increment 13](docs/increments/0013-single-window.md)):
the window bar has one row with a tab for each open document
([increment 38](docs/increments/0038-one-row-of-tabs.md)), the clock pinned
at its right end, and Watch opens beside its Map. To start a project
of your own, open a folder that has none: `.cache/bin/berad-editor open
--project DIR` makes one there, holding only what every project holds.
To try an increment in a fresh sample, as the sample is made only in an
empty folder: `make demo DEMO_PROJECT=.cache/demo-<name>`. `local.mk` is
never committed; it holds what belongs to one computer, such as where its
game's project is.

- **Project browser:** opens on Home: what you pinned, what needs attention
  and what you opened or changed lately. The places on the left hold each
  kind and its folders; the main pane shows the place picked as rows,
  pictures, cards or a preview, and the bar's search and facets narrow it.
  Create zones, floors, workflows, NPCs and art; rename in the inspector
  (Enter or the Rename button saves); delete with a where-used check; reorder
  floors; double-click or Enter opens.
- **Map:** three tools on the left (`S` select, `E` erase, `R` resize
  floor) and under them the project's layers, top first: Things, Walls and
  doors, and the ground layers. A click on a layer, or `[` and `]`, takes
  it in hand, and a drag then paints on that layer alone with the paint it
  last had; `1`-`9` pick its paint, and Erase rubs out that layer alone
  ([increment 79](docs/increments/0079-the-layers-are-the-maps-tools.md)).
  Other layers, at the head of the list, draws the layers not in hand in
  full, pale or not at all (`H`), and an eye on each row hides one
  ([increment 80](docs/increments/0080-other-layers-full-subdued-or-hidden.md)).
  Edit layers… opens Layers in the Project window, where the project's
  layers are named, ordered, added and deleted
  ([increment 81](docs/increments/0081-layers-a-place-in-the-project-window.md)).
  The zone origin, cell 0,0, is outlined, with axes along its edges; every
  floor of the zone shares it. Resize floor drags an edge or corner of the
  floor, or adds and removes rows and columns from buttons. With Select,
  click an anchor, an NPC, an ambient sound, a portal or the player start
  to select it: the inspector on the right shows it with its controls, and
  dragging it moves it. A cell that holds several asks which. Click a wall
  for its run or double-click inside a room for its walls, then pick a
  family to change them all. A right-click on a cell adds and removes
  ([increment 65](docs/increments/0065-select-then-inspect.md)). Click a
  cell with nothing to select, or drag a box, to select cells: the
  inspector says what each layer holds in them, and Fill…, Clear, Move to…
  and Select those act on one layer there
  ([increment 82](docs/increments/0082-what-the-cells-hold.md)).
  `PageUp` / `PageDown` change floor; the floor below shows faintly (`F`).
  Scroll pans, `Cmd`+scroll or `Cmd+=` / `Cmd+-` zoom, `Space`+drag pans.
- **Preview:** in a Map press `P` (or the Preview button) and click a
  cell to start the player there. The arrow keys walk, one cell per tap, and
  two together walk diagonally; walking onto stairs changes floor. You can keep
  editing while you walk, other views of the zone show the player, and `P`
  stops. A preview never changes the project. It runs the engine's game
  runtime, as Launch and a game do. How fast the player and the NPCs walk
  is the project's walking pace, set in the Settings row's inspector in
  the project browser
  ([increment 88](docs/increments/0088-a-games-walking-pace.md)).
- **Move the player here:** while a game runs, right-click a cell on a Map.
  During a preview it moves the preview's player within the zone. While
  Launch's game runs in the Play tab it moves that game's player, into
  another zone if the Map shows one: the zone left stops, and the game's
  values and clock carry on
  ([increment 63](docs/increments/0063-preview-on-the-runtime.md)).
- **Portals:** right-click a cell on a Map and choose Add portal here…,
  choose the zone it leads into, then click an anchor in that zone's Map.
  Launch's player, and a game's, is taken to the anchor once they have
  stepped onto the cell; a Preview stays in its zone and says where the portal leads.
  The way back is a portal of its own. A new portal fades through black
  once the player stands on it; select it and the inspector changes that
  to a cut, or leads it somewhere else
  ([increment 64](docs/increments/0064-portals.md)).
- **Text:** Enter saves, `Cmd+Enter` or `Ctrl+J` starts a new line,
  Escape reverts; "Pick on map" chooses an anchor in a Map.
- **Workflow:** New workflow in the project browser, then Open. Click a
  palette entry to add a node after the selected one, or drag it onto the
  canvas; drag from an output's port to a node to connect them; drag nodes to
  move them; Backspace removes the selected node. The inspector edits the
  selected node: Enter saves a field, and "Pick on map" chooses a Go to's
  destination. Auto-arrange lays the workflow out.
- **Audio:** the project browser's Audio section lists the cues; open
  one, or click the section's [+] to add a sound. Adding a sound asks for a
  file, copies it into the project and asks who made it and whether it may be
  used in a commercial game. Audio lists cues by category, or
  recordings, with filters for problems and for sounds not cleared; it plays
  them, and edits a cue's name, category, gain and the recordings it plays in
  turn. A recording's waveform shows where its sound is: trim it to a region,
  make a new recording from a region, and even out its level with the gain
  berad-audio measures. An ambient cue is heard from a distance, drawn on the
  curve the game uses. The soundscape plays cues together at monitor levels,
  and is never saved.
- **Templates:** the project browser's Templates section makes a template
  and opens it in the Template editor, whose buttons add rules, marking the
  pixels near a tile's border, sides, top or bottom discouraged or not
  allowed, and guides to draw to, with a preview over any sprite. In the
  Pixel editor, Template chooses a sprite's template, and New ▾ offers a
  sprite drawn to each. The pencil and the fill skip what a template does
  not allow; discouraged pixels are shaded and counted. The sample's lantern
  is drawn to Pickup, and its people to Character.
- **Figures:** a figure ties a character's sprites together, one for each
  action, Stand and Walk, and each way it faces. New ▾ › Figure in the
  project browser makes one and opens it in the Figure editor: a board of
  its slots. Click a slot to take it in hand; in the inspector, New sprite
  here makes a sprite for it and opens it in the Pixel editor, and Choose…
  puts in a sprite the project has. An empty west or east slot shows its
  opposite turned over, and the board says what every empty slot shows. The
  arrow keys walk the figure on the stage under the board. Where a sprite
  is chosen to show an NPC or the player, a figure can be chosen instead,
  and they then show the sprite for what they are doing and the way they
  face ([increment 86](docs/increments/0086-a-characters-figure.md)). While
  a sprite that sits in a figure is drawn, the Pixel editor shows the
  figure's slots under the canvas: click one to go to its sprite, or an
  empty one for a new sprite
  ([increment 87](docs/increments/0087-a-sprites-figure-under-its-canvas.md)).
- **Frames:** each of a sprite's tiles can move. Under the Pixel editor's
  canvas, the strip's second row holds the frames of the tile in hand:
  + Frame adds a copy of the frame in hand, a card takes its frame in hand,
  and − and + under a card change how long it shows. Play turns the frames
  on the canvas, and Frame before, by Grid, shows the frame before the one
  in hand faintly. For a sprite of several tiles, + Frame in every tile
  gives each a frame at once, and Cells keep time says whether the cells of
  a map turn together or each on its own. A game, the Play tab, a Map's
  Preview and the Figure editor's stage turn the frames by the clock
  ([increment 90](docs/increments/0090-each-tiles-own-frames.md)).
- **Sequences:** a tile's frames are in sequences, so a torch can burn, now
  and then glint, and burn on. + Sequence in the frames row gives the tile
  in hand another, a copy of the frame in hand; a letter takes a sequence
  in hand; and under the cards a number for each, from none to 9, says how
  often it comes next when the one in hand ends. Play follows the numbers
  and marks the sequence showing, as a game does
  ([increment 91](docs/increments/0091-a-tiles-sequences.md)).
- **Select:** in the Pixel editor, S takes Select. Click a drawing to select
  all of it, or drag a box round part of it. The arrow keys move what is
  selected a pixel at a time, and dragging it moves it freely, past the
  tile's edge too: what is past it comes back if you move it back, and is
  lost when you let go. Cut, Copy, Paste and the two flips, under the tools
  with their keys, act on what is selected, and what is pasted lands in the
  same place in another frame or another sprite
  ([increment 92](docs/increments/0092-selecting-and-moving-a-drawing.md)).

`Cmd+Z` / `Cmd+Shift+Z` undo and redo (a whole stroke is one step); `Cmd+N`
opens another view of the same zone, and the views update live and share undo;
`Cmd+W` closes a tab. `Cmd+Q`, or closing the project browser's tab or the
window, quits the editor after asking. Every change is saved automatically;
the files are in the project folder.

A tab that crashes closes alone: the others show a notice, and a crash
report appears in the project's `.berad/logs`. To test that, start the editor
with `BERAD_TEST_CRASH_KEY=1` set; `Cmd+Shift+K` then crashes the current tab
on purpose. Without it the key does nothing.

## How it fits together

- The **orchestrator** (`editor/orchestrator`) is the only writer of project
  data. One goroutine owns all state. It runs in the editor's process, and
  each pane connects to it over an in-memory pipe of its own.
- The **editor window** (`editor/window`, behaviour in `editor/views`) shows
  each view in a pane of a tab. Panes send commands and change only when the
  orchestrator's event arrives (strict updates).
- The **protocol** (`editor/protocol`) defines every message once as Go types,
  JSON-encoded behind a codec interface, with revision numbers so a pane that
  misses an event reloads instead of drifting.
- **Edits** come from plug-ins registered in one explicit list
  (`editor/plugin`); each edit kind knows how to undo itself and must pass the
  shared apply-then-undo test (`editor/model`).
- Every saved file is a **versioned envelope** (`engine/content`), upgraded step
  by step on load after a backup. Edits are journaled before they are
  acknowledged and folded into the files, written then renamed.
- The **project index** (`editor/plugins/project`) lists every document.
  Creating, renaming and deleting documents are ordinary edits on it, so they
  are journaled and undoable like any other change.
- **Views** (`editor/views`) share a frame (`editor/views/frame`) and a small
  widget kit (`editor/ui`). Text fields keep a draft (`editor/ui/textedit`) and
  use berad-text for layout; the editor window runs the input method so
  accents and composed characters work.

## Checks

Both modules follow berad-sdk's strict Go policy: the same lint configuration
(`.golangci.yml`) and pinned tools (golangci-lint 2.15.0, goimports from
golang.org/x/tools v0.37.0), with zero findings and no baseline.

```sh
make tools     # install the pinned tools into .cache/tools (needs network)
make check     # formatting, lint, go vet and race tests for both modules
make format    # apply formatting
make gui-test  # tests that open the real editor window, driven by input scripts
make latency   # strict-mode command-to-event time over a pane's connection
```

Real-window tests need a desktop session, so they run only with
`make gui-test` (`BERAD_GUI_TESTS=1`); `BERAD_SHOT_DIR` keeps their
screenshots. While input scripts drive it, the editor window opens without
taking focus. `BERAD_SCREENSHOT=path` makes each pane save a screenshot of
the window once, for visual checks.

## Dependencies

The editor uses Ebitengine v2.10.5 and berad-sdk's berad-text and berad-audio:
berad-audio's authoring package reads a project's audio files and its runtime
plays them. Its widgets are
its own (`editor/ui`): ebitenui was not used, because its text input is
single-line and has no input method support. The two modules are joined by
`go.work` for development.

## Documentation

Design decisions, vocabulary and each increment of work are in [docs](docs/README.md).

## Contributing

Read [AGENTS.md](AGENTS.md) before working in this repository.

## License

MIT. See [LICENSE](LICENSE).
