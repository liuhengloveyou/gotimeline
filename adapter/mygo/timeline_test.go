package mygo

import (
	"testing"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/interaction"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestNewStateTrackScrollResetsOnDocumentReplacement(t *testing.T) {
	doc := timeline.Document{
		ID: "first",
		Media: []timeline.Media{{ID: "voice", Duration: 10 * timeline.Second}},
		Tracks: []timeline.Track{{ID: "track", Name: "Voice", Kind: timeline.TrackAudio, Volume: 1}},
	}
	state := NewState(doc, engine.Viewport{PixelsPerSecond: 80})
	state.TrackScroll.Set(48)

	next := doc
	next.ID = "second"
	if err := state.ReplaceDocument(next); err != nil {
		t.Fatalf("ReplaceDocument() error = %v", err)
	}
	if got := state.TrackScroll.Peek(); got != 0 {
		t.Fatalf("track scroll after document replacement = %v, want 0", got)
	}
}

func TestViewBuilds(t *testing.T) {
	doc := timeline.Document{
		ID:"demo",
		Media:[]timeline.Media{{ID:"voice", Duration:20*timeline.Second}},
		Tracks:[]timeline.Track{{ID:"voice-track", Name:"Voice", Kind:timeline.TrackAudio, Volume:1, Clips:[]timeline.Clip{
			{ID:"clip-1", MediaID:"voice", Start:timeline.Second, SourceIn:0, SourceOut:4*timeline.Second, Rate:timeline.NormalRate(), Gain:1},
		}}},
	}
	view := func() { View(NewState(doc, engine.Viewport{PixelsPerSecond:80}), Options{}) }
	tester := ui.NewTester(view, 800, 260)
	if tester == nil { t.Fatal("expected tester") }
}

func TestStateInvalidatesHitIndexAcrossCommitUndoRedoAndReplace(t *testing.T) {
	doc:=timeline.Document{
		ID:"hit-index",
		Media:[]timeline.Media{{ID:"voice",Duration:20*timeline.Second}},
		Tracks:[]timeline.Track{{ID:"track",Kind:timeline.TrackAudio,Volume:1,Clips:[]timeline.Clip{
			{ID:"clip",MediaID:"voice",Start:timeline.Second,SourceIn:0,SourceOut:4*timeline.Second,Rate:timeline.NormalRate(),Gain:1},
		}}},
	}
	state:=NewState(doc,engine.Viewport{PixelsPerSecond:100})
	first:=state.cachedHitIndex(doc)
	updated,err:=editing.MoveClip(doc,"track","clip",2*timeline.Second)
	if err!=nil { t.Fatal(err) }
	if err:=state.CommitDocument(updated);err!=nil { t.Fatal(err) }
	second:=state.cachedHitIndex(updated)
	if first==second { t.Fatal("commit did not invalidate hit index") }
	undone,ok:=state.Undo()
	if !ok { t.Fatal("undo failed") }
	third:=state.cachedHitIndex(undone)
	if second==third { t.Fatal("undo did not invalidate hit index") }
	redone,ok:=state.Redo()
	if !ok { t.Fatal("redo failed") }
	fourth:=state.cachedHitIndex(redone)
	if third==fourth { t.Fatal("redo did not invalidate hit index") }
	if err:=state.ReplaceDocument(doc);err!=nil { t.Fatal(err) }
	fifth:=state.cachedHitIndex(doc)
	if fourth==fifth { t.Fatal("replace did not invalidate hit index") }
}

func TestStateGroupedTransactionPublishesPreviewAndCommitsOneUndo(t *testing.T) {
	doc := timeline.Document{
		ID: "transaction",
		Media: []timeline.Media{{ID: "voice", Duration: 20 * timeline.Second}},
		Tracks: []timeline.Track{{ID: "track", Kind: timeline.TrackAudio, Volume: 1, Clips: []timeline.Clip{
			{ID: "clip", MediaID: "voice", Start: timeline.Second, SourceIn: 0, SourceOut: 4 * timeline.Second, Rate: timeline.NormalRate(), Gain: 1},
		}}},
	}
	state := NewState(doc, engine.Viewport{PixelsPerSecond: 80})
	if err := state.BeginTransaction(); err != nil { t.Fatal(err) }
	first, err := editing.MoveClip(state.Document.Peek(), "track", "clip", 2*timeline.Second)
	if err != nil { t.Fatal(err) }
	if err := state.UpdateTransaction(first); err != nil { t.Fatal(err) }
	second, err := editing.SetClipGain(state.Document.Peek(), "track", "clip", 0.5)
	if err != nil { t.Fatal(err) }
	if err := state.UpdateTransaction(second); err != nil { t.Fatal(err) }
	if _, ok := state.Undo(); ok { t.Fatal("undo must be disabled during active transaction") }
	if err := state.CommitTransaction(); err != nil { t.Fatal(err) }
	if got := state.Document.Peek().Tracks[0].Clips[0].Gain; got != 0.5 { t.Fatalf("committed gain = %v", got) }
	restored, ok := state.Undo()
	if !ok { t.Fatal("expected one undo for grouped edits") }
	if restored.Tracks[0].Clips[0].Start != timeline.Second || restored.Tracks[0].Clips[0].Gain != 1 {
		t.Fatalf("undo did not restore grouped transaction: %+v", restored.Tracks[0].Clips[0])
	}
}

func TestStateAbortTransactionRestoresDocumentAndHitIndex(t *testing.T) {
	doc := timeline.Document{
		ID: "transaction-abort",
		Media: []timeline.Media{{ID: "voice", Duration: 20 * timeline.Second}},
		Tracks: []timeline.Track{{ID: "track", Kind: timeline.TrackAudio, Volume: 1, Clips: []timeline.Clip{
			{ID: "clip", MediaID: "voice", Start: timeline.Second, SourceIn: 0, SourceOut: 4 * timeline.Second, Rate: timeline.NormalRate(), Gain: 1},
		}}},
	}
	state := NewState(doc, engine.Viewport{PixelsPerSecond: 80})
	originalIndex := state.cachedHitIndex(doc)
	if err := state.BeginTransaction(); err != nil { t.Fatal(err) }
	updated, err := editing.MoveClip(doc, "track", "clip", 3*timeline.Second)
	if err != nil { t.Fatal(err) }
	if err := state.UpdateTransaction(updated); err != nil { t.Fatal(err) }
	if !state.AbortTransaction() { t.Fatal("expected transaction abort") }
	if got := state.Document.Peek().Tracks[0].Clips[0].Start; got != timeline.Second { t.Fatalf("aborted document start = %v", got) }
	if state.cachedHitIndex(state.Document.Peek()) == originalIndex { t.Fatal("abort did not invalidate hit index") }
	if _, ok := state.Undo(); ok { t.Fatal("aborted transaction must not create history") }
}

func TestViewOpensTargetedTrackAndClipContextMenus(t *testing.T) {
	doc := timeline.Document{
		ID: "targeted-context-menu",
		Media: []timeline.Media{{ID: "voice", Duration: 20 * timeline.Second}},
		Tracks: []timeline.Track{{ID: "voice-track", Name: "Voice", Kind: timeline.TrackAudio, Volume: 1, Clips: []timeline.Clip{
			{ID: "voice-clip", MediaID: "voice", Start: timeline.Second, SourceIn: 0, SourceOut: 4 * timeline.Second, Rate: timeline.NormalRate(), Gain: 1},
			{ID: "voice-clip-2", MediaID: "voice", Start: 7 * timeline.Second, SourceIn: 4 * timeline.Second, SourceOut: 8 * timeline.Second, Rate: timeline.NormalRate(), Gain: 1},
		}}},
	}
	state := NewState(doc, engine.Viewport{PixelsPerSecond: 80})
	tester := ui.NewTester(func() { View(state, Options{}) }, 800, 260)

	// The row's header area opens the menu for that track, not the current
	// clip selection menu attached to the whole timeline surface.
	tester.RightClickAt(ui.Point{X: 24, Y: 60})
	if menu := tester.Menu(); !slices.Contains(menu, "Mute Track") || !slices.Contains(menu, "Select Clips on Track") {
		t.Fatalf("track context menu = %v", menu)
	}
	if err := tester.ChooseMenuItem("Mute Track"); err != nil {
		t.Fatalf("choose Mute Track: %v", err)
	}
	if !state.Document.Peek().Tracks[0].Muted {
		t.Fatal("track context action did not mute the target track")
	}
	tester.RightClickAt(ui.Point{X: 24, Y: 60})
	if err := tester.ChooseMenuItem("Select Clips on Track"); err != nil {
		t.Fatalf("choose Select Clips on Track: %v", err)
	}
	if got := state.Selection.Peek().Clips; len(got) != 2 || !state.Selection.Peek().Contains(editing.ClipRef{TrackID: "voice-track", ClipID: "voice-clip-2"}) {
		t.Fatalf("track context selection = %+v", got)
	}

	// Right-clicking an unselected clip selects it before building the menu,
	// so clip commands apply to the clip under the pointer.
	tester.RightClickAt(ui.Point{X: 288, Y: 74})
	if got := state.Selection.Peek().Clips; len(got) != 2 || !state.Selection.Peek().Contains(editing.ClipRef{TrackID: "voice-track", ClipID: "voice-clip"}) {
		t.Fatalf("right-click selection = %+v", got)
	}
	if menu := tester.Menu(); !slices.Contains(menu, "Split at Playhead") || !slices.Contains(menu, "Ripple Delete Across Tracks") || !slices.Contains(menu, "Group Clips") || !slices.Contains(menu, "Link Clips") {
		t.Fatalf("clip context menu = %v", menu)
	}
	if err := tester.ChooseMenuItem("Group Clips"); err != nil {
		t.Fatalf("choose Group Clips: %v", err)
	}
	if state.Document.Peek().Tracks[0].Clips[0].GroupID == "" || state.Document.Peek().Tracks[0].Clips[0].GroupID != state.Document.Peek().Tracks[0].Clips[1].GroupID {
		t.Fatal("Group Clips context action did not group the selected clips")
	}
	tester.RightClickAt(ui.Point{X: 288, Y: 74})
	if err := tester.ChooseMenuItem("Mute Clips"); err != nil {
		t.Fatalf("choose Mute Clips: %v", err)
	}
	if !state.Document.Peek().Tracks[0].Clips[0].Muted {
		t.Fatal("clip context action did not mute the target clip")
	}
}

func TestGridSnapAnchorUsesClipStartForMovesAndPointerForTrims(t *testing.T) {
	move := interaction.Gesture{
		Mode: interaction.ModeMove,
		AnchorTime: 3 * timeline.Second,
		OriginalStart: 2 * timeline.Second,
	}
	if got, ok := gridSnapAnchor(&move, 4*timeline.Second); !ok || got != 3*timeline.Second {
		t.Fatalf("move grid anchor = %v, %v", got, ok)
	}
	trim := interaction.Gesture{Mode: interaction.ModeTrimStart}
	if got, ok := gridSnapAnchor(&trim, 4*timeline.Second); !ok || got != 4*timeline.Second {
		t.Fatalf("trim grid anchor = %v, %v", got, ok)
	}
	if got, ok := gridSnapAnchor(&move, 0); !ok || got != 0 {
		t.Fatalf("clamped move grid anchor = %v, %v", got, ok)
	}
}
