package interaction

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestSelectedMoveGesturePreviewsAndCommitsGroupAtomically(t *testing.T) {
	doc := gestureDocument()
	doc.Tracks[0].Clips = append(doc.Tracks[0].Clips, timeline.Clip{
		ID: "clip-2", MediaID: "media", Start: 7 * timeline.Second,
		SourceIn: 4 * timeline.Second, SourceOut: 8 * timeline.Second,
		Rate: timeline.NormalRate(), Gain: 1,
	})
	selection := (editing.Selection{}).SelectAll(doc)
	vp := engine.Viewport{PixelsPerSecond: 100}
	layout := engine.HitLayout{RulerHeight: 24, TrackHeight: 60, ClipTop: 12, ClipHeight: 32, EdgeTolerance: 4}

	g, err := BeginSelected(doc, vp, layout, 300, 45, selection)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.MultiClips) != 2 {
		t.Fatalf("group size = %d, want 2", len(g.MultiClips))
	}
	if err := g.Update(vp, 1500, nil, 0); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"clip", "clip-2"} {
		if _, _, ok := g.PreviewFor("track", id); !ok {
			t.Fatalf("missing preview for %s", id)
		}
	}
	start, end, _ := g.PreviewFor("track", "clip-2")
	if start != 19*timeline.Second || end != 23*timeline.Second {
		t.Fatalf("second clip preview = [%d,%d], want [19s,23s]", start, end)
	}
	updated, _, _, err := g.Commit(doc)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Tracks[0].Clips[0].Start != 14*timeline.Second || updated.Tracks[0].Clips[1].Start != 19*timeline.Second {
		t.Fatalf("group move result = %+v", updated.Tracks[0].Clips)
	}
	if doc.Tracks[0].Clips[0].Start != 2*timeline.Second {
		t.Fatal("group gesture mutated original document")
	}
}

func TestBeginSelectedDoesNotStartMoveForLockedSelection(t *testing.T) {
	doc := gestureDocument()
	doc.Tracks[0].Clips = append(doc.Tracks[0].Clips, timeline.Clip{
		ID: "clip-2", MediaID: "media", Start: 7 * timeline.Second,
		SourceIn: 4 * timeline.Second, SourceOut: 8 * timeline.Second,
		Rate: timeline.NormalRate(), Gain: 1,
	})
	doc.Tracks[0].Locked = true
	selection := (editing.Selection{}).SelectAll(doc)
	vp := engine.Viewport{PixelsPerSecond: 100}
	layout := engine.HitLayout{RulerHeight: 24, TrackHeight: 60, ClipTop: 12, ClipHeight: 32, EdgeTolerance: 4}
	g, err := BeginSelected(doc, vp, layout, 300, 45, selection)
	if err != nil {
		t.Fatal(err)
	}
	if g.Mode != ModeIdle || len(g.MultiClips) != 0 {
		t.Fatalf("locked group gesture = %+v, want idle non-group gesture", g)
	}
}

func TestSingleSelectedClipMovesItsPersistentGroupAndLinkMembers(t *testing.T) {
	doc := gestureDocument()
	doc.Tracks[0].Clips = append(doc.Tracks[0].Clips, timeline.Clip{
		ID: "clip-2", MediaID: "media", Start: 7 * timeline.Second,
		SourceIn: 4 * timeline.Second, SourceOut: 8 * timeline.Second,
		Rate: timeline.NormalRate(), Gain: 1,
	})
	doc.Tracks[0].Clips[0].GroupID = "dialogue"
	doc.Tracks[0].Clips[1].GroupID = "dialogue"
	selection, err := (editing.Selection{}).Select(doc, editing.ClipRef{TrackID: "track", ClipID: "clip"})
	if err != nil { t.Fatal(err) }
	vp := engine.Viewport{PixelsPerSecond: 100}
	layout := engine.HitLayout{RulerHeight: 24, TrackHeight: 60, ClipTop: 12, ClipHeight: 32, EdgeTolerance: 4}
	g, err := BeginSelected(doc, vp, layout, 300, 45, selection)
	if err != nil { t.Fatal(err) }
	if len(g.MultiClips) != 2 { t.Fatalf("group gesture members = %d, want 2", len(g.MultiClips)) }
	if err := g.Update(vp, 400, nil, 0); err != nil { t.Fatal(err) }
	updated, _, _, err := g.Commit(doc)
	if err != nil { t.Fatal(err) }
	if updated.Tracks[0].Clips[0].Start != 3*timeline.Second || updated.Tracks[0].Clips[1].Start != 8*timeline.Second {
		t.Fatalf("grouped move starts = %v, %v", updated.Tracks[0].Clips[0].Start, updated.Tracks[0].Clips[1].Start)
	}
}
