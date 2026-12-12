// Package model defines the editor's document and edit seams: what a document
// is, what an edit kind must do, and the shared contract every edit kind meets.
package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/bradhannah/berad-engine/engine/content"
	"github.com/bradhannah/berad-engine/engine/ids"
)

// ErrWrongDocument reports an edit applied to a document of another format.
var ErrWrongDocument = errors.New("edit does not apply to this document")

// ErrArgs reports invalid edit arguments.
var ErrArgs = errors.New("invalid edit arguments")

// ErrUndoContract reports an edit kind whose undo does not restore the document.
var ErrUndoContract = errors.New("undo did not restore the document")

// Document is an editable document held in memory.
type Document interface {
	// Format names the document's content format.
	Format() string
	// Encode returns the document's saved data.
	Encode() (json.RawMessage, error)
	// Clone returns an independent copy.
	Clone() Document
}

// DocumentType registers a document format and how to read it. Layout, when
// set, is the format of the layout file a Layered document keeps beside its
// own.
type DocumentType struct {
	Format content.Format
	Decode func(data json.RawMessage) (Document, error)
	Layout *content.Format
	// Prepare, when set, completes a new document's data before it is
	// created, such as giving its parts permanent IDs (D4).
	Prepare func(data json.RawMessage, newID IDSource) (json.RawMessage, error)
}

// Layered is implemented by documents that save their layout, such as where
// a workflow's nodes sit, in a file of its own beside the document, so moving
// things never shows up as a change to the logic (D17).
type Layered interface {
	EncodeLayout() (json.RawMessage, error)
	DecodeLayout(data json.RawMessage) error
}

// LayoutOf returns a document's layout data, or nil for a document that has
// none.
func LayoutOf(document Document) (json.RawMessage, error) {
	layered, ok := document.(Layered)
	if !ok {
		return nil, nil
	}
	data, err := layered.EncodeLayout()
	if err != nil {
		return nil, fmt.Errorf("encode layout: %w", err)
	}

	return data, nil
}

// DecodeWithLayout reads a document and, when given, its layout.
//
//nolint:ireturn // Documents are polymorphic.
func (t DocumentType) DecodeWithLayout(data, layout json.RawMessage) (Document, error) {
	document, err := t.Decode(data)
	if err != nil {
		return nil, err
	}
	layered, ok := document.(Layered)
	if !ok || len(layout) == 0 {
		return document, nil
	}
	if err := layered.DecodeLayout(layout); err != nil {
		return nil, fmt.Errorf("decode layout: %w", err)
	}

	return document, nil
}

// Applied describes what an applied edit changed.
type Applied struct {
	// Inverse is the argument set that undoes the edit. It is applied with
	// InverseEdit, or with the same edit kind when InverseEdit is empty.
	Inverse json.RawMessage
	// InverseEdit names the edit kind that applies Inverse, for edits whose
	// opposite is a different kind (adding versus removing an anchor).
	InverseEdit string
	// Touched lists the items the edit changed, for detecting undo clashes.
	Touched []string
	// Covers lists documents whose whole content the edit creates or removes.
	// Undoing it clashes with any later change to them from another window.
	Covers []ids.ULID
}

// EditKind is one kind of change. Apply must either change the document and
// succeed, or leave it untouched and fail.
type EditKind interface {
	// Name identifies the edit kind, unique across all plug-ins.
	Name() string
	// Format names the document format the edit applies to.
	Format() string
	// Apply changes the document in place.
	Apply(document Document, args json.RawMessage) (Applied, error)
}

// IDSource supplies new permanent IDs.
type IDSource func() (ids.ULID, error)

// Preparer is implemented by edit kinds whose arguments need values only the
// orchestrator can supply, such as new permanent IDs (D4). The orchestrator
// prepares the arguments before applying them, then journals and broadcasts
// the prepared arguments, so every copy applies exactly the same change.
// Preparing arguments that are already complete must leave them unchanged, so
// redo applies the original change again.
type Preparer interface {
	Prepare(document Document, args json.RawMessage, newID IDSource) (json.RawMessage, error)
}

// Reference is a link from one document to another document or to an item
// inside it, such as an anchor on a floor.
type Reference struct {
	// Document is the document referred to.
	Document ids.ULID
	// Item names an item inside it; empty refers to the whole document.
	Item string
	// Label says where the reference is, for where-used lists.
	Label string
}

// AudioLibraryID is the ID the project's audio library goes by. The library
// keeps berad-audio's own files rather than being a document (D11), but a
// reference to one of its cues names it, with the cue's ID as the Item, and
// so do its edits in undo histories. Its time part is zero, so no generated
// ID ever equals it.
func AudioLibraryID() ids.ULID { return ids.MustParse("00000000000000000000000001") }

// Kinded is implemented by documents made as one kind of their format,
// which never changes, such as a workflow made as an NPC behaviour or a zone
// loop; the project index lists each document's kind.
type Kinded interface {
	Kind() string
}

// KindOf returns a document's kind, or "" for a document of a format with
// no kinds.
func KindOf(document Document) string {
	if kinded, ok := document.(Kinded); ok {
		return kinded.Kind()
	}

	return ""
}

// Referencer is implemented by documents that refer to others, so deleting
// something can show where it is used.
type Referencer interface {
	References() []Reference
}

// KeptWhileUsed is implemented by documents that are not deleted while
// another document refers to them, such as a palette that tiles are painted
// with: each reference is removed first.
type KeptWhileUsed interface {
	KeptWhileUsed() bool
}

// Container is implemented by documents that list other documents as their
// parts, such as a zone listing its floors. A part's name must be unique among
// the parts of its container; other documents' names are unique within their
// format.
type Container interface {
	Parts() []ids.ULID
}

// Remover is implemented by edit kinds that remove items other documents may
// refer to, such as a palette's shade that tiles are painted with. It names
// the items the edit would remove, as references name them. The orchestrator
// refuses the edit, and an undo or redo that would apply it, while another
// document refers to any of them.
type Remover interface {
	Removes(document Document, args json.RawMessage) ([]string, error)
}

// Needer is implemented by edit kinds that put something in a document that
// belongs to an item of another document, such as a ground on one of the
// project's layers. It names those items, as references name them, each
// with a Label that says what it is. The orchestrator refuses the edit, and
// an undo or redo that would apply it, while the document named does not
// hold one of them: the other half of Remover, so what is used is not taken
// out and nothing is put on what has been.
type Needer interface {
	Needs(document Document, args json.RawMessage) ([]Reference, error)
}

// Holder is implemented by documents that can say whether they hold an item
// a reference names, such as a project's layers asked for one layer.
type Holder interface {
	Holds(item string) bool
}

// Dependent is implemented by documents that keep something on items of
// another document, such as a floor's cells on the project's layers. It
// names those items as a Needer does. The orchestrator refuses to make such
// a document, as the undo of deleting it does, while the document named
// does not hold one of them: a document does not come back on what was
// taken out while it was gone.
type Dependent interface {
	Needs() []Reference
}

// Upgrader is implemented by edit kinds whose arguments meant something
// else to an editor built before. It brings arguments journalled by that
// editor up to date, so that replaying them leaves the document as that
// editor left it; journal is the version of the journal's entry. Arguments
// that need no change are returned as they are.
type Upgrader interface {
	Upgrade(args json.RawMessage, journal int) (json.RawMessage, error)
}

// RequiredDocument is a document every project holds, with a fixed ID, such
// as the art settings. The orchestrator adds it, from Data, to a project
// that lacks it when the project opens, before replaying the journal, and
// refuses to delete or rename it. Data must be the same every time, so a
// project reopened after a crash adds the same document again. A ReadOnly
// document, such as Default, is always the engine's: the orchestrator makes
// it from Data whenever the project opens and refuses every edit to it.
type RequiredDocument struct {
	ID       ids.ULID
	Format   string
	Name     string
	Data     func() (json.RawMessage, error)
	ReadOnly bool
}

// Starter makes a project's first documents of some kind, once (increment
// 71): the definitions a project starts with are made from the built-in
// stand-ins, and are then the project's own, to rename or delete. The
// orchestrator runs every starter when a project opens, after it has added
// the documents every project holds and before it replays the journal. A
// starter keeps its own record of having run, in a document every project
// holds, and does nothing once it has. What it returns must be the same
// every time for the same files, so a project reopened after a crash is
// started the same way again.
type Starter struct {
	Name string
	Run  func(project Held) (Started, error)
}

// Held is a project's documents as a starter reads them. It must not
// change a document it is shown; it returns a changed copy instead.
type Held interface {
	Document(id ids.ULID) (Document, bool)
	OfFormat(format string) []ids.ULID
}

// Started is what a starter makes: documents to add, each under a fixed ID,
// and documents the project already holds, changed.
type Started struct {
	Add    []StartedDocument
	Change map[ids.ULID]Document
}

// StartedDocument is a document a starter adds. One the project already
// holds under that ID is left as it is.
type StartedDocument struct {
	ID       ids.ULID
	Name     string
	Document Document
}

// Pickable is implemented by documents that hold things a pick on map can
// choose, such as a floor holding anchors.
type Pickable interface {
	CanPick(what string) bool
}

// Lookup returns the edit kind with a name, for VerifyUndo to apply inverses
// that use a different kind.
type Lookup func(name string) (EditKind, bool)

// VerifyUndo checks the shared contract every edit kind must meet: applying an
// edit and then applying its inverse restores exactly the same data. The
// document itself is not modified.
func VerifyUndo(document Document, kind EditKind, args json.RawMessage, lookup Lookup) error {
	before, err := encodeAll(document)
	if err != nil {
		return fmt.Errorf("encode before: %w", err)
	}
	working := document.Clone()
	applied, err := kind.Apply(working, args)
	if err != nil {
		return fmt.Errorf("apply %s: %w", kind.Name(), err)
	}
	inverse := kind
	if applied.InverseEdit != "" {
		found, ok := lookup(applied.InverseEdit)
		if !ok {
			return fmt.Errorf("%w: %s has unknown inverse %s", ErrUndoContract, kind.Name(), applied.InverseEdit)
		}
		inverse = found
	}
	if _, err := inverse.Apply(working, applied.Inverse); err != nil {
		return fmt.Errorf("apply inverse of %s: %w", kind.Name(), err)
	}
	after, err := encodeAll(working)
	if err != nil {
		return fmt.Errorf("encode after: %w", err)
	}
	if !bytes.Equal(before, after) {
		return fmt.Errorf("%w: %s", ErrUndoContract, kind.Name())
	}

	return nil
}

// encodeAll returns a document's data followed by its layout, if it has one,
// so the undo contract covers both.
func encodeAll(document Document) ([]byte, error) {
	data, err := document.Encode()
	if err != nil {
		return nil, fmt.Errorf("encode: %w", err)
	}
	layout, err := LayoutOf(document)
	if err != nil {
		return nil, err
	}

	return append(append(data, '\n'), layout...), nil
}
