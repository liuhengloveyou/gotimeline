package mygo

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestNextClipRelationIDAvoidsExistingIDs(t *testing.T) {
	doc := timeline.Document{ID: "doc", Tracks: []timeline.Track{{
		ID: "track", Kind: timeline.TrackAudio, Volume: 1,
		Clips: []timeline.Clip{
			{ID: "a", GroupID: "group-a-1", LinkID: "link-a-1"},
			{ID: "b", GroupID: "group-a-2", LinkID: "link-a-2"},
		},
	}}}
	refs := []editing.ClipRef{{TrackID: "track", ClipID: "a"}}
	if got := nextClipRelationID(doc, "group", refs); got != "group-a-3" {
		t.Fatalf("group ID = %q, want group-a-3", got)
	}
	if got := nextClipRelationID(doc, "link", refs); got != "link-a-3" {
		t.Fatalf("link ID = %q, want link-a-3", got)
	}
}
