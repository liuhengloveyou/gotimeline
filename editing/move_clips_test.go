package editing

import (
	"reflect"
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestMoveClipsPreservesRelativeTimingAcrossTracks(t *testing.T) {
	doc := sampleDocument()
	secondTrack := doc.Tracks[0]
	secondTrack.ID = "track-2"
	secondTrack.Clips = append([]timeline.Clip(nil), doc.Tracks[0].Clips...)
	secondTrack.Clips[0].ID = "c"
	secondTrack.Clips[1].ID = "d"
	doc.Tracks = append(doc.Tracks, secondTrack)
	refs := []ClipRef{{TrackID: "track", ClipID: "a"}, {TrackID: "track-2", ClipID: "c"}}

	got, err := MoveClips(doc, refs, 12*timeline.Second)
	if err != nil {
		t.Fatal(err)
	}
	if gotStart := clipStart(got.Tracks[0], "a"); gotStart != doc.Tracks[0].Clips[0].Start+12*timeline.Second {
		t.Fatalf("first clip start = %d", gotStart)
	}
	if gotStart := clipStart(got.Tracks[1], "c"); gotStart != doc.Tracks[1].Clips[0].Start+12*timeline.Second {
		t.Fatalf("second clip start = %d", gotStart)
	}
	if !reflect.DeepEqual(doc.Tracks[0].Clips, sampleDocument().Tracks[0].Clips) {
		t.Fatal("input document was mutated")
	}
}

func TestMoveClipsIsAtomicOnLockedTrack(t *testing.T) {
	doc := sampleDocument()
	doc.Tracks = append(doc.Tracks, timeline.Track{ID: "locked", Kind: timeline.TrackAudio, Volume: 1, Locked: true,
		Clips: []timeline.Clip{{ID: "c", MediaID: "media", Start: timeline.Second, SourceIn: 0, SourceOut: timeline.Second, Rate: timeline.NormalRate(), Gain: 1}},
	})
	before := cloneDocument(doc)
	_, err := MoveClips(doc, []ClipRef{{TrackID: "track", ClipID: "a"}, {TrackID: "locked", ClipID: "c"}}, timeline.Second)
	if err == nil {
		t.Fatal("expected locked-track error")
	}
	if !reflect.DeepEqual(doc, before) {
		t.Fatal("failed transaction mutated input document")
	}
}

func TestMoveClipsRejectsOverlapAtomically(t *testing.T) {
	doc := sampleDocument()
	before := cloneDocument(doc)
	_, err := MoveClips(doc, []ClipRef{{TrackID: "track", ClipID: "a"}}, 5*timeline.Second)
	if err == nil {
		t.Fatal("expected overlap error")
	}
	if !reflect.DeepEqual(doc, before) {
		t.Fatal("failed transaction mutated input document")
	}
}

func TestMoveClipsRejectsDuplicateAndNegativeStart(t *testing.T) {
	doc := sampleDocument()
	ref := ClipRef{TrackID: "track", ClipID: "a"}
	if _, err := MoveClips(doc, []ClipRef{ref, ref}, timeline.Second); err == nil {
		t.Fatal("expected duplicate-reference error")
	}
	if _, err := MoveClips(doc, []ClipRef{ref}, -3*timeline.Second); err == nil {
		t.Fatal("expected negative-start error")
	}
}
