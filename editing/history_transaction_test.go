package editing

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestHistoryTransactionCommitsMultipleUpdatesAsOneUndo(t *testing.T) {
	initial := sampleDocument()
	h, err := NewHistory(initial, 10)
	if err != nil { t.Fatal(err) }
	if err := h.BeginTransaction(); err != nil { t.Fatal(err) }
	first, err := SetClipTiming(h.Current(), "track", "a", ClipTiming{
		Start: timeline.Second, SourceIn: 0, SourceOut: 5*timeline.Second, Rate: timeline.NormalRate(),
	})
	if err != nil { t.Fatal(err) }
	if err := h.UpdateTransaction(first); err != nil { t.Fatal(err) }
	second, err := SetClipGain(h.Current(), "track", "a", 0.5)
	if err != nil { t.Fatal(err) }
	if err := h.UpdateTransaction(second); err != nil { t.Fatal(err) }
	if _, ok := h.Undo(); ok { t.Fatal("undo must be disabled while a transaction is active") }
	if err := h.CommitTransaction(); err != nil { t.Fatal(err) }
	if !h.CanUndo() { t.Fatal("committed transaction should create one undo step") }
	restored, ok := h.Undo()
	if !ok { t.Fatal("expected undo") }
	if restored.Tracks[0].Clips[0].Start != initial.Tracks[0].Clips[0].Start || restored.Tracks[0].Clips[0].Gain != initial.Tracks[0].Clips[0].Gain {
		t.Fatalf("single undo did not restore transaction base: %+v", restored.Tracks[0].Clips[0])
	}
}

func TestHistoryTransactionAbortAndNoop(t *testing.T) {
	initial := sampleDocument()
	h, err := NewHistory(initial, 10)
	if err != nil { t.Fatal(err) }
	if err := h.BeginTransaction(); err != nil { t.Fatal(err) }
	changed, err := SetClipGain(h.Current(), "track", "a", 0.25)
	if err != nil { t.Fatal(err) }
	if err := h.UpdateTransaction(changed); err != nil { t.Fatal(err) }
	restored, ok := h.AbortTransaction()
	if !ok { t.Fatal("expected abort") }
	if restored.Tracks[0].Clips[0].Gain != 1 || h.CanUndo() { t.Fatal("abort should restore base without history entry") }
	if err := h.BeginTransaction(); err != nil { t.Fatal(err) }
	if err := h.CommitTransaction(); err != nil { t.Fatal(err) }
	if h.CanUndo() { t.Fatal("no-op transaction should not create history entry") }
}

func TestHistoryRejectsInvalidTransactionUpdateAndNestedBegin(t *testing.T) {
	h, err := NewHistory(sampleDocument(), 10)
	if err != nil { t.Fatal(err) }
	if err := h.BeginTransaction(); err != nil { t.Fatal(err) }
	if err := h.BeginTransaction(); err == nil { t.Fatal("expected nested transaction rejection") }
	invalid := sampleDocument()
	invalid.Tracks[0].Clips[0].Gain = -1
	if err := h.UpdateTransaction(invalid); err == nil { t.Fatal("expected invalid update rejection") }
	if _, ok := h.AbortTransaction(); !ok { t.Fatal("expected abort") }
}
