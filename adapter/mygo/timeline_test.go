package mygo

import (
	"testing"

	"github.com/egoist/mygo/ui"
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
