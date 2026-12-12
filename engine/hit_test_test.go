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
