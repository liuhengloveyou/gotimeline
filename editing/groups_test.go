package editing

import (
	"reflect"
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func groupedFixture() timeline.Document {
	doc := sampleDocument()
	doc.Tracks = append(doc.Tracks, timeline.Track{
		ID: "track-2", Kind: timeline.TrackAudio, Volume: 1,
		Clips: []timeline.Clip{
			{ID: "c", MediaID: "media", Start: 12 * timeline.Second, SourceIn: 0, SourceOut: 2 * timeline.Second, Rate: timeline.NormalRate(), Gain: 1},
			{ID: "d", MediaID: "media", Start: 16 * timeline.Second, SourceIn: 2 * timeline.Second, SourceOut: 4 * timeline.Second, Rate: timeline.NormalRate(), Gain: 1},
		},
	})
	return doc
}

func TestGroupAndUngroupClips(t *testing.T) {
	doc := groupedFixture()
	refs := []ClipRef{{TrackID: "track", ClipID: "a"}, {TrackID: "track-2", ClipID: "c"}}
	grouped, err := GroupClips(doc, refs, "dialogue")
	if err != nil { t.Fatal(err) }
	if grouped.Tracks[0].Clips[0].GroupID != "dialogue" || grouped.Tracks[1].Clips[0].GroupID != "dialogue" {
		t.Fatalf("group identity not assigned: %+v", grouped.Tracks)
	}
	if doc.Tracks[0].Clips[0].GroupID != "" { t.Fatal("input document was mutated") }
	ungrouped, err := UngroupClips(grouped, refs[:1])
	if err != nil { t.Fatal(err) }
	if ungrouped.Tracks[0].Clips[0].GroupID != "" || ungrouped.Tracks[1].Clips[0].GroupID != "" {
		t.Fatal("ungroup must clear the complete group")
	}
}

func TestLinkedSelectionExpandsTransitivelyAcrossGroupsAndLinks(t *testing.T) {
	doc := groupedFixture()
	ab := []ClipRef{{TrackID: "track", ClipID: "a"}, {TrackID: "track", ClipID: "b"}}
	grouped, err := GroupClips(doc, ab, "group-ab")
	if err != nil { t.Fatal(err) }
	bc := []ClipRef{{TrackID: "track", ClipID: "b"}, {TrackID: "track-2", ClipID: "c"}}
	linked, err := LinkClips(grouped, bc, "link-bc")
	if err != nil { t.Fatal(err) }
	got, err := ExpandRelatedClips(linked, []ClipRef{{TrackID: "track", ClipID: "a"}})
	if err != nil { t.Fatal(err) }
	want := []ClipRef{{TrackID: "track", ClipID: "a"}, {TrackID: "track", ClipID: "b"}, {TrackID: "track-2", ClipID: "c"}}
	if !reflect.DeepEqual(got, want) { t.Fatalf("expanded refs = %+v, want %+v", got, want) }
}

func TestMoveAndTrimFollowGroupAndLinkRelations(t *testing.T) {
	doc := groupedFixture()
	grouped, err := GroupClips(doc, []ClipRef{{TrackID: "track", ClipID: "a"}, {TrackID: "track", ClipID: "b"}}, "dialogue")
	if err != nil { t.Fatal(err) }
	linked, err := LinkClips(grouped, []ClipRef{{TrackID: "track", ClipID: "b"}, {TrackID: "track-2", ClipID: "c"}}, "take")
	if err != nil { t.Fatal(err) }
	before := map[string]timeline.Time{}
	for _, track := range linked.Tracks { for _, clip := range track.Clips { before[clip.ID] = clip.Start } }
	moved, err := MoveClips(linked, []ClipRef{{TrackID: "track", ClipID: "a"}}, 100*timeline.Millisecond)
	if err != nil { t.Fatal(err) }
	for _, track := range moved.Tracks {
		for _, clip := range track.Clips {
			if clip.ID == "d" { continue }
			if clip.Start != before[clip.ID]+100*timeline.Millisecond {
				t.Fatalf("related clip %q was not moved: start=%v", clip.ID, clip.Start)
			}
		}
	}
	trimmed, err := TrimClipsStart(linked, []ClipRef{{TrackID: "track", ClipID: "a"}}, 100*timeline.Millisecond)
	if err != nil { t.Fatal(err) }
	for _, track := range trimmed.Tracks {
		for _, clip := range track.Clips {
			if clip.ID == "d" { continue }
			if clip.Start != before[clip.ID]+100*timeline.Millisecond {
				t.Fatalf("related clip %q was not trimmed: start=%v", clip.ID, clip.Start)
			}
		}
	}
}

func TestGroupAndLinkRejectLockedOrStaleReferencesAtomically(t *testing.T) {
	doc := groupedFixture()
	doc.Tracks[1].Locked = true
	refs := []ClipRef{{TrackID: "track", ClipID: "a"}, {TrackID: "track-2", ClipID: "c"}}
	if _, err := GroupClips(doc, refs, "g"); err == nil { t.Fatal("expected locked group operation to fail") }
	if _, err := LinkClips(doc, refs, "l"); err == nil { t.Fatal("expected locked link operation to fail") }
	if doc.Tracks[0].Clips[0].GroupID != "" || doc.Tracks[0].Clips[0].LinkID != "" { t.Fatal("failed relation operation mutated input") }
	if _, err := GroupClips(groupedFixture(), refs[:1], "g"); err == nil { t.Fatal("expected single clip grouping to fail") }
	if _, err := ExpandRelatedClips(doc, []ClipRef{{TrackID: "track", ClipID: "missing"}}); err == nil { t.Fatal("expected stale ref to fail") }
}

func TestUnlinkClearsWholeLinkSet(t *testing.T) {
	doc := groupedFixture()
	refs := []ClipRef{{TrackID: "track", ClipID: "a"}, {TrackID: "track-2", ClipID: "c"}}
	linked, err := LinkClips(doc, refs, "voice-take")
	if err != nil { t.Fatal(err) }
	unlinked, err := UnlinkClips(linked, refs[:1])
	if err != nil { t.Fatal(err) }
	if unlinked.Tracks[0].Clips[0].LinkID != "" || unlinked.Tracks[1].Clips[0].LinkID != "" {
		t.Fatal("unlink must clear the complete link set")
	}
}

func TestGroupingRejectsReusedIdentityFromAnotherGroup(t *testing.T) {
	doc := groupedFixture()
	first := []ClipRef{{TrackID: "track", ClipID: "a"}, {TrackID: "track", ClipID: "b"}}
	grouped, err := GroupClips(doc, first, "existing")
	if err != nil { t.Fatal(err) }
	other := []ClipRef{{TrackID: "track-2", ClipID: "c"}, {TrackID: "track-2", ClipID: "d"}}
	if _, err := GroupClips(grouped, other, "existing"); err == nil {
		t.Fatal("expected collision with an unrelated group identity to fail")
	}
	linked, err := LinkClips(doc, first, "linked")
	if err != nil { t.Fatal(err) }
	if _, err := LinkClips(linked, other, "linked"); err == nil {
		t.Fatal("expected collision with an unrelated link identity to fail")
	}
}

func TestDuplicateAndPasteCreateIndependentClips(t *testing.T) {
	doc := groupedFixture()
	refs := []ClipRef{{TrackID: "track", ClipID: "a"}, {TrackID: "track", ClipID: "b"}}
	grouped, err := GroupClips(doc, refs, "grouped")
	if err != nil { t.Fatal(err) }
	linked, err := LinkClips(grouped, refs, "linked")
	if err != nil { t.Fatal(err) }
	ids := map[ClipRef]string{refs[0]: "a-copy", refs[1]: "b-copy"}
	duplicated, created, err := DuplicateClips(linked, refs, 20*timeline.Second, ids)
	if err != nil { t.Fatal(err) }
	if len(created) != 2 { t.Fatalf("created refs = %+v", created) }
	for _, clip := range duplicated.Tracks[0].Clips {
		if clip.ID == "a-copy" || clip.ID == "b-copy" {
			if clip.GroupID != "" || clip.LinkID != "" { t.Fatalf("duplicate inherited relation metadata: %+v", clip) }
		}
	}
	clipboard, err := CopyClips(linked, refs)
	if err != nil { t.Fatal(err) }
	pasteIDs := map[ClipRef]string{refs[0]: "a-paste", refs[1]: "b-paste"}
	pasted, _, err := PasteClips(linked, clipboard, 30*timeline.Second, nil, pasteIDs)
	if err != nil { t.Fatal(err) }
	for _, clip := range pasted.Tracks[0].Clips {
		if clip.ID == "a-paste" || clip.ID == "b-paste" {
			if clip.GroupID != "" || clip.LinkID != "" { t.Fatalf("pasted clip inherited relation metadata: %+v", clip) }
		}
	}
}

func TestRegroupRejectsPartialExistingGroupWithoutMutation(t *testing.T) {
	doc := groupedFixture()
	originalRefs := []ClipRef{{TrackID: "track", ClipID: "a"}, {TrackID: "track", ClipID: "b"}}
	grouped, err := GroupClips(doc, originalRefs, "old-group")
	if err != nil { t.Fatal(err) }

	partial := []ClipRef{{TrackID: "track", ClipID: "a"}, {TrackID: "track-2", ClipID: "c"}}
	if _, err := GroupClips(grouped, partial, "new-group"); err == nil {
		t.Fatal("regrouping a subset must not silently detach the unselected old member")
	}
	if grouped.Tracks[0].Clips[0].GroupID != "old-group" || grouped.Tracks[0].Clips[1].GroupID != "old-group" {
		t.Fatal("failed regroup mutated the original document")
	}
}

func TestRelinkRejectsPartialExistingLinkSetWithoutMutation(t *testing.T) {
	doc := groupedFixture()
	originalRefs := []ClipRef{{TrackID: "track", ClipID: "a"}, {TrackID: "track", ClipID: "b"}}
	linked, err := LinkClips(doc, originalRefs, "old-link")
	if err != nil { t.Fatal(err) }

	partial := []ClipRef{{TrackID: "track", ClipID: "a"}, {TrackID: "track-2", ClipID: "c"}}
	if _, err := LinkClips(linked, partial, "new-link"); err == nil {
		t.Fatal("relinking a subset must not silently detach the unselected old member")
	}
	if linked.Tracks[0].Clips[0].LinkID != "old-link" || linked.Tracks[0].Clips[1].LinkID != "old-link" {
		t.Fatal("failed relink mutated the original document")
	}
}
