package engine

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestHitTestClipRegions(t *testing.T) {
	doc := timeline.Document{
		Tracks: []timeline.Track{{ID:"voice", Kind:timeline.TrackAudio, Clips:[]timeline.Clip{
			{ID:"clip", Start:2*timeline.Second, SourceIn:0, SourceOut:4*timeline.Second, Rate:timeline.NormalRate()},
		}}},
	}
	vp := Viewport{PixelsPerSecond:100}
	layout := HitLayout{RulerHeight:24, TrackHeight:60, ClipTop:12, ClipHeight:32, EdgeTolerance:5}
	tests := []struct{x,y float64; kind HitKind}{
		{200, 45, HitClipStart},
		{300, 45, HitClip},
		{600, 45, HitClipEnd},
		{700, 45, HitTrack},
		{50, 10, HitRuler},
	}
	for _, tt := range tests {
		got, err := HitTest(doc, vp, tt.x, tt.y, layout)
		if err != nil { t.Fatal(err) }
		if got.Kind != tt.kind { t.Errorf("HitTest(%v,%v) = %v, want %v", tt.x, tt.y, got.Kind, tt.kind) }
	}
}

func TestHitTestSkipsHiddenTrackClips(t *testing.T) {
	doc := timeline.Document{Tracks: []timeline.Track{{ID:"hidden", Kind:timeline.TrackAudio, Hidden:true, Clips:[]timeline.Clip{{ID:"clip",Start:timeline.Second,SourceIn:0,SourceOut:4*timeline.Second,Rate:timeline.NormalRate()}}}}}
	doc.Tracks[0].Hidden = true
	hit, err := HitTest(doc, Viewport{PixelsPerSecond:100}, 150, 40, HitLayout{RulerHeight:24,TrackHeight:60,ClipTop:10,ClipHeight:30,EdgeTolerance:4})
	if err != nil { t.Fatal(err) }
	if hit.Kind == HitClip || hit.Kind == HitClipStart || hit.Kind == HitClipEnd {
		t.Fatalf("hidden track clip should not be hittable: %+v",hit)
	}
}
