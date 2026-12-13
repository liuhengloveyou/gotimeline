package editing

import (
	"errors"
	"reflect"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// History stores validated document snapshots. The first implementation uses
// bounded snapshots for correctness; command deltas can replace it once edit
// operations and document sizes are benchmarked.
type History struct {
	states []timeline.Document
	cursor int
	limit int

	transactionActive bool
	transactionBase timeline.Document
	transactionWorking timeline.Document
}

func NewHistory(initial timeline.Document, limit int) (*History, error) {
	if err := initial.Validate(); err != nil { return nil, err }
	if limit < 1 { return nil, errors.New("history limit must be positive") }
	return &History{states:[]timeline.Document{cloneDocument(initial)}, limit:limit}, nil
}

// Current returns an independent copy of the current document.
func (h *History) Current() timeline.Document {
	if h == nil || len(h.states) == 0 { return timeline.Document{} }
	if h.transactionActive { return cloneDocument(h.transactionWorking) }
	return cloneDocument(h.states[h.cursor])
}

func (h *History) CanUndo() bool { return h != nil && !h.transactionActive && h.cursor > 0 }
func (h *History) CanRedo() bool { return h != nil && !h.transactionActive && h.cursor+1 < len(h.states) }

// Commit adds one user-visible edit. Call once per completed gesture, not for
// each pointer-move preview. Committing after Undo discards the redo branch.
func (h *History) Commit(next timeline.Document) error {
	if h == nil { return errors.New("history is nil") }
	if h.transactionActive { return errors.New("cannot commit outside an active history transaction") }
	if err := next.Validate(); err != nil { return err }
	return h.appendSnapshot(next)
}

func (h *History) appendSnapshot(next timeline.Document) error {
	current := h.states[h.cursor]
	if reflect.DeepEqual(current, next) { return nil }
	h.states = h.states[:h.cursor+1]
	h.states = append(h.states, cloneDocument(next))
	h.cursor++
	if len(h.states) > h.limit {
		drop := len(h.states)-h.limit
		h.states = append([]timeline.Document(nil), h.states[drop:]...)
		h.cursor -= drop
	}
	return nil
}

// BeginTransaction starts a grouped edit. Intermediate documents are visible
// through Current but do not add history entries until CommitTransaction.
func (h *History) BeginTransaction() error {
	if h == nil { return errors.New("history is nil") }
	if h.transactionActive { return errors.New("history transaction is already active") }
	h.transactionBase = cloneDocument(h.states[h.cursor])
	h.transactionWorking = cloneDocument(h.states[h.cursor])
	h.transactionActive = true
	return nil
}

// UpdateTransaction publishes a validated intermediate document without
// creating an undo step.
func (h *History) UpdateTransaction(next timeline.Document) error {
	if h == nil || !h.transactionActive { return errors.New("no active history transaction") }
	if err := next.Validate(); err != nil { return err }
	h.transactionWorking = cloneDocument(next)
	return nil
}

// CommitTransaction records all intermediate edits as one undoable snapshot.
func (h *History) CommitTransaction() error {
	if h == nil || !h.transactionActive { return errors.New("no active history transaction") }
	next := cloneDocument(h.transactionWorking)
	h.transactionActive = false
	h.transactionBase = timeline.Document{}
	h.transactionWorking = timeline.Document{}
	return h.appendSnapshot(next)
}

// AbortTransaction discards all intermediate edits and restores the base.
func (h *History) AbortTransaction() (timeline.Document, bool) {
	if h == nil || !h.transactionActive { return timeline.Document{}, false }
	base := cloneDocument(h.transactionBase)
	h.transactionActive = false
	h.transactionBase = timeline.Document{}
	h.transactionWorking = timeline.Document{}
	return base, true
}

func (h *History) TransactionActive() bool {
	return h != nil && h.transactionActive
}

func (h *History) Undo() (timeline.Document, bool) {
	if h == nil || h.transactionActive { return h.Current(), false }
	if !h.CanUndo() { return h.Current(), false }
	h.cursor--
	return h.Current(), true
}

func (h *History) Redo() (timeline.Document, bool) {
	if h == nil || h.transactionActive { return h.Current(), false }
	if !h.CanRedo() { return h.Current(), false }
	h.cursor++
	return h.Current(), true
}
