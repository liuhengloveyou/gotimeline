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
