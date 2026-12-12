package mygo

import (
	"math"
	"testing"

	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestClipGainYRoundTrip(t *testing.T) {
	for _, gain := range []float64{0, 0.001, 0.1, 0.5, 1, 2, math.Pow(10, 12.0/20)} {
		y := clipGainY(gain, 20, 40)
		got := clipGainFromY(y, 20, 40)
		if gain == 0 {
			if got > math.Pow(10, -59.0/20) { t.Fatalf("zero gain mapped to %v", got) }
			continue
		}
		if math.Abs(20*math.Log10(got)-20*math.Log10(gain)) > 1e-8 {
			t.Fatalf("gain round trip %v -> %v -> %v", gain, y, got)
		}
	}
}

func TestHitClipGainHandleRequiresSelectedUnlockedVisibleClip(t *testing.T) {
	doc := fadeTestDocument()
	selection := editing.Selection{Clips: []editing.ClipRef{{TrackID:"voice-track",ClipID:"clip"}}}
	viewport := engine.Viewport{PixelsPerSecond:100}
	y := float32(clipGainY(1, 57, 34))
	drag, ok := hitClipGainHandle(doc, selection, viewport, 700, y, 0, 28, 72, 29, 34)
	if !ok || drag.ClipID != "clip" { t.Fatalf("expected selected clip gain handle, got %v %+v",ok,drag) }
	if _, ok := hitClipGainHandle(doc, editing.Selection{}, viewport, 700, y, 0, 28, 72, 29, 34); ok {
		t.Fatal("unselected clip must not expose gain handle")
	}
	doc.Tracks[0].Locked = true
	if _, ok := hitClipGainHandle(doc, selection, viewport, 700, y, 0, 28, 72, 29, 34); ok {
		t.Fatal("locked clip must not expose gain handle")
	}
	doc.Tracks[0].Locked = false
	doc.Tracks[0].Hidden = true
	if _, ok := hitClipGainHandle(doc, selection, viewport, 700, y, 0, 28, 72, 29, 34); ok {
		t.Fatal("hidden clip must not expose gain handle")
	}
}

func TestUpdateClipGainPreview(t *testing.T) {
	drag := &clipGainDragState{Top:20,Height:40}
	updateClipGainPreview(drag, 20)
	if math.Abs(drag.Preview-math.Pow(10,12.0/20)) > 1e-9 {
		t.Fatalf("top of gain range = %v",drag.Preview)
	}
	updateClipGainPreview(drag, 55)
	if math.Abs(drag.Preview-math.Pow(10,-60.0/20)) > 1e-9 {
		t.Fatalf("bottom of gain range = %v",drag.Preview)
	}
}
