package editing

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestRippleInsertTimeAcrossTracksShiftsClipsAndMarkers(t *testing.T) {
	doc := sampleDocument()
	doc.Tracks = append(doc.Tracks, timeline.Track{ID:"track-2", Kind:timeline.TrackAudio, Volume:1, Clips:[]timeline.Clip{
		{ID:"c", MediaID:"media", Start:12*timeline.Second, SourceIn:0, SourceOut:2*timeline.Second, Rate:timeline.NormalRate(), Gain:1},
	}})
	doc.Markers = []timeline.Marker{{ID:"m", Position:6*timeline.Second, Name:"cue"}}
	got, err := RippleInsertTimeAcrossTracks(doc, 6*timeline.Second, 3*timeline.Second)
	if err != nil { t.Fatal(err) }
	if got.Tracks[0].Clips[1].Start != 9*timeline.Second { t.Fatalf("track 1 clip start = %v", got.Tracks[0].Clips[1].Start) }
	if got.Tracks[1].Clips[0].Start != 15*timeline.Second { t.Fatalf("track 2 clip start = %v", got.Tracks[1].Clips[0].Start) }
	if got.Markers[0].Position != 9*timeline.Second { t.Fatalf("marker position = %v", got.Markers[0].Position) }
	if doc.Tracks[0].Clips[1].Start != 6*timeline.Second || doc.Markers[0].Position != 6*timeline.Second { t.Fatal("input document mutated") }
}

func TestRippleInsertTimeAcrossTracksRejectsCrossingAndLockedTracks(t *testing.T) {
	doc := sampleDocument()
	if _, err := RippleInsertTimeAcrossTracks(doc, 2*timeline.Second, timeline.Second); err == nil { t.Fatal("expected crossing clip rejection") }
	doc = sampleDocument()
	doc.Tracks[0].Locked = true
	if _, err := RippleInsertTimeAcrossTracks(doc, 6*timeline.Second, timeline.Second); err == nil { t.Fatal("expected locked track rejection") }
}

func TestRippleInsertTimeOnlyShiftsTargetTrack(t *testing.T) {
	doc := sampleDocument()
	doc.Tracks = append(doc.Tracks, timeline.Track{ID:"track-2", Kind:timeline.TrackAudio, Volume:1, Clips:[]timeline.Clip{
		{ID:"c", MediaID:"media", Start:12*timeline.Second, SourceIn:0, SourceOut:2*timeline.Second, Rate:timeline.NormalRate(), Gain:1},
	}})
	got, err := RippleInsertTime(doc, "track", 6*timeline.Second, 2*timeline.Second)
	if err != nil { t.Fatal(err) }
	if got.Tracks[0].Clips[1].Start != 8*timeline.Second { t.Fatalf("target track start = %v", got.Tracks[0].Clips[1].Start) }
	if got.Tracks[1].Clips[0].Start != 12*timeline.Second { t.Fatalf("unrelated track moved = %v", got.Tracks[1].Clips[0].Start) }
}


func TestRippleInsertAcrossTracksSplitsCrossingClipAndPreservesMapping(t *testing.T) {
	doc := sampleDocument()
	clip := &doc.Tracks[0].Clips[0]
	clip.Rate = timeline.Rate{Numerator: 3, Denominator: 2}
	clip.FadeIn = 200 * timeline.Millisecond
	clip.FadeOut = 300 * timeline.Millisecond
	clip.GainEnvelope = []timeline.AutomationPoint{
		{Offset: 0, Value: 1, Curve: timeline.AutomationLinear},
		{Offset: 2 * timeline.Second, Value: 0.5, Curve: timeline.AutomationHold},
		{Offset: 3 * timeline.Second, Value: 0.25, Curve: timeline.AutomationLinear},
	}
	doc.Tracks = append(doc.Tracks, timeline.Track{ID: "track-2", Kind: timeline.TrackAudio, Volume: 1, Clips: []timeline.Clip{
		{ID: "c", MediaID: "media", Start: 0, SourceIn: 0, SourceOut: 2 * timeline.Second, Rate: timeline.NormalRate(), Gain: 1},
	}})
	ids := map[ClipRef]string{
		{TrackID: "track", ClipID: "a"}: "a-right",
		{TrackID: "track-2", ClipID: "c"}: "c-right",
	}
	got, err := RippleInsertTimeAcrossTracksWithSplit(doc, timeline.Second, 2*timeline.Second, ids)
	if err != nil { t.Fatal(err) }

	left := got.Tracks[0].Clips[0]
	right := got.Tracks[0].Clips[1]
	if left.ID != "a" || right.ID != "a-right" { t.Fatalf("unexpected split IDs: %q, %q", left.ID, right.ID) }
	if left.SourceOut != 1500*timeline.Millisecond || right.SourceIn != left.SourceOut || right.SourceOut != 5*timeline.Second {
		t.Fatalf("source ranges are not contiguous: left=%+v right=%+v", left, right)
	}
	if left.Start != 0 || right.Start != 3*timeline.Second {
		t.Fatalf("unexpected timeline positions: left=%d right=%d", left.Start, right.Start)
	}
	if left.FadeIn != 200*timeline.Millisecond || left.FadeOut != 0 || right.FadeIn != 0 || right.FadeOut != 300*timeline.Millisecond {
		t.Fatalf("outer fades were not preserved: left=%+v right=%+v", left, right)
	}
	if len(left.GainEnvelope) != 2 || len(right.GainEnvelope) != 3 ||
		left.GainEnvelope[1].Offset != timeline.Second || right.GainEnvelope[0].Offset != 0 ||
		left.GainEnvelope[1].Value != 0.75 || right.GainEnvelope[0].Value != 0.75 {
		t.Fatalf("automation was not split at the edit point: left=%+v right=%+v", left.GainEnvelope, right.GainEnvelope)
	}
	if got.Tracks[0].Clips[2].Start != 8*timeline.Second {
		t.Fatalf("downstream clip start = %d, want 8s", got.Tracks[0].Clips[2].Start)
	}
	if got.Tracks[1].Clips[0].Start != 0 || got.Tracks[1].Clips[1].Start != 3*timeline.Second {
		t.Fatalf("second track was not split consistently: %+v", got.Tracks[1].Clips)
	}
	if doc.Tracks[0].Clips[0].SourceOut != 5*timeline.Second || len(doc.Tracks[0].Clips) != 2 {
		t.Fatal("input document was mutated")
	}
}

func TestRippleInsertAcrossTracksSplitRequiresExactFreshIDs(t *testing.T) {
	doc := sampleDocument()
	if _, err := RippleInsertTimeAcrossTracksWithSplit(doc, timeline.Second, timeline.Second, nil); err == nil {
		t.Fatal("expected missing split ID to fail")
	}
	if _, err := RippleInsertTimeAcrossTracksWithSplit(doc, timeline.Second, timeline.Second, map[ClipRef]string{
		{TrackID: "track", ClipID: "a"}: "b",
	}); err == nil {
		t.Fatal("expected duplicate clip ID to fail")
	}
	if _, err := RippleInsertTimeAcrossTracksWithSplit(doc, 8*timeline.Second, timeline.Second, map[ClipRef]string{
		{TrackID: "track", ClipID: "a"}: "unused",
	}); err == nil {
		t.Fatal("expected unused split ID to fail")
	}
}

func TestRippleInsertAcrossTracksRejectsLockedOnlyWhenTrackChanges(t *testing.T) {
	doc := sampleDocument()
	doc.Tracks[0].Locked = true
	if _, err := RippleInsertTimeAcrossTracks(doc, 20*timeline.Second, timeline.Second); err != nil {
		t.Fatalf("locked track with no downstream content should not block insert: %v", err)
	}
	if _, err := RippleInsertTimeAcrossTracks(doc, 6*timeline.Second, timeline.Second); err == nil {
		t.Fatal("expected locked downstream track to block insert")
	}
}

func TestRippleInsertAcrossTracksRejectsOverflowAtomically(t *testing.T) {
	doc := sampleDocument()
	doc.Tracks[0].Clips[1].Start = timeline.Time(1<<63 - 1 - 6*int64(timeline.Second))
	doc.Tracks[0].Clips[1].SourceIn = 0
	doc.Tracks[0].Clips[1].SourceOut = 5 * timeline.Second
	if _, err := RippleInsertTimeAcrossTracks(doc, 6*timeline.Second, 2*timeline.Second); err == nil {
		t.Fatal("expected shifted clip end overflow")
	}
	if doc.Tracks[0].Clips[1].Start != timeline.Time(1<<63-1-6*int64(timeline.Second)) {
		t.Fatal("input document changed after failed operation")
	}
}
