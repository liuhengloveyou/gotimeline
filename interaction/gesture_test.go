package interaction

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func gestureDocument() timeline.Document {
	return timeline.Document{
		ID:"doc",
		Media:[]timeline.Media{{ID:"media", Duration:20*timeline.Second}},
		Tracks:[]timeline.Track{{ID:"track", Kind:timeline.TrackAudio, Volume:1, Clips:[]timeline.Clip{
			{ID:"clip", MediaID:"media", Start:2*timeline.Second, SourceIn:0, SourceOut:4*timeline.Second, Rate:timeline.NormalRate(), Gain:1},
		}}},
	}
}

func TestMoveGesturePreviewAndCommit(t *testing.T) {
	doc := gestureDocument()
	vp := engine.Viewport{PixelsPerSecond:100}
	layout := engine.HitLayout{RulerHeight:24, TrackHeight:60, ClipTop:12, ClipHeight:32, EdgeTolerance:4}
	g, err := Begin(doc, vp, layout, 300, 45)
	if err != nil { t.Fatal(err) }
	if g.Mode != ModeMove { t.Fatalf("mode = %v, want move", g.Mode) }
	if err := g.Update(vp, 500, nil, 0); err != nil { t.Fatal(err) }
	if g.PreviewStart != 4*timeline.Second { t.Fatalf("preview start = %d", g.PreviewStart) }
	updated, _, _, err := g.Commit(doc)
	if err != nil { t.Fatal(err) }
	if updated.Tracks[0].Clips[0].Start != 4*timeline.Second { t.Fatal("move was not committed") }
	if doc.Tracks[0].Clips[0].Start != 2*timeline.Second { t.Fatal("gesture mutated original document") }
}

func TestTrimEndGesture(t *testing.T) {
	doc := gestureDocument()
	vp := engine.Viewport{PixelsPerSecond:100}
	layout := engine.HitLayout{RulerHeight:24, TrackHeight:60, ClipTop:12, ClipHeight:32, EdgeTolerance:4}
	g, err := Begin(doc, vp, layout, 600, 45)
	if err != nil { t.Fatal(err) }
	if g.Mode != ModeTrimEnd { t.Fatalf("mode = %v, want trim end", g.Mode) }
	if err := g.Update(vp, 500, nil, 0); err != nil { t.Fatal(err) }
	updated, _, _, err := g.Commit(doc)
	if err != nil { t.Fatal(err) }
	if updated.Tracks[0].Clips[0].SourceOut != 3*timeline.Second { t.Fatalf("source out = %d", updated.Tracks[0].Clips[0].SourceOut) }
}

func TestBeginKeepsLockedClipSelectableButIdle(t *testing.T) {
	doc := gestureDocument()
	doc.Tracks[0].Locked = true
	vp := engine.Viewport{PixelsPerSecond: 100}
	layout := engine.HitLayout{RulerHeight: 24, TrackHeight: 60, ClipTop: 12, ClipHeight: 32, EdgeTolerance: 4}
	g, err := Begin(doc, vp, layout, 300, 45)
	if err != nil {
		t.Fatal(err)
	}
	if g.ClipID != "clip" || g.Mode != ModeIdle {
		t.Fatalf("locked clip gesture = %+v, want selectable idle gesture", g)
	}
}
