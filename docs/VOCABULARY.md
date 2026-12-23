# Vocabulary

One term per concept. Use these terms in code, documents and the editor's
interface, and do not introduce synonyms.

## Spatial terms, from the top down

| Term | Meaning |
| --- | --- |
| **Network** | The travel layer between zones: nodes on a map, where the space between them is not simulated. |
| **Zone** | The live unit. Floors and areas within a zone are simulated together, and the entities in it are alive. Leaving a zone is a departure. A whole city, including its interiors, can be one zone. |
| **Floor** | A zone's vertical level (its "z"). |
| **Area** | An authored, named region, defined only when something needs to refer to it ("wander in area X"). Areas can be indoors or outdoors, may overlap, and can sit inside other areas. A kind (for example building or room) may add detail. |
| **Anchor** | A single named point that other content refers to, such as a destination or a place to stand. |
| **Portal** | A cell that leads to an anchor, in another zone or its own. Stepping onto it takes the player there. It leads one way; the way back is another portal. |
| **Cell** | One grid position on a floor. Every map coordinate names a cell. |
| **Zone origin** | Cell 0,0, the fixed point every floor of a zone is positioned from. Columns count to the right and rows downwards; cells left of or above it have negative numbers. |
| **Floor bounds** | The rectangle of cells a floor covers, around the zone origin. Resizing a floor changes its bounds. |
| **Placement** | An object or NPC put on a map. One definition can have many placements. |

Retired synonyms: "meta map" and "major map area" (use zone), "site" and "space"
(use area), "instance" (use placement), "vertical slice" (use floor), "tile"
for a grid position (use cell).

## Boundaries

- **Zones** are the hard boundary: entities outside the current zone are not
  simulated. When an entity leaves the simulation, what happens to the objects it
  carries is decided by those objects' own properties. A portal takes the
  player from one zone to another: the zone left stops, and the one entered
  starts.
- **Floors** are hard boundaries for vertical position. Stairs connect floors
  within the same live zone; a connection (such as an elevator) can be flagged to
  teleport instead, which a portal to an anchor of its own zone does.
- **Areas** are not engine boundaries. They are regions that logic asks about
  ("is the player in area X?"), for example for trespassing or wandering.
- Lighting follows geometry (walls, openings), not areas.

## Storage

- **Anchors** live inside the floor document they mark, each with its own
  permanent ID. A reference to an anchor names the floor and the anchor.
- A placement's presence can depend on logic, so one NPC can have placements in
  several zones and appear in whichever applies; only one zone is simulated at a
  time.

## Art terms

| Term | Meaning |
| --- | --- |
| **Tile** | One cell-sized piece of art, drawn in the pixel editor; the game sets its size |
| **Sprite** | What a definition shows: one or more tiles. A static sprite has one frame; a sprite bigger than one cell has a grid of tiles in each frame |
| **Frame** | One picture of a tile, shown for its own length. Each of a sprite's tiles has frames of its own, in sequences; the first frame of its first sequence is the tile itself |
| **Turn** | Once through a sequence's frames, from the first to the last; its length is the sum of theirs |
| **Frames row** | The second row of the Pixel editor's strip: the frames of the tile in hand, of the sequence in hand, each on a card with how long it shows, with Play, + Frame, + Sequence and Remove, and under the cards how often each sequence comes next |
| **Frame before** | The tick in the Pixel editor's toolbar that shows the frame before the one in hand faintly over it; before a sequence's first frame it shows its last |
| **Cells keep time** | How the cells of a map that show a moving sprite turn its frames: Together, every cell at the same frame, or Each on its own, each cell from a point of its own, fixed by where the cell is |
| **Sequence** | Frames of a tile played in order, named by a letter. A tile starts with one, which shows again when it ends; with more, a number for each, from none to 9, says how often it comes next when one ends |
| **Comes next** | What a sequence's numbers say: how often each of the tile's sequences is the one that plays when it ends |
| **Alternative** | One of a sprite's interchangeable tiles, such as one of three grasses; each cell picks one by weight from its position |
| **Linked tile** | A tile shared by several places, so a change to it follows everywhere; reuse copies a tile unless it is pasted linked |
| **Base row** | The row of a sprite where it touches the ground; what stands on the map is drawn in order of base row, lower on screen in front |
| **Overlay** | A sprite drawn over a definition's own, shown when a state or flag is set, such as moss |
| **Palette** | A document of named colours in ramps that art is painted with: Default, built in and read only, and a game's own palettes, such as "gloomy" |
| **Default** | The engine's built-in palette of 256 colours, the same in every game; its colours are copied, never changed |
| **Ramp** | A palette's named list of colours for one use, numbered dark to light, such as `default / grass 2` |
| **Label** | A colour's optional short name, at most 15 characters, unique within its palette |
| **Gradient** | A tool that fills a ramp from a left colour, a right colour and a number of steps |
| **Loose colour** | A pixel's colour that names no palette, left when a palette is removed from a tile; flagged until repainted |
| **Shadow record** | A palette's note of a colour's old place after the colour moves to another ramp, so tiles painted with it still find it |
| **Opacity** | How see-through a palette colour is, such as glass at 40%; one colour is fully clear |
| **Template** | Rules about where a sprite may be painted, and guides to draw to, shown while drawing and never part of the art; a sprite is drawn to at most one |
| **Rule** | A template's mark for the pixels within a width of a tile's border, sides, top or bottom: discouraged or not allowed; where rules overlap, the strictest wins |
| **Not allowed** | Pixels a template keeps clear: the tools never paint them (formerly "kept clear") |
| **Discouraged** | Pixels a template warns about: they can be painted, and are shown and counted |
| **Guide** | A named line of a template, across or down, at a distance from a tile's edge or middle, to draw to |
| **Drawing layer** | One layer of a tile while it is painted, such as shading; the game receives the layers flattened into one tile |

Retired synonyms: "cel" and "raw tile" (use tile). The engine's `tiles` package
was named before these terms; it holds definitions and stand-ins, not art.

## Workflow terms

| Term | Meaning |
| --- | --- |
| **Workflow** | Behaviour authored as typed nodes and the connections between them, starting at its start node |
| **Node** | One step of a workflow; its kind declares its parameters and outputs |
| **Kind of workflow** | What a workflow is for, chosen when it is made: an NPC behaviour or a zone loop. It decides the nodes the workflow offers and how the engine runs it; code calls it the workflow's purpose, as a node's kind is already its own |
| **Runs in** | The zone a workflow runs in, or any zone; its places, the NPCs that follow it and the zones that loop it are checked against it |
| **Zone loop** | A zone's own workflow, set in its details, running while the zone is alive to set its values and play its sounds; it has no body to move |
| **Output** | One way out of a node, connected to the node it leads to; an output with nothing connected ends the branch |
| **Entry** | One link coming into a node, shown as its own dot on the node's left edge; any number of links can come in. ("Input" is kept for the values passed into a reusable workflow.) |
| **Time-bound container** | A group of nodes that repeats while its time lasts, then leaves by its exit |
| **Constant** | Words or a whole number its designer sets and the game never changes, declared in the world, a template, or an NPC's or zone's own; each NPC or zone a template is on can hold a value of its own. Where constants and values mix, paths read `const.` and `var.`, a constant's drawn amber and a value's slate |
| **Markup** | Tags in a message's text that the game draws: `[b]` bold, `[i]` italic and `[color=gold]` a colour, each closed by its end tag, as `[/b]`; `[[` writes a `[` |
| **Selection** | The nodes and containers selected on a workflow's canvas: one, whose inspector shows, or several, chosen with Cmd+click or a box dragged on empty canvas, which move, nudge, colour, delete, duplicate, copy and arrange together; lines are never part of it |
| **Writing sheet** | The large sheet over a window that long text is written in: a constant's text, or a message's line from Write…, with bold, italic and colour buttons and a preview as the game shows it |

## Sound terms

| Term | Meaning |
| --- | --- |
| **Audio library** | A project's sounds, its cues and recordings, kept in berad-audio's own formats in the project's `audio` folder |
| **Cue** | A sound something asks for by its ID, such as `door/open`; it plays one recording, or cycles through several |
| **Recording** | One sound file of the audio library, which cues play; an intentional silent slot has none |
| **Category** | Whether a cue is music, SFX or ambient |
| **Audio** | The view where sounds are added and cues edited |
| **Attribution** | Who made a recording, where it came from and what kind of source that was, its licence and its processing steps, as its author recorded them |
| **Processing step** | One thing done to a recording before it came into the project, such as trimming it, with the tool used and who did it |
| **Cleared** | A recording its author has marked as allowed in a commercial game; until then it is not cleared |
| **Region** | The part of a recording that plays, from its start to its end; all of it when none is set |
| **Waveform** | A picture of how loud a recording is from moment to moment |
| **Gain** | How loud a cue, or a layer of the soundscape, plays, as a percentage; a mixing choice |
| **Level** | How much louder or quieter a recording plays than as recorded, in dB, so recordings sound equally loud; every cue that plays it gets it. It is measured to reach its target, set by hand, or not set |
| **Target** | The loudness a measured recording's level aims at; its family's unless its author sets one |
| **Acoustic family** | A group of recordings that sound alike, which sets the target measuring aims at |
| **Profile** | What kind of moment a cue plays for, such as a door starting to open, which a search finds it by |
| **Distance** | How many cells away an ambient cue is heard, louder closer; 0 is everywhere, as a background |
| **Ambient sound** | An ambient cue placed on a cell of a floor, heard within its distance |
| **Zone sounds** | The cues a zone plays the whole time the player is in it, such as music or a bed |
| **Soundscape** | Up to four cues Audio plays together, two ambient, one music and one SFX, to hear how they sit together; never saved |
| **Layer** (of the soundscape) | One cue of the soundscape, with its own gain, mute and solo. Not a layer of a floor |
| **Monitor level** | How loud Audio plays a category while its author listens, standing in for a player's volume settings; never saved |

## Editor terms

| Term | Meaning |
| --- | --- |
| **Orchestrator** | The editor's core, the only writer of project data; it runs in the editor's process, beside the editor window |
| **Editor window** | The editor's one operating-system window: the window bar over the tab in front |
| **Window bar** | The top of the editor window: a tab for each kind of view open, a second row for the documents of the kind in front when there are several, and the pinned clock |
| **Tab** | One place on the window bar, showing one pane, or two side by side (a split) |
| **Pane** | One view running in a tab, such as a Map or Watch, with its own connection to the orchestrator and its own status bar; the code and the protocol call its ID a window ID |
| **View** | What a pane shows: the project browser, Map, Text, Workflow, Watch, Audio, Pixel editor, Palette Editor or Template editor |
| **Split** | A tab showing two panes side by side, such as a Map with Watch beside it |
| **Pinned clock** | The preview's clock: its readout at the right end of the window bar on every tab, and its controls in a panel under it; before a preview it sets the time the next one starts at |
| **Command** / **Event** | A request to change project data / the notice that it changed |
| **Edit** | One kind of change, implemented by a plug-in, that knows how to undo itself |
| **Project data** / **Session state** | Saved, undoable content / live, unsaved, never-undone state |
| **Project index** | The orchestrator's list of every document; creating, renaming and deleting documents are edits on it |
| **Stand-in** | A typed placeholder (ground, wall, door, stairs, pickup), drawn in a flat colour until it has a sprite; the built-in ones became each project's first definitions |
| **Definition** | A ground, wall, door, stairs or pickup a project's author makes: a document with a name, what it does, a flat colour and the sprite that shows it; a cell of a floor names one |
| **In hand** | What the next click will use. In the Map: a layer and its paint, or one of the tools Select, Erase and Resize floor. The status bar and the Map's inspector say it |
| **Layer in hand** | The layer a drag in the Map paints on and Erase rubs out. While it is the brush its row is filled; while a tool is in hand it is washed, since painting comes back to it. [ and ] step it down and up the list. It is the layer the Map draws at full strength while the other layers are subdued or hidden |
| **Other layers** (the Map's switch) | How the Map draws the layers that are not in hand: Full, as a game shows them; Subdued, pale; or Hidden, not at all. It is at the head of the Map's list of layers and H steps it. It changes what the Map draws and never what a cell holds, a Preview or a game |
| **Subdued** (layer) | Drawn pale on the Map, at about a third of its strength, so the layer in hand stands out over it. A subdued layer is still selected from and taken from; a hidden one is not |
| **Eye** (of a layer) | The mark at the left of a layer's row in the Map. Shut, it hides that one layer on the Map whatever the switch for the other layers says, the layer in hand too, which is then not painted on until it is opened |
| **Paint** (of a layer) | What a layer in hand puts on a cell: a definition, or on Things the anchor or an NPC. Each layer keeps the paint it last had, shown at the end of its row |
| **Kind** (of definition) | Which of the five a definition is: ground, wall, door, stairs or pickup. It is fixed when the definition is made and decides which settings it has |
| **Wall family** | A kind of wall (for example "old brick"); a family supplies one sprite, its variant, per neighbour arrangement |
| **Piece** (of a wall) | What a wall's cell shows for one way of joining its four neighbours; there are sixteen. Its author draws four (Alone, Straight across, Straight down, Cross) and the rest are put together from their quarters, unless drawn by hand |
| **Shadow** (of a piece) | The pale shape the Pixel editor shows behind a piece, about where its wall or its ground goes: a middle half the tile across with an arm to each side the piece joins, and for a ground's Middle the whole tile. A pixel painted outside it is past the shadow, and is marked, not refused. It is a guide and never part of the art; not a shadow record, which is a palette's |
| **Piece** (of a ground) | One of the five drawings a ground with an edge is shown by: Alone, Straight across, Straight down and Cross, named by which of its sides have more of the same ground, and Middle, with more of it all round. A cell shows each of its quarters from one of the five; none is put together for its author or drawn by hand. Middle not yet drawn shows the middle of Cross |
| **Edge** (of a ground) | Where a ground drawn as pieces ends on its layer: the clear part of its pieces, through which whatever is painted on the layers below shows, and nothing where nothing is. Nothing is worked out under it. The floor's edge counts as more of the same ground, so there is no edge against it. Beside a wall there is an edge where another ground shows behind the wall, and none where the same ground does |
| **More of the same** (ground) | What a neighbour is to a quarter of a cell of a ground drawn as pieces when it shows the same ground on the same layer where it touches that quarter, or is off the floor: the quarter joins it, at a side or a corner. A neighbour with a wall on it shows the ground behind the wall, which may differ from one of its quarters to the next |
| **Facing** | One of the four ways a character looks: south, down the screen and towards whoever plays; west; north; and east. A character faces the way it last stepped, and starts facing south. A figure holds a sprite for each; a character one sprite shows looks the same every way |
| **Figure** | What ties a character's sprites together: a thing of the project with a slot for each action and each facing, so that the player or an NPC shown by a figure shows the sprite for what it is doing and the way it faces. It opens in a tab of its own, and several characters can share one. It took the place of the Facings arrangement, a sprite of four tiles, before that was merged |
| **Slot** | One action and one facing of a figure, such as Walk · Facing east: it holds a sprite or is empty. An empty west or east slot shows its opposite turned over left to right; where that does not serve, an empty Walk slot shows what Stand shows for the same facing, and an empty Stand slot shows Stand · Facing south. A slot whose sprite has nothing painted on it yet counts as empty. The word was drawn for its author and is not yet settled |
| **Action** | What a character is doing, for a figure: **Stand**, or **Walk** while it takes a step. The two words were drawn for its author and are not yet settled |
| **Slot in hand** | The slot of a figure its tab's inspector shows and sets: the one outlined on the board |
| **Tile in hand** | The one of a sprite's tiles the Pixel editor's canvas shows and paints on: the card ringed in its strip. While nothing is selected on it, Cut, Copy, Paste and the two flips act on it as a whole |
| **Selected** (in the Pixel editor) | The painted pixels Select has taken, outlined in blue: a whole thing, every painted pixel that touches the one clicked, or what is painted in a box dragged round it. They move as one, and Cut, Copy, Paste and the two flips act on them |
| **Layer** (of a floor) | One of the levels every floor of a project has, listed top first: Things, Walls and doors, and the ground layers. A cell holds at most one ground on each ground layer, one wall, door or stairs on Walls and doors, and one pickup on Things, the layer the NPCs and anchors placed on a floor belong to as well; the Map counts all three for Things, and Layers in the Project window its pickups alone. A project has one list of them, a record called Layers, and a floor keeps its cells by a layer's permanent ID, so a layer can be renamed or moved without touching a floor. They are named and ordered in Layers, a place in the Project window. Not a layer of the soundscape, nor a drawing layer of a tile |
| **Layers** (the place) | The place in the Project window, beside Settings, where a project's layers are set: listed top first with what each holds and how much is on it across every floor. A layer selected there is named, moved among the grounds or deleted, and + Ground layer adds one. A change there is on every floor. Edit layers… in the Map opens it |
| **Ground layer** | A layer that holds grounds. A project starts with two, Ground 1 and above it Ground 2, and a cell's grounds are drawn lowest first, so water on Ground 2 lies over grass on Ground 1. More are added in Layers, where a ground layer is moved among the grounds and deleted once nothing is on it. The first, Ground 1 until it is renamed, is never deleted |
| **The ground that counts** | The highest ground a cell holds: the one walked on, or not, and the one a workflow's wait for a ground and the small pictures of a floor go by |
| **Things** (the layer) | The top layer: a cell's pickup, and the NPCs and anchors placed on a floor |
| **Walls and doors** (the layer) | The layer of what stands on a cell: a wall, a door or stairs, at most one |
| **Cells selected** | In the Map, the cells a click or a box with Select took: one cell with nothing on it to select, or every cell of a box dragged from one. The inspector then shows a card for each layer. They are never selected together with a thing or with walls, and they stay selected while tools and layers are taken in hand. Not the Selection of a workflow's canvas |
| **Card** (of a layer) | The inspector's box for one layer while cells are selected: the layer's name, what the layer holds in the cells, as "Water in 12" or "nothing", and the buttons that act on it there. There is one for each of the project's layers, top first. Not a zone's card in the Project window, nor a piece's in the Pixel editor |
| **Fill…** / **Clear** / **Move to…** | The buttons of a card that change its layer in the cells selected, each at once and as one step of undo. Fill… paints the layer there with one of its paints; Clear rubs it out; Move to…, on a ground layer, lifts what it holds there onto another ground layer, and is refused where that layer already holds something in a cell to be moved |
| **Select those** / **Narrowed** | Select those, on a card, keeps of the cells selected the ones its layer holds something in: one kind, chosen from a menu where the layer holds several. The cells are then narrowed, and stay the same cells whatever is done to them after |
| **Select walls** | The button on the card of Walls and doors: it selects the walls among the cells selected, in the cells' place, so that a family clicked on the left changes them. Doors and stairs are left out |
| **Pattern** | A sprite's tiles laid in a grid that repeats across a map, counted from the zone origin |
| **Arrangement** | How a cell chooses among a sprite's tiles: one tile, a pattern, one picked at random, a wall's pieces or a ground's. It is chosen when the sprite is made and then stays. Also the number that fixes every random pick, which Shuffle changes |
| **Make it…** | The button on the Pixel editor's strip for a sprite of one tile, the one way an arrangement changes: it makes the sprite a pattern, tiles picked at random, a wall's pieces or a ground's, once, its tile the first of them |
| **Quarter** | One of the four parts of a cell, cut across and down at half a tile; behind a wall or a door each shows the ground of a cell beside it |
| **Draft** | A text field's unsaved text; Save, Cmd+S, or Enter in a one-line field saves it as an ordinary edit |
| **Save bar** | The strip at the foot of an inspector, or of Text, that says how many changes are unsaved and holds Revert and Save |
| **Section** | A group of one document type in the project browser, such as Zones or NPCs, with a count and a [+] |
| **On top** | The editor window kept above every other application's windows, set with the toggle at the right of a pane's status bar |
| **Keys sheet** | The list of a view's keys, opened with its Keys button or ? |
| **Folder** | A folder in a section of the project browser, holding documents of that type and other folders; a real folder on disk |
| **Tag** | A word an author gives a document to find it by, such as "town"; tags group documents across types and mean nothing to a game |
| **Search** | The project browser's box that shows only the documents whose name, folder or tag holds what is typed; "#town" looks at tags only |
| **Pick** | Choosing something in a Map for another pane, through the orchestrator |
| **Preview** | Playing a zone inside the editor, run by the Map that started it (D15); it never changes the project |
| **Launch** | Playing the project as a game would, in a Play tab, from the player start and as the project was when launched |
| **Play tab** | The tab Launch opens: the game's screen with nothing of the editor around it |
| **Player start** | The one cell, on one floor of one zone, where Launch puts the player |
| **Walking pace** | How fast a game's player and NPCs walk, in cells a second, set in the Settings inspector; a game that sets none walks at six |
| **Game runtime** | The engine package that runs a project's zone as a game: the player, NPCs, what is drawn and what is heard; the Play tab and a game's own program both use it |
| **Run** | One play of a zone from its start; a preview is a run, and each has its own ID |

## Working terms

| Term | Meaning |
| --- | --- |
| **Increment** | One planned piece of work on the engine and editor, with its own record in `docs/increments/`: what it proves, its decisions, its steps and their results |
| **Increment status** | Planned until an increment's steps are built; Built once they are and the checks pass; Judged once its author has tried it and accepted it |
