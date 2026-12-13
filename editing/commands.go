package editing

import (
	"errors"
	"fmt"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// DeleteClips removes all referenced clips atomically. A stale reference or a
// locked track aborts the whole operation; the input document is never mutated.
func DeleteClips(doc timeline.Document, refs []ClipRef) (timeline.Document, error) {
	out := cloneDocument(doc)
	if len(refs) == 0 { return out, nil }
	wanted := make(map[ClipRef]struct{}, len(refs))
	for _, ref := range refs {
		if _, duplicate := wanted[ref]; duplicate { continue }
		wanted[ref] = struct{}{}
		found := false
		for _, track := range out.Tracks {
			if track.ID != ref.TrackID { continue }
			if track.Locked { return timeline.Document{}, fmt.Errorf("track %q is locked", ref.TrackID) }
			for _, clip := range track.Clips { if clip.ID == ref.ClipID { found = true; break } }
			break
		}
		if !found { return timeline.Document{}, fmt.Errorf("clip %q not found in track %q", ref.ClipID, ref.TrackID) }
	}
	for ti := range out.Tracks {
		track := &out.Tracks[ti]
		kept := track.Clips[:0]
		for _, clip := range track.Clips {
			if _, remove := wanted[ClipRef{TrackID: track.ID, ClipID: clip.ID}]; !remove { kept = append(kept, clip) }
		}
		track.Clips = kept
	}
	normalizeSingletonRelations(&out)
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	return out, nil
}

// normalizeSingletonRelations removes group/link metadata when deletion leaves
// only one surviving member. A one-clip relation has no editing semantics.
func normalizeSingletonRelations(doc *timeline.Document) {
	groupCounts := make(map[string]int)
	linkCounts := make(map[string]int)
	for _, track := range doc.Tracks {
		for _, clip := range track.Clips {
			if clip.GroupID != "" { groupCounts[clip.GroupID]++ }
			if clip.LinkID != "" { linkCounts[clip.LinkID]++ }
		}
	}
	for ti := range doc.Tracks {
		for ci := range doc.Tracks[ti].Clips {
			clip := &doc.Tracks[ti].Clips[ci]
			if clip.GroupID != "" && groupCounts[clip.GroupID] < 2 { clip.GroupID = "" }
			if clip.LinkID != "" && linkCounts[clip.LinkID] < 2 { clip.LinkID = "" }
		}
	}
}
