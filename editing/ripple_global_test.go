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


func TestGlobalRippleDeleteRemapsMarkersAndAnnotations(t *testing.T) {
	doc := sampleDocument()
	doc.Markers = []timeline.Marker{{ID:"before", Position:timeline.Second}, {ID:"inside", Position:7*timeline.Second}, {ID:"after", Position:12*timeline.Second}}
	doc.Annotations = []timeline.Annotation{
		{ID:"before", Start:0, End:timeline.Second},
		{ID:"crossing", Start:4*timeline.Second, End:7*timeline.Second},
		{ID:"removed", Start:7*timeline.Second, End:10*timeline.Second},
		{ID:"after", Start:12*timeline.Second, End:13*timeline.Second},
	}
	updated, err := RippleDeleteClipsAcrossTracks(doc, []ClipRef{{TrackID:"track", ClipID:"b"}})
	if err != nil { t.Fatal(err) }
	if updated.Markers[0].Position != timeline.Second || updated.Markers[1].Position != 6*timeline.Second || updated.Markers[2].Position != 7*timeline.Second {
		t.Fatalf("markers not remapped: %+v", updated.Markers)
	}
	if len(updated.Annotations) != 3 { t.Fatalf("fully removed cue should be dropped: %+v", updated.Annotations) }
	if updated.Annotations[1].Start != 4*timeline.Second || updated.Annotations[1].End != 6*timeline.Second {
		t.Fatalf("crossing cue not compacted: %+v", updated.Annotations[1])
	}
	if updated.Annotations[2].Start != 7*timeline.Second || updated.Annotations[2].End != 8*timeline.Second {
		t.Fatalf("later cue not shifted: %+v", updated.Annotations[2])
	}
}

func TestGlobalRippleInsertExpandsAndMovesAnnotations(t *testing.T) {
	doc := sampleDocument()
	doc.Annotations = []timeline.Annotation{
		{ID:"before", Start:0, End:timeline.Second},
		{ID:"crossing", Start:4*timeline.Second, End:6*timeline.Second},
		{ID:"after", Start:6*timeline.Second, End:7*timeline.Second},
	}
	updated, err := RippleInsertTimeAcrossTracks(doc, 5*timeline.Second, timeline.Second)
	if err != nil { t.Fatal(err) }
	if updated.Annotations[0].End != timeline.Second { t.Fatalf("preceding cue moved: %+v", updated.Annotations[0]) }
	if updated.Annotations[1].Start != 4*timeline.Second || updated.Annotations[1].End != 7*timeline.Second { t.Fatalf("crossing cue should expand: %+v", updated.Annotations[1]) }
	if updated.Annotations[2].Start != 7*timeline.Second || updated.Annotations[2].End != 8*timeline.Second { t.Fatalf("following cue should shift: %+v", updated.Annotations[2]) }
}


func TestGlobalRippleDeleteUnlinksSurvivingCueWhenPeerIsRemoved(t *testing.T) {
	doc := sampleDocument()
	doc.Annotations = []timeline.Annotation{
		{ID:"before", Start:5*timeline.Second, End:6*timeline.Second, EndLinkID:"deleted"},
		{ID:"deleted", Start:6*timeline.Second, End:7*timeline.Second, StartLinkID:"before"},
	}
	updated, err := RippleDeleteClipsAcrossTracks(doc, []ClipRef{{TrackID:"track", ClipID:"b"}})
	if err != nil { t.Fatal(err) }
	if len(updated.Annotations) != 1 { t.Fatalf("expected deleted cue to be removed: %+v", updated.Annotations) }
	if updated.Annotations[0].EndLinkID != "" { t.Fatalf("surviving cue retained dangling endpoint link: %+v", updated.Annotations[0]) }
}


func TestGlobalRippleInsertUnlinksBoundaryWhenItCreatesGap(t *testing.T) {
	doc := sampleDocument()
	doc.Annotations = []timeline.Annotation{
		{ID:"left", Start:4*timeline.Second, End:5*timeline.Second, EndLinkID:"right"},
		{ID:"right", Start:5*timeline.Second, End:6*timeline.Second, StartLinkID:"left"},
	}
	updated, err := RippleInsertTimeAcrossTracks(doc, 5*timeline.Second, timeline.Second)
	if err != nil { t.Fatal(err) }
	if updated.Annotations[0].End != 5*timeline.Second || updated.Annotations[1].Start != 6*timeline.Second {
		t.Fatalf("ripple insert did not open the expected gap: %+v", updated.Annotations)
	}
	if updated.Annotations[0].EndLinkID != "" || updated.Annotations[1].StartLinkID != "" {
		t.Fatalf("link should be removed when insertion separates endpoints: %+v", updated.Annotations)
	}
}
