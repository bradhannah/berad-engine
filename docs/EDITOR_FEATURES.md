# Editor features

What the editor must let an author do, and the agreed directions for each
feature. [The architecture](ARCHITECTURE.md) covers how the editor is built;
this document covers what it offers. Status words: **agreed** (settled
direction), **tentative** (current leaning, may change), **candidate** (an idea
under consideration), **open** (undecided).

## Principles

- **Agreed:** an author must be able to build and revise a game world through
  the editor alone. Routine content (maps, objects, NPCs, workflows,
  conversations, art) never requires changing engine code or asking an AI.
- **Agreed:** all authoring happens inside the editor. There is no separate
  hand-editing workflow for definitions and no round-tripping of workflows
  through text.
- **Agreed:** the editor reuses the engine's own systems and widgets wherever it
  can, so authoring, testing and play stay consistent. Editor components are
  written to be reusable (for example a workflow view as a game's debug overlay),
  but not everything needs to be.
- **Agreed:** apply SOLID deliberately so views, layouts and configuration can
  change without large rewrites; avoid reuse infrastructure for hypothetical
  needs.
- **Agreed:** a plain white look, keeping attention on the content, in the
  style of the editor wireframes for every view: IBM Plex Sans and Mono,
  dark outlines and rounded boxes, small uppercase labels, blue for selection
  and orange for anything live.
- **Agreed (2026-11-11):** **explicit over clever.** In its author's words,
  clever behaviour "can conceal the why did that happen and what actually
  just happened", most of all with nodes. Every behaviour of the editor is
  held to six rules. The editor never opens, folds, closes, pans or switches
  anything unless its key or button was pressed. One gesture has one result,
  whatever is selected, nearby or free; where the result must differ, the
  control says which it will be before it is pressed. A result that is
  large or easy to miss is shown before it happens: an area about to be
  painted, a link about to be replaced, the uses a rename will touch. Every
  change is said afterwards in words, and kept. A slip (a missed drop, a
  stray Esc, a click on nothing) changes nothing. Remembering is allowed and
  guessing is not: the editor may put things back as they were left, never
  decide a better arrangement. The entries dated 2026-11-11 in this document
  follow from it. None is built yet.
- **Agreed (2026-11-11):** **a desk and a stage** replaces the plain white
  look, whose five surfaces sat within seven points of white, so that only
  outlines told regions apart. Four tones, each with one job. *Field*,
  white, is where the author types or chooses, and is the only white.
  *Page* (`#f4f2ec`) is what is read: panels, lists and a Workflow's canvas.
  *Desk* (`#e7e4da`) is the window's frame: bar, tool rail and status bar.
  *Stage* (`#35373b`, with no hue) is behind the game alone: a Map, a
  sprite, the Pixel editor, a preview and Play; so the game is the brightest
  thing in the window and pixel art is judged on a neutral ground. Regions
  meet at a step in tone and a hairline; the dark outline is kept for what
  is pressed or typed in, and a fact that can only be read has no box.
  Nothing read at length is light on dark. IBM Plex stays, Mono for what the
  engine reads: paths, values, numbers, keys, times and cells. Tones are
  flat and edges hard; what floats casts a hard shadow, never a blur. All
  text is at least 4.5 to 1 against its ground, and states that must be told
  apart differ in tone or shape as well as hue. The values are a starting
  point until judged in the real window. (Rejected: a dark theme; paper
  throughout, which leaves the game no brighter than its surround; a dark
  frame round light pages, where the frame outweighs the game.)
- **Agreed (2026-11-11):** **a colour has one job.** Blue is where the
  author is: the selection, the field with the keyboard, the tool in hand
  and a panel's one main button. Orange is running now. Red is stop:
  refused, never runs, will delete. **Waiting for Save is ink, not red:** a
  dot on the tab, a dot and a heavier outline on the field, and a solid ink
  save bar that stays in place and goes quiet when nothing waits. The seven
  tints stay organisation, not meaning, and a type's muted colour stays on
  its icon, drawn as a filled chip. At most one filled button in a panel.
- **Agreed (2026-11-22):** **a control is as strong as its job.** With
  every button an ink outline and every selected row a heavy blue one, the
  author found the Map's left panel "jarring and old looking". A button has
  three strengths: *main*, filled blue, one a panel; *plain*, a white box
  with an ink outline, for a panel's few real choices; *quiet*, the page's
  tone inside a hairline, for the rest. A selected row has two: *in hand*,
  filled blue, for the one thing a panel is about, and *chosen*, a wash in
  a thin ring, for a choice under it. Keys and counts are small caps at the
  right edge. A tool list is grouped by job, and what the tool in hand
  paints with is a grid of swatches. Buttons that are one choice stand
  together as one control. Text stays the size it is, and no control moves
  or changes what it does. Built for the Map's left panel, the Project
  window's list, filters and inspector, the Map's inspector, the Workflow's
  palette and the window and status bars; the other views' inspectors wait.
  See [increment 66](increments/0066-a-calmer-editor.md). (Changed in
  [increment 79](increments/0079-the-layers-are-the-maps-tools.md): the
  Map's three tools are under one heading, and the project's layers are
  listed under them.)
- **Agreed (2026-11-11):** **a history that can be read.** Every change is a
  sentence saying what kind of change, to what, and where it went. The
  first is what Cmd+Z will undo, and Undo answers with it in place of
  "Undone". The list opens from the status bar, one for each pane as undo
  is, and a click on a line selects what it names. A refusal stays in it
  with its reason, and stays in the status bar until dismissed; other
  messages still fade. The status bar always names the tool in hand and
  what the pointer is over.
- **Agreed:** typed changes wait for an explicit save: every inspector with
  fields to type into has a save bar with Revert and Save, and Cmd+S saves
  in any pane. Enter saves a one-line field and
  starts a new line in a field of several lines. A Say's and a Show
  message's line is one field that may break: Enter saves it, and
  Shift+Enter starts a new line (2026-11-06). What is put in a field
  another way waits for Save as typing does: a colour picked, a value or
  constant inserted, a constant chosen for a number, a line written in the
  writing sheet (2026-11-06, [increment 33](increments/0033-constants.md)).
  Buttons, choices and pick
  on map still apply at once and can be undone. Selecting something else or
  closing a tab with unsaved changes asks: Save, Don't save or Cancel.
  (Since [increment 83](increments/0083-a-typed-name-is-asked-about.md), in a
  Map so does whatever else lets go of an anchor whose name is typed and
  not saved: Escape, another floor, another tab asking the Map to show
  something, and the stairs a Preview takes.)
- **Agreed (2026-11-13):** **keys in a field do only what the field shows.**
  Esc leaves the field and keeps what was typed, waiting for Save, as a
  click elsewhere does; throwing typing away is Revert's. Cmd+Z in a field
  stops at the field's own history and says so, so it never takes back a
  saved change unseen. Tab moves to the next field in the panel and
  Shift+Tab to the one before, bringing it into view; at the last or first
  field it stays and says so. The keyboard is where the text cursor is,
  never where the pointer rests: a panel over a tab, such as the clock's,
  takes keys only once its field is clicked, and Esc or a click outside
  closes it. (Rejected: Esc asking Save, Don't save or Cancel; Esc
  dropping the typing for Cmd+Z to bring back; Tab wrapping round; keys
  following the pointer; a modal clock.) (Esc in a field is still so. In
  a Map the Escape after it, pressed with the keyboard off the field,
  selects nothing, and since
  [increment 83](increments/0083-a-typed-name-is-asked-about.md) asks about an
  anchor's typed name first.)
- **Agreed (2026-11-13):** **the files are shared,** with git, agents and
  the author's own hands, and the editor never overwrites what it has not
  seen. Before writing a document it checks the file is as it read it. A
  document with nothing waiting in the editor takes in a file changed
  outside it, and History says so; one changed in both places asks Keep
  mine or Take the file's, or Later, and the version not kept goes to the
  project's backups. A project that cannot open as it is opens a window
  naming each file that cannot be read, and why, and a journal that no
  longer fits the files, and offers Open without them or Quit. A file left
  out is never written over, and a journal set aside is kept whole in
  backups, never applied in part. Anything in a file the editor does not
  know is said in a lasting notice when the project opens, and each such
  file is copied to backups before the save that drops it. (Rejected:
  asking only, leaving unchanged documents behind their files; overwriting
  after a backup; opening without asking; opening read-only; keeping
  unknown fields, which reaches every kind of document the game shares;
  refusing such files.)
- **Agreed (2026-11-13):** **nothing used goes unseen.** Before anything is
  removed, what goes with it is listed: a zone's floors, the uses of a
  document, the unsaved changes another tab holds to it, and everything in
  the cells a floor gives up (anchors and their uses, NPCs, ambient sounds,
  stairs, and stairs on other floors that lead into those cells). The
  orchestrator refuses a zone or a floor deleted out of step with the
  other. A value in use, local or world, is refused until nothing uses it,
  with its uses listed and each a click away. A floor that would leave the
  player start outside it is refused until the start is moved, and a tab
  closed because its document went says why. (Rejected: the orchestrator
  deleting a zone's floors whenever a zone goes; refusing a delete while
  another tab holds changes; keeping a tab open on a deleted document;
  saving its changes first; moving the player start for the author;
  deleting a value in use after asking.)
- **Agreed (2026-11-13):** **a crashed tab reopens when told.** Its notice
  offers Reopen, and nothing reopens by itself. Opening documents, quick
  open and Launch do not depend on the Project tab, so they keep working
  while it is closed. When several notices last at once, the newest shows
  with how many there are, and History holds each. (Rejected: reopening by
  itself, which could crash again at once; quitting the editor when the
  Project tab crashes.)
- **Agreed (2026-10-30):** the editor is **one window**, the editor window,
  in one process ([increment 13](increments/0013-single-window.md)). Its
  window bar has a tab for each kind of view open, the project browser's
  first; a second row lists the open documents of the kind in front when
  there are several; the pinned clock sits at its right end; and Watch opens
  beside a Map of its zone, in that Map's tab. Each view runs in a pane of a
  tab. There are no separate windows, and nothing pops out into one.
  (Rejected: a window process for each view, as the editor ran until
  increment 12.) Its bar's two rows gave way to one row of tabs, below,
  in [increment 38](increments/0038-one-row-of-tabs.md).
- **Agreed (2026-11-11):** **one row of tabs,** every open document a tab,
  so that going from a map to a workflow is one click or one key. A
  document's tab keeps its tint, a wash and a band along its top. **The tab
  in front joins its page** (settled by its author after trying it,
  2026-11-11): it stands the bar's full height in the page's tone, over the
  bar's rule, framed by hairlines, with a thicker band and its name in the
  semi-bold face, while the tabs behind sit lower in their washes with
  their names in the muted ink. (Replaced: a stronger wash and a blue line
  under the tab in front, which did not say clearly enough which tab was
  in front; also considered, the tab in front filled with its tint.) A dot
  says a tab holds something waiting for Save, and "live" in orange that it
  is previewing. Its type is its icon. Tabs shrink together and the last go
  under a "more" tab. Cmd+1 to 9 choose a tab by position, Ctrl+Tab the one
  last used, and Cmd+Shift+[ and ] its neighbours; Cmd+[ and Cmd+] step back
  and forward through where the author has been, the tab and what was
  selected in it. **Quick open,** Cmd+P from any tab, is the Project
  window's search in a sheet over the window, and Cmd+Enter opens a result
  beside the tab in front. Launch shows its key, and the clock's controls
  sit in the bar. (Replaced: a tab for each kind with a second row for its
  documents, which came and went and cost a click on the commonest move.
  Quick open was set aside on 2026-11-05.)
- **Agreed (2026-11-04):** **the inspector folds.** An Inspector toggle in
  the status bar folds every tab's inspector to a strip at the right edge,
  and clicking the strip opens it again. (Rejected: an inspector floating
  beside the selection, quick settings on the node, one docked along the
  bottom, auto-hide, and a layout fitted to the window's width; each meant
  another layout to keep in step.)
- **Agreed (2026-11-11):** **every panel folds, when told to.** The
  inspector and a view's left panel each have a fold button and a key,
  Cmd+I and Cmd+Shift+I; folded, a panel is a strip with its name on it,
  and the left panel of a Map or a Workflow is a rail of its tools. Dividers
  drag, and a double-click puts one back. A panel's width and fold belong
  to the kind of view, so folding it for one Map folds it for every Map and
  leaves Workflows alone; they are kept per person, never in the project.
  The screen's size chooses starting widths once, the first time a kind of
  view opens on it, and the status bar says so; each size of screen keeps
  its own arrangement. A Map keeps two, one for editing and one for
  previewing, each as it was last left in that mode. Nothing changes while
  the window is resized: the canvas takes up the change, and the window
  stops narrowing rather than fold a panel. What will not fit is refused
  with the reason and the keys that make room. Beside the canvas any tab
  can sit beside any other. The window reopens as it was left, its frame,
  tabs and what sits beside what, and says what could not be found. The
  editor draws at the screen's own resolution and offers a scale for text
  and controls, which changes nothing else. (Replaced: one toggle folding
  every tab's inspector. This is not the layout fitted to the window's
  width rejected on 2026-11-04: there is one layout, and only its author
  moves it.)
- **Agreed (2026-11-16):** **what does not fit a small window wraps,
  scrolls or is refused.** A row of buttons too wide for its room carries
  on below; an inspector's fields scroll between its heading and its foot,
  where the save bar and Delete stay and take their own presses; and a tab
  that would need more than the window has is refused, saying why and what
  makes room: a pane opens in a tab of its own, and a larger scale of text
  and controls is not taken. (Rejected: a More button for what does not
  fit; headings that fold their sections; the window stopping narrowing or
  shortening where every row and field fits; the window widening; a Map's
  panels folding to make room for Watch.) [Increment
  61](increments/0061-views-fit-a-small-window.md) builds it.
- **Agreed (2026-11-04):** on a wide window **a list keeps a readable
  width,** each row's detail in a column close to its name, and the
  inspector stands beside the list instead of at the far edge. World
  state's Values and Signals do so first. [Increment
  29](increments/0029-lines-state-and-picking.md) builds the readable lists
  and the fold.
- **Agreed (2026-11-05):** the Project window is sliced by **facets**:
  Kind, Zone, Runs as, Folder, Tags, Changed and Problems, each value with
  how many things ticking it would list, so no tick leads to nothing. The
  list stays the tree until something is typed or ticked, then shows a
  table of what is left. A set of ticks is saved with the project as a
  view. Every document records when it last changed, and every workflow's
  problems are known without opening it. (Set aside, from the [research
  notes](RESEARCH_NOTES.md#the-project-window-at-scale-researched-2026-11-04):
  a working set, stepping along relations, an overview, columns and quick
  open; the atlas is kept as an idea, with a graph of how things relate,
  for when the strong associations between them are settled.) [Increment
  30](increments/0030-project-facets.md) builds it.
- **Agreed (2026-11-06):** after trying the facets, **the Project is Home,
  then folders beside what they hold.** Home, at the top left and what the
  window opens on, lists recent things across every kind, pinned things,
  what needs attention and saved views; recents and pins are kept per
  person. A tree of folders on the left holds folders, never things; the
  main pane shows the folder picked in a view that suits it: pictures for
  sprites, tiles and palettes; rows with columns for workflows; cards for
  NPCs and zones; waveforms with loudness for sounds; and a preview, one
  large with the rest in a strip. The facets become a bar of dropdowns that
  narrows the tree to the folders holding matches. (Replaced: increment
  30's facets column, and the table a tick switched to, since a flat table
  does not scale and a tick changed what the list was. Set aside: a
  narrowing tree beside the facets, grouping by any facet, and working
  inside one place at a time.) [Increment
  32](increments/0032-project-by-folders.md) builds it.
- **Agreed:** Cmd+W closes the focused pane, and a tab's close box closes its
  tab; Cmd+Q, or closing the project browser's tab or the editor window, asks
  whether the author is done and, if so, closes the editor. With unsaved
  changes in any tab it names them and offers Save and quit, Don't save or
  Cancel.
- **Agreed:** document types are told apart by an icon, always with a muted
  colour beside it, never by colour alone: zones and floors green, workflows
  purple, NPCs slate. Blue and orange stay for selection and live.
- **Agreed:** the editor window can be kept above every other application's
  windows with the On top toggle at the right of any pane's status bar.
- **Agreed:** a view's keys are listed on a sheet opened with its Keys
  button or ?, rather than always on screen.
- **Agreed:** the project browser keeps a growing project findable with
  folders, tags and a search box. Folders sit inside each type's section,
  hold documents of that type, nest to any depth, and are real folders on
  disk. Tags group documents across types. The search box matches names,
  folder names and tags, and "#" searches tags only. Documents and folders
  move by dragging or with Move to….
- **Agreed (2026-11-06):** the Project window's search also finds what the
  game says: each constant whose path, default or own text has the words,
  and each line typed into a Say, Show message or Log. Opening one selects
  it in the Constants window or in its workflow.
  [Increment 35](increments/0035-finding-by-words.md) builds it.
- **Agreed:** right-clicking in the project browser makes documents and
  folders where the click landed: a section heading makes them at the top
  of its section, a folder inside it, and a document beside it.
- **Agreed (2026-11-29):** a right-click in the **empty part of the list
  offers what the place in hand holds,** not everything. Its author said:
  "I would prefer it is context sensitive to our project resource
  selection." A place that lists one kind offers that kind and its folder,
  made in the folder in hand; Home and a search's matches offer everything
  New ▾ makes; World state and Settings offer nothing. New ▾ is unchanged.
  See [increment 74](increments/0074-a-right-click-for-the-place.md).
  (Changed in
  [increment 81](increments/0081-layers-a-place-in-the-project-window.md):
  Layers, the place added there, offers nothing either, on a row or below
  the rows.)

## Maps and tiles

- **Agreed:** a visual map editor, with a floating zoom control in the map's
  bottom-right corner (−, the zoom as a percentage, + and Fit). Scrolling
  pans the Map, Workflow and Watch the same way.
- **Agreed (2026-10-30):** a two-finger scroll on a trackpad moves the Map,
  Watch, Workflow and Pixel editor canvases, and the palette swatch lists,
  with the fingers, as macOS scrolls pages; it had moved them the other way.
- **Agreed:** **stand-ins** let an author lay out a map before its art
  exists. Stand-ins are typed (for example ground, generic wall, generic door,
  stairs up and down, small or medium pickup) so their role is recognisable. Default behaviour and
  how stand-ins are replaced are open.
- **Agreed:** a definition editor, separate as a function from drawing art.
- **Agreed:** **wall families** (meta-tiles): the author picks a family such as
  "old brick" and the editor chooses each corner and edge variant from its
  neighbours, without routine manual tweaking; manual overrides remain possible.
  Where different families meet, a plain hard join is acceptable at first;
  blending is later.
- **Agreed:** **drawing walls** is a hybrid. Walls are drawn as structure with a
  current family, which defaults to unassigned (the stand-in) or the last family
  used. The family is a property that can be changed for a whole selection: a
  connected run, a room, or every wall in an area, plus a replace-everywhere
  command. Floors and roads can follow the same pattern.
- **Agreed (2026-10-30):** until wall families exist, a wall stand-in can show
  **one sprite**, the same in every cell, with no corner or edge pieces.
- **Agreed:** walls **occupy whole cells** (a wall is one cell thick and a
  doorway is a cell), not cell edges.
- **Agreed:** a cell has its **ground** and at most **one thing on top** (a
  wall, a door, stairs or a pickup stand-in). Objects and placements come
  later. (Changed in
  [increment 78](increments/0078-a-floors-cells-in-layers.md): a cell
  holds a ground on each ground layer, what stands on it, and a pickup,
  each apart.)
- **Agreed (2026-11-29):** **behind a wall, each quarter of its cell shows
  the ground of the cell beside it**: the open cell above or below that
  quarter; failing that, the one beside it; failing that, the one at its
  corner; failing all three, the wall's own. So a room's walls have the
  outside's ground on their outer half and the room's floor on their inner
  half, and a wall with clear pixels never puts grass indoors. Its author
  raised it: "you could have grass indoors", and asked for "a quadrant
  notion". A door keeps its own ground. (Changed in
  [increment 78](increments/0078-a-floors-cells-in-layers.md): a door is
  drawn by quarter as a wall is.) The Map and a game draw it from one
  plan. (Rejected: walls that must fill their cell, which any wall can
  still do by having no clear pixels; and a wall told which side of its
  cell it favours.) See
  [increment 68](increments/0068-the-ground-behind-a-wall.md).
- **Agreed (2026-11-28):** **ground painted under a wall stays under it,**
  kept for when the wall goes, and the Map's status bar says how many cells
  of a stroke were hidden that way. (Rejected: the ground replacing the
  wall, and refusing the stroke.)
- **Agreed (2026-11-29):** a wall or a door with **no art is drawn the same
  in a game as on the Map**: a core half a cell wide with an arm towards
  each neighbour it joins, the ground showing beside it.
- **Agreed:** **stairs** are stand-ins, up or down. Walking onto them takes the
  player to the same cell one floor up or down.
- **Agreed (2026-10-25):** stairs are **one-way** or **two-way**. One-way
  stairs, such as a hole, lead to the floor below and need only their down
  end. Two-way stairs record an up end and a down end: placing one end places
  the other on the floor above or below, in the same cell, and deleting one
  end asks about the other.
- **Agreed (2026-10-25):** the engine fixes the map's **draw order** for every
  game, with nothing to configure: the ground first, then what stands on the
  map, then whatever is marked to draw over everything, such as roof tops.
- **Agreed (2026-10-25):** what stands on the map, objects and characters
  alike, is drawn in order of its **base row**, the row where it touches the
  ground, so whatever is lower on screen is drawn in front. Walking behind a
  tree's trunk puts the player under its canopy; walking in front of it puts
  them over it. Each sprite has one base row, its bottom row unless its author
  chooses another. Flat things such as rugs and shadows stay with the ground.
  Fully top-down art loses nothing: every base row is then its sprite's only
  row. (Rejected: heights authored per tile or pixel, as too costly to author
  and to reason about; and marking each tile under or over characters, which
  breaks when sprites overlap neighbouring cells.)
- **Agreed:** doors are simply passable for now; opening and closing come
  later.
- **Agreed:** stand-ins are **built in** for now; editable definitions arrive
  with the definition editor.
- **Agreed (2026-11-29):** **definitions are the project's own.** Its author
  asked on 2026-11-28 "to be able to dynamicaly describe create different
  wall types, ground types etc.", and on 2026-11-29 for "a new project
  resource type where we have specific menus for configuring them". The
  Project window has a place, Definitions, listing the grounds, walls,
  doors, stairs and pickups; each is a document with a name, a folder and
  tags. Its inspector shows only what fits its kind: a ground can be walked
  on or not and can block sight, a wall always blocks walking and can block
  sight, a door is walked through, stairs lead up or down, a pickup is
  small or medium. Each has a flat colour and the sprite that shows it,
  chosen there. A project made before opens with the built-in ten as its
  own, each keeping the name its floors hold, and a lettered wall family
  only where a floor uses it. A definition a map uses is not deleted. The
  Pixel editor's Shows menu is gone: it says what a sprite is used by, and
  the sprite that shows the player is chosen in Settings. See
  [increment 71](increments/0071-definitions.md).
- **Agreed (2026-11-29):** **the Map lists every definition the tool in
  hand paints with,** under its folder's name, each showing its sprite or
  its flat colour. Its author asked that it be "clean and easy to select
  them in the map editor". Find appears once there are more than nine and
  narrows the list by name. + New ground… makes one in place, from a name,
  a flat colour and whether it can be walked on, and takes it in hand. A
  right-click on one offers Show in Project, Move up and Move down; the
  order is the project's, the same on every map, and an edit like any
  other. Alt-click on a cell takes what it holds in hand. 1 to 9 take the
  first nine of the list. The inspector says what is in hand: its name,
  what it does and its sprite. Walls, and doors, stairs and pickups, have
  the same list under their own tools. See
  [increment 72](increments/0072-definitions-in-the-map.md). (Changed in
  [increment 79](increments/0079-the-layers-are-the-maps-tools.md): the
  list is of what the layer in hand is painted with, and Alt-click takes
  what a cell holds on its top layer that holds something, with that
  layer.)
- **Agreed (2026-11-29):** **a wall is drawn as four pieces.** Of five
  ideas drawn for walls its author chose "2 and 4 yes": the ground behind a
  wall, and this. The four are Alone, Straight across, Straight down and
  Cross. A cell of a wall that joins its neighbours any other way shows a
  piece put together from their quarters: each quarter comes from the one
  of the four that joins as that quarter does on its two sides, the same
  corner of it. A straight or the cross not yet drawn takes its quarters
  from Alone, so a wall with one tile looks as it always did. Any of the
  other twelve can be drawn by hand, starting from how it was put together,
  and is then used as drawn; Put together again drops the drawing. The
  pieces are the tiles of a sprite of the wall's own, arranged as Wall
  pieces in the Pixel editor, which lists all sixteen as they will look. A
  wall's inspector counts the pieces drawn, with Open its pieces. Mirrored
  pieces, walls set to one side of their cell and a check of the cuts are
  left out. See [increment 73](increments/0073-a-walls-four-pieces.md).
- **Agreed (2026-12-06):** **a piece's shadow stays.** Its author asked:
  "don't get rid of the shadow tiles we use as guides when drawing walls
  once a wall has a pixel drawn, keep it visible on non assigned tiles,
  also find a way to make it more visually obvious when we are past the
  shadow (went too far)". The shadow is the pale shape behind a piece in
  the Pixel editor: a middle half the tile across with an arm to each side
  the piece joins. It is drawn under the piece's own pixels, so it shows
  wherever nothing is painted. A pixel painted outside it is past the
  shadow: outlined in red with the shadow's edge, counted under the canvas
  and marked on the piece's card. It is painted all the same; the shadow
  is a guide. Shadow, in the toolbar, puts it away. How it is marked was
  chosen while building, for its author to check. See
  [increment 75](increments/0075-a-pieces-shadow-stays.md).
- **Agreed (2026-12-06):** **a ground's edge.** Its author asked: "water
  needs to have angles like walls", imagining "something underneath it for
  the parts that don't take the whole tile", for "a fountain, or a stream
  or river". Shown his own pond three ways, he chose the rule for areas:
  "Yes, build it". A ground is drawn as five pieces, a sprite of a ground's
  pieces in the Pixel editor: the wall's four, named by which of its sides have
  more of the same ground, and Middle, with more of it all round. Each
  quarter of a cell comes from the one of the five that fits the neighbour
  above or below it, the one beside it and the one at its corner. Where a
  piece is clear, the ground of the cell beside shows under it. The
  floor's edge counts as more of the same ground, so water runs off a map.
  Beside a wall a ground goes by the ground that shows behind the wall: it
  keeps its edge where another ground shows there, and runs up to the wall
  where its own does. Until Middle is drawn a map shows the middle of Cross
  there, so a lake is whole from the four; and a ground shown by a wall's
  pieces, as a project made before may hold, is read as a ground's. These
  three were changed the same day, after he ran it and said: "I just ran
  it but water still looks wrong", and then: "Close - looks like when next
  to a wall it is incorrect". The Map, a Preview and a game draw it alike. A
  wall's pieces are kept to walls and a ground's to grounds, in the Pixel
  editor as in the Project window. What counts as more of the same, what
  shows under, the shadows and the changes between a wall's pieces and a
  ground's were chosen while building, for its author to check. See
  [increment 77](increments/0077-a-grounds-edge.md). (Changed in
  [increment 78](increments/0078-a-floors-cells-in-layers.md): nothing is
  worked out under an edge; what shows there is what is painted on the
  layer below.)
- **Agreed (2026-12-06):** **a floor's cells are in layers, and a project
  has one list of them.** Its author's pond showed the road under its bank:
  "I want grass underneath - BUT if I put grass down then it gets rid of
  the water", and his room's floor showed outside its door: "the floor tile
  is bleeding into the outside - this is incorrect too". He asked to "stop
  inferring when possible and give control - except where we have inside
  and outside like on walls". A cell holds a ground on each ground layer,
  what stands on it, and a pickup, each apart. A project starts with
  Things, Walls and doors, Ground 2 and Ground 1, top first, the same on
  every floor: "I would think universal right". Grounds are drawn lowest
  first, so water on Ground 2 lies over grass on Ground 1, and under an
  edge with nothing painted below it nothing shows: he chose "Nothing" over
  working it out. Walking goes by the highest ground a cell holds. A pickup
  is on the layer of things, so it can lie in a doorway. Behind a wall the
  ground is still worked out, and a door now follows the same rule, so a
  room's floor stops at its door. The Map, a Preview and a game draw it
  alike. A floor saved before is read as it was and its pickups are moved
  when the project opens; edits an editor from before left unsaved are
  replayed as that editor meant them. The starting four, the IDs, the
  saved format, the limits and what the Map's tools do until the layers
  replace them were chosen while building, for its author to check. See
  [increment 78](increments/0078-a-floors-cells-in-layers.md).
- **Agreed (2026-12-06):** **the layers are the Map's tools.** Shown five
  ways to lay layers out, its author said "I see more of a riff of 2 and
  3.. A list top to bottom, but easily accessible." and "I do want
  painting of the layers to still be easy."; of a second pass he chose its
  first sample: "Yes, go with A". Under Select, Erase and Resize floor the
  left panel lists the project's layers, top first, each with the paint it
  last had. A click takes a layer in hand and it is the brush: a drag
  paints on that layer alone, with its own paint, and Erase rubs out that
  layer alone. [ and ] step down and up the list. Under the layers is what
  the layer in hand is painted with: a ground layer's grounds; the walls,
  doors and stairs of Walls and doors; the pickups, the anchor and the
  NPCs of Things. The Ground, Walls, Doors, Anchors and NPC tools are
  gone, with their keys G, W, O, A and N. Alt-click takes what a cell
  holds on its top layer that holds something, with that layer. The status
  bar, a stroke's sentence and the lines under the pointer name layers.
  How the layer in hand looks, what [ and ] do at the ends and to the tool
  in hand, the heading over two lines in a narrow panel, the order of
  Things' list and the sentences were chosen while building, for its
  author to check. See
  [increment 79](increments/0079-the-layers-are-the-maps-tools.md).
  (Changed in
  [increment 80](increments/0080-other-layers-full-subdued-or-hidden.md):
  a layer taken in hand by a click says so in the status bar, as [ and ]
  did.)
- **Agreed (2026-12-06):** **the Map can draw the other layers pale, or
  leave them out.** Asked for by its author: "could we have a layer filter
  in map mode where it subdues or hides the unselected layers? then it
  would be easier to see what is where". At the head of the list of
  layers, under OTHER LAYERS, a switch has three settings, and H steps
  them: Full draws every layer as a game shows it; Subdued draws the layer
  in hand at full strength and the others pale; Hidden draws the layer in
  hand alone. An eye at the left of each row hides that one layer,
  whatever the switch says. Things covers pickups, NPCs, anchors, sounds,
  portals and the player's start. Both are the Map's alone: a Preview and
  a game always show every layer, and neither is kept between sessions.
  While the Map is not showing every layer in full the status bar says so.
  A layer that is not drawn is not there to act on: nothing on it is
  selected, taken by Alt-click, or added or removed from the right-click
  menu, and the layer in hand is not painted on while its eye is shut; a
  subdued layer is acted on as a full one is. How pale Subdued is, what
  each press says, what a hidden layer leaves in the right-click menu,
  that what is selected stays selected, and that a ground is still drawn
  as it shows behind a hidden wall were chosen while building, for its
  author to check. See
  [increment 80](increments/0080-other-layers-full-subdued-or-hidden.md).
- **Agreed (2026-12-06):** **the project's layers are set in Layers, a
  place in the Project window.** Its author asked "for A, where do we
  define where the Layers", and of whether they are the project's or a
  zone's: "I would think universal right". Layers is beside Settings. It
  lists the layers top first, each with what it holds and how much is on
  it across every floor, as "Holds grounds · 12 cells on 1 floor". The
  layer selected has its name in the inspector, which waits for Save;
  Move up and Move down, which put a ground layer among the grounds at
  once; and Delete layer. + Ground layer adds one above the ground layer
  selected. Only ground layers are added, moved and deleted: Things and
  Walls and doors keep their places above the grounds, and any layer can
  be renamed. Delete layer is always offered and says why it does
  nothing: a layer a floor holds something on is cleared first, and every
  project keeps Things, Walls and doors and its first ground layer. Each
  change sets the whole list as one step of undo, on every floor at once,
  and an undo or a redo that would take out a layer in use is refused
  too, as is a stroke, an undo or a redo that would put cells on a layer
  that is gone. A change made from a list another window has since
  changed is refused, and says so. Edit
  layers… under the Map's list opens the place with the layer in hand
  selected, and an open Map follows the list as it changes. That Layers
  is a place of its own, where + Ground layer is and what it calls the
  layer, what a row and each press say, how often the counts are asked,
  and that a row has no right-click menu were chosen while building, for
  its author to check. See
  [increment 81](increments/0081-layers-a-place-in-the-project-window.md).
  (Changed in [increment 82](increments/0082-what-the-cells-hold.md):
  what a layer holds is cleared, or moved to another layer, from a
  Map's cards, and Delete layer says so.)
- **Agreed (2026-12-06):** **cells are selected, and the inspector says
  what each layer holds in them.** Its author's pond had lost the grass
  under its bank: "I want grass underneath - BUT if I put grass down then
  it gets rid of the water"; and shown a drawing of this, he chose "Yes,
  after A". With Select, a click on a cell with nothing to select, or a
  box dragged from one, selects cells; a click on a thing still selects
  the thing. The inspector then has a card for each of the project's
  layers, top first, that says what the layer holds in the cells: "Water
  in 12", "nothing". A card's buttons act on its layer in those cells
  alone, at once, each as one step of undo: Fill… paints it with one of
  the layer's paints, Clear rubs it out, and Move to… lifts a ground
  layer's cells onto another ground layer, refused where that one already
  holds something in them. Select those narrows the cells to the ones a
  layer holds something in, by kind where it holds several; on Walls and
  doors the button is Select walls, which selects the walls among the
  cells so that a family clicked on the left changes them. A click on a
  layer's name on its card takes the layer in hand. Cells are never
  selected together with a thing or with walls, and stay selected while
  tools and layers are taken in hand. A hidden layer's card still counts,
  and its buttons say how to show it. That Select those narrows by kind,
  Select walls, Fill… on every card, the limit of 65,536 cells, what a
  card and each press say, and that the drawing's note about Alt-click is
  left out were chosen while building, for its author to check. A box
  follows the pointer and stops at the floor's edge; over the bar of
  tabs, the inspector's heading and foot and the strip of a folded
  inspector, which keep the pointer for themselves, and once a key has
  brought another tab or quick open in front of the Map, it is selected
  there and then as it was. What is being dragged with a tool, a
  box, a move, a stroke of paint or an edge of the floor, ends when the
  button is let go, also while the map is being moved about, and is let
  go where it is broken off before that, by the key of a tool, another
  floor, a menu, the sheet of keys, a question, a pick for another tab or
  the start of a preview, and a box or a move by Escape too: it then
  selects nothing, moves nothing, paints no further and resizes nothing.
  See [increment 82](increments/0082-what-the-cells-hold.md).
- **Agreed:** a Map opens a **zone** and shows one floor at a time, with
  the **floor below shown faintly** (it can be turned off). All views of a zone
  share one undo list.
- **Agreed:** pan and zoom the map; integer cell sizes keep pixel art uniformly
  scaled once sprites replace stand-ins.
- **Agreed:** beyond the floor bounds the map is shaded, with a fainter grid of
  the same cells, so the space around the floor can be pictured.
- **Agreed:** right-click on the map opens a menu of what can be done at that
  cell, acting on what is there (an anchor, an NPC placement, a wall) or on
  the cell itself (add an anchor, place the chosen NPC, remove what is on
  top, preview from here). On a cell beyond the floor bounds it offers
  Extend floor to here.
- **Agreed (2026-11-21):** a thing on a cell is **selected, then set in the
  inspector**. One **Select** tool, first in the list, selects an anchor, an
  NPC, an ambient sound, a portal, the player start, or a wall's run; where
  a cell holds several, a menu at the cell asks which. The inspector shows
  the one selected with its controls, and dragging it moves it. A click
  with Select never adds or changes anything. Its author's reason: "an
  anchor should not be configured entirely with right click menu - it
  should have an inspector after I selected it". See [increment
  65](increments/0065-select-then-inspect.md). (Changed in
  [increment 82](increments/0082-what-the-cells-hold.md): a click on a
  cell with nothing to select, or a box dragged from one, selects
  cells, and the walls in a box are selected from the card of Walls and
  doors.)
- **Agreed (2026-12-07):** **an anchor's name that is typed and not saved
  is asked about before the anchor is let go of,** whatever lets go of
  it. A press on the map, a choice from a cell's menu and the closing of
  the tab asked already: `Save changes to “Desk”?`, with Save, Don't save
  and Cancel. Escape, Page Up, Page Down, a click in the list of floors,
  another tab asking the Map to show an NPC or an anchor (Show on map in
  the Project window, Open on a portal) and the stairs a Preview takes
  now ask the same, where the name was lost with no question. Save and
  Don't save carry on with what was pressed. Cancel changes nothing: the
  same floor, the anchor selected, alone, with its name as typed. At a
  Preview's stairs the Preview waits under the question, and after
  Cancel it runs on with the player out of sight until its author goes
  to their floor. (Rejected: the key or click doing nothing while the
  name is unsaved, with the status bar saying why.) A line in History
  and Back still keep what is selected in a tab that has something
  waiting for Save, and say so. In the same increment, what is painted
  after an undo or a redo in the middle of a stroke counts its own cells
  in its line of History, and Backspace on a thing held in the middle of
  a move removes it and moves nothing. See
  [increment 83](increments/0083-a-typed-name-is-asked-about.md).
- **Agreed (2026-11-21):** the **right-click menu on a cell adds and
  removes only**; how a thing is set is in the inspector. The **Anchors and
  Place NPC tools only add**, and say so on a cell that already has one.
  This replaces the menu's Rename anchor, Select NPC, Open behaviour,
  Select walls, and its items that changed or moved a sound or a portal.
  (Changed in
  [increment 79](increments/0079-the-layers-are-the-maps-tools.md): the
  two tools are the anchor and an NPC in hand on the layer of things; they
  still only add.)
- **Agreed:** the **zone origin**, cell 0,0, is fixed and shown on the map, and
  every floor of a zone shares it, so stairs line up. Floors grow or shrink on
  any side without moving what is already placed; cells left of or above the
  origin have negative numbers. New floors start centred on the origin.
- **Agreed:** floors are **resized** in the Map, adding or removing rows
  and columns on any side, each change one undo step.
- **Tentative:** keep the map view simple at first (no full lighting or
  visibility editing) and enrich it over time.
- **Agreed:** portal-linked maps do not need to be shown stitched together;
  convenient access through their doorways is enough.
- **Agreed (2026-11-21):** a **portal** is a cell that leads to an anchor, in
  another zone or its own. A cell's menu adds one: the zone is chosen, then
  the anchor is clicked in that zone's Map, which opens if none shows it.
  Each leads one way; the way back is another portal. The Map draws it as a
  teal diamond with where it leads beside it, red when it leads nowhere,
  and its menu opens where it leads, leads it somewhere else, moves it and
  removes it. See [increment 64](increments/0064-portals.md).
- **Agreed (2026-11-21):** the player first walks onto a portal's cell and
  is seen standing there; then the screen changes as that portal says: a
  **fade** through black of a third of a second each way, during which the
  keys wait, or a **cut** at once. A new portal fades, since a cut alone
  looked like a teleport when its author tried it. More kinds can be added.
- **Candidate:** finding what to paint through an atlas, a tree, keyword
  search, packs, or a combination, with the same definition possibly appearing
  in several groups.
- **Agreed:** tile size and base resolution are settings each game chooses, not
  hard-coded. A game decides its tile size up front and redraws its art if that
  changes; tiles of an incompatible size are flagged.

## Objects and definitions

- **Tentative:** **composition, not inheritance.** Walls, floors, roads, doors and
  items share one basic object type and differ by their characteristics (a wall
  is placed and static; a door is similar but changes state). One definition
  editor therefore covers what might otherwise be separate editors for walls,
  floors and items.
- **Agreed:** definitions can grow new properties as a game needs them. Example
  properties: gettable, weight, passable, blocks sight (independent of
  passable), emits light (with an amount and a type whose meaning is open),
  moveable, strength needed to move, and whether other objects can sit on top.
- **Agreed:** the ground sits on the bottom layer, under everything else, and
  cannot be picked up.
- **Agreed:** an object can cover several cells while staying one entity; its
  sprite is a grid of tiles (see [the pixel editor](#pixel-editor)).
- **Agreed (2026-10-25):** a definition's characteristics decide which sprites
  it needs, as a wall family needs one per neighbour arrangement. A door's
  state needs a closed and an open sprite, with optional opening and closing
  sprites that play once; two-way stairs need an up and a down sprite; a
  character's Moves characteristic needs a sprite for each facing and action
  (stand, walk), and walk frames advance one per step, so a slow walker never
  slides. Each game sets how many facings it uses. The game's state picks which
  sprite shows, and the sprite animates itself; one sprite can serve several
  definitions. (Rejected: one sprite with named sequences the game jumps
  between; separate definitions for each state.)
- **Agreed (2026-10-25):** moss, damage, snow and the like are **overlays**:
  a definition lists sprites drawn over its own, each shown when a state or
  flag is set, so they combine freely. A wall family's overlay is a family
  too.
- **Agreed:** interactions start as simple flags (can pick up, can move).
  **Candidate:** an optional workflow attached to using an object, which might
  occasionally pause for player input.
- **Candidate:** properties split into unalterable ones and defaults that a
  placement can change.
- **Candidate:** items sharing one sprite, told apart by generated borders.
- **Agreed:** a **placement** is a definition put on a map; it inherits from the
  definition and can override some properties.

## Pixel editor

- **Agreed:** a built-in pixel editor, despite the extra work, so art can be made
  with the game's own rules in mind: templates and guides (for example a stair
  angle that must line up with floor height), drawing variants in context, and
  control of palettes.
- **Agreed:** it understands transparency and the palette, and offers basic
  tools (pencil, line, rectangle, circle, ellipse, fill, select, eyedropper),
  with filled and outline modes. Gradients and similar come later.
- **Agreed:** no vector art; shape tools produce pixel art.
- **Agreed (2026-11-29):** the Pixel editor's **tools are listed down the
  left, grouped by job** (Draw, Shapes, Fill and pick), each with its key,
  in a panel that folds to a rail and is as wide as it is dragged, as the
  Map's is. (Rejected: more buttons in the row above the canvas.)
- **Agreed (2026-11-29):** a **line, a rectangle and an ellipse** are
  dragged out and painted on letting go, as one step of undo; the pixels
  show while dragging and Escape drops the shape. Each is one pixel thick;
  the rectangle and the ellipse are in outline or filled, each its own;
  Shift keeps a shape regular, which is how a circle is drawn. The chosen
  colour paints and clear cuts out, and a template's refused pixels are
  left out and counted. Thicker lines and a shape drawn from its middle
  are not built. See
  [increment 69](increments/0069-shapes-and-a-tool-rail.md).
- **Agreed (2026-12-22):** **one Select tool: a click selects a whole
  thing, a drag a box,** as the Map's does. Its author asked for "a
  rectangle select and a solid thing select (magic) tool", to "easily
  select my hero sprite and move it upward in a second cell so I can
  animate the movement up and down". What is selected moves as one, by the
  arrow keys or by dragging it. It can **go past the tile's edge**: the
  part past it shows faintly, comes back if it is moved back, and is lost
  on letting go, which undo takes back. **Cut** joins Copy, Paste and the
  two flips, and all five act on what is selected. (Rejected: two tools, a
  box and a wand; and one tool with a choice of two under it.) That a
  thing is every painted pixel that touches, whatever its colour, and what
  lets go of it, were chosen while building, for its author to check. See
  [increment 92](increments/0092-selecting-and-moving-a-drawing.md).
- **Agreed (2026-12-06):** **a key switches a tool's choice of two.** Its
  author asked that "for rectange their should be a hotkey to change
  between fill and outline". F switches the tool in hand to the other of
  its two: a rectangle or an ellipse between outline and filled, the Eraser
  between a pixel and a box. The key, and that it serves the Ellipse and
  the Eraser too, were chosen while building, for its author to check. See
  [increment 76](increments/0076-a-key-for-filled-and-a-colour-in-place.md).
- **Agreed (2026-10-25):** art is drawn only in the built-in pixel editor.
  Nothing is imported from, or round-tripped with, other tools such as
  Aseprite. (Changed on 2026-11-01: art may be **imported one way**, such
  as a bought pack or a stand-in, and is never exported or round-tripped.
  How it comes in, sprite sheets or separate files, is worked out with its
  author once there is a real pack to bring in, together with each tile's
  origin and whether it was made with AI.)
- **Candidate:** editing an item's art and definition together.

Asked for by its author on 2026-10-25, paraphrased: an editor in the spirit of
Aseprite that understands the game (its tile size, what is a wall, what can be
picked up), restricts what may be painted where the game needs it (stairs),
treats palettes as central (a default for the game's look, others for a
feeling), understands transparency and semi-transparency (glass), and animates
with frames of varying length and optional parts, starting simple. Agreed by
its author on 2026-10-25, over several rounds of questions and wireframes:

### Tiles and sprites

- **Agreed (2026-10-25):** a **tile** is one cell-sized piece of art; a
  **sprite** is one or more tiles, and is what a definition shows. The grid
  position on a map is a **cell** (see [the vocabulary](VOCABULARY.md)).
- **Agreed (2026-10-25):** a sprite bigger than one cell has a grid of tiles in
  each frame: a 3 × 2 table has six, and a longer table repeats the middle
  ones. Overhang, such as a canopy above a trunk, is a tile in the
  neighbouring cell. A big sprite is drawn on one canvas, with its tile
  boundaries shown. (Rejected: one larger image per frame.)
- **Agreed (2026-10-25):** reusing a tile **copies** it by default. **Paste
  linked** shares one tile instead, so a change follows everywhere; a linked
  tile shows its other uses and can be made unique again.
- **Agreed (2026-10-25):** no sheets. Tiles are found with folders and tags
  like other documents; how they are packed into image files on disk is the
  editor's business.
- **Agreed (2026-10-25):** a sprite can list **alternatives** with weights,
  such as three grasses. Each cell picks one from its position, so the choice
  is stable and the same in the editor and the game, and a placement can pin
  one by hand.
- **Agreed (2026-11-29):** a sprite's tiles are **one tile, a repeating
  pattern, or one picked at random**, only one of the three at a time. Its
  author proposed the pattern: "give it a grid and then it will
  automatically mod % to make the pattern repeat", with random "mutually
  exclusive" to it. A pattern is a grid up to 8 by 8, counted from the
  zone's origin and painted as one picture. Tiles picked at random are the
  alternatives above: each has a number, how often it is picked, and
  Shuffle gives every map a new arrangement, which painting never does.
  Changing between the three kept the tiles, until its author took that
  back on 2026-12-13, below. Pinning one cell's tile by hand is not built.
  See [increment 70](increments/0070-a-sprites-tiles.md).
- **Agreed (2026-12-13):** **a sprite's arrangement is chosen when it is
  made.** Its author wrote: "when I am bouncing between One tile, a pattern
  etc - it gets messy because artifacts from stick from the other. I wonder
  if we select up front when we create a sprite and don't let it change?"
  Shown three ways weighed, he chose that it is fixed when the sprite is
  made and that a sprite of one tile can grow once. New in the Project
  window asks which of the five a sprite is: one tile, a pattern, picked at
  random, a wall's pieces or a ground's. The Pixel editor's row of choices
  is gone; the first line of its strip says what the sprite is, and on a
  sprite of one tile Make it… makes it one of the other four, its tile the
  first of them, with undo. After that nothing changes it but a pattern's
  size, which is not a new arrangement. (Rejected: changing it freely, as
  before; fixing it outright, so that a tile that should later be a pattern
  needs a new sprite.) Chosen while building, for him to check: a wall's
  pieces that a ground shows can still be made a ground's, and a sprite of
  one tile that carries others from before is offered Take the others
  away. See
  [increment 89](increments/0089-a-sprites-arrangement-chosen-when-made.md).
- **Agreed (2026-12-13):** **a character's facings.** Its author asked for
  "a title sprite pattern similar to ground pieces - but for npc
  directions, there will be four cardinal directions. We would describe the
  direction they are FACING". A sprite set to Facings in the Pixel editor
  holds four tiles, Facing south, west, north and east, and the player and
  an NPC shown by it show the one for the way they last stepped, in a game,
  in a Preview and on the Map. South is down the screen, towards whoever
  plays, and is the way a character starts; a facing not drawn yet shows
  Facing south. A sprite of one tile keeps it as Facing south and is given
  the other three, empty. Facings are refused to a definition. That the
  player turns as well as NPCs, the four names, what a diagonal step shows
  and the rest were chosen while building, for its author to check. This
  holds the four standing tiles in one sprite; the sprite for each facing
  and action agreed on 2026-10-25, under
  [objects and definitions](#objects-and-definitions), with walking and a
  game's own number of facings, is not built. See
  [increment 85](increments/0085-a-characters-facings.md). Having tried it
  that day, its author chose the figure, below, to take this arrangement's
  place before it was merged, and
  [increment 86](increments/0086-a-characters-figure.md) took it out: a
  sprite is no longer set to Facings. That a character faces one of the
  four, the way it last stepped, stays.
- **Agreed (2026-12-13):** **a figure ties a character's sprites together.**
  Having tried the facings above, its author said he would want to animate
  them, and wondered "if I should have split these into separate sprites,
  which I can animate and then tie them together through a different
  construct". He asked for "wireframes of how we can stitch them together",
  adding "Perhaps, the stiching UI helps us easily access them", and chose
  from them. Each facing is a sprite of its own, as agreed on 2026-10-25 under
  [objects and definitions](#objects-and-definitions); a sprite stays one
  picture, or its frames, and knows nothing of facing or action. What ties
  them is called a **figure**. As drawn for him, it has a slot for each
  action, Stand and Walk, and each facing, and a slot holds a sprite; the
  player and an NPC are shown by a figure, and several can share one; one
  shown by a single sprite never turns, as before. A figure is a thing in the
  Project window, as a sprite is, and opens in a tab of its own: a board of
  the slots, each showing its sprite, with the slot in hand set in the
  inspector, and a stage where the arrow keys walk the figure as a game will
  show it. A sprite opens from its slot, and while it is drawn the Pixel
  editor shows its figure under the canvas, where every other slot is a click
  away and an empty one offers a new sprite. An empty west or east slot shows
  its opposite, flipped left to right, by itself, and says so, and a sprite of
  its own in that slot takes the flipped one's place: asked whether a slot
  should be able to show another facing flipped, he said "both modes perhaps -
  one that allows inferred flip, and the other that lets you override?", and
  then settled it so. The Facings arrangement goes before it is merged, and
  the figure takes its place; the turning in a game, in a Preview and on the
  Map stays, and so do Copy, Paste and the two flips of the tile in hand.
  (Rejected: a sprite for each action holding its four facings, as increment
  85 held them; the figure set in the Pixel editor's strip; the figure set in
  the Project window's inspector.) **Tentative,** drawn for him and not yet
  answered: where no flip serves, an empty Walk slot shows what Stand shows
  for the same facing, and an empty Stand slot shows Stand, Facing south, so a
  figure with that one sprite already works; Stand and Walk are the only
  actions for now; a sprite made new in a slot is empty and named for its
  slot; a sprite is taken out of a slot as it is elsewhere, by the first row
  of the list it was chosen from; and the words slot, Stand and Walk. What
  increment 85 left for him to check still is: that the player turns as well
  as NPCs, the four names and what a diagonal step shows. Frames and their
  timing, under [animation](#animation), have not been drawn for a figure.
  Built as drawn, the tentative parts with it: the figure, its tab, the
  Figures place in the Project window and what shows the player and an NPC
  in [increment 86](increments/0086-a-characters-figure.md), and the figure
  under the Pixel editor's canvas in
  [increment 87](increments/0087-a-sprites-figure-under-its-canvas.md).
  Each lists what was chosen while building, for its author to check. A
  slot's sprite shows its first tile; frames are not built.

### Animation

- **Agreed (2026-10-25):** a sprite animates as a graph of **sequences**. A
  sequence is frames in order, each shown for its own duration; when it ends,
  weighted choices pick the sequence that plays next, so a torch burns, now
  and then glints, and burns on. Sequences chain one into another. The
  smallest sprite is one sequence of one frame. (Rejected: marking single
  frames optional with a chance, since an optional moment can need several
  frames.)
- **Agreed (2026-10-25):** whether a sprite's placements animate **in step**
  or each from its own point is chosen per sprite: water in step, so
  neighbouring cells join up; torches offset, so they don't flicker in unison.
  The offset comes from the cell, so the editor and the game always agree.
- **Agreed (2026-12-13):** **each tile has frames of its own.** Its author
  asked for "a 2x2 pattern of grass, plus it needs to be animated
  individually". Asked whether a sprite's tiles move together, frame for
  frame, or each has frames of its own, he chose "Each its own". The Pixel
  editor's strip has a second row, for the frames of the tile in hand:
  + Frame adds a copy of the frame in hand, a card takes its frame in hand
  and holds how long it shows, + Frame in every tile gives each tile a
  frame at once, Play turns the frames on the canvas, and Frame before
  shows the frame before the one in hand faintly. The cells of a map keep
  time Together or Each on its own; of the second he wrote "'each on it's
  own' sounds good". A game turns the frames by its clock, each for the
  length its author gave it, whatever else happens: "By the clock". So do
  the Play tab, a Map's Preview and the Figure editor's stage; a map being
  edited shows each tile's first frame. When a tile's last frame has shown
  its first shows again: the sequences above came after, in the entry
  below. (Not built: a gust that crosses the map, drawn for him as a
  third way for cells to keep time, which "was just an illustration".)
  Chosen while building, for him to check: a frame's length is set in
  steps, from a twentieth of a second to ten seconds; a character's frames
  turn from the first when it begins to show a sprite; a press on the
  canvas stops Play and paints nothing; and a strip higher than the room
  it may take scrolls, so that the canvas keeps room in a small window. See
  [increment 90](increments/0090-each-tiles-own-frames.md).
- **Agreed (2026-12-13):** **sequences are in the first build of frames.**
  Asked whether the runs and their chances wait, he chose "First build". A
  tile starts with one sequence, which shows again when it ends. + Sequence
  in the frames row gives the tile in hand another, and under the cards a
  number for each says how often it comes next when the one in hand ends,
  as tiles picked at random have. A game follows the numbers by its clock,
  the same each time it is played, and so do the Play tab, a Map's Preview
  and the Figure editor's stage. Asked on 2026-12-14 whether
  a letter for each sequence is enough for now or sequences need names, he
  chose "Letters for now". Chosen while building, for him to check: the
  letters go from A to H, in the order the sequences were made; a
  number goes from none to 9, and something always comes next; a new
  sequence is one frame, a copy of the frame in hand, and comes next after
  the one that was in hand, which comes next after it; Remove takes a
  sequence away with its last frame; a character starts at the first frame
  of the first sequence when it begins to show a sprite; and a tile has at
  most eight sequences. (Not built: a name for a sequence, a sequence that
  plays once and stops or that a game asks for, and a picture of which
  leads to which.) See
  [increment 91](increments/0091-a-tiles-sequences.md).
- **Candidate:** palette cycling: a ramp turning its shades over time, so
  everything painted with it shimmers without extra frames.

### Palettes and transparency

- **Agreed (2026-10-25):** a pixel refers to a palette colour by its **scoped
  name**, such as `default / grass 2` or `gloomy / smoke 1`, never by number or
  value, so changing a palette colour changes every tile that uses it.
- **Candidate:** each name sits on a permanent ID, as anchors do, so renaming a
  ramp never breaks a tile.
- **Agreed (2026-10-25):** colours come in **ramps** named for their use, not
  their hue, numbered dark to light ("grass" 1 to 6); in its author's words,
  "It's not green - it's grassColor1". This is how pixel art is shaded, and
  keeps names few. (Rejected: a name on every colour.)
- **Agreed (2026-10-25):** **palettes** are documents of their own: one
  palette for the game's look, and further palettes named for a feeling rather
  than a place, such as "gloomy". (Changed on 2026-10-28: the palette for the
  game's look is Default, below.) A further palette adds colours; it never
  recolours the shared ones. A tile can use colours from any palette and keeps
  them wherever it is placed, so a palette matters while drawing, not while
  placing. A zone can refer to a palette, so the editor offers it first while
  drawing that zone's art.
- **Agreed (2026-10-25):** no colour budget: the editor does not limit how
  many colours a palette holds or a zone shows.
- **Agreed (2026-10-25):** each palette colour can carry its own **opacity**
  ("glass 1, 40%"), so painting with it is see-through; one colour is fully
  clear. (Rejected: opacity steps per pixel, dither-only transparency, and one
  opacity for a whole sprite.)

- **Agreed (2026-10-28):** the engine ships one built-in palette, **Default**,
  of 256 colours of its own making, the same in every game and read only: its
  colours can be copied, never changed. A game adds palettes of its own beside
  it, made empty or from Default's ramps and single colours, and every palette
  but Default can be edited, renamed and deleted.
- **Agreed (2026-10-28):** all palette editing is in the **Palette Editor**, a
  view of its own; the Pixel editor only picks colours. A colour can
  carry a short **label**, at most 15 characters and unique within its
  palette. A **gradient** fills a ramp from a left colour, a right colour and
  a number of steps, mixing the colour, the opacity or both.
- **Agreed (2026-10-28):** moving a colour keeps a shadow record of its old
  place, so tiles still find it and warn until repainted. Deleting a palette
  is refused while a zone or tile refers to it; removing a palette from a tile
  keeps each pixel's colour, as Default's exact match or as a **loose colour**
  that names no palette and is flagged.
- **Agreed (2026-10-28):** a zone lists the palettes it uses, and the Pixel
  editor offers the palettes of the zones a sprite is placed in first, A–Z,
  then Default, then the rest. The details are in
  [increment 12](increments/0012-palettes.md).
- **Agreed (2026-10-30):** a colour is chosen with a colour picker as well as
  by its hex value; the editor draws the picker, so it is the same on every
  system.
- **Agreed (2026-12-06):** **a colour is added one at a time, in place.**
  Its author said: "In palette - I don't see a clear way to add simple
  colours one by one". A square with a plus follows each ramp's last
  colour; pressed, it adds one colour at the ramp's end, a mid grey, and
  chooses it, to be set in the inspector. Where it is and what it adds
  were chosen while building, for its author to check. See
  [increment 76](increments/0076-a-key-for-filled-and-a-colour-in-place.md).
- **Candidate:** **VGA colours to choose from** when adding to a palette.
  Its author asked on 2026-12-06 for "helping to select VGA colours as well
  to add to palette". Which colours, and where they are offered, are not
  settled.

### Drawing

- **Agreed (2026-10-25):** a **template** can keep part of a tile clear, where
  the pencil cannot paint, so the floor below shows through stairs or a hole,
  besides the guides it gives to draw to, such as a step angle or a floor
  height. Guides are never part of the tile.
- **Agreed (2026-11-01):** a template marks pixels **not allowed** (its
  author's words, for "kept clear") or **discouraged**: an item that never
  uses its outside border pixels, a character that keeps three pixels clear
  at each side. Not allowed is absolute: the tools never paint there, and
  breaking it means changing or removing the template. Discouraged pixels
  can be painted, and are shown and counted. Templates are documents of
  their own, edited in a **Template editor** tab; the Pixel editor chooses a
  sprite's template, and New ▾ makes a sprite already drawn to one
  ([increment 16](increments/0016-templates.md)).
- **Agreed (2026-12-13):** **the tile in hand is copied, pasted and
  flipped.** Its author asked: "I will want to be able to easily select one
  of those images, copy it and paste it, then flip it horiz or vertical".
  Copy puts the tile in hand on the clipboard; Paste paints what was copied
  over the tile in hand, in this sprite or another; Flip horizontal turns
  it over left to right and Flip vertical top to bottom. Each of Paste and
  a flip is one step of undo, and leaves out, and counts, the pixels the
  sprite's template does not allow. A tile of another size is refused. The
  buttons, under the tools in the left panel, and the keys, Cmd+C, Cmd+V, H
  and V, were chosen while building, for its author to check. On 2026-12-22
  its author said that Copy and Paste should have Cmd+C and Cmd+V, and
  asked for Cut: it is Cmd+X, and every button now shows its key. See
  [increment 85](increments/0085-a-characters-facings.md) and
  [increment 92](increments/0092-selecting-and-moving-a-drawing.md).
- **Candidate:** a folder names the template its new sprites are drawn to,
  once folders can carry settings; and families of pieces, such as a wall
  family made into a folder of its pieces, each with a template made from
  the family's guides.
- **Agreed (2026-10-25):** **drawing layers** (base, detail, shading) while
  painting a tile, kept by the editor for later edits and flattened into one
  tile for the game. (Moss and the like are overlays, not layers: see
  [objects and definitions](#objects-and-definitions).)
- **Agreed (2026-10-25):** the **dither** tool is a pencil with a pattern. It
  paints the two current colours at 25%, 50% or 75%; the second colour starts
  as the next shade of the ramp, and any colour can be chosen instead. Nothing
  cleverer.
- **Agreed (2026-11-13):** a sprite opens with **the colour last used in
  it,** kept per person; one never painted opens with none, and the Pencil
  and Fill refuse until a colour is chosen, saying so. (Rejected: none each
  time; clear first with the Pencil refusing clear; clear first, as before,
  which drew nothing and said nothing.)
- **Tentative:** characteristics such as wall or gettable belong to the
  definition, shown beside the art in the editor, and the art itself knows
  nothing of them, since one sprite can serve several definitions.

## World state, quests and rules

- **Agreed:** tracked state (flags), including state set by conversations, can
  change NPC behaviour, which objects appear and where, which sprite a
  definition shows, and access to parts of a map. Logic flags work for access
  rules, not only for dialogue.
- **Tentative:** placement conditions refer to flags, not to the conversations
  that set them, so any workflow can set the flag.
- **Agreed:** world state is organised as a tree of flags, stats, skills and
  capabilities.
- **Agreed:** games define their own numeric **skills** and **stats** and their
  own binary **capabilities**, evaluated dynamically.
- **Agreed:** quests are first-class, with workflow operations to give a quest,
  add or tick off tasks, and complete it explicitly. Finding something can give a
  quest, not only a conversation. *Open:* whether completing every task
  completes the quest.
- **Candidate:** workflows writing journal or quest-log notes.
- **Tentative:** control over when a conditional change becomes visible (for
  example on leaving a zone or area, immediately, or with a visual effect), so
  objects never appear inexplicably in view.
- **Agreed (2026-11-02):** in the World state window a value or group moves
  into a group by a right-click, Move into, or by dragging it onto the group,
  and out of one by dragging it onto its section's heading; it never moves
  between the world, zones and NPCs. A dotted name in the Name box moves it
  too, which a line under the box says. Workflows name a value by itself, not
  by its path, so a move rewrites nothing; a value something uses asks first,
  listing each use as it will read, and a move is undone as one change.
- **Agreed (2026-11-02):** a row's right-click menu in the World state
  window adds inside it: a group's, a template's, the World heading's, and
  an NPC's or zone's own, Add value by type and Add group; the add buttons
  say where they add. A value anything uses keeps its type: its other types
  are greyed, and a new value is declared for another type. (Rejected:
  changing a used value's type after asking, leaving its uses broken.)
- **Agreed (2026-11-02):** **Find a value**, by its button or Cmd+F, opens the
  workflow's value picker over the World state window, with the window's own
  scopes, every type and how many places use each value; a pick shows the
  value in the tree, and a name that matches nothing is declared from it in
  the world, a zone, an NPC or a template, then shown.
- **Agreed (2026-11-04):** **World state is a section** of the Project
  window holding **Values** and **Signals**, each opening its own window,
  so later kinds of world state join the section rather than crowding one
  window. Both windows are filed under World state on the window bar.
  (Rejected: one World state window whose top level is VALUES and
  SIGNALS.) [Increment 29](increments/0029-lines-state-and-picking.md)
  builds it.

## Workflows

- **Agreed:** behaviour is authored as workflows in the editor, so routine
  behaviour never needs new engine code. Start simple and extend as worlds grow.
- **Agreed:** workflows are built from **typed nodes** (logic, movement, action,
  audio, effects) whose parameters have types, including enums such as slow and
  fast or and and or. Node and parameter structures must be designed carefully,
  because the editor builds its controls from them (an anchor parameter offers
  "Pick on map"). Start with basic nodes and extend.
- **Agreed:** conversations are workflow diagrams too, including optional skill
  or stat evaluations with more than two outcomes.
- **Agreed:** a conversation can be tested on its own, without a map, using a
  changeable test profile for the player (stats and skills to start with). Test
  profiles form a collection and are not game characters.
- **Agreed:** ambient NPC-to-NPC exchanges live in the NPCs' behaviour
  workflows, not in conversation workflows.
- **Tentative:** schedules and behaviour workflows are two parts of one thing. A
  workflow can have a hub that evaluates conditions and branches. Time enters
  through a dedicated time-switch node, or through general logic nodes where time
  is one comparison among many, or both.
- **Tentative:** a **time-bound container** of nodes has a known exit; when its
  time is up, flow leaves through the exit to wherever the author wires it.
  Explicit checks inside a branch also work. **Agreed:** the NPC leaves at once
  when the time is up, even partway through a node. *Open:* nesting
  containers.
- **Agreed:** when the flow reaches the end of a branch with nothing connected
  after it, it goes back to the start, so a time switch there picks the
  branch for the time now; inside a time-bound container it repeats the
  container's contents.
- **Agreed:** reusable workflows with input parameters, assigned to many NPCs.
  **Tentative:** changes to a shared workflow apply to every NPC using it; a
  derived workflow inherits parent steps it has not overridden. **Candidate:**
  showing which NPCs use a workflow, and duplicating one (an independent copy).
- **Agreed (2026-11-02):** any workflow can be called from another by a
  **Call workflow** node in the Flow palette, which shows the module's name
  and inputs and has one output per way out, then done. Its inspector
  chooses the workflow, with Open, fills each input with a fixed value,
  Pick on map or another value, and keeps each output in a value chosen
  with the picker, or leaves it; a double-click opens the module's tab,
  whose strip names who calls it. A **Return** node at a module's top level
  names a way out; renaming it keeps its callers' lines. A local's role is
  Local, Input or Output, and **place** joins the types for locals, so Go
  to can go to a place value. A Call that no longer fits is flagged on the
  node, and Watch shows the path down through the calls.
  [Increment 21](increments/0021-flow-modules.md) builds it.
- **Agreed (2026-11-02):** a place is an anchor on a map, marked wherever
  it appears by the ring the map draws for one. Every place control is
  one box naming the place, its zone and floor, which opens a list of
  every place by name, with Pick on map; picking makes the map a mode of
  its own, saying what the place is for and what it is now, and brings the
  asking tab back with the place. [Increment
  21](increments/0021-flow-modules.md) builds it, after its author tried
  picking.
- **Agreed:** custom behaviours compose logic, randomness and built-in
  behaviours such as wandering.
- **Agreed:** editing flow matters more than arranging boxes: layout should mostly
  take care of itself, with manual arrangement available. Optional colours on
  nodes and containers, annotations and note nodes keep large workflows readable;
  layout is saved apart from logic (D17).
- **Agreed (2026-11-01):** right-click on a Workflow node or line selects it
  and opens a menu that deletes it, as Backspace does. The start node cannot
  be deleted.
- **Agreed (2026-10-31):** the Workflow canvas zooms with the Map's floating
  zoom control and keys, and Recentre in its toolbar brings a workflow panned
  out of sight back to the middle.
- **Agreed (2026-11-01):** every interior leg of a line can be dragged: a
  forward line's upright part, as today, and a back line's drop, level run
  and end legs. Each is one offset saved with the layout, measured from the
  line's own node, so the line keeps its shape when its nodes move; Reset
  line puts it back where the editor would run it. No free waypoints: lines
  stay level and upright. *Candidate:* an Add bend menu item that splits a
  leg in three, if a real workflow ever needs a line to go round something.
- **Agreed (2026-11-01):** the status bar names the line under the pointer:
  where it leaves, by which outcome, where it enters, whether it loops back
  and whether it was moved by hand. A Legend toggle in the toolbar says what
  each look means: solid goes forward, dashed loops back, grey is a time
  switch's otherwise, blue is lit, orange is live.
- **Agreed (2026-11-01):** colour is organisation, not meaning. The editor
  offers seven fixed tints, none blue and none red, so selection and
  problems stay unmistakable; the project declares no colours of its own. A
  node, a container or an outcome (one output of a node) can be given one. A
  line's colour is unset, from its outcome, or set by hand, and the
  inspector says which; selected and live always win over it. Colours are
  layout, saved with positions and bends, and mean nothing to the engine.
- **Agreed (2026-11-01):** a long line shows its outcome's name again near
  its arrowhead, small and muted; a short line does not, since the outcome's
  own row is in view.
- **Agreed (2026-11-01):** several nodes and containers can be selected,
  with Cmd+click or a box dragged from empty canvas, and moved, coloured,
  duplicated (Cmd+D, or copied and pasted into another workflow) or deleted
  together, each one undo step. Lines are never part of a group. A
  container brings its contents, and a dragged group stops at a container's
  wall, as one node does. Arrow keys nudge the selection, and Arrange can
  lay out the selection alone. (Changed on 2026-11-06 from Shift-click:
  Shift suggests a range, a path from one node to another, which a graph
  does not have; and Ctrl+click is a Mac's right-click.)
  [Increment 34](increments/0034-multi-select.md) builds it. A copy keeps
  the lines between its nodes and their colours, a paste declares the
  locals it needs, and the inspector shows how many are selected, with
  Colour and Delete (2026-11-06). The right-click menu offers Duplicate,
  Copy and Delete, and Auto-arrange lays out the selection alone while
  several are selected.
- **Replaced (2026-11-04):** dropping a node onto a line, from the palette
  or from the canvas, put it in the flow: the line ended at the new node,
  and the node's first output continued to the old target. In use it kept
  catching lines whose ends were far away.
- **Agreed (2026-11-04):** the author draws the lines. A node dropped from
  the palette lands where it falls, connected to nothing, even on a line;
  Add after connects the new node to a free output of the selected one, or,
  with none free, places it beside, connected to nothing. A back line runs
  just under its own two nodes and dips below a node only where it would
  run through it, and only for nodes in its own container. [Increment
  29](increments/0029-lines-state-and-picking.md) builds it.
- **Agreed (2026-11-11):** **a line does only what its author did.** A line
  dropped on empty canvas opens a menu of nodes whose first line says what
  will be joined to what; choosing one adds it there, joined by that line
  alone, as one step, and Esc or a click elsewhere leaves the line as it
  was. Tab, or a double-click on empty canvas, opens the same menu with
  nothing joined. A line held over a dot that already has one shows the old
  line red and dashed, with what would be replaced, before it is let go.
  Unlinking is a command of its own: the line's menu, Backspace, and Unlink
  beside each link in the inspector, which writes out what joins to a node
  and where each output goes. Add after says which it will do: join from a
  named output, or place beside when none is free. A Say or Show message
  wraps its line on the node, and its field gets the room in the inspector.
  (Replaced: a missed drop disconnecting the line, a drop on a used dot
  replacing its link without a word, and Add after reading the same either
  way.)
- **Agreed (2026-11-05):** a node over a line shows it is not joined to it.
  A line that crosses a node is drawn over it at 40% strength, through its
  dots, and a node nothing links to rings its loose dots red and says "Not
  linked: never runs" under itself. (Rejected: solid lines over nodes,
  which strike through them; the line showing through as dashes, which
  mean a loop; a gap in the line; a shadow under the node.) [Increment
  30](increments/0030-project-facets.md) builds it.
- **Agreed (2026-11-03):** the palette says what a node does before it is
  placed: a search matches what each node does as well as its name,
  hovering an entry gives its one line, and clicking it shows its help page
  in the inspector, with Add after. Only dragging places a node; a click no
  longer adds one after the selected node. [Increment
  25](increments/0025-palette.md) builds it.
- **Agreed (2026-11-01):** Check value compares by its value's type, and
  shows only the comparisons that type allows. An integer compares with
  `=`, `≠`, `<`, `≤`, `>` and `≥`, as symbols, or is between two numbers,
  both included, or at its maximum or minimum; its right side is a typed
  number or another integer value the node may read, and a line under the
  row reads the chosen symbol back in words. A bool has no comparison to
  choose, only true or false. A choice is any of, or none of, a ticked list
  of its choices. Text is, or is not, typed text. A bool is true or false
  in every word of the editor, never yes or no; a Check value's outcomes
  stay yes and otherwise. *Candidate:* a Switch on a value, one outcome per
  choice, when a workflow wants a fan-out; Check value stays a yes or no
  question.
- **Agreed (2026-11-01):** a value is chosen in a **picker**, a dialog over
  the window, not a list inside the inspector, which gets too cramped as
  values multiply. The box in the inspector opens it, by click or Enter,
  with its search focused so typing starts at once; the search matches any
  part of a path. Type chips narrow the list and are locked to the type an
  operand must match; a scope rail, Everywhere, Local, This NPC, This zone,
  World, Other NPCs and Zones, shows how many match in each and narrows to
  one. Results sit under headings with path, type and description; values
  of another type are counted and hidden, shown on request. With nothing
  typed, groups fold as the World state tree does, arrows open them, and
  the last group opened is remembered. A name that matches nothing can be
  declared from the picker, with where, type and starting value, and is
  chosen at once. Arrows move, Enter picks, Esc closes. The inspector keeps
  only the box, showing the path and one line of type, limits and
  description. Every chooser uses it: Set value's and Check value's Value,
  Find NPC nearby's Only one whose and Keep it in, and an integer's Another
  value. (Rejected: a popover anchored to the box; shorter for a short
  list, cramped again for a long one.)
- **Agreed (2026-11-04):** a signal is chosen in a **signal picker**, a
  dialog over the window like the value picker, as a project soon has too
  many signals for a button each. Its search matches any part of a path.
  With nothing typed, the signals this workflow sends or answers come
  first, then every signal under folding groups, each saying how often it
  is sent and answered. Send signal's and On signal's inspectors keep only
  the box. (Rejected: columns of groups and signals, and type-ahead in the
  box.) [Increment 29](increments/0029-lines-state-and-picking.md) builds
  it.
- **Agreed (2026-11-06):** reusable text, its author's "static strings",
  becomes **constants**: a list of its own beside values, of strings, from a
  sign to long dialogue, and whole numbers, which the designer sets and a
  game never changes. Constants are scoped as values are, to the world, a
  zone or an NPC. Messages, Check value and Set value can use them, and they
  are deleted under the same rules as values. Their text takes markup for
  colour, bold and italic, and nothing that changes the flow, such as a
  pause. Long text is not paged for now. They are built once the Project
  window's new design is settled.
- **Agreed (2026-11-06):** a constant belongs wherever a designer might
  change a typed-in value later, rather than hunt for where it was typed.
  Paths say which they are, as `const.` and `var.`, wherever the two mix,
  and not inside their own lists. An NPC's or a zone's constant can hold a
  value of its own for each one, edited on its inspector and in the
  Constants window, which is World state's third part. Markup comes with
  them. [Increment 33](increments/0033-constants.md) builds them.
- **Agreed (2026-11-06):** constants follow templates, as values do. A
  template holds constants beside its values, and every NPC or zone it is
  on holds them, with a value of its own kept in its own file; an NPC or a
  zone can also have constants of its own. Long text is written in a sheet
  over the window, beside a preview of how the game draws it. Making a
  constant from a typed-in value lists the other places typed the same, to
  tick and switch, with one Undo for all of it.
- **Agreed (2026-11-13):** a line of text holds **a brace as `{{`,** as it
  holds a bracket as `[[` in markup: "Use the {{red} door" reads "Use the
  {red} door" in the game, and `{` alone still begins a value's name.
  (Rejected: values only as chips, with typed braces always text, a larger
  change to the field; an unknown name kept as text, which lets a misspelt
  value through without a refusal.)
- **Removed (2026-11-06):** Text documents, a placeholder kept to prove the
  text field and picking a place, are gone, as constants will hold a game's
  text ([increment 31](increments/0031-no-text-documents.md)).
- **Candidate:** cut scenes as workflows that block player input.

## NPCs

- **Agreed:** selecting an NPC on the map gives immediate access to its details
  and workflows. NPC flags grow as a game needs them.
- **Agreed:** each NPC can carry private author notes, never shown to players.
  **Candidate:** description fields usable in an in-game guide.
- **Agreed (2026-11-02):** an NPC lives in one zone and only one, set in its
  details as its behaviour is, and is placed only on that zone's maps; it
  can change floors within the zone by the stairs. A character that seems
  to live in two zones is two NPCs. Changing an NPC's zone asks first,
  listing the places it could no longer reach, then flags them. Zones are
  chosen with a zone picker over the window, with search, folders, tags
  and a look at each zone, serving whatever asks for a zone. This replaces
  an NPC keeping one identity across zones with placements in several.
  [Increment 22](increments/0022-npc-zones.md) builds it.
- **Agreed (2026-11-03):** a workflow runs in one zone or in any zone, set
  on the workflow with the zone picker, and its places, the NPCs that
  follow it and the zones that loop it are checked against that. Where a
  workflow, a behaviour or a place is chosen, what fits comes first and
  the rest is greyed with the reason; changing where a workflow runs asks
  first, listing what breaks, then flags it. [Increment
  23](increments/0023-workflow-kinds.md) builds it.
- **Agreed:** NPCs travel to destinations by pathfinding and perform behaviour
  there, looping within scheduled times.
- **Candidate:** positions entered by picking on the map rather than typing
  coordinates, using anchors and areas.

## Sound

- **Agreed:** audio editing moves into the editor. The berad-sdk terminal audio
  editor stays for Ultima V Redux. Both read and write berad-audio's formats
  only through its authoring package, and those formats change only through a
  new version, so Ultima V Redux stays compatible. Choosing cues for workflows
  comes first ([increment 4](increments/0004-sounds-in-workflows.md)); Audio follows
  ([increment 5](increments/0005-audio-window.md)), then trimming and levels ([increment 6](increments/0006-trimming-and-levels.md)), then ambient distance, profiles and families, and
  the soundscape ([increment 7](increments/0007-ambient-and-soundscape.md)).
- **Agreed:** Audio does everything the terminal audio editor does
  except its Ultima V routing (sounds per tile type, footstep surfaces, named
  emitters, the music, dungeon and naval groups), in three increments: adding and
  editing sounds and cues, then trimming and levels, then ambient distance,
  fades and the soundscape.
- **Agreed:** audio is always saved and undone with Cmd+Z, like everything
  else; there is no Save button.
- **Agreed:** adding a sound copies its file into the project and asks
  straight away who made it, where it came from and its licence, with an
  "Allowed in a commercial game" checkbox and a reminder that some free
  licences forbid commercial use. The checkbox is berad-audio's schema 4.
- **Agreed (2026-10-25):** the attribution of the recording in focus shows in
  Audio's panel, as the terminal editor shows it in its details,
  with the commercial checkbox ticked there. Its source type and processing
  steps, which berad-audio already keeps, can be seen and edited.
- **Agreed (2026-10-25):** a recording's dB adjustment is its **level**;
  **gain** means only a cue's, or a soundscape layer's, percentage.
- **Agreed (2026-10-25):** on the waveform, only the region's two ends are
  dragged; a press elsewhere does nothing.
- **Agreed (2026-10-25):** recordings sound equally loud without their
  author judging them by ear: each is evened out to one reference loudness,
  measured automatically, and the editor shows it on a meter. How loud a cue
  is meant to sound is chosen on the cue, in a few named steps around the
  reference; a Play sound node may choose another step for one moment.
  Monitor levels and soundscape gains are for listening only. Five steps,
  from −12 to +8 dB; one reference for every recording with an adjustment per
  category; louder cues through berad-audio's schema 5 ([increment 8](increments/0008-loudness.md)).
- **Agreed (2026-10-25):** a file is kept apart from its uses: one file can
  be cut into many recordings, and one recording used by many cues, without
  copying the file. Evening out belongs to the recording; how loud it is meant
  to sound belongs to the cue. A file's pieces are seen together on its own
  screen ([increment 9](increments/0009-files-and-pieces.md)).
- **Agreed:** the editor understands a cue's category: music, SFX or ambient.
- **Agreed:** a Play sound node plays a cue once and the workflow carries on;
  most sounds can come from a node.
- **Candidate:** a sound that comes with a conversation, such as a "mumble".
- **Candidate:** ambient sounds that keep playing, so the world and its NPCs
  feel alive. An object's sound belongs to its definition, so every fountain
  gurgles, unless a placement overrides it.
- **Candidate:** NPCs have an optional ambient sound: a default on the NPC, or
  a node that sets it, which the engine then keeps playing. After a workflow
  restarts, authors tidy it up in their own workflows for now; convenience
  nodes can come later.
- **Candidate:** music changes without sounds disagreeing. Zones have handlers
  such as On enter and On exit that set the music; later, state machine nodes
  change it.
- **Candidate:** handlers, workflows that run when something happens, for each
  kind of thing: the game, zones, areas, object definitions and placements,
  NPCs, conversations and quests. "On create" runs each time something comes
  alive, for example when its zone loads, not once per game. It also runs when
  a placement appears partway through a visit because a flag changed, so the
  placement behaves the same as one that was there when the player arrived.
  The proposed term is *handler*, since *event* already means the
  orchestrator's notice of a change.
- **Candidate:** a zone loop that watches flags and other things affecting the
  zone, and can control ambient sounds as well as music. It is not based on
  turns and pauses when the game pauses; *open:* whether a second loop runs by
  turn.
- **Agreed (2026-11-03):** the zone loop is a kind of workflow, set in a
  zone's details, beside NPC behaviour; it sets zone and world values and
  plays sounds across the zone. [Increment
  23](increments/0023-workflow-kinds.md) builds it; music and ambient
  nodes, handlers and a loop by turn wait.
- **Agreed:** an ambient sound is heard from a number of cells, N, growing
  louder as the player comes closer, with Ultima V Redux's curve
  (berad-audio's `QuadraticDistanceGain`): full volume within one cell, then
  1 − (distance ÷ N)², silent at N. Distance is a straight line between cells,
  and walls are ignored. Only the loudest source of each cue plays, the
  nearest when two are equally loud; different cues still play together.
- **Candidate:** N comes from the cue, and an object definition, placement or
  NPC can override it and the volume in the game's data, so the audio formats
  stay unchanged.
- **Candidate:** each floor between the player and a sound adds 6 cells to the
  distance before the curve applies, as one project-wide setting tuned by ear.
- Sound on the map, such as a layer showing where ambient sounds are heard,
  is set aside for later.

## Preview, testing and validation

- **Agreed:** the editor plays a map: walking around, NPCs running their
  routines, interactions, and talking to NPCs (D15 covers preview behaviour).
- **Agreed (2026-10-30):** **Launch** plays the project as a game would, in
  a **Play tab** with nothing of the editor around it, beside the Map's
  Preview, which stays for quick checks. It starts at the **player start**,
  placed once per project, and plays the project as it was when launched;
  relaunching picks up edits. The screen shows a fixed number of cells set
  per game, filling the tab while keeping its shape (2026-10-31), with the
  player always centred. NPC cues, ambient sounds placed on the map and a
  zone's own sounds are heard. The player and each NPC show one sprite. See
  [increment 14](increments/0014-launch.md). Where the screen is drawn at
  a whole number of times its size, as a game's own window is when it
  opens, every pixel of the game is a block of one colour; at a size in
  between only the pixels' edges soften
  ([increment 84](increments/0084-hard-edges-at-a-whole-number-scale.md)).
- **Agreed (2026-11-21):** Launch's game travels by portals, as a game's own
  window does: the zone left stops, the one entered starts, and the values
  and the clock carry over. A Map's Preview stays in its zone: stepping onto
  a portal says where it leads and leaves the player there.
- **Agreed:** a global clock for testing routines; on a jump, NPCs adapt to the
  new time immediately rather than simulating the gap: each restarts its
  workflow from the start and walks to wherever its new branch sends it.
- **Agreed:** the clock is pinned to the window bar: its readout shows the
  preview's time on every tab, and its controls open in a panel under it.
  Before a preview it sets the time the next one starts at; during one it
  runs the preview's clock: an hour back or on, a jump to a time, stopping
  and starting it, and its rate. Its panel opens by itself when a preview
  starts.
- **Agreed (2026-11-11):** **starting a preview opens nothing.** The clock's
  hour steps, pause, rate and jump sit in the window bar beside its readout,
  and no panel opens over the inspector. Watch opens when asked and stays
  where it was put. Watch has a **Follow** switch, orange while on, that
  keeps the node being run in view; panning by hand turns it off, and the
  switch shows that. Watch keeps a **trail**: each node the watched NPC
  passed, what it did and why, with the time it read, the value it compared
  and what that value was, and what was in its way. A restart caused by a
  change to the clock is a line in the trail, with what was cleared. Step
  says why when it cannot run, and gives up after a bounded number of
  ticks. Values, Log and Path share one strip, a zone or a behaviour is
  shown by its name, and a split has one status bar. Play from here starts
  the game at a cell for one run, beside Preview from here. (Replaced: the
  clock's panel opening by itself. *Candidate:* setting a value by hand for
  one preview.)
- **Agreed (early compromise):** editing during preview restarts affected NPCs'
  behaviour rather than preserving their place in a changed workflow.
- **Agreed:** a workflow view can show the step each NPC is on and its inputs,
  ideally with the surrounding steps visible.
- **Agreed:** Step to next change goes straight to the watched NPC's next
  node, however long its node takes, and shows the way it went (each node
  passed, the choice taken, what was blocked) until the NPCs resume or step
  again.
- **Tentative:** loadable test scenarios set just enough state (conditions true
  or false) to test something without replaying the game. Later: prepared save
  states and jumping straight to a location.
- **Agreed:** built-in checks for common problems: broken references and
  unreferenced content. Unused content is not automatically an error.

## Games and debugging

- **Agreed:** games contain no editor functionality. Games may have debug tools
  that inspect and change state at run time, for the current session only, never
  the authored files; debug tools may be "a little unsafe" rather than heavily
  guarded. *Candidate:* a debug display as an in-game overlay or a separate
  application connected over a socket.
- **Agreed (2026-11-03):** a workflow's **Log** node writes a line of text
  and values, each value in its text form, to a log in the editor's Watch
  window, for its author. [Increment 24](increments/0024-built-ins-and-log.md)
  builds it.

## Runtime directions

What the engine provides to games, as far as decided:

- **Agreed:** avoid large amounts of specialised game logic in compiled engine
  code. Workflows are the designer-authored layer above the engine; the engine
  provides the building blocks. The balance between engine logic and scripting is
  deliberate, and no scripting language is chosen.
- **Agreed:** the player walks one cell at a time: a tap moves exactly one cell,
  holding keeps walking, and the player slides smoothly between cells, in eight
  directions, never squeezing diagonally between two cells that block (the
  engine's `play` package; see [increment 2](increments/0002-walk-the-map.md)).
  A step is taken the moment its key goes down and only drawn sliding, as
  Ultima V Redux does; a held key steps every 10 ticks, the slide taking 8
  ([increment 14](increments/0014-launch.md)).
- **Agreed (2026-12-13):** each game sets its **walking pace**, how fast its
  player and its NPCs walk, in its Settings; the engine does not fix one
  pace for every game. As built it is a whole number of cells a second from
  1 to 6, and a game that sets none walks at six, the timings above. The
  slide keeps four fifths of the step. See
  [increment 88](increments/0088-a-games-walking-pace.md).
- **Agreed (2026-11-28):** a key pressed while a step is under way cuts it
  short and takes its own step at once, the same key or another, as Ultima V
  Redux does, so quick taps are all taken and tapping can outrun holding. The
  step cut short is drawn carrying on from where the player is. The key
  pressed decides its step alone, whatever is still held; two keys held
  still walk diagonally once it ends, and two pressed within 4 ticks still
  make one diagonal step ([increment 67](increments/0067-quick-taps.md)).
  (Rejected: keeping the fixed step and remembering every tap, which plays
  them out at six a second, so the player walks on after the tapping stops.)
- **Agreed:** uniform pixel scaling is guaranteed (no stretching), and layout
  supports several popular aspect ratios rather than one fixed layout. Text uses
  TTF fonts.
- *Candidate (2026-11-06):* a project chooses its own fonts, as TTF files,
  for its game's text. Until then a game's text uses the editor's faces,
  which are free to use in a commercial game: IBM Plex Sans and Mono, under
  the SIL Open Font License. [Increment 33](increments/0033-constants.md)
  adds Plex Sans's italics for markup.
- **Agreed:** OS-specific features stay behind abstractions; broad portability is
  intended, with development on macOS.
- *Open:* the game save format. JSON (readable, possibly large) and SQLite
  (compact, possibly too rigid while iterating) are candidates.

## Editor inventory

**Agreed candidates** for what the editor covers: maps and tiles, the pixel
editor, object and NPC definitions, behaviour and conversation workflows,
schedules, quests, world state (flags, stats, skills, capabilities) and the rules
catalogue. Many overlap: definitions of objects, walls and floors are one editor; schedules
are part of workflows; quests and rules are views of world state. Audio editing
moves into the editor (see [Sound](#sound)).

**Views (current wireframes):** project browser, Map, Workflow (including
conversations), Pixel editor, World state, Conversation test, Clock and Problems,
each with an embedded inspector (D13).

## First useful authoring milestone

Build a map, place NPCs with basic logic and schedule loops, then walk around it
and interact:

- player movement and a basic command foundation (action first, then target);
- NPC schedules and custom behaviour workflows from the start, not only built-in
  behaviours;
- layered ground, furniture on top, and items on furniture that can be picked up;
- conversation workflows with standalone testing and test profiles;
- walking up to NPCs and talking to them in preview, with a simple provisional
  conversation interface.

## Open questions

- Which workflows should be visual, textual, or both.
- How much scripting beyond workflows, if any.
- Which kinds of changes should never need engine changes.
- What feedback makes conditions and interactions understandable.
- The smallest toolset that allows fully independent authoring.
