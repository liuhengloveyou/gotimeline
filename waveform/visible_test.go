package waveform

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestVisibleClipRequestMapsTimelineToSourceSamples(t *testing.T) {
	media := timeline.Media{ID: "voice", Duration: 10 * timeline.Second, SampleRate: 48000, Channels: 2}
	clip := timeline.Clip{
		ID: "clip", MediaID: media.ID,
		Start: 2 * timeline.Second, SourceIn: timeline.Second, SourceOut: 5 * timeline.Second,
		Rate: timeline.NormalRate(),
	}
	viewport := engine.Viewport{PixelsPerSecond: 100}
	request, samplesPerPixel, err := VisibleClipRequest(clip, media, 17, viewport, 250, 450, 64)
	if err != nil {
		t.Fatalf("VisibleClipRequest() error = %v", err)
	}
	if request.MediaID != media.ID || request.Revision != 17 || request.SamplesPerPeak != 64 {
		t.Fatalf("request identity/level = %+v", request)
	}
	if request.StartSample != 72000 || request.EndSample != 168000 {
		t.Fatalf("sample range = [%d,%d), want [72000,168000)", request.StartSample, request.EndSample)
	}
	if samplesPerPixel != 480 {
		t.Fatalf("samples per pixel = %v, want 480", samplesPerPixel)
	}
}

func TestVisibleClipRequestAccountsForPlaybackRate(t *testing.T) {
	media := timeline.Media{ID: "voice", Duration: 10 * timeline.Second, SampleRate: 48000}
	clip := timeline.Clip{
		ID: "clip", MediaID: media.ID,
		Start: 2 * timeline.Second, SourceIn: timeline.Second, SourceOut: 5 * timeline.Second,
		Rate: timeline.Rate{Numerator: 2, Denominator: 1},
	}
	request, samplesPerPixel, err := VisibleClipRequest(
		clip, media, 3, engine.Viewport{PixelsPerSecond: 100}, 250, 350, 32,
	)
	if err != nil {
		t.Fatalf("VisibleClipRequest() error = %v", err)
	}
	if request.StartSample != 96000 || request.EndSample != 192000 {
		t.Fatalf("sample range = [%d,%d), want [96000,192000)", request.StartSample, request.EndSample)
	}
	if samplesPerPixel != 960 {
		t.Fatalf("samples per pixel = %v, want 960", samplesPerPixel)
	}
}

func TestVisibleClipRequestRejectsNonIntersectingClip(t *testing.T) {
	media := timeline.Media{ID: "voice", Duration: 10 * timeline.Second, SampleRate: 48000}
	clip := timeline.Clip{
		ID: "clip", MediaID: media.ID,
		Start: 5 * timeline.Second, SourceIn: 0, SourceOut: 2 * timeline.Second,
		Rate: timeline.NormalRate(),
	}
	_, _, err := VisibleClipRequest(clip, media, 0, engine.Viewport{PixelsPerSecond: 100}, 0, 100, 16)
	if err == nil {
		t.Fatal("expected non-intersecting clip to be rejected")
	}
}
