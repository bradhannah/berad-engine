// Package protocol defines the messages exchanged between the orchestrator and
// the editor window's panes, and how they travel over a connection.
//
// Every message is a Kind, an optional request number for correlating replies,
// and a payload. Payload types are defined once here as Go types; the encoding
// sits behind the Codec interface so it can change without touching them.
package protocol

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/bradhannah/berad-engine/engine/clock"
	"github.com/bradhannah/berad-engine/engine/game"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// Version is the protocol version exchanged in the handshake.
const Version = 17

// ErrPayload reports a payload that does not match its message kind.
var ErrPayload = errors.New("invalid message payload")

// Kind names a message type.
type Kind string

// Message kinds.
const (
	KindHello     Kind = "hello"
	KindWelcome   Kind = "welcome"
	KindSubscribe Kind = "subscribe"
	KindSnapshot  Kind = "snapshot"
	KindCommand   Kind = "command"
	KindUndo      Kind = "undo"
	KindRedo      Kind = "redo"
	KindResult    Kind = "result"
	KindEvent     Kind = "event"
	KindSession   Kind = "session"
	KindOpen      Kind = "open"
	KindShutdown  Kind = "shutdown"
	// KindQuery asks the orchestrator a question about the whole project;
	// KindAnswer replies.
	KindQuery  Kind = "query"
	KindAnswer Kind = "answer"
	// KindAttention asks a window to draw attention to itself, for example
	// when something already open in it is opened again.
	KindAttention Kind = "attention"
	// KindHost asks the editor window to show a pane (increment 13).
	KindHost Kind = "host"
	// The four pick-on-map messages (D13).
	KindPickAsk    Kind = "pick-ask"
	KindPickStart  Kind = "pick-start"
	KindPickAnswer Kind = "pick-answer"
	KindPickCancel Kind = "pick-cancel"
	// The preview messages (D7, D15): a Map window starts a preview, streams
	// its live state through the orchestrator, and stops it; other windows
	// of the zone control its NPCs.
	KindPreviewStart   Kind = "preview-start"
	KindPreviewState   Kind = "preview-state"
	KindPreviewStop    Kind = "preview-stop"
	KindPreviewControl Kind = "preview-control"
	// Quitting: a window reports its unsaved changes as they change, asks
	// what quitting would close, and asks the orchestrator to quit, which
	// closes every window.
	KindUnsaved Kind = "unsaved"
	KindQuitAsk Kind = "quit-ask"
	KindQuit    Kind = "quit"
	// KindCrashed tells the orchestrator a pane failed and is closing, so it
	// saves a crash report (increment 13).
	KindCrashed Kind = "crashed"
	// KindNoticeChoice answers a notice with one of its buttons, or the
	// question a project that cannot open as it is asks (increment 57).
	KindNoticeChoice Kind = "notice-choice"
	// The audio messages (D8): a window asks for the project's audio
	// library, the cues it can play, and for a recording's bytes, a part at
	// a time. The orchestrator replies to each with the same kind, filled in.
	KindAudioLibrary Kind = "audio-library"
	KindRecording    Kind = "recording"
	// KindAudioEdit asks the orchestrator to change the audio library, and is
	// answered with a Result. KindAudioChanged tells every window that the
	// library changed, so windows that show it ask for it again.
	KindAudioEdit    Kind = "audio-edit"
	KindAudioChanged Kind = "audio-changed"
	// KindAudioAnalysis asks for a recording's waveform and suggestions,
	// KindAudioCheck for every recording to be decoded, and KindAudioLoudness
	// for how loud every recording measures; the orchestrator replies to each
	// with the same kind, filled in.
	KindAudioAnalysis Kind = "audio-analysis"
	KindAudioCheck    Kind = "audio-check"
	KindAudioLoudness Kind = "audio-loudness"
)

// Message is one framed protocol message.
type Message struct {
	Kind    Kind            `json:"kind"`
	Request uint64          `json:"request,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// Hello opens a window's connection. The orchestrator refuses a different
// protocol version or build.
type Hello struct {
	Protocol int      `json:"protocol"`
	Window   ids.ULID `json:"window"`
	View     string   `json:"view"`
	Target   ids.ULID `json:"target"`
	// UndoGroup names the undo list this window shares. Views of the same map
	// share one; other windows use their own.
	UndoGroup string `json:"undoGroup"`
	// Hosts says this is the editor window's own connection: the
	// orchestrator asks it to show every window it opens as a pane.
	Hosts bool `json:"hosts,omitempty"`
}

// Welcome accepts a Hello.
type Welcome struct {
	Window ids.ULID `json:"window"`
}

// Subscribe asks for a document's snapshot and its future change events.
type Subscribe struct {
	Document ids.ULID `json:"document"`
}

// Snapshot is a document's full current state.
type Snapshot struct {
	Document ids.ULID        `json:"document"`
	Format   string          `json:"format"`
	Name     string          `json:"name"`
	Revision uint64          `json:"revision"`
	Data     json.RawMessage `json:"data"`
	// Layout is the document's layout, for documents that keep one (D17).
	Layout json.RawMessage `json:"layout,omitempty"`
	// Said, on a snapshot no window asked for, says why the document was
	// sent again, as when its file changed outside the editor and was taken
	// in (increment 57).
	Said string `json:"said,omitempty"`
}

// Command asks the orchestrator to apply one edit to one document.
type Command struct {
	Document ids.ULID `json:"document"`
	Edit     string   `json:"edit"`
	// Gesture groups consecutive commands (for example one paint stroke) into
	// one undo step. Empty means the command is its own step.
	Gesture string          `json:"gesture,omitempty"`
	Args    json.RawMessage `json:"args"`
	// Says is the change in the view's own words, as "Painted 6 cells of
	// Road on Ground floor": the orchestrator says it in place of its own
	// sentence, and one said by a later command of the same gesture
	// replaces the step's (increment 51).
	Says string `json:"says,omitempty"`
}

// The reasons an Undo or Redo gives when there is no step to take back or
// put back. Windows say them as plain messages, not refusals (increment 39).
const (
	NothingToUndo = "nothing to undo"
	NothingToRedo = "nothing to redo"
)

// Result answers a Command, Undo, Redo, Subscribe, Open, PickStart or
// PreviewStart request.
type Result struct {
	OK       bool   `json:"ok"`
	Reason   string `json:"reason,omitempty"`
	Revision uint64 `json:"revision,omitempty"`
	// Created is the ID the orchestrator assigned to something the command
	// created, such as a document or an anchor. Item names something it
	// created that has no ID of its own, such as a cue.
	Created ids.ULID `json:"created,omitzero"`
	Item    string   `json:"item,omitempty"`
	// Said is the sentence the change an Undo or Redo took back or put back
	// was said with, such as "Painted Ground floor" (increment 39).
	Said string `json:"said,omitempty"`
	// Touched is what the change said with Said touched, so a line in
	// History can select what it names (increment 45).
	Touched Touch `json:"touched,omitzero"`
}

// Touch is a change's document and the parts of it the change touched, in
// the document's own words, as "node:<ID>" in a workflow. A Touch keeps the
// first TouchedLength parts: enough to find something to select.
type Touch struct {
	Document ids.ULID `json:"document,omitzero"`
	Items    []string `json:"items,omitempty"`
}

// TouchedLength is the most parts of a document a Touch keeps.
const TouchedLength = 16

// Touching is what a change to a document touched, keeping the first
// TouchedLength parts.
func Touching(document ids.ULID, items []string) Touch {
	return Touch{Document: document, Items: slices.Clone(items[:min(len(items), TouchedLength)])}
}

// Untouched is the Touch of a result that changed nothing.
func Untouched() Touch { return Touch{Document: ids.ULID{}, Items: nil} }

// Event reports an applied edit. Windows apply the same edit with the same
// arguments to their copy of the document.
type Event struct {
	Document ids.ULID        `json:"document"`
	Revision uint64          `json:"revision"`
	Edit     string          `json:"edit"`
	Args     json.RawMessage `json:"args"`
	Origin   ids.ULID        `json:"origin"`
	// Request is the originating window's request number, so it can measure
	// command-to-event time. Zero for undo and redo replays.
	Request uint64 `json:"request,omitempty"`
}

// Session carries shared, unsaved, never-undone session state.
type Session struct {
	Topic string          `json:"topic"`
	Value json.RawMessage `json:"value"`
}

// TopicNotice is the session topic for user-facing notices.
const TopicNotice = "notice"

// TopicClockStart is the session topic for the time the next preview starts
// at, a ClockStart. The Clock window sets it; until then a preview starts at
// DefaultClockStart.
const TopicClockStart = "clock-start"

// TopicPlaying is the session topic for whether Launch's game is running in
// the Play tab, a Playing. The Play tab sets it, and a Map offers to move the
// game's player while it is set (increment 63).
const TopicPlaying = "playing"

// Playing says whether Launch's game is running in the Play tab.
type Playing struct {
	Running bool `json:"running"`
}

// DefaultClockStart is the time of day, in seconds, a preview starts at until
// the Clock window sets another: 08:00.
const DefaultClockStart = game.DefaultStartSeconds

// ClockStart is the time of day, in seconds, the next preview starts at.
type ClockStart struct {
	Seconds float64 `json:"seconds"`
}

// TopicHomeOpened is the session topic of the documents opened lately, a
// HomeOpened, newest first. The orchestrator keeps it, for this person
// alone, in the project's own state; windows only read it.
const TopicHomeOpened = "home-opened"

// TopicHomeKept is the session topic of what the author keeps in the Project
// window, a HomeKept: the pinned documents and how each folder is shown. The
// Project window sets it, and the orchestrator keeps it beside what was
// opened.
const TopicHomeKept = "home-kept"

// HomeOpen is a document opened in a tab, and when.
type HomeOpen struct {
	Document ids.ULID  `json:"document"`
	At       time.Time `json:"at"`
}

// HomeOpened lists the documents opened lately, newest first, each once.
type HomeOpened struct {
	Opened []HomeOpen `json:"opened"`
}

// FolderChoice is how a folder is shown: the view chosen for it, the column
// its rows are sorted by, and its pictures' size; empty fields keep the
// defaults.
type FolderChoice struct {
	View       string `json:"view,omitempty"`
	Sort       string `json:"sort,omitempty"`
	Descending bool   `json:"descending,omitempty"`
	// Size is Pictures' size: 1 small, 2 medium, 3 large; 0 keeps the
	// default, medium.
	Size int `json:"size,omitempty"`
}

// HomeKept is what the author keeps: the pinned documents, in order, and
// each folder's choice, by the folder's key.
type HomeKept struct {
	Pins    []ids.ULID              `json:"pins"`
	Folders map[string]FolderChoice `json:"folders"`
}

// TopicLayout is the session topic of how this person arranges the editor
// window, a Layout (increment 53). The window sets it, and the orchestrator
// keeps it, for this person alone, in the project's own state.
const TopicLayout = "layout"

// Layout is how the editor window is arranged on each size of screen, by the
// screen's size, as "1512x982".
type Layout struct {
	Screens map[string]Arrangement `json:"screens"`
}

// Arrangement is the window's arrangement on one size of screen: each kind
// of view's panels, by the view's name; and the window's frame, its tabs,
// what sits beside what, and the tab in front, by its place in Tabs, to
// reopen as it was left (increment 55); and the scale of text and controls,
// 1 for 100% and 0 for none chosen (increment 56).
type Arrangement struct {
	Kinds     map[string]KindLayout `json:"kinds"`
	Frame     WindowFrame           `json:"frame,omitzero"`
	Tabs      []TabLayout           `json:"tabs,omitempty"`
	Active    int                   `json:"active,omitempty"`
	TextScale float64               `json:"textScale,omitempty"`
}

// WindowFrame is where the editor window is on the screen, and its size.
type WindowFrame struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// TabLayout is one tab: its panes, side by side, and the share of the tab
// the first takes when there are two.
type TabLayout struct {
	Panes []PaneLayout `json:"panes"`
	Split float64      `json:"split,omitempty"`
}

// PaneLayout is one pane: its kind of view and what it shows.
type PaneLayout struct {
	View   string   `json:"view"`
	Target ids.ULID `json:"target,omitzero"`
}

// TopicPixelColours is the session topic of the colour this person last
// painted with in each sprite, a PixelColours (increment 60). The Pixel
// editor sets it, and the orchestrator keeps it beside the arrangement.
const TopicPixelColours = "pixel-colours"

// PixelColours is the colour last painted with in each sprite, by the
// sprite's ID.
type PixelColours struct {
	Sprites map[string]json.RawMessage `json:"sprites"`
}

// KindLayout is one kind of view's panels: the inspector's and the left
// panel's widths, 0 for the starting width, and whether each is folded.
type KindLayout struct {
	Inspector       int  `json:"inspector,omitempty"`
	Left            int  `json:"left,omitempty"`
	InspectorFolded bool `json:"inspectorFolded,omitempty"`
	LeftFolded      bool `json:"leftFolded,omitempty"`
}

// NoticeWindowCrashed is the notice kind for a window that closed unexpectedly.
const NoticeWindowCrashed = "window-crashed"

// NoticeSaveFailed is the notice kind for changes that could not be saved to
// the project's files, and NoticeSaved the kind for a save that then
// succeeded, which ends it.
const (
	NoticeSaveFailed = "save-failed"
	NoticeSaved      = "saved"
)

// NoticeFilesLeftOut is the notice kind for files left out of the project
// when it opened, because they could not be read as documents.
const NoticeFilesLeftOut = "files-left-out"

// NoticeChangedOnDisk is the notice kind for a document whose file changed
// outside the editor while it had changes of its own, NoticeUnknownFields
// for files holding what the editor does not know, and NoticeStandIn for a
// document every project holds that stands in for a file that cannot be
// read (increment 57).
const (
	NoticeChangedOnDisk = "changed-on-disk"
	NoticeUnknownFields = "unknown-fields"
	NoticeStandIn       = "stand-in"
)

// NoticeTabClosed is the notice kind for a tab closed because its document
// was deleted (increment 58).
const NoticeTabClosed = "tab-closed"

// Notice is a user-facing message, published on TopicNotice. Key tells
// notices apart, for a choice to name; Actions are its buttons; More is how
// many other notices last beside it, newest first (increment 57).
type Notice struct {
	Kind    string         `json:"kind"`
	Text    string         `json:"text"`
	Window  ids.ULID       `json:"window"`
	Report  string         `json:"report,omitempty"`
	Key     string         `json:"key,omitempty"`
	Actions []NoticeAction `json:"actions,omitempty"`
	More    int            `json:"more,omitempty"`
}

// NoticeAction is a button on a notice.
type NoticeAction struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// NoticeChoice is the button pressed on the notice with Key.
type NoticeChoice struct {
	Key    string `json:"key"`
	Action string `json:"action"`
}

// TopicOpening is the session topic of a project that cannot open as it
// is, an Opening, kept until its author answers (increment 57).
const TopicOpening = "opening"

// OpeningKey is the key a NoticeChoice answering an Opening carries, with
// OpenAnyway to open without what could not be read.
const (
	OpeningKey = "opening"
	OpenAnyway = "open"
)

// Opening is what keeps a project from opening as it is: the files that
// cannot be read, each with why, and the journal when it does not fit the
// files.
type Opening struct {
	Project string       `json:"project"`
	Files   []UnreadFile `json:"files,omitempty"`
	Journal string       `json:"journal,omitempty"`
}

// UnreadFile is a file left out of the project, and why.
type UnreadFile struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

// Open asks the orchestrator to open a window. Opening a view and target that
// is already open draws attention to that window instead, unless NewView asks
// for another view of it. Item, when set, is something in the window to show,
// such as a cue in the Audio window; the window is sent an Attention naming it.
type Open struct {
	View    string   `json:"view"`
	Target  ids.ULID `json:"target"`
	NewView bool     `json:"newView,omitempty"`
	Item    string   `json:"item,omitempty"`
}

// Attention asks a window to draw attention to itself and, when Item is set,
// to show that item.
type Attention struct {
	Item string `json:"item,omitempty"`
}

// Host asks the editor window to show a window as a pane. The pane connects
// with Window as its ID, so it is the window the orchestrator opened.
type Host struct {
	View   string   `json:"view"`
	Target ids.ULID `json:"target"`
	Window ids.ULID `json:"window"`
}

// QuestionWhereUsed asks which documents refer to a document, or to one item
// inside it.
const QuestionWhereUsed = "where-used"

// QuestionRunners asks which NPCs and zones run a workflow: the NPCs whose
// behaviour it is, labelled RunsAsBehaviour, the zones whose loop it is,
// labelled RunsAsLoop, and those whose behaviour or loop calls it through
// any number of Calls, labelled RunsByCall. The answer's uses are the NPCs
// and zones.
const QuestionRunners = "runners"

// QuestionOpenUnsaved asks which windows show a document and hold unsaved
// changes to it, other than the window asking, each as a Use: its name, its
// view as Format and how many changes as Label (increment 58).
const QuestionOpenUnsaved = "open-unsaved"

// Labels of the NPCs and zones that run a workflow.
const (
	RunsAsBehaviour = "behaviour"
	RunsAsLoop      = "zone loop"
	RunsByCall      = "calls it"
)

// Query asks a question that needs the whole project.
type Query struct {
	Question string   `json:"question"`
	Document ids.ULID `json:"document"`
	Item     string   `json:"item,omitempty"`
}

// Use is one place that refers to the thing asked about, and the item in
// it referred to.
type Use struct {
	Document ids.ULID `json:"document"`
	Name     string   `json:"name"`
	Format   string   `json:"format"`
	Label    string   `json:"label"`
	Item     string   `json:"item,omitempty"`
}

// Answer replies to a Query.
type Answer struct {
	Uses []Use `json:"uses"`
}

// PickAnchor is what a pick of an anchor asks for.
const PickAnchor = "anchor"

// PickMap describes an open Map window a pick could use.
type PickMap struct {
	Window ids.ULID `json:"window"`
	Zone   ids.ULID `json:"zone"`
	// Shows is true when the map holds something that can be picked.
	Shows bool `json:"shows"`
}

// PickAsk asks which open maps a pick could use. The orchestrator replies
// with the same kind, Maps filled in.
type PickAsk struct {
	What string    `json:"what"`
	Maps []PickMap `json:"maps,omitempty"`
}

// PickStart starts a pick. The requesting window names an open Map window, or
// a zone for the orchestrator to open one on, and what the pick would
// replace. The orchestrator forwards it to the Map window with From set.
type PickStart struct {
	Pick   string   `json:"pick"`
	What   string   `json:"what"`
	Label  string   `json:"label"`
	Window ids.ULID `json:"window,omitzero"`
	Zone   ids.ULID `json:"zone,omitzero"`
	From   ids.ULID `json:"from,omitzero"`
	Now    PickNow  `json:"now,omitzero"`
}

// PickNow is what a pick would replace, so the Map window can mark it: the
// floor and item, and its name; zero when nothing is there yet.
type PickNow struct {
	Floor ids.ULID `json:"floor,omitzero"`
	Item  string   `json:"item,omitempty"`
	Name  string   `json:"name,omitempty"`
}

// PickAnswer reports what was picked, and its name; the requesting window
// then makes an ordinary edit.
type PickAnswer struct {
	Pick  string   `json:"pick"`
	Floor ids.ULID `json:"floor"`
	Item  string   `json:"item"`
	Name  string   `json:"name,omitempty"`
}

// PickCancel ends a pick without an answer, from either side.
type PickCancel struct {
	Pick   string `json:"pick"`
	Reason string `json:"reason,omitempty"`
}

// PreviewStart asks to start a preview of a zone (D15); one preview runs at
// a time. The orchestrator answers with a Result whose Created is the new
// run's ID, then tells the zone's other Map windows with this kind, Run and
// Window filled in.
type PreviewStart struct {
	Zone   ids.ULID `json:"zone"`
	Run    ids.ULID `json:"run,omitzero"`
	Window ids.ULID `json:"window,omitzero"`
}

// EntityPlayer is the player's ID among a preview's entities.
const EntityPlayer = "player"

// PreviewEntity is one live entity of a preview: where it is, in cells,
// part-way between two cells while it moves. The player's ID is
// EntityPlayer; an NPC's is its placement's.
type PreviewEntity struct {
	ID    string   `json:"id"`
	Floor ids.ULID `json:"floor"`
	X     float64  `json:"x"`
	Y     float64  `json:"y"`
	// Face is the direction of the entity's latest step or attempt, one
	// cell, and Faces which of the four ways it faces, a step of one cell
	// up, down, left or right, which is the tile a sprite arranged as
	// facings shows for it (increment 85). Walking says a step of its is
	// under way: with Faces it is the slot a figure shows for it
	// (increment 86).
	Face    [2]int `json:"face"`
	Faces   [2]int `json:"faces"`
	Walking bool   `json:"walking,omitempty"`
	// An NPC also says which NPC it is, the workflow it follows now, its
	// behaviour or a workflow it called, the node it is on, what it is
	// doing there, what keeps it from following its workflow, its latest
	// change of node and how many changes it has made. Calls are the calls
	// it is inside, its behaviour's first.
	NPC      ids.ULID      `json:"npc,omitzero"`
	Workflow ids.ULID      `json:"workflow,omitzero"`
	Node     ids.ULID      `json:"node,omitzero"`
	Activity string        `json:"activity,omitempty"`
	Status   string        `json:"status,omitempty"`
	Last     PreviewChange `json:"last,omitzero"`
	Changes  uint64        `json:"changes,omitempty"`
	Calls    []PreviewCall `json:"calls,omitempty"`
	// Way is the stairs a Go to still has to take, in order.
	Way []PreviewClimb `json:"way,omitempty"`
	// Loop is the zone a zone loop runs for: such an entity is the zone's
	// loop, with no NPC and no place on a floor, and its ID is the zone's.
	Loop ids.ULID `json:"loop,omitzero"`
	// Sprite is the sprite an NPC shows now, which its workflows can
	// change; zero is none, its token.
	Sprite ids.ULID `json:"sprite,omitzero"`
	// Saying is the line an NPC is saying over its head, and SayingLeft
	// the share of its time left, from 1 down to 0.
	Saying     string  `json:"saying,omitempty"`
	SayingLeft float64 `json:"sayingLeft,omitempty"`
	// Lanes are the lanes of the Together an NPC is on, in lane order.
	Lanes []PreviewLane `json:"lanes,omitempty"`
	// Handling is the signal an NPC is handling, by name, HandlingFrom who
	// sent it, Resumes what it goes back to when it resumes, and Held the
	// signals waiting to land, by name.
	Handling     string   `json:"handling,omitempty"`
	HandlingFrom string   `json:"handlingFrom,omitempty"`
	Resumes      string   `json:"resumes,omitempty"`
	Held         []string `json:"held,omitempty"`
}

// PreviewLane is one lane of the Together an NPC is on: its output, its
// name, the node it is on, what it is doing there, and whether it is done.
type PreviewLane struct {
	Port  string   `json:"port"`
	Label string   `json:"label"`
	Node  ids.ULID `json:"node,omitzero"`
	Doing string   `json:"doing"`
	Done  bool     `json:"done,omitempty"`
}

// PreviewBox is the message box a preview shows now: its text, the name on
// it, the share of its time left, how many boxes are queued with it, and
// whether it waits for the player to close it.
type PreviewBox struct {
	Text    string  `json:"text"`
	Name    string  `json:"name,omitempty"`
	Left    float64 `json:"left"`
	Queued  int     `json:"queued"`
	Closing bool    `json:"closing,omitempty"`
}

// PreviewClimb is a flight of stairs on an NPC's way: the floor it leaves,
// the cell of the stairs, whether they go up, and the floor they lead to.
type PreviewClimb struct {
	From ids.ULID `json:"from"`
	Col  int      `json:"col"`
	Row  int      `json:"row"`
	Up   bool     `json:"up,omitempty"`
	To   ids.ULID `json:"to"`
}

// PreviewCall is a call an NPC is inside: the workflow that called and its
// Call workflow node.
type PreviewCall struct {
	Workflow ids.ULID `json:"workflow"`
	Call     ids.ULID `json:"call"`
}

// PreviewChange is an NPC's change from one node to another: the output it
// took, the tick, when the node it left could not do its work and carried
// on, why, and the output of the Together's lane it was in, if any.
type PreviewChange struct {
	From   ids.ULID `json:"from,omitzero"`
	Output string   `json:"output,omitempty"`
	To     ids.ULID `json:"to,omitzero"`
	Tick   uint64   `json:"tick,omitempty"`
	Status string   `json:"status,omitempty"`
	Lane   string   `json:"lane,omitempty"`
	// Why says what the node it left read or did that sent it this way,
	// or why it started again (increment 46).
	Why string `json:"why,omitempty"`
}

// PreviewTrail is one change of node on the watched NPC's trail: its number
// in the preview, from 1, the game time of day in seconds it was made at,
// and the change (increment 46).
type PreviewTrail struct {
	Seq    uint64        `json:"seq"`
	Clock  float64       `json:"clock"`
	Change PreviewChange `json:"change"`
}

// TrailLength is how many of the watched NPC's latest changes a preview's
// state holds.
const TrailLength = 50

// PreviewState is a preview's latest live state, sent at a limited rate; the
// latest value wins (D7). Tick orders the states of one run, so a receiver
// discards a state older than the one it holds.
type PreviewState struct {
	Run      ids.ULID        `json:"run"`
	Tick     uint64          `json:"tick"`
	Entities []PreviewEntity `json:"entities"`
	// Clock is the game clock's time of day in seconds, Rate how many game
	// seconds pass in a real one, and ClockStopped whether it is stopped.
	Clock        float64 `json:"clock"`
	Rate         int     `json:"rate"`
	ClockStopped bool    `json:"clockStopped,omitempty"`
	// NPCsPaused says the NPCs are paused; Watched is the placement of the
	// NPC being watched, if any.
	NPCsPaused bool     `json:"npcsPaused,omitempty"`
	Watched    ids.ULID `json:"watched,omitzero"`
	// Stepping says a step is running. Step is the changes the watched NPC
	// made in the latest step, oldest first, kept until the NPCs resume or
	// another step starts.
	Stepping bool            `json:"stepping,omitempty"`
	Step     []PreviewChange `json:"step,omitempty"`
	// Values are the watched NPC's values as they are now: its workflow's
	// local values and its own, then its zone's and the world's.
	Values []PreviewValue `json:"values,omitempty"`
	// Log is the latest lines the NPCs' and the zone loop's Logs wrote,
	// oldest first, at most RecentLines, so a window keeps those it has not
	// seen by their numbers.
	Log []PreviewLine `json:"log,omitempty"`
	// Trail is the watched NPC's latest changes of node, oldest first, at
	// most TrailLength, so a window keeps those it has not seen by their
	// numbers; it starts again when another NPC is watched.
	Trail []PreviewTrail `json:"trail,omitempty"`
	// Box is the message box shown now, if any, and ShakeX and ShakeY how
	// far the world is shaken, in pixels of the game's scale.
	Box    *PreviewBox `json:"box,omitempty"`
	ShakeX float64     `json:"shakeX,omitempty"`
	ShakeY float64     `json:"shakeY,omitempty"`
}

// RecentLines is how many of the latest Log lines a preview's state holds.
const RecentLines = 50

// PreviewLine is a line a Log wrote in a preview: its number in the
// preview, from 1, the game time of day in seconds, the entity whose
// workflow wrote it, an NPC's placement or the zone loop's zone, with its
// NPC or zone, and the workflow and node that wrote it.
type PreviewLine struct {
	Seq      uint64   `json:"seq"`
	Clock    float64  `json:"clock"`
	Entity   string   `json:"entity"`
	NPC      ids.ULID `json:"npc,omitzero"`
	Loop     ids.ULID `json:"loop,omitzero"`
	Workflow ids.ULID `json:"workflow"`
	Node     ids.ULID `json:"node"`
	Text     string   `json:"text"`
}

// PreviewValue is one value as the Watch window shows it: its path, such
// as npc.mood, and what it is now.
type PreviewValue struct {
	Path  string `json:"path"`
	Value string `json:"value"`
}

// Preview controls.
const (
	ControlWatch      = "watch"
	ControlPause      = "pause"
	ControlResume     = "resume"
	ControlStep       = "step"
	ControlRate       = "rate"
	ControlJump       = "jump"
	ControlStopClock  = "stop-clock"
	ControlStartClock = "start-clock"
)

// PreviewControl asks the window running a preview to watch an NPC, by its
// placement, or to pause, resume or step its NPCs: a step runs them, as fast
// as it can, until the watched NPC changes node, then pauses them. It also
// runs the preview's clock: a rate, a jump to a time of day in Seconds, and
// stopping and starting it. It comes from a Watch window, the Clock window
// or another Map window of the zone, and the orchestrator passes it to the
// window running the preview.
type PreviewControl struct {
	Run       ids.ULID `json:"run"`
	Action    string   `json:"action"`
	Placement ids.ULID `json:"placement,omitzero"`
	Rate      int      `json:"rate,omitempty"`
	Seconds   float64  `json:"seconds,omitempty"`
}

// PreviewStop ends a preview. The window running it sends it; the
// orchestrator tells the zone's other Map windows, and sends it itself when
// that window closes.
type PreviewStop struct {
	Run    ids.ULID `json:"run"`
	Reason string   `json:"reason,omitempty"`
}

// Shutdown tells a window to clean up and close. With Save, the window first
// saves its unsaved changes, and stays open if it cannot.
type Shutdown struct {
	Reason string `json:"reason"`
	Save   bool   `json:"save,omitempty"`
}

// Crashed is a pane's failure, with its stack, sent as it closes.
type Crashed struct {
	Failure string `json:"failure"`
}

// Unsaved is a window's typed changes not saved yet: how many, and what they
// belong to, such as an NPC's name. A window sends it whenever it changes.
type Unsaved struct {
	Count int    `json:"count"`
	Name  string `json:"name,omitempty"`
}

// UnsavedWindow is one window with unsaved changes.
type UnsavedWindow struct {
	Window ids.ULID `json:"window"`
	View   string   `json:"view"`
	Name   string   `json:"name"`
	Count  int      `json:"count"`
}

// QuitAsk asks what quitting would close; the orchestrator replies with how
// many windows are open and which have unsaved changes.
type QuitAsk struct {
	Windows int             `json:"windows"`
	Unsaved []UnsavedWindow `json:"unsaved"`
}

// Quit asks the orchestrator to quit the editor: every window closes, saving
// its unsaved changes first when Save is set.
type Quit struct {
	Save bool `json:"save,omitempty"`
}

// Cue categories, as berad-audio's CueCategory names them.
const (
	CategoryMusic   = "music"
	CategorySFX     = "sfx"
	CategoryAmbient = "ambient"
)

// Recording statuses: ready to play, an intentional silent slot with no
// file, a file the project does not have, or one too large to send.
const (
	RecordingReady    = "ready"
	RecordingNoFile   = "no file"
	RecordingMissing  = "missing"
	RecordingTooLarge = "too large"
)

// MaxRecording bounds the size of a recording the orchestrator sends, and
// MaxRecordingPart the bytes one reply carries, so it fits in a frame.
const (
	MaxRecording     = 128 << 20
	MaxRecordingPart = 8 << 20
)

// AudioLibrary asks for the project's audio library. The reply lists every
// cue, ordered by ID, or says in Problem why there is nothing to play, such
// as a project with no audio library. Schema is the library's schema version
// and Unused lists the recordings no cue plays, ordered by ID.
type AudioLibrary struct {
	Problem string           `json:"problem,omitempty"`
	Cues    []AudioCue       `json:"cues,omitempty"`
	Schema  int              `json:"schema,omitempty"`
	Unused  []AudioRecording `json:"unused,omitempty"`
	// Profiles are the classification profiles a cue can have, and Families
	// the acoustic families a recording can be in, each by name.
	Profiles []AudioProfile `json:"profiles,omitempty"`
	Families []string       `json:"families,omitempty"`
	// AmbientPreset is what the audio project gives a new ambient cue, if
	// anything; SliderGains are its 11 volume levels, 0 to 10, as gains from 0
	// to 1, or none for even steps.
	AmbientPreset *AmbientPreset `json:"ambientPreset,omitempty"`
	SliderGains   []float64      `json:"sliderGains,omitempty"`
	// ReferenceDB is the loudness every measured recording is evened out to;
	// CategoryGainsDB the adjustment, in dB, each category's cues apply on top
	// of their step, none for 0; MaxCueGain the largest gain a cue may have in
	// the library's schema.
	ReferenceDB     float64            `json:"referenceDb,omitempty"`
	CategoryGainsDB map[string]float64 `json:"categoryGainsDb,omitempty"`
	MaxCueGain      float64            `json:"maxCueGain,omitempty"`
}

// CueTicks is how many ticks of play a cue lasts: its longest recording's
// played part. A cue that loops, music or ambient, or whose lengths are not
// known, lasts none, so a Play sound waiting for it carries on at once.
func (l *AudioLibrary) CueTicks(cueID string) int {
	longest := int64(0)
	for _, cue := range l.Cues {
		if cue.ID != cueID || cue.Category != CategorySFX {
			continue
		}
		for _, recording := range cue.Recordings {
			longest = max(longest, recording.LengthMs)
		}
	}
	const millisecond = 1000

	return int((longest*clock.TicksPerSecond + millisecond - 1) / millisecond)
}

// AudioProfile is a classification profile: the kind of moment a cue plays
// for, which a search finds it by. Its fields are berad-audio's.
type AudioProfile struct {
	Name        string   `json:"name"`
	Family      string   `json:"family"`
	Phase       string   `json:"phase"`
	Outcome     string   `json:"outcome"`
	MixRole     string   `json:"mixRole"`
	Emitters    []string `json:"emitters,omitempty"`
	Contexts    []string `json:"contexts,omitempty"`
	SearchTerms []string `json:"searchTerms,omitempty"`
}

// AmbientSettings say how an ambient cue is heard: from up to RadiusTiles
// tiles away, louder closer, or everywhere when zero; fading in and out over
// the given milliseconds.
type AmbientSettings struct {
	RadiusTiles float64 `json:"radiusTiles"`
	FadeInMs    int64   `json:"fadeInMs"`
	FadeOutMs   int64   `json:"fadeOutMs"`
}

// AmbientPreset is what a new ambient cue starts with: its ID's first part,
// its profile, its first recording's family, how to hear it and its gain.
type AmbientPreset struct {
	CuePrefix string  `json:"cuePrefix"`
	Profile   string  `json:"profile"`
	Family    string  `json:"family"`
	HowToHear string  `json:"howToHear"`
	Gain      float64 `json:"gain"`
}

// AudioCue is one cue of the audio library: its ID, which a cue parameter
// stores; its name; its category, and whether the audio project names it
// rather than it following from the cue's routing; its gain; how to hear it;
// the words a search also finds it by; and its recordings, in the order a
// cycle plays them. For the Audio window it also has its classification
// profile and, for an ambient cue, how far away it is heard.
type AudioCue struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Category    string           `json:"category"`
	CategorySet bool             `json:"categorySet,omitempty"`
	Gain        float64          `json:"gain"`
	HowToHear   string           `json:"howToHear,omitempty"`
	SearchTerms []string         `json:"searchTerms,omitempty"`
	Recordings  []AudioRecording `json:"recordings"`
	Profile     string           `json:"profile,omitempty"`
	Ambient     *AmbientSettings `json:"ambient,omitempty"`
}

// AudioRecording is one recording a cue plays: its ID; its file's
// extension, which says how to decode it; a version that changes whenever
// the file does, so a window keeps bytes it already holds; its size in
// bytes; its calibration gain in dB; the part of it that plays, in
// milliseconds, both zero for all of it, and how long that part lasts, zero
// when it is not known; and its status. For the Audio
// window it also has how its calibration was set (CalibrationAuto, manual,
// or empty for none) and its target, zero for its family's; its acoustic
// family; its file, relative to the audio folder; the file it was copied
// from; its note and search terms; and its attribution.
type AudioRecording struct {
	ID              string      `json:"id"`
	Extension       string      `json:"extension,omitempty"`
	Version         string      `json:"version,omitempty"`
	Size            int64       `json:"size,omitempty"`
	CalibrationDB   float64     `json:"calibrationDb,omitempty"`
	CalibrationMode string      `json:"calibrationMode,omitempty"`
	TargetDB        float64     `json:"targetDb,omitempty"`
	Family          string      `json:"family,omitempty"`
	StartMs         int64       `json:"startMs,omitempty"`
	EndMs           int64       `json:"endMs,omitempty"`
	LengthMs        int64       `json:"lengthMs,omitempty"`
	Status          string      `json:"status"`
	File            string      `json:"file,omitempty"`
	OriginalFile    string      `json:"originalFile,omitempty"`
	Note            string      `json:"note,omitempty"`
	SearchTerms     []string    `json:"searchTerms,omitempty"`
	Attribution     Attribution `json:"attribution"`
}

// Unknown is how the audio library spells an attribution nobody recorded.
const Unknown = "unknown"

// How a recording's calibration was set: measured from it, or by hand.
const (
	CalibrationAuto   = "auto"
	CalibrationManual = "manual"
)

// AudioWindow is a part of a recording, in source milliseconds.
type AudioWindow struct {
	StartMs int64 `json:"startMs"`
	EndMs   int64 `json:"endMs"`
}

// AudioAnalysis asks for a recording's waveform: Columns peaks between From
// and To, in source milliseconds, both zero for all of it, and a calibration
// suggestion for Region, the recording's own when nil. The reply adds the
// recording's version and length, the peaks, each the loudest moment of its
// column from 0 for −72 dB or quieter to 255 for 0 dB, the region its sound
// fills, each sound in it that silence separates from the next, and the
// suggestion; or Problem, such as a file that cannot be decoded.
type AudioAnalysis struct {
	Recording   string            `json:"recording"`
	From        int64             `json:"from,omitempty"`
	To          int64             `json:"to,omitempty"`
	Columns     int               `json:"columns"`
	Region      *AudioWindow      `json:"region,omitempty"`
	Version     string            `json:"version,omitempty"`
	DurationMs  int64             `json:"durationMs,omitempty"`
	Peaks       []byte            `json:"peaks,omitempty"`
	Suggested   *AudioWindow      `json:"suggested,omitempty"`
	Sounds      []AudioWindow     `json:"sounds,omitempty"`
	Calibration *AudioCalibration `json:"calibration,omitempty"`
	Problem     string            `json:"problem,omitempty"`
}

// AudioLoudness asks how loud every recording with a file measures. The
// reply lists each, ordered by ID.
type AudioLoudness struct {
	Recordings []RecordingLoudness `json:"recordings,omitempty"`
}

// RecordingLoudness is how loud a recording's region measures, its loudest
// sample and the target measuring aims it at, all in dB; or Problem when it
// cannot be measured, such as silence or a file that cannot be decoded.
type RecordingLoudness struct {
	ID         string  `json:"id"`
	MeasuredDB float64 `json:"measuredDb,omitempty"`
	PeakDB     float64 `json:"peakDb,omitempty"`
	TargetDB   float64 `json:"targetDb,omitempty"`
	Problem    string  `json:"problem,omitempty"`
}

// AudioCalibration is a calibration suggestion: how loud the region measures
// and how it was measured, the target, its loudest sample, the gain that
// brings it to the target, and whether the gain was limited to stop it
// clipping or to stay in range. All in dB; estimates, never a listening
// judgement.
type AudioCalibration struct {
	Method     string  `json:"method"`
	MeasuredDB float64 `json:"measuredDb"`
	TargetDB   float64 `json:"targetDb"`
	PeakDB     float64 `json:"peakDb"`
	GainDB     float64 `json:"gainDb"`
	Limited    bool    `json:"limited,omitempty"`
}

// AudioCheck asks for every recording with a file to be decoded. The reply
// lists those that cannot play, with why.
type AudioCheck struct {
	Broken []AudioProblem `json:"broken,omitempty"`
}

// AudioProblem is why a recording cannot play.
type AudioProblem struct {
	Recording string `json:"recording"`
	Reason    string `json:"reason"`
}

// Attribution is who made a recording, where it came from, what kind of
// source that was and on what licence, and what was done to it before it
// came in, as its author recorded them, Unknown where nobody did; and
// whether the author cleared it for use in a commercial game. The editor
// records these; it verifies no licence.
type Attribution struct {
	Creator    string           `json:"creator"`
	Source     string           `json:"source"`
	SourceType string           `json:"sourceType"`
	License    string           `json:"license"`
	Processing []ProcessingStep `json:"processing,omitempty"`
	Commercial bool             `json:"commercial,omitempty"`
}

// ProcessingStep is one thing done to a recording before it came in, such
// as trimming it, with the tool used and who did it.
type ProcessingStep struct {
	Description string `json:"description"`
	Tool        string `json:"tool"`
	PerformedBy string `json:"performedBy"`
}

// Audio edits, as AudioEdit names them, with the arguments each takes.
const (
	// AudioCreateCue makes a cue, NewCue, with an empty recording slot.
	AudioCreateCue = "audio.create-cue"
	// AudioAddSound copies a file into the project as a new recording, AddSound.
	AudioAddSound = "audio.add-sound"
	// AudioReplaceFile copies a file in for an existing recording, ReplaceFile.
	AudioReplaceFile = "audio.replace-file"
	// AudioSetCue, AudioSetCategory and AudioSetRecordings change a cue:
	// CueChange, CategoryChange and CueRecordings.
	AudioSetCue        = "audio.set-cue"
	AudioSetCategory   = "audio.set-category"
	AudioSetRecordings = "audio.set-recordings"
	// AudioSetRecording and AudioSetAttribution change a recording:
	// RecordingChange and AttributionChange.
	AudioSetRecording   = "audio.set-recording"
	AudioSetAttribution = "audio.set-attribution"
	// AudioDeleteCue and AudioDeleteRecording delete one, AudioItem; a
	// recording only when no cue plays it.
	AudioDeleteCue       = "audio.delete-cue"
	AudioDeleteRecording = "audio.delete-recording"
	// AudioSetRegion sets the part of a recording that plays, RegionChange;
	// AudioDuplicateRegion makes a new recording of part of one, DuplicateRegion.
	AudioSetRegion       = "audio.set-region"
	AudioDuplicateRegion = "audio.duplicate-region"
	// AudioAcceptCalibration measures a recording and sets its gain from the
	// measurement, AudioItem; AudioSetCalibration sets its gain or its target
	// by hand, CalibrationChange.
	AudioAcceptCalibration = "audio.accept-calibration"
	AudioSetCalibration    = "audio.set-calibration"
	// AudioSetAmbient sets how far away an ambient cue is heard and its
	// fades, AmbientChange.
	AudioSetAmbient = "audio.set-ambient"
	// AudioSetProfile sets a cue's classification profile, ProfileChange;
	// AudioSetFamily a recording's acoustic family, FamilyChange.
	AudioSetProfile = "audio.set-profile"
	AudioSetFamily  = "audio.set-family"
	// AudioSetLoudness sets how loud a cue is meant to sound, LoudnessChange.
	// AudioSetCategoryGain sets a category's adjustment, CategoryGainChange,
	// and AudioSetReference the loudness recordings are evened out to,
	// ReferenceChange; each changes every cue or recording it affects.
	AudioSetLoudness     = "audio.set-loudness"
	AudioSetCategoryGain = "audio.set-category-gain"
	AudioSetReference    = "audio.set-reference"
	// AudioMeasureAll measures every recording no level was set for, with no
	// arguments; AudioUseReference measures one again, AudioItem, dropping a
	// level or target set by hand.
	AudioMeasureAll   = "audio.measure-all"
	AudioUseReference = "audio.use-reference"
	// AudioSetFileAttribution sets the attribution of every recording of a
	// file, FileAttributionChange; AudioMakePieces makes a recording of each
	// of several parts of one's file, MakePieces.
	AudioSetFileAttribution = "audio.set-file-attribution"
	AudioMakePieces         = "audio.make-pieces"
)

// AudioEdit asks for one change to the audio library: Edit names it and Args
// holds its arguments, as for a Command. Gesture groups consecutive edits
// into one undo step. The Result's Item names a cue or recording it created.
type AudioEdit struct {
	Edit    string          `json:"edit"`
	Gesture string          `json:"gesture,omitempty"`
	Args    json.RawMessage `json:"args"`
}

// AudioChanged tells windows the audio library changed: an edit, an undo or
// a change another program made to its files. Revision counts the changes
// the orchestrator has seen.
type AudioChanged struct {
	Revision uint64 `json:"revision"`
}

// NewCue is a cue to create: its ID, which never changes; its name; its
// category, or empty for the default; and how to hear it in the game.
type NewCue struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Category  string `json:"category,omitempty"`
	HowToHear string `json:"howToHear"`
}

// AddSound copies the file at Path into the project as a new recording with
// its attribution: into a new cue, NewCue, or as another recording of Cue,
// filling its empty slot when it has one.
type AddSound struct {
	Cue         string      `json:"cue,omitempty"`
	NewCue      *NewCue     `json:"newCue,omitempty"`
	Path        string      `json:"path"`
	Attribution Attribution `json:"attribution"`
}

// ReplaceFile copies the file at Path into the project for a recording, with
// the new file's attribution.
type ReplaceFile struct {
	Recording   string      `json:"recording"`
	Path        string      `json:"path"`
	Attribution Attribution `json:"attribution"`
}

// CueChange changes some of a cue's fields; a nil field stays as it is.
type CueChange struct {
	Cue         string    `json:"cue"`
	Name        *string   `json:"name,omitempty"`
	Gain        *float64  `json:"gain,omitempty"`
	HowToHear   *string   `json:"howToHear,omitempty"`
	SearchTerms *[]string `json:"searchTerms,omitempty"`
}

// CategoryChange sets a cue's category; empty returns it to the default.
type CategoryChange struct {
	Cue      string `json:"cue"`
	Category string `json:"category,omitempty"`
}

// CueRecordings sets the recordings a cue plays, in turn when there are
// several.
type CueRecordings struct {
	Cue        string   `json:"cue"`
	Recordings []string `json:"recordings"`
}

// RecordingChange changes a recording's note or search terms; a nil field
// stays as it is.
type RecordingChange struct {
	Recording   string    `json:"recording"`
	Note        *string   `json:"note,omitempty"`
	SearchTerms *[]string `json:"searchTerms,omitempty"`
}

// AttributionChange sets a recording's attribution.
type AttributionChange struct {
	Recording   string      `json:"recording"`
	Attribution Attribution `json:"attribution"`
}

// AudioItem names the cue or recording an edit deletes, or the recording it
// measures.
type AudioItem struct {
	ID string `json:"id"`
}

// RegionChange sets the part of a recording that plays; nil plays all of it.
type RegionChange struct {
	Recording string       `json:"recording"`
	Region    *AudioWindow `json:"region,omitempty"`
}

// DuplicateRegion makes a new recording of part of one, nil for all of it, and
// adds it to the recordings Cue plays in turn when Cue is set.
type DuplicateRegion struct {
	Recording string       `json:"recording"`
	Region    *AudioWindow `json:"region,omitempty"`
	Cue       string       `json:"cue,omitempty"`
}

// CalibrationChange sets a recording's gain by hand, in dB, or the loudness
// its measurement aims at, in dB; DefaultTarget returns that to its family's.
// A nil field stays as it is.
type CalibrationChange struct {
	Recording     string   `json:"recording"`
	GainDB        *float64 `json:"gainDb,omitempty"`
	TargetDB      *float64 `json:"targetDb,omitempty"`
	DefaultTarget bool     `json:"defaultTarget,omitempty"`
}

// AmbientChange sets an ambient cue's settings.
type AmbientChange struct {
	Cue     string          `json:"cue"`
	Ambient AmbientSettings `json:"ambient"`
}

// ProfileChange sets a cue's classification profile, one the library has.
type ProfileChange struct {
	Cue     string `json:"cue"`
	Profile string `json:"profile"`
}

// FamilyChange puts a recording in an acoustic family, a new one when no
// recording is in it yet; a measured recording is measured again.
type FamilyChange struct {
	Recording string `json:"recording"`
	Family    string `json:"family"`
}

// LoudnessChange sets how loud a cue is meant to sound: a step of package
// loudness, such as "louder".
type LoudnessChange struct {
	Cue  string `json:"cue"`
	Step string `json:"step"`
}

// CategoryGainChange sets the adjustment, in dB, every cue of a category
// applies on top of its step.
type CategoryGainChange struct {
	Category string  `json:"category"`
	GainDB   float64 `json:"gainDb"`
}

// ReferenceChange sets the loudness, in dB, every measured recording is
// evened out to.
type ReferenceChange struct {
	TargetDB float64 `json:"targetDb"`
}

// FileAttributionChange sets the attribution of every recording whose file
// is File, relative to the audio folder.
type FileAttributionChange struct {
	File        string      `json:"file"`
	Attribution Attribution `json:"attribution"`
}

// MakePieces makes a new recording of each region of Recording's file, and
// adds them, in order, to the recordings Cue plays in turn when Cue is set.
type MakePieces struct {
	Recording string        `json:"recording"`
	Regions   []AudioWindow `json:"regions"`
	Cue       string        `json:"cue,omitempty"`
}

// Recording asks for a recording's bytes from Offset. The reply carries its
// Version and Size and at most MaxRecordingPart bytes from Offset; a window
// asks again from the end of each part until it has Size bytes.
type Recording struct {
	ID      string `json:"id"`
	Offset  int64  `json:"offset,omitempty"`
	Version string `json:"version,omitempty"`
	Size    int64  `json:"size,omitempty"`
	Data    []byte `json:"data,omitempty"`
}

// NewMessage encodes a payload into a message.
func NewMessage(kind Kind, request uint64, payload any) (Message, error) {
	if payload == nil {
		return Message{Kind: kind, Request: request, Payload: nil}, nil
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return Message{}, fmt.Errorf("%w: %s: %w", ErrPayload, kind, err)
	}

	return Message{Kind: kind, Request: request, Payload: data}, nil
}

// DecodePayload decodes a message's payload as T.
//
//nolint:ireturn // T is the caller-chosen concrete payload type.
func DecodePayload[T any](message Message) (T, error) {
	var payload T
	if len(message.Payload) == 0 {
		return payload, fmt.Errorf("%w: %s has no payload", ErrPayload, message.Kind)
	}
	if err := json.Unmarshal(message.Payload, &payload); err != nil {
		return payload, fmt.Errorf("%w: %s: %w", ErrPayload, message.Kind, err)
	}

	return payload, nil
}
