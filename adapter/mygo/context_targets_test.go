package mygo

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestBuildTrackContextTargetsFollowVariableRowsAndScroll(t *testing.T) {
	doc := timeline.Document{Tracks: []timeline.Track{
		{ID: "one", Height: 80},
		{ID: "two", Height: 120},
	}}
	got := buildTrackContextTargets(doc, 10, 28, nil)
	if len(got) != 2 {
		t.Fatalf("target count = %d, want 2", len(got))
	}
	if got[0].Top != 18 || got[0].Height != 80 {
		t.Fatalf("first target = %+v", got[0])
	}
	if got[1].Top != 98 || got[1].Height != 120 {
		t.Fatalf("second target = %+v", got[1])
	}
}

func TestBuildClipContextTargetsMatchPaintedClipGeometry(t *testing.T) {
	doc := timeline.Document{
		ID: "context-targets",
		Media: []timeline.Media{{ID: "voice", Duration: 20 * timeline.Second}},
		Tracks: []timeline.Track{
			{ID: "one", Height: 80, Kind: timeline.TrackAudio, Volume: 1, Clips: []timeline.Clip{
				{ID: "visible", MediaID: "voice", Start: timeline.Second, SourceIn: 0, SourceOut: 3 * timeline.Second, Rate: timeline.NormalRate(), Gain: 1},
				{ID: "after", MediaID: "voice", Start: 9 * timeline.Second, SourceIn: 0, SourceOut: 500 * timeline.Millisecond, Rate: timeline.NormalRate(), Gain: 1},
			}},
			{ID: "two", Height: 100, Kind: timeline.TrackAudio, Volume: 1, Clips: []timeline.Clip{
				{ID: "second-row", MediaID: "voice", Start: 2 * timeline.Second, SourceIn: 0, SourceOut: 2 * timeline.Second, Rate: timeline.NormalRate(), Gain: 1},
			}},
			{ID: "hidden", Height: 72, Hidden: true, Kind: timeline.TrackAudio, Volume: 1, Clips: []timeline.Clip{
				{ID: "not-shown", MediaID: "voice", Start: timeline.Second, SourceIn: 0, SourceOut: timeline.Second, Rate: timeline.NormalRate(), Gain: 1},
			}},
		},
	}
	viewport := engine.Viewport{Origin: 0, OriginX: 0, PixelsPerSecond: 100}
	got := buildClipContextTargets(doc, viewport, 10, 800, 168, 28, 29, 34, nil)
	if len(got) != 2 {
		t.Fatalf("target count = %d, want 2: %+v", len(got), got)
	}
	if got[0].Ref != (editing.ClipRef{TrackID: "one", ClipID: "visible"}) {
		t.Fatalf("first target ref = %+v", got[0].Ref)
	}
	if got[0].Left != 268 || got[0].Top != 47 || got[0].Width != 300 || got[0].Height != 34 {
		t.Fatalf("first target geometry = %+v", got[0])
	}
	if got[1].Ref != (editing.ClipRef{TrackID: "two", ClipID: "second-row"}) || got[1].Top != 127 {
		t.Fatalf("second target = %+v", got[1])
	}
}
