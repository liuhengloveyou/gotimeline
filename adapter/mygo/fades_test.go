package mygo

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func fadeTestDocument() timeline.Document {
	return timeline.Document{
		ID: "fade-test",
		Media: []timeline.Media{{ID: "voice", Duration: 20 * timeline.Second}},
		Tracks: []timeline.Track{{
			ID: "voice-track", Name: "Voice", Kind: timeline.TrackAudio, Volume: 1,
			Clips: []timeline.Clip{{
				ID: "clip", MediaID: "voice", Start: 2 * timeline.Second,
				SourceIn: 0, SourceOut: 10 * timeline.Second,
				Rate: timeline.NormalRate(), Gain: 1,
				FadeIn: 2 * timeline.Second, FadeOut: 3 * timeline.Second,
			}},
		}},
	}
}

func TestHitFadeHandles(t *testing.T) {
	doc := fadeTestDocument()
	viewport := engine.Viewport{PixelsPerSecond: 100}
	for _, tc := range []struct {
		name string
		x float32
		fadeIn bool
	}{
		{name: "fade in", x: 400, fadeIn: true},
		{name: "fade out", x: 900, fadeIn: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			drag, ok := hitFadeHandle(doc, editing.Selection{Clips: []editing.ClipRef{{TrackID: "voice-track", ClipID: "clip"}}}, viewport, tc.x, 55, 0, 28, 56, 22, 27)
			if !ok {
				t.Fatal("expected fade handle hit")
			}
			if drag.FadeIn != tc.fadeIn {
				t.Fatalf("FadeIn = %v, want %v", drag.FadeIn, tc.fadeIn)
			}
		})
	}
}

func TestHitFadeHandlesRequiresSelection(t *testing.T) {
	doc := fadeTestDocument()
	if _, ok := hitFadeHandle(doc, editing.Selection{}, engine.Viewport{PixelsPerSecond: 100}, 400, 55, 0, 28, 56, 22, 27); ok {
		t.Fatal("unselected clips must not expose fade handles")
	}
}

func TestFadePreviewClampsToOtherFade(t *testing.T) {
	doc := fadeTestDocument()
	viewport := engine.Viewport{PixelsPerSecond: 100}
	drag := &fadeDragState{
		TrackID: "voice-track", ClipID: "clip", FadeIn: true,
		OriginalIn: 2 * timeline.Second, OriginalOut: 3 * timeline.Second,
		PreviewIn: 2 * timeline.Second, PreviewOut: 3 * timeline.Second,
	}
	updateFadePreview(drag, doc, viewport, 1000) // 10s; max fade-in is 7s.
	if drag.PreviewIn != 7*timeline.Second {
		t.Fatalf("fade-in preview = %v, want 7s", drag.PreviewIn)
	}
	drag.FadeIn = false
	updateFadePreview(drag, doc, viewport, 200) // 2s; max fade-out is 8s.
	if drag.PreviewOut != 8*timeline.Second {
		t.Fatalf("fade-out preview = %v, want 8s", drag.PreviewOut)
	}
}

func TestHitFadeHandlesIgnoresLockedTracks(t *testing.T) {
	doc := fadeTestDocument()
	doc.Tracks[0].Locked = true
	if _, ok := hitFadeHandle(doc, editing.Selection{Clips: []editing.ClipRef{{TrackID: "voice-track", ClipID: "clip"}}}, engine.Viewport{PixelsPerSecond: 100}, 400, 55, 0, 28, 56, 22, 27); ok {
		t.Fatal("locked track must not expose editable fade handles")
	}
}
