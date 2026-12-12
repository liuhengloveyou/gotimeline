package mygo

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/engine"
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
