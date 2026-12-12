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
}

func NewHistory(initial timeline.Document, limit int) (*History, error) {
	if err := initial.Validate(); err != nil { return nil, err }
	if limit < 1 { return nil, errors.New("history limit must be positive") }
	return &History{states:[]timeline.Document{cloneDocument(initial)}, limit:limit}, nil
}

// Current returns an independent copy of the current document.
func (h *History) Current() timeline.Document {
	if h == nil || len(h.states) == 0 { return timeline.Document{} }
	return cloneDocument(h.states[h.cursor])
}

func (h *History) CanUndo() bool { return h != nil && h.cursor > 0 }
func (h *History) CanRedo() bool { return h != nil && h.cursor+1 < len(h.states) }

// Commit adds one user-visible edit. Call once per completed gesture, not for
// each pointer-move preview. Committing after Undo discards the redo branch.
func (h *History) Commit(next timeline.Document) error {
	if h == nil { return errors.New("history is nil") }
	if err := next.Validate(); err != nil { return err }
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

func (h *History) Undo() (timeline.Document, bool) {
	if !h.CanUndo() { return h.Current(), false }
	h.cursor--
	return h.Current(), true
}

func (h *History) Redo() (timeline.Document, bool) {
	if !h.CanRedo() { return h.Current(), false }
	h.cursor++
	return h.Current(), true
}
