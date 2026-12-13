package editing

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestSetTrackColor(t *testing.T) {
	doc := sampleDocument()
	updated, err := SetTrackColor(doc, "track", "#4F8EF7")
	if err != nil { t.Fatal(err) }
	if updated.Tracks[0].Color != "#4F8EF7" { t.Fatalf("track color = %q", updated.Tracks[0].Color) }
	if doc.Tracks[0].Color != "" { t.Fatal("input document was mutated") }
	cleared, err := SetTrackColor(updated, "track", "")
	if err != nil { t.Fatal(err) }
	if cleared.Tracks[0].Color != "" { t.Fatal("empty color should clear override") }
}

func TestSetTrackColorRejectsInvalidColorAndTrack(t *testing.T) {
	doc := sampleDocument()
	for _, color := range []string{"red", "#123", "#GGGGGG", "1234567"} {
		if _, err := SetTrackColor(doc, "track", color); err == nil { t.Fatalf("invalid color %q should fail", color) }
	}
	if _, err := SetTrackColor(doc, "missing", "#4F8EF7"); err == nil { t.Fatal("unknown track should fail") }
	doc.Tracks[0].Color = "blue"
	if err := doc.Validate(); err == nil { t.Fatal("document validation should reject invalid track color") }
	_ = timeline.TrackAudio
}
