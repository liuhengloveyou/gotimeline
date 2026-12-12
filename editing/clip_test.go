package editing

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func sampleDocument() timeline.Document {
	return timeline.Document{
		ID:"doc",
		Media:[]timeline.Media{{ID:"media", Duration:30*timeline.Second}},
		Tracks:[]timeline.Track{{ID:"track", Kind:timeline.TrackAudio, Volume:1, Clips:[]timeline.Clip{
			{ID:"a", MediaID:"media", Start:0, SourceIn:0, SourceOut:5*timeline.Second, Rate:timeline.NormalRate(), Gain:1},
			{ID:"b", MediaID:"media", Start:6*timeline.Second, SourceIn:5*timeline.Second, SourceOut:10*timeline.Second, Rate:timeline.NormalRate(), Gain:1},
		}}},
	}
}

func TestMoveClipDoesNotMutateInput(t *testing.T) {
	doc := sampleDocument()
	moved, err := MoveClip(doc, "track", "a", 12*timeline.Second)
	if err != nil { t.Fatal(err) }
	if doc.Tracks[0].Clips[0].Start != 0 { t.Fatal("input document was mutated") }
	if got := clipStart(moved.Tracks[0], "a"); got != 12*timeline.Second { t.Fatalf("moved clip start = %d", got) }
}

func TestMoveClipRejectsOverlap(t *testing.T) {
	_, err := MoveClip(sampleDocument(), "track", "a", 2*timeline.Second)
	if err == nil { t.Fatal("expected overlap error") }
}

func TestTrimClipEnd(t *testing.T) {
	doc := sampleDocument()
	trimmed, err := TrimClipEnd(doc, "track", "a", 4*timeline.Second)
	if err != nil { t.Fatal(err) }
	if got := trimmed.Tracks[0].Clips[0].SourceOut; got != 4*timeline.Second {
		t.Fatalf("source out = %d, want %d", got, 4*timeline.Second)
	}
	if doc.Tracks[0].Clips[0].SourceOut != 5*timeline.Second { t.Fatal("input document was mutated") }
}

func TestMoveClipDetectsOverlapWithEarlierLongClip(t *testing.T) {
	doc := sampleDocument()
	doc.Tracks[0].Clips[0].SourceOut = 20 * timeline.Second
	doc.Tracks[0].Clips[1].Start = 2 * timeline.Second
	doc.Tracks[0].Clips[1].SourceIn = 0
	doc.Tracks[0].Clips[1].SourceOut = timeline.Second
	if _, err := MoveClip(doc, "track", "b", 3*timeline.Second); err == nil {
		t.Fatal("expected overlap with the earlier long clip")
	}
}

func TestTrimClipStartPreservesRightEdge(t *testing.T) {
	doc := sampleDocument()
	trimmed, err := TrimClipStart(doc, "track", "a", 2*timeline.Second)
	if err != nil { t.Fatal(err) }
	clip := trimmed.Tracks[0].Clips[0]
	if clip.Start != 2*timeline.Second || clip.SourceIn != 2*timeline.Second {
		t.Fatalf("unexpected left trim result: %+v", clip)
	}
	end, err := clip.End()
	if err != nil { t.Fatal(err) }
	if end != 5*timeline.Second { t.Fatalf("right edge moved to %d", end) }
	if doc.Tracks[0].Clips[0].SourceIn != 0 { t.Fatal("input document was mutated") }
}

func TestTrimClipStartCanExtendEarlierIntoSource(t *testing.T) {
	doc := sampleDocument()
	doc.Tracks[0].Clips[0].Start = timeline.Second
	doc.Tracks[0].Clips[0].SourceIn = timeline.Second
	trimmed, err := TrimClipStart(doc, "track", "a", 0)
	if err != nil { t.Fatal(err) }
	clip := trimmed.Tracks[0].Clips[0]
	if clip.Start != 0 || clip.SourceIn != 0 { t.Fatalf("unexpected earlier trim: %+v", clip) }
}

func TestTrimClipStartRejectsInvalidSourceIn(t *testing.T) {
	doc := sampleDocument()
	if _, err := TrimClipStart(doc, "track", "a", -timeline.Second); err == nil {
		t.Fatal("expected negative timeline start to be rejected")
	}
}

func TestTrimClipEndRejectsLockedTrack(t *testing.T) {
	doc := sampleDocument()
	doc.Tracks[0].Locked = true
	if _, err := TrimClipEnd(doc, "track", "a", 4*timeline.Second); err == nil {
		t.Fatal("expected locked track error")
	}
}

func clipStart(track timeline.Track, id string) timeline.Time {
	for _, clip := range track.Clips {
		if clip.ID == id {
			return clip.Start
		}
	}
	return -1
}
