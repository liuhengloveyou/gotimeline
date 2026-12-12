package editing

import (
	"reflect"
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestSelectionSelectAll(t *testing.T) {
	doc := sampleDocument()
	got := (Selection{}).SelectAll(doc)
	want := []ClipRef{{TrackID: "track", ClipID: "a"}, {TrackID: "track", ClipID: "b"}}
	if !reflect.DeepEqual(got.Clips, want) {
		t.Fatalf("SelectAll = %#v, want %#v", got.Clips, want)
	}
	if got.Anchor != want[0] || !got.HasAnchor {
		t.Fatalf("unexpected anchor: %+v", got)
	}
}

func TestSelectionSelectInRegionAcrossChosenTracks(t *testing.T) {
	doc := sampleDocument()
	second := doc.Tracks[0]
	second.ID = "track-2"
	second.Clips = append([]timeline.Clip(nil), second.Clips...)
	second.Clips[0].ID = "c"
	second.Clips[1].ID = "d"
	doc.Tracks = append(doc.Tracks, second)

	got, err := (Selection{}).SelectInRegion(doc, 4*timeline.Second, 7*timeline.Second, []string{"track-2"})
	if err != nil {
		t.Fatal(err)
	}
	want := []ClipRef{{TrackID: "track-2", ClipID: "c"}, {TrackID: "track-2", ClipID: "d"}}
	if !reflect.DeepEqual(got.Clips, want) {
		t.Fatalf("region selection = %#v, want %#v", got.Clips, want)
	}
}

func TestSelectionSelectInRegionNormalizesAndIncludesBoundary(t *testing.T) {
	doc := sampleDocument()
	got, err := (Selection{}).SelectInRegion(doc, 5*timeline.Second, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []ClipRef{{TrackID: "track", ClipID: "a"}}
	if !reflect.DeepEqual(got.Clips, want) {
		t.Fatalf("region selection = %#v, want %#v", got.Clips, want)
	}
}

func TestSelectionSelectInRegionRejectsNegativeRange(t *testing.T) {
	if _, err := (Selection{}).SelectInRegion(sampleDocument(), -1, timeline.Second, nil); err == nil {
		t.Fatal("expected negative range error")
	}
}
