package editing

import (
	"errors"
	"fmt"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// GroupClips assigns the referenced clips to one persistent edit group.
// groupID must be a fresh, non-empty identifier.
func GroupClips(doc timeline.Document, refs []ClipRef, groupID string) (timeline.Document, error) {
	if groupID == "" { return timeline.Document{}, errors.New("group ID is required") }
	out, indexes, err := relationTargets(doc, refs, 2)
	if err != nil { return timeline.Document{}, err }
	oldGroups := make(map[string]struct{})
	for _, target := range indexes {
		if id := out.Tracks[target.track].Clips[target.clip].GroupID; id != "" { oldGroups[id] = struct{}{} }
	}
	if err := validateCompleteRelationSelection(out, refs, func(c timeline.Clip) string { return c.GroupID }, oldGroups); err != nil {
		return timeline.Document{}, fmt.Errorf("cannot regroup a partial existing group: %w", err)
	}
	for _, track := range out.Tracks {
		for _, clip := range track.Clips {
			if clip.GroupID == groupID {
				if _, replacing := oldGroups[groupID]; !replacing { return timeline.Document{}, fmt.Errorf("group ID %q is already in use", groupID) }
			}
		}
	}
	for ti := range out.Tracks {
		for ci := range out.Tracks[ti].Clips {
			if _, ok := oldGroups[out.Tracks[ti].Clips[ci].GroupID]; ok { out.Tracks[ti].Clips[ci].GroupID = "" }
		}
	}
	for _, target := range indexes { out.Tracks[target.track].Clips[target.clip].GroupID = groupID }
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	return out, nil
}

// UngroupClips removes the group relation for every group touched by refs.
func UngroupClips(doc timeline.Document, refs []ClipRef) (timeline.Document, error) {
	out, indexes, err := relationTargets(doc, refs, 1)
	if err != nil { return timeline.Document{}, err }
	groups := make(map[string]struct{})
	for _, target := range indexes {
		if id := out.Tracks[target.track].Clips[target.clip].GroupID; id != "" { groups[id] = struct{}{} }
	}
	for ti := range out.Tracks {
		for ci := range out.Tracks[ti].Clips {
			if _, ok := groups[out.Tracks[ti].Clips[ci].GroupID]; ok { out.Tracks[ti].Clips[ci].GroupID = "" }
		}
	}
	return out, out.Validate()
}

// LinkClips assigns the referenced clips to one persistent linked-edit set.
// Moving or trimming any member will move or trim every linked member.
func LinkClips(doc timeline.Document, refs []ClipRef, linkID string) (timeline.Document, error) {
	if linkID == "" { return timeline.Document{}, errors.New("link ID is required") }
	out, indexes, err := relationTargets(doc, refs, 2)
	if err != nil { return timeline.Document{}, err }
	oldLinks := make(map[string]struct{})
	for _, target := range indexes {
		if id := out.Tracks[target.track].Clips[target.clip].LinkID; id != "" { oldLinks[id] = struct{}{} }
	}
	if err := validateCompleteRelationSelection(out, refs, func(c timeline.Clip) string { return c.LinkID }, oldLinks); err != nil {
		return timeline.Document{}, fmt.Errorf("cannot relink a partial existing link set: %w", err)
	}
	for _, track := range out.Tracks {
		for _, clip := range track.Clips {
			if clip.LinkID == linkID {
				if _, replacing := oldLinks[linkID]; !replacing { return timeline.Document{}, fmt.Errorf("link ID %q is already in use", linkID) }
			}
		}
	}
	for ti := range out.Tracks {
		for ci := range out.Tracks[ti].Clips {
			if _, ok := oldLinks[out.Tracks[ti].Clips[ci].LinkID]; ok { out.Tracks[ti].Clips[ci].LinkID = "" }
		}
	}
	for _, target := range indexes { out.Tracks[target.track].Clips[target.clip].LinkID = linkID }
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	return out, nil
}

// UnlinkClips removes the link relation for every linked set touched by refs.
func UnlinkClips(doc timeline.Document, refs []ClipRef) (timeline.Document, error) {
	out, indexes, err := relationTargets(doc, refs, 1)
	if err != nil { return timeline.Document{}, err }
	links := make(map[string]struct{})
	for _, target := range indexes {
		if id := out.Tracks[target.track].Clips[target.clip].LinkID; id != "" { links[id] = struct{}{} }
	}
	for ti := range out.Tracks {
		for ci := range out.Tracks[ti].Clips {
			if _, ok := links[out.Tracks[ti].Clips[ci].LinkID]; ok { out.Tracks[ti].Clips[ci].LinkID = "" }
		}
	}
	return out, out.Validate()
}

// ExpandRelatedClips returns refs plus all transitive group and link members,
// ordered by document order. This is used by move/trim gestures and commands.
func ExpandRelatedClips(doc timeline.Document, refs []ClipRef) ([]ClipRef, error) {
	if len(refs) == 0 { return nil, errors.New("at least one clip is required") }
	type relation struct { group, link string }
	byRef := make(map[ClipRef]relation)
	groupMembers := make(map[string][]ClipRef)
	linkMembers := make(map[string][]ClipRef)
	for _, track := range doc.Tracks {
		for _, clip := range track.Clips {
			ref := ClipRef{TrackID: track.ID, ClipID: clip.ID}
			byRef[ref] = relation{group: clip.GroupID, link: clip.LinkID}
			if clip.GroupID != "" { groupMembers[clip.GroupID] = append(groupMembers[clip.GroupID], ref) }
			if clip.LinkID != "" { linkMembers[clip.LinkID] = append(linkMembers[clip.LinkID], ref) }
		}
	}
	selected := make(map[ClipRef]struct{}, len(refs))
	queue := make([]ClipRef, 0, len(refs))
	for _, ref := range refs {
		if _, ok := byRef[ref]; !ok { return nil, fmt.Errorf("clip %q not found in track %q", ref.ClipID, ref.TrackID) }
		if _, exists := selected[ref]; exists { return nil, fmt.Errorf("duplicate clip reference %q", ref.ClipID) }
		selected[ref] = struct{}{}
		queue = append(queue, ref)
	}
	for len(queue) > 0 {
		ref := queue[0]
		queue = queue[1:]
		rel := byRef[ref]
		members := append([]ClipRef(nil), groupMembers[rel.group]...)
		members = append(members, linkMembers[rel.link]...)
		for _, member := range members {
			if _, exists := selected[member]; exists { continue }
			selected[member] = struct{}{}
			queue = append(queue, member)
		}
	}
	out := make([]ClipRef, 0, len(selected))
	for _, track := range doc.Tracks {
		for _, clip := range track.Clips {
			ref := ClipRef{TrackID: track.ID, ClipID: clip.ID}
			if _, ok := selected[ref]; ok { out = append(out, ref) }
		}
	}
	return out, nil
}

type relationTarget struct { track, clip int }

func relationTargets(doc timeline.Document, refs []ClipRef, minimum int) (timeline.Document, []relationTarget, error) {
	if len(refs) < minimum { return timeline.Document{}, nil, fmt.Errorf("at least %d clip(s) are required", minimum) }
	out := cloneDocument(doc)
	seen := make(map[ClipRef]struct{}, len(refs))
	targets := make([]relationTarget, 0, len(refs))
	for _, ref := range refs {
		if _, duplicate := seen[ref]; duplicate { return timeline.Document{}, nil, fmt.Errorf("duplicate clip reference %q", ref.ClipID) }
		seen[ref] = struct{}{}
		found := false
		for ti := range out.Tracks {
			if out.Tracks[ti].ID != ref.TrackID { continue }
			if out.Tracks[ti].Locked { return timeline.Document{}, nil, fmt.Errorf("track %q is locked", ref.TrackID) }
			for ci := range out.Tracks[ti].Clips {
				if out.Tracks[ti].Clips[ci].ID == ref.ClipID {
					targets = append(targets, relationTarget{track: ti, clip: ci})
					found = true
					break
				}
			}
			break
		}
		if !found { return timeline.Document{}, nil, fmt.Errorf("clip %q not found in track %q", ref.ClipID, ref.TrackID) }
	}
	return out, targets, nil
}

// validateCompleteRelationSelection prevents replacing only part of an existing
// relation. Otherwise the unselected members would silently become detached.
func validateCompleteRelationSelection(doc timeline.Document, refs []ClipRef, relationID func(timeline.Clip) string, touched map[string]struct{}) error {
	selected := make(map[ClipRef]struct{}, len(refs))
	for _, ref := range refs { selected[ref] = struct{}{} }
	for _, track := range doc.Tracks {
		for _, clip := range track.Clips {
			id := relationID(clip)
			if id == "" { continue }
			if _, affected := touched[id]; !affected { continue }
			ref := ClipRef{TrackID: track.ID, ClipID: clip.ID}
			if _, included := selected[ref]; !included {
				return fmt.Errorf("clip %q in relation %q was not selected", clip.ID, id)
			}
		}
	}
	return nil
}
