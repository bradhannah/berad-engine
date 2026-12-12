package orchestrator

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/bradhannah/berad-engine/editor/model"
	projectindex "github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// ErrRequired reports an attempt to delete or rename a document every project
// holds.
var ErrRequired = errors.New("every project holds this document")

// ErrInUse reports an edit that would remove something other documents still
// refer to.
var ErrInUse = errors.New("still in use")

// ErrGone reports an edit that would put something on an item another
// document no longer holds, such as a ground on a layer that was deleted.
var ErrGone = errors.New("no longer there")

// ErrReadOnly reports an edit to a document the engine makes, which nothing
// changes.
var ErrReadOnly = errors.New("read only")

// addRequired adds the documents every project holds that this one lacks.
// They are saved at the next save, and since their data is the same every
// time, a project reopened before then adds the same documents again. A
// read-only document is made again every time, so it is always the engine's.
func (o *Orchestrator) addRequired() error {
	for _, required := range o.cfg.Registry.Required() {
		held, holds := o.docs[required.ID]
		if holds && !required.ReadOnly {
			continue
		}
		documentType, ok := o.cfg.Registry.Document(required.Format)
		if !ok {
			return fmt.Errorf("%w: %s", ErrUnknownDocument, required.Format)
		}
		data, err := required.Data()
		if err != nil {
			return fmt.Errorf("required %s: %w", required.Name, err)
		}
		document, err := documentType.Decode(data)
		if err != nil {
			return fmt.Errorf("required %s: %w", required.Name, err)
		}
		if holds {
			o.restoreReadOnly(held, document, data)

			continue
		}
		path, standIn := o.standInFor(required.ID)
		if !standIn {
			path = documentPath(required.Format, "", required.Name, required.ID)
		}
		o.docs[required.ID] = &documentEntry{
			info: DocumentInfo{
				ID: required.ID, Name: required.Name, Format: required.Format, Revision: 0,
				Path: path, Folder: folderOf(required.Format, path), Tags: nil, Changed: time.Time{},
			},
			version:  documentType.Format.Current,
			document: document,
			dirty:    !standIn,
			standIn:  standIn,
			unknown:  nil,
		}
		o.cfg.Logger.Info("added a document every project holds", "name", required.Name)
	}

	return nil
}

// startProject adds the documents every project holds, then runs the
// starters, which read them.
func (o *Orchestrator) startProject() error {
	if err := o.addRequired(); err != nil {
		return err
	}

	return o.runStarters()
}

// runStarters runs each plug-in's starters, which make a project's first
// documents of some kind once (increment 71): what a starter adds is held
// under its fixed ID unless the project already holds that, and what it
// changes replaces the document held. All are saved at the next save.
func (o *Orchestrator) runStarters() error {
	for _, starter := range o.cfg.Registry.Starters() {
		started, err := starter.Run(heldDocuments{orchestrator: o})
		if err != nil {
			return fmt.Errorf("start %s: %w", starter.Name, err)
		}
		for _, add := range started.Add {
			if _, holds := o.docs[add.ID]; holds {
				continue
			}
			documentType, ok := o.cfg.Registry.Document(add.Document.Format())
			if !ok {
				return fmt.Errorf("start %s: %w: %s", starter.Name, ErrUnknownDocument, add.Document.Format())
			}
			path := documentPath(add.Document.Format(), "", add.Name, add.ID)
			o.docs[add.ID] = &documentEntry{
				info: DocumentInfo{
					ID: add.ID, Name: add.Name, Format: add.Document.Format(), Revision: 0, Path: path,
					Folder: folderOf(add.Document.Format(), path), Tags: nil, Changed: time.Time{},
				},
				version:  documentType.Format.Current,
				document: add.Document,
				dirty:    true,
				standIn:  false,
				unknown:  nil,
			}
			o.cfg.Logger.Info("made one of a project's first documents", "starter", starter.Name, "name", add.Name)
		}
		for documentID, changed := range started.Change {
			if entry, holds := o.docs[documentID]; holds {
				entry.document, entry.dirty = changed, true
			}
		}
	}

	return nil
}

// heldDocuments shows a starter the project's documents.
type heldDocuments struct {
	orchestrator *Orchestrator
}

// Document returns a document the project holds.
//
//nolint:ireturn // Documents are polymorphic.
func (h heldDocuments) Document(documentID ids.ULID) (model.Document, bool) {
	entry, ok := h.orchestrator.docs[documentID]
	if !ok {
		return nil, false
	}

	return entry.document, true
}

// OfFormat lists the documents of a format, in the order of their IDs.
func (h heldDocuments) OfFormat(format string) []ids.ULID {
	var listed []ids.ULID
	for documentID, entry := range h.orchestrator.docs {
		if entry.info.Format == format {
			listed = append(listed, documentID)
		}
	}
	slices.SortFunc(listed, func(a, b ids.ULID) int { return a.Compare(b) })

	return listed
}

// restoreReadOnly puts back the engine's data for a read-only document whose
// saved copy differs, keeping its folder and tags.
func (o *Orchestrator) restoreReadOnly(held *documentEntry, document model.Document, data json.RawMessage) {
	saved, err := held.document.Encode()
	if err == nil && string(saved) == string(data) {
		return
	}
	held.document = document
	held.dirty = true
	o.cfg.Logger.Info("restored a document the engine makes", "name", held.info.Name)
}

// refuseReadOnly refuses any edit to a document the engine makes.
func (o *Orchestrator) refuseReadOnly(documentID ids.ULID) error {
	if !o.cfg.Registry.IsReadOnly(documentID) {
		return nil
	}
	name := documentID.String()
	if entry, ok := o.docs[documentID]; ok {
		name = entry.info.Name
	}

	return fmt.Errorf("%w: %s is the engine's and never changes", ErrReadOnly, name)
}

// refuseRequired refuses deleting or renaming a document every project holds.
func (o *Orchestrator) refuseRequired(documentID ids.ULID) error {
	if !o.cfg.Registry.IsRequired(documentID) {
		return nil
	}
	name := documentID.String()
	if entry, ok := o.docs[documentID]; ok {
		name = entry.info.Name
	}

	return fmt.Errorf("%w: %s", ErrRequired, name)
}

// checkRemoval refuses an edit that would remove items other documents still
// refer to, naming the documents that use them. A part, such as a sprite's
// tile, is named by the document it is part of.
func (o *Orchestrator) checkRemoval(
	documentID ids.ULID, document model.Document, remover model.Remover, args json.RawMessage,
) error {
	items, err := remover.Removes(document, args)
	if err != nil {
		return fmt.Errorf("removes: %w", err)
	}
	var users []string
	for _, item := range items {
		users = o.users(documentID, item, users)
	}
	if len(users) > 0 {
		return fmt.Errorf("%w: used by %s", ErrInUse, strings.Join(users, ", "))
	}

	return nil
}

// refuseKept refuses deleting a document that is kept while used, naming
// the documents that still refer to it.
func (o *Orchestrator) refuseKept(documentID ids.ULID, document model.Document) error {
	kept, ok := document.(model.KeptWhileUsed)
	if !ok || !kept.KeptWhileUsed() {
		return nil
	}
	if users := o.users(documentID, "", nil); len(users) > 0 {
		return fmt.Errorf("%w: used by %s", ErrInUse, strings.Join(users, ", "))
	}

	return nil
}

// users adds the names of the documents that refer to a document, or to one
// item in it, to a list. A part is named by the document it is part of.
func (o *Orchestrator) users(documentID ids.ULID, item string, users []string) []string {
	question := protocol.Query{Question: protocol.QuestionWhereUsed, Document: documentID, Item: item}
	for _, use := range o.whereUsed(question) {
		name := use.Name
		if container := o.containerOf(use.Document); !container.IsZero() {
			if entry, ok := o.docs[container]; ok {
				name = entry.info.Name
			}
		}
		if !slices.Contains(users, name) {
			users = append(users, name)
		}
	}

	return users
}

// checkNeeds refuses an edit that would put something on items another
// document no longer holds, naming them.
func (o *Orchestrator) checkNeeds(document model.Document, needer model.Needer, args json.RawMessage) error {
	needs, err := needer.Needs(document, args)
	if err != nil {
		return fmt.Errorf("needs: %w", err)
	}

	return o.refuseGone(needs)
}

// checkMade refuses making a document that keeps something on items
// another document no longer holds: a floor that was deleted, then a layer
// its cells are on, comes back by the undo of its deletion only once the
// layer is back. A new document names nothing that is gone.
func (o *Orchestrator) checkMade(args json.RawMessage) error {
	var create projectindex.DocumentArgs
	if err := json.Unmarshal(args, &create); err != nil {
		return fmt.Errorf("%w: %w", model.ErrArgs, err)
	}
	documentType, ok := o.cfg.Registry.Document(create.Format)
	if !ok {
		return nil
	}
	document, err := documentType.DecodeWithLayout(create.Data, create.Layout)
	if err != nil {
		return fmt.Errorf("%w: %w", model.ErrArgs, err)
	}
	if dependent, ok := document.(model.Dependent); ok {
		return o.refuseGone(dependent.Needs())
	}

	return nil
}

// refuseGone refuses for the items, of those named, that their document no
// longer holds, naming them. A document that is not in the project, or
// that cannot say what it holds, refuses nothing.
func (o *Orchestrator) refuseGone(needs []model.Reference) error {
	var gone []string
	for _, need := range needs {
		entry, found := o.docs[need.Document]
		if !found {
			continue
		}
		if holder, ok := entry.document.(model.Holder); ok && !holder.Holds(need.Item) {
			gone = append(gone, need.Label+" of "+entry.info.Name)
		}
	}
	if len(gone) > 0 {
		return fmt.Errorf("%w: %s", ErrGone, strings.Join(gone, ", "))
	}

	return nil
}

// refuses reports why an edit may not be applied to a document as things
// stand: it would remove something still in use, put something on what is
// gone, or make a document that keeps something on what is gone.
func (o *Orchestrator) refuses(
	documentID ids.ULID, document model.Document, kind model.EditKind, args json.RawMessage,
) error {
	if remover, ok := kind.(model.Remover); ok {
		if err := o.checkRemoval(documentID, document, remover, args); err != nil {
			return err
		}
	}
	if needer, ok := kind.(model.Needer); ok {
		return o.checkNeeds(document, needer, args)
	}
	if isIndex(documentID) && kind.Name() == projectindex.CreateEdit {
		return o.checkMade(args)
	}

	return nil
}

// refusedStep reports a step whose undo or redo would remove something
// still in use, or put something on what is gone. Undo and redo check
// before changing anything, so a refused step stays where it was and can
// be tried again once nothing stands in its way.
func (o *Orchestrator) refusedStep(actions []action, undoing bool) error {
	for _, step := range actions {
		editName, args := step.edit, step.forward
		if undoing {
			editName, args = step.inverseEdit(), step.back
		}
		kind, known := o.cfg.Registry.Edit(editName)
		entry, found := o.docs[step.document]
		if !known || !found {
			continue
		}
		if err := o.refuses(step.document, entry.document, kind, args); err != nil {
			return fmt.Errorf("%s refused: %w", editName, err)
		}
	}

	return nil
}
