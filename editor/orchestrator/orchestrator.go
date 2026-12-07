// Package orchestrator is the editor's core: the only writer of project data.
// It runs in the editor's process beside the editor window, whose panes
// connect to it, send commands and receive events; they never touch project
// files.
//
// All project state is owned by one goroutine (Run), so it needs no locks.
// Connection goroutines only frame messages and pass them to that loop.
package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/bradhannah/berad-engine/editor/model"
	projectindex "github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/engine/content"
	"github.com/bradhannah/berad-engine/engine/ids"
	flow "github.com/bradhannah/berad-engine/engine/workflow"
)

// ErrRunning reports a call that is only allowed before Run.
var ErrRunning = errors.New("orchestrator is already running")

// ErrStopped reports a connection asked of an orchestrator that has stopped.
var ErrStopped = errors.New("the orchestrator has stopped")

// ErrUnknownDocument reports a document ID the project does not hold.
var ErrUnknownDocument = errors.New("unknown document")

// ErrUnknownEdit reports an edit kind no plug-in registered.
var ErrUnknownEdit = errors.New("unknown edit")

// ErrNotSaved reports an edit undone because it could not be journaled.
var ErrNotSaved = errors.New("edit could not be saved and was undone")

// ErrJournalGap reports a journal that skips document revisions.
var ErrJournalGap = errors.New("journal skips a document revision")

// DocumentInfo describes a document in the project.
type DocumentInfo struct {
	ID       ids.ULID
	Name     string
	Format   string
	Revision uint64
	Path     string
	// Folder is the folder holding the document within its type, and Tags
	// the tags an author gave it. Changed is when its content last changed,
	// zero when not known.
	Folder  string
	Tags    []string
	Changed time.Time
}

type documentEntry struct {
	info     DocumentInfo
	version  int
	document model.Document
	dirty    bool
	// standIn is set on a document every project holds that stands in for
	// a file that cannot be read: it is never written (increment 57).
	standIn bool
	// unknown is what its file holds that the editor does not know, which
	// the next save drops, after copying the file to the backups.
	unknown []string
}

type window struct {
	id    ids.ULID
	hello protocol.Hello
	group string
	conn  *protocol.Conn
	out   chan protocol.Message
	// unsaved is what the window last reported of its unsaved changes.
	unsaved protocol.Unsaved
}

type inbound struct {
	from    *window
	message protocol.Message
}

// Orchestrator owns one open project.
type Orchestrator struct {
	cfg     Config
	project *project
	journal *journal
	lock    *projectLock
	ids     *ids.Generator

	docs       map[ids.ULID]*documentEntry
	history    *history
	session    map[string]json.RawMessage
	home       homeFile
	windows    map[ids.ULID]*window
	subscribed map[ids.ULID]map[ids.ULID]*window
	recent     map[ids.ULID]*ring
	hosting    *hosting
	picks      *picks
	preview    *preview
	// audio answers windows' questions about the project's audio library,
	// and edits carries out their changes to it.
	audio    *projectAudio
	edits    *audioEdits
	analyses *audioAnalyses
	// attentions are items to show in windows being opened, sent once each
	// joins.
	attentions map[ids.ULID]string
	// notices are the lasting notices, oldest first (increment 57).
	notices []protocol.Notice
	// held are documents changed both outside the editor and in it, not
	// written until their author chooses; opening is what keeps the project
	// from opening as it is, until its author answers.
	held    map[ids.ULID]bool
	opening *opening
	// crashedPanes are the tabs that crashed, by their notice's key, to
	// reopen when told (increment 60).
	crashedPanes map[string]hostedPane
	// removed holds files of deleted, renamed or moved documents, moved to
	// the backups at the next save.
	removed map[string]bool
	// folders are the folders of each document type, and removedDirs the
	// directories of folders that went, removed at the next save if empty.
	folders     map[projectindex.Folder]bool
	removedDirs map[string]bool
	seq         uint64
	stopping    bool
	quit        bool
	// quitting is set once a window asks to quit: the orchestrator stops
	// when its last window has left.
	quitting bool

	// accepted are the served ends of connections panes opened.
	accepted chan net.Conn
	inbound  chan inbound
	joins    chan *window
	leaves   chan *window
	stopped  chan struct{}
	running  atomic.Bool
}

// New opens a project: it takes the project lock, loads and upgrades its
// documents and replays the journal. Panes connect with Connect.
func New(cfg Config) (*Orchestrator, error) {
	cfg, err := cfg.withDefaults()
	if err != nil {
		return nil, err
	}
	if _, ok := cfg.Registry.Edit(projectindex.CreateEdit); !ok {
		return nil, fmt.Errorf("%w: %w", ErrConfig, ErrNoProjectPlugin)
	}
	opened, err := openProject(cfg.ProjectDir, cfg.Logger)
	if err != nil {
		return nil, err
	}
	orch := newOrchestrator(cfg, opened)
	if err := orch.open(); err != nil {
		return nil, errors.Join(err, orch.closeResources())
	}

	return orch, nil
}

func newOrchestrator(cfg Config, opened *project) *Orchestrator {
	return &Orchestrator{
		cfg:        cfg,
		project:    opened,
		journal:    nil,
		lock:       nil,
		ids:        ids.NewGenerator(cfg.Clock, cfg.Random),
		docs:       map[ids.ULID]*documentEntry{},
		history:    newHistory(cfg.UndoLimit),
		session:    map[string]json.RawMessage{},
		home:       newHomeFile(),
		windows:    map[ids.ULID]*window{},
		subscribed: map[ids.ULID]map[ids.ULID]*window{},
		recent:     map[ids.ULID]*ring{},
		hosting:    newHosting(),
		picks:      newPicks(),
		preview:    nil,
		audio:      &projectAudio{root: opened.root, dir: cfg.ProjectDir, lengths: newRecordingLengths()},
		edits:      newAudioEdits(), analyses: newAudioAnalyses(),
		attentions: map[ids.ULID]string{}, notices: nil, held: map[ids.ULID]bool{}, opening: nil,
		crashedPanes: map[string]hostedPane{},
		removed:      map[string]bool{},
		folders:      map[projectindex.Folder]bool{}, removedDirs: map[string]bool{},
		seq:      0,
		stopping: false,
		quit:     false,
		quitting: false,
		accepted: make(chan net.Conn),
		inbound:  make(chan inbound),
		joins:    make(chan *window),
		leaves:   make(chan *window),
		stopped:  make(chan struct{}),
		running:  atomic.Bool{},
	}
}

func (o *Orchestrator) open() error {
	lock, err := acquireLock(o.project.root, lockInfo{PID: os.Getpid()})
	if err != nil {
		return err
	}
	o.lock = lock
	o.journal, err = openJournal(o.project.root)
	if err != nil {
		return err
	}
	if err := o.load(); err != nil {
		return err
	}
	o.loadHome()
	o.loadLayout()
	o.loadColours()

	return nil
}

// load reads the project's documents and replays the journal. A file that
// cannot be read is left out, and a journal that does not fit the files is
// not applied at all: the project is then held until its author answers
// (increment 57).
func (o *Orchestrator) load() error {
	stored, dirs, err := o.project.loadDocuments(o.cfg.Registry.Formats(), o.cfg.Clock())
	if err != nil {
		return err
	}
	unreadFiles := slices.Clone(o.project.unread)
	o.folders = o.foldersOnDisk(dirs)
	beforeZones := o.decodeStored(stored)
	if err := o.startProject(); err != nil {
		return err
	}
	entries, skipped, replayErr := o.replay()
	if replayErr != nil {
		o.cfg.Logger.Warn("the journal does not fit the files; loading without it", "error", replayErr)
		o.docs, o.removed, o.removedDirs, o.seq = map[ids.ULID]*documentEntry{}, map[string]bool{}, map[string]bool{}, 0
		o.project.unread = unreadFiles
		o.folders = o.foldersOnDisk(dirs)
		beforeZones = o.decodeStored(stored)
		if err := o.startProject(); err != nil {
			return err
		}
	}
	o.settleHomes()
	o.settleRunsIn(beforeZones)
	o.buildIndex()
	o.askOpening(journalSaid(entries, replayErr, skipped), replayErr != nil)

	return nil
}

// decodeStored decodes the documents read from disk. One that cannot be
// decoded is left out, with why; workflows from before zones are named, to
// be settled.
func (o *Orchestrator) decodeStored(stored []storedDocument) map[ids.ULID]bool {
	beforeZones := map[ids.ULID]bool{}
	for _, document := range stored {
		documentType, ok := o.cfg.Registry.Document(document.envelope.Format)
		if !ok {
			continue
		}
		var layout json.RawMessage
		if document.layout != nil {
			layout = document.layout.envelope.Data
		}
		decoded, err := documentType.DecodeWithLayout(document.envelope.Data, layout)
		if err != nil {
			o.project.unread = append(o.project.unread, unreadFile{path: document.path, reason: plainReason(err)})

			continue
		}
		if document.envelope.Format == flow.FormatName && document.fromVersion < workflowZonesSince {
			beforeZones[document.envelope.ID] = true
		}
		o.docs[document.envelope.ID] = &documentEntry{
			info: DocumentInfo{
				ID:       document.envelope.ID,
				Name:     document.envelope.Name,
				Format:   document.envelope.Format,
				Revision: document.envelope.Revision,
				Path:     document.path,
				Folder:   folderOf(document.envelope.Format, document.path),
				Tags:     document.envelope.Tags,
				Changed:  document.envelope.Changed,
			},
			version:  document.envelope.Version,
			document: decoded,
			dirty:    document.upgraded(),
			standIn:  false,
			unknown:  unknownIn(document, decoded),
		}
	}

	return beforeZones
}

// replay applies journal entries newer than the saved documents. It returns
// how many entries the journal holds and how many were for documents not in
// the project, which were skipped; an entry that does not fit fails it.
func (o *Orchestrator) replay() (int, int, error) {
	entries, err := o.journal.entries()
	if err != nil {
		return 0, 0, err
	}
	skipped, older := 0, false
	for _, entry := range entries {
		o.seq = max(o.seq, entry.Seq)
		if err := o.settleOlder(&older, entry.Version); err != nil {
			return len(entries), skipped, err
		}
		if isIndex(entry.Document) {
			if err := o.replayLifecycle(entry); err != nil {
				return len(entries), skipped, err
			}

			continue
		}
		target, found := o.docs[entry.Document]
		if !found || target.standIn {
			o.cfg.Logger.Warn("journal entry for a missing document", "document", entry.Document)
			skipped++

			continue
		}
		if err := o.replayOne(target, entry); err != nil {
			return len(entries), skipped, err
		}
	}
	if err := o.settleOlder(&older, journalVersion); err != nil {
		return len(entries), skipped, err
	}
	if len(entries) > 0 {
		o.cfg.Logger.Info("recovered edits from the journal", "entries", len(entries))
	}

	return len(entries), skipped, nil
}

// settleOlder runs the starters again once the entries an editor from
// before wrote have been replayed, and before any that this program wrote:
// they settle what those entries left, as they settled what the files
// held, such as a pickup painted where walls stand (increment 78). older
// says whether such entries have been replayed and are still to be settled;
// version is that of the entry about to be replayed.
func (o *Orchestrator) settleOlder(older *bool, version int) error {
	if version < journalVersion {
		*older = true

		return nil
	}
	if !*older {
		return nil
	}
	*older = false

	return o.runStarters()
}

// replayOne applies one journal entry to its document, unless the document
// already holds it.
func (o *Orchestrator) replayOne(target *documentEntry, entry journalEntry) error {
	if entry.Revision <= target.info.Revision {
		return nil
	}
	if entry.Revision != target.info.Revision+1 {
		return fmt.Errorf("%w: %s at %d, entry %d", ErrJournalGap, target.info.Name, target.info.Revision, entry.Revision)
	}
	kind, ok := o.cfg.Registry.Edit(entry.Edit)
	if !ok {
		return fmt.Errorf("replay: %w: %s", ErrUnknownEdit, entry.Edit)
	}
	args := entry.Args
	if upgrader, ok := kind.(model.Upgrader); ok && entry.Version < journalVersion {
		upgraded, err := upgrader.Upgrade(entry.Args, entry.Version)
		if err != nil {
			return fmt.Errorf("replay %s on %s: %w", entry.Edit, target.info.Name, err)
		}
		args = upgraded
	}
	if _, err := kind.Apply(target.document, args); err != nil {
		return fmt.Errorf("replay %s on %s: %w", entry.Edit, target.info.Name, err)
	}
	target.info.Revision, target.info.Changed = entry.Revision, o.cfg.Clock()
	target.dirty = true

	return nil
}

// Connect opens a connection to the orchestrator, as a pane does: one end of
// an in-memory pipe, whose other end the orchestrator serves once it runs.
func (o *Orchestrator) Connect(ctx context.Context) (net.Conn, error) {
	pane, served := net.Pipe()
	select {
	case o.accepted <- served:
		return pane, nil
	case <-o.stopped:
		return nil, errors.Join(ErrStopped, pane.Close(), served.Close())
	case <-ctx.Done():
		return nil, errors.Join(ctx.Err(), pane.Close(), served.Close())
	}
}

// Documents lists the project's documents, sorted by name. Call before Run.
func (o *Orchestrator) Documents() ([]DocumentInfo, error) {
	if o.running.Load() {
		return nil, ErrRunning
	}
	infos := make([]DocumentInfo, 0, len(o.docs))
	for id, entry := range o.docs {
		if !isIndex(id) {
			infos = append(infos, entry.info)
		}
	}
	slices.SortFunc(infos, func(a, b DocumentInfo) int { return strings.Compare(a.Name, b.Name) })

	return infos, nil
}

// CreateDocument adds a new document and saves it immediately. Call before Run.
func (o *Orchestrator) CreateDocument(name string, document model.Document) (ids.ULID, error) {
	documentID, err := o.ids.New()
	if err != nil {
		return ids.ULID{}, fmt.Errorf("document id: %w", err)
	}

	return documentID, o.CreateDocumentAt(documentID, name, document)
}

// CreateDocumentAt adds a new document under an ID that is the same in
// every project, such as a built-in stand-in's own definition, and saves it
// immediately. It refuses an ID the project already holds. Call before Run.
func (o *Orchestrator) CreateDocumentAt(documentID ids.ULID, name string, document model.Document) error {
	if o.running.Load() {
		return ErrRunning
	}
	documentType, ok := o.cfg.Registry.Document(document.Format())
	if !ok {
		return fmt.Errorf("%w: %s", content.ErrUnknownFormat, document.Format())
	}
	if _, holds := o.docs[documentID]; holds || documentID.IsZero() {
		return fmt.Errorf("%w: %s is already held", model.ErrArgs, documentID)
	}
	path := documentPath(document.Format(), "", name, documentID)
	entry := &documentEntry{
		info: DocumentInfo{
			ID: documentID, Name: name, Format: document.Format(), Revision: 0, Path: path, Folder: "", Tags: nil,
			Changed: o.cfg.Clock(),
		},
		version:  documentType.Format.Current,
		document: document,
		dirty:    true,
		standIn:  false,
		unknown:  nil,
	}
	if err := o.save(entry); err != nil {
		return err
	}
	o.docs[documentID] = entry
	o.buildIndex()

	return nil
}

// ChangeDocument changes a document in place and saves it immediately, for
// content made before Run, such as a sample project's additions to a
// document every project holds. A change that fails must leave the document
// as it was. Call before Run.
func (o *Orchestrator) ChangeDocument(documentID ids.ULID, change func(model.Document) error) error {
	if o.running.Load() {
		return ErrRunning
	}
	entry, ok := o.docs[documentID]
	if !ok {
		return fmt.Errorf("%w: %s", ErrUnknownDocument, documentID)
	}
	if err := change(entry.document); err != nil {
		return fmt.Errorf("change %s: %w", entry.info.Name, err)
	}
	entry.dirty, entry.info.Changed = true, o.cfg.Clock()

	return o.save(entry)
}

// NewID returns a new permanent ID from the orchestrator's generator (D4),
// for content created before Run such as a sample project's anchors.
func (o *Orchestrator) NewID() (ids.ULID, error) {
	id, err := o.ids.New()
	if err != nil {
		return ids.ULID{}, fmt.Errorf("new id: %w", err)
	}

	return id, nil
}

// Close releases an orchestrator that was never run, saving any changes. An
// orchestrator that runs releases everything itself when Run returns.
func (o *Orchestrator) Close() error {
	if !o.running.CompareAndSwap(false, true) {
		return ErrRunning
	}
	close(o.stopped)

	return errors.Join(o.flush(), o.closeResources())
}

// Run serves windows until ctx is cancelled, then shuts down: windows are told
// to close, documents are saved and the project lock is released.
func (o *Orchestrator) Run(ctx context.Context) error {
	if !o.running.CompareAndSwap(false, true) {
		return ErrRunning
	}
	go o.acceptLoop(ctx)
	flush := time.NewTicker(o.cfg.FlushInterval)
	defer flush.Stop()
	sync := time.NewTicker(o.cfg.SyncInterval)
	defer sync.Stop()
	o.flushLogged()
	o.edits.stamp = o.audio.stamp()
	for {
		select {
		case <-ctx.Done():
			return o.shutdown()
		case joined := <-o.joins:
			o.join(joined)
		case left := <-o.leaves:
			o.leave(left)
		case message := <-o.inbound:
			o.handle(ctx, message)
		case outcome := <-o.edits.done:
			o.audioFinished(outcome)
		case answer := <-o.analyses.done:
			o.analysisFinished(answer)
		case <-flush.C:
			o.flushLogged()
			o.watchAudio()
		case <-sync.C:
			if err := o.journal.sync(); err != nil {
				o.cfg.Logger.Error("journal sync failed", "error", err)
			}
		}
		if o.quit {
			return o.shutdown()
		}
	}
}

func (o *Orchestrator) shutdown() error {
	o.stopping = true
	for _, connected := range o.windows {
		o.send(connected, mustMessage(protocol.KindShutdown, 0, protocol.Shutdown{
			Reason: "the editor is closing", Save: false,
		}))
	}
	for _, connected := range slices.Collect(maps.Values(o.windows)) {
		o.leave(connected)
	}
	o.waitForAudio(o.cfg.Clock().Add(o.cfg.ShutdownTimeout))
	close(o.stopped)
	flushErr := o.flush()

	return errors.Join(flushErr, o.closeResources())
}

func (o *Orchestrator) closeResources() error {
	var errs []error
	if o.journal != nil {
		errs = append(errs, o.journal.close())
	}
	if o.lock != nil {
		errs = append(errs, o.lock.release())
	}
	errs = append(errs, o.project.close())

	return errors.Join(errs...)
}

// flush saves every changed document to its file, moves the files of deleted
// and renamed documents to the backups, then empties the journal. New files
// are written before old ones move, so a crash in between leaves two copies,
// which loading resolves, rather than none.
//
// Nothing is written while the project waits for its author's answer, and
// a document changed outside the editor is taken in or held first
// (increment 57). A held document keeps its changes in the journal, which
// is then not emptied; a stand-in is never written.
func (o *Orchestrator) flush() error {
	if o.opening != nil {
		return nil
	}
	o.checkOutside()
	var errs []error
	live := map[string]bool{}
	keepJournal := false
	for _, entry := range o.docs {
		live[entry.info.Path] = true
		live[layoutPath(entry.info.Path)] = true
		if !entry.dirty || entry.info.Path == "" || entry.standIn {
			continue
		}
		if o.held[entry.info.ID] {
			keepJournal = true

			continue
		}
		if err := o.save(entry); err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	errs = o.retireRemoved(live)
	if err := o.flushFolders(); err != nil {
		errs = append(errs, err)
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	if keepJournal {
		return nil
	}

	return o.journal.reset()
}

// retireRemoved moves the files of deleted, renamed and moved documents to
// the backups, once the live documents are saved. A path that names a live
// document's file under another spelling is left alone: where the file
// system ignores case, a folder renamed only in its capitals leaves each
// document's old and new paths naming one file, the one just saved.
func (o *Orchestrator) retireRemoved(live map[string]bool) []error {
	var errs []error
	var saved []fs.FileInfo
	read := false
	for _, path := range slices.Sorted(maps.Keys(o.removed)) {
		if !live[path] {
			if !read {
				saved, read = o.project.filesAt(maps.Keys(live)), true
			}
			if !o.project.isOneOf(path, saved) {
				if err := o.project.retire(path, o.cfg.Clock()); err != nil {
					errs = append(errs, err)

					continue
				}
			}
		}
		delete(o.removed, path)
	}

	return errs
}

// flushLogged saves on the timer. A save that fails is logged and told to
// every window, which go on saying so until a save succeeds.
func (o *Orchestrator) flushLogged() {
	err := o.flush()
	if err != nil {
		o.cfg.Logger.Error("saving documents failed; edits remain in the journal", "error", err)
	}
	o.tellSaving(err)
}

func (o *Orchestrator) save(entry *documentEntry) error {
	if entry.standIn {
		return nil
	}
	if len(entry.unknown) > 0 {
		if err := o.keepUnknown(entry); err != nil {
			return err
		}
	}
	data, err := entry.document.Encode()
	if err != nil {
		return fmt.Errorf("encode %s: %w", entry.info.Name, err)
	}
	envelope := content.Envelope{
		Format:   entry.info.Format,
		Version:  entry.version,
		ID:       entry.info.ID,
		Name:     entry.info.Name,
		Revision: entry.info.Revision,
		Tags:     entry.info.Tags,
		Changed:  entry.info.Changed,
		Data:     data,
	}
	if err := o.project.writeDocument(entry.info.Path, envelope); err != nil {
		return err
	}
	if err := o.saveLayout(entry); err != nil {
		return err
	}
	entry.dirty, entry.unknown = false, nil

	return nil
}

// saveLayout writes a layered document's layout file beside it (D17). Its
// envelope carries no revision, so the file changes only when the layout
// does.
func (o *Orchestrator) saveLayout(entry *documentEntry) error {
	layout, err := model.LayoutOf(entry.document)
	if err != nil {
		return fmt.Errorf("save %s: %w", entry.info.Name, err)
	}
	if layout == nil {
		return nil
	}
	documentType, ok := o.cfg.Registry.Document(entry.info.Format)
	if !ok || documentType.Layout == nil {
		return fmt.Errorf("%w: %s has a layout but no layout format", content.ErrUnknownFormat, entry.info.Format)
	}
	envelope := content.Envelope{
		Format: documentType.Layout.Name, Version: documentType.Layout.Current, ID: entry.info.ID,
		Name: entry.info.Name, Revision: 0, Tags: nil, Changed: time.Time{}, Data: layout,
	}

	return o.project.writeDocument(layoutPath(entry.info.Path), envelope)
}

// mustMessage builds a message from a payload type defined in this program;
// encoding such a payload cannot fail.
func mustMessage(kind protocol.Kind, request uint64, payload any) protocol.Message {
	message, err := protocol.NewMessage(kind, request, payload)
	if err != nil {
		panic(err)
	}

	return message
}
