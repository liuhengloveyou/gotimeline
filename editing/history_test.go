package editing

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestHistoryUndoRedoAndBranch(t *testing.T) {
	initial := sampleDocument()
	h, err := NewHistory(initial, 4)
	if err != nil { t.Fatal(err) }
	first, err := MoveClip(initial, "track", "a", timeline.Second)
	if err != nil { t.Fatal(err) }
	if err := h.Commit(first); err != nil { t.Fatal(err) }
	second, err := MoveClip(first, "track", "a", timeline.Second/2)
	if err != nil { t.Fatal(err) }
	if err := h.Commit(second); err != nil { t.Fatal(err) }
	got, ok := h.Undo()
	if !ok || got.Tracks[0].Clips[0].Start != timeline.Second { t.Fatal("undo did not restore first edit") }
	branch, err := MoveClip(got, "track", "a", timeline.Second/4)
	if err != nil { t.Fatal(err) }
	if err := h.Commit(branch); err != nil { t.Fatal(err) }
	if h.CanRedo() { t.Fatal("new commit should discard redo branch") }
}

func TestHistoryBounded(t *testing.T) {
	doc := sampleDocument()
	h, err := NewHistory(doc, 2)
	if err != nil { t.Fatal(err) }
	for _, start := range []timeline.Time{timeline.Second/4, timeline.Second/2, 3*timeline.Second/4} {
		next, err := MoveClip(doc, "track", "a", start)
		if err != nil { t.Fatal(err) }
		if err := h.Commit(next); err != nil { t.Fatal(err) }
		doc = next
	}
	if !h.CanUndo() { t.Fatal("expected undo after commits") }
	h.Undo()
	if h.CanUndo() { t.Fatal("oldest state should have been evicted") }
}
