package editing

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestRippleDeleteClipsAcrossTracksShiftsAllTracks(t *testing.T) {
	doc := sampleDocument()
	doc.Tracks = append(doc.Tracks, timeline.Track{
		ID: "track-2", Kind: timeline.TrackAudio, Volume: 1,
		Clips: []timeline.Clip{
			{ID: "c", MediaID: "media", Start: 6 * timeline.Second, SourceIn: 0, SourceOut: 2 * timeline.Second, Rate: timeline.NormalRate(), Gain: 1},
			{ID: "d", MediaID: "media", Start: 12 * timeline.Second, SourceIn: 2 * timeline.Second, SourceOut: 4 * timeline.Second, Rate: timeline.NormalRate(), Gain: 1},
		},
	})
	updated, err := RippleDeleteClipsAcrossTracks(doc, []ClipRef{{TrackID: "track", ClipID: "a"}})
	if err != nil { t.Fatal(err) }
	if got := updated.Tracks[0].Clips[0].Start; got != 1*timeline.Second { t.Fatalf("same-track clip start = %v, want 1s", got) }
	if got := updated.Tracks[1].Clips[0].Start; got != 1*timeline.Second { t.Fatalf("other-track clip start = %v, want 1s", got) }
	if got := updated.Tracks[1].Clips[1].Start; got != 7*timeline.Second { t.Fatalf("later other-track clip start = %v, want 7s", got) }
	if len(doc.Tracks[0].Clips) != 2 || doc.Tracks[1].Clips[0].Start != 6*timeline.Second { t.Fatal("input document was mutated") }
}

func TestRippleDeleteClipsAcrossTracksMergesSelectedIntervals(t *testing.T) {
	doc := sampleDocument()
	doc.Tracks[0].AllowOverlap = true
	doc.Tracks[0].Clips = append(doc.Tracks[0].Clips, timeline.Clip{
		ID: "c", MediaID: "media", Start: 3 * timeline.Second, SourceIn: 0, SourceOut: 2 * timeline.Second, Rate: timeline.NormalRate(), Gain: 1,
	})
	doc.Tracks = append(doc.Tracks, timeline.Track{ID: "track-2", Kind: timeline.TrackAudio, Volume: 1})
	doc.Tracks[1].Clips = []timeline.Clip{
		{ID: "d", MediaID: "media", Start: 10 * timeline.Second, SourceIn: 0, SourceOut: 2 * timeline.Second, Rate: timeline.NormalRate(), Gain: 1},
	}
	updated, err := RippleDeleteClipsAcrossTracks(doc, []ClipRef{
		{TrackID: "track", ClipID: "a"},
		{TrackID: "track", ClipID: "c"},
	})
	if err != nil { t.Fatal(err) }
	if got := updated.Tracks[1].Clips[0].Start; got != 5*timeline.Second {
		t.Fatalf("global merged ripple should remove union once; later clip starts at %v", got)
	}
}

func TestRippleDeleteClipsAcrossTracksRejectsUnselectedOverlapAtomically(t *testing.T) {
	doc := sampleDocument()
	doc.Tracks = append(doc.Tracks, timeline.Track{ID: "track-2", Kind: timeline.TrackAudio, Volume: 1})
	doc.Tracks[1].Clips = []timeline.Clip{
		{ID: "overlap", MediaID: "media", Start: timeline.Second, SourceIn: 0, SourceOut: timeline.Second, Rate: timeline.NormalRate(), Gain: 1},
	}
	if _, err := RippleDeleteClipsAcrossTracks(doc, []ClipRef{{TrackID: "track", ClipID: "a"}}); err == nil {
		t.Fatal("expected overlap on another track to reject global ripple")
	}
	if len(doc.Tracks[0].Clips) != 2 || len(doc.Tracks[1].Clips) != 1 {
		t.Fatal("failed operation mutated the original document")
	}
}

func TestRippleDeleteClipsAcrossTracksRejectsLockedSelectedTrack(t *testing.T) {
	doc := sampleDocument()
	doc.Tracks[0].Locked = true
	if _, err := RippleDeleteClipsAcrossTracks(doc, []ClipRef{{TrackID: "track", ClipID: "a"}}); err == nil {
		t.Fatal("expected locked selected track to reject global ripple")
	}
}
