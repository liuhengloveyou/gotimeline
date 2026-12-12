package editing

import (
	"errors"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// ClipRef identifies a clip independently of its current position in a track.
type ClipRef struct {
	TrackID string
	ClipID  string
}

// Selection is editor state, not document content. It is intentionally kept
// outside timeline.Document so selection changes never dirty a project or enter
// the document undo history.
type Selection struct {
	Clips  []ClipRef
	Anchor ClipRef
	HasAnchor bool
}

// Clear returns an empty selection.
func (s Selection) Clear() Selection { return Selection{} }

// Contains reports whether ref is selected.
func (s Selection) Contains(ref ClipRef) bool {
	for _, item := range s.Clips {
		if item == ref { return true }
	}
	return false
}

// Select replaces the current selection with one clip.
func (s Selection) Select(doc timeline.Document, ref ClipRef) (Selection, error) {
	if !clipExists(doc, ref) { return Selection{}, errors.New("cannot select an unknown clip") }
	return Selection{Clips: []ClipRef{ref}, Anchor: ref, HasAnchor: true}, nil
}

// Add adds a clip without changing the existing anchor. The result is ordered
// by document order so adapters get deterministic keyboard navigation.
func (s Selection) Add(doc timeline.Document, ref ClipRef) (Selection, error) {
	if !clipExists(doc, ref) { return Selection{}, errors.New("cannot add an unknown clip to selection") }
	out := cloneSelection(s)
	if !out.Contains(ref) { out.Clips = append(out.Clips, ref) }
	out.Clips = orderSelection(doc, out.Clips)
	if !out.HasAnchor { out.Anchor, out.HasAnchor = ref, true }
	return out, nil
}

// Toggle adds or removes one clip. Removing the anchor chooses the first
// remaining selected clip as the new anchor.
func (s Selection) Toggle(doc timeline.Document, ref ClipRef) (Selection, error) {
	if !clipExists(doc, ref) { return Selection{}, errors.New("cannot toggle an unknown clip") }
	out := cloneSelection(s)
	found := false
	for i, item := range out.Clips {
		if item == ref {
			out.Clips = append(out.Clips[:i], out.Clips[i+1:]...)
			found = true
			break
		}
	}
	if !found { out.Clips = append(out.Clips, ref) }
	out.Clips = orderSelection(doc, out.Clips)
	if len(out.Clips) == 0 { return Selection{}, nil }
	if !out.HasAnchor || out.Anchor == ref && found {
		out.Anchor, out.HasAnchor = out.Clips[0], true
	}
	return out, nil
}

// SelectRange replaces the selection with every clip between two endpoints in
// document order. It works across tracks and does not depend on timeline time.
func (s Selection) SelectRange(doc timeline.Document, from, to ClipRef) (Selection, error) {
	flat := make([]ClipRef, 0)
	fromIndex, toIndex := -1, -1
	for _, track := range doc.Tracks {
		if track.Hidden { continue }
		for _, clip := range track.Clips {
			ref := ClipRef{TrackID: track.ID, ClipID: clip.ID}
			if ref == from { fromIndex = len(flat) }
			if ref == to { toIndex = len(flat) }
			flat = append(flat, ref)
		}
	}
	if fromIndex < 0 || toIndex < 0 { return Selection{}, errors.New("selection range endpoint does not exist") }
	if fromIndex > toIndex { fromIndex, toIndex = toIndex, fromIndex }
	selected := append([]ClipRef(nil), flat[fromIndex:toIndex+1]...)
	return Selection{Clips: selected, Anchor: from, HasAnchor: true}, nil
}

// Bounds returns the absolute timeline interval occupied by the selection.
// It returns ok=false for an empty selection and rejects stale references.
func (s Selection) Bounds(doc timeline.Document) (start, end timeline.Time, ok bool, err error) {
	if len(s.Clips)==0 { return 0,0,false,nil }
	start=timeline.Time(1<<63-1)
	for _,ref:=range s.Clips {
		track,clip,findErr:=findClipInDocument(doc,ref.TrackID,ref.ClipID)
		if findErr!=nil { return 0,0,false,findErr }
		if track.Hidden { continue }
		clipEnd,endErr:=clip.End()
		if endErr!=nil { return 0,0,false,endErr }
		if clip.Start<start { start=clip.Start }
		if clipEnd>end { end=clipEnd }
		ok=true
	}
	if !ok { return 0,0,false,nil }
	return start,end,true,nil
}

// Prune removes references to clips that no longer exist after a document edit.
func (s Selection) Prune(doc timeline.Document) Selection {
	out := Selection{Clips: make([]ClipRef, 0, len(s.Clips))}
	for _, ref := range s.Clips {
		if clipExists(doc, ref) && !out.Contains(ref) { out.Clips = append(out.Clips, ref) }
	}
	out.Clips = orderSelection(doc, out.Clips)
	if s.HasAnchor && clipExists(doc, s.Anchor) && out.Contains(s.Anchor) {
		out.Anchor, out.HasAnchor = s.Anchor, true
	} else if len(out.Clips) > 0 {
		out.Anchor, out.HasAnchor = out.Clips[0], true
	}
	return out
}

func clipExists(doc timeline.Document, ref ClipRef) bool {
	for _, track := range doc.Tracks {
		if track.ID != ref.TrackID { continue }
		for _, clip := range track.Clips { if clip.ID == ref.ClipID { return true } }
		return false
	}
	return false
}

func cloneSelection(s Selection) Selection {
	return Selection{Clips: append([]ClipRef(nil), s.Clips...), Anchor: s.Anchor, HasAnchor: s.HasAnchor}
}

func orderSelection(doc timeline.Document, refs []ClipRef) []ClipRef {
	set := make(map[ClipRef]struct{}, len(refs))
	for _, ref := range refs { set[ref] = struct{}{} }
	ordered := make([]ClipRef, 0, len(set))
	for _, track := range doc.Tracks {
		for _, clip := range track.Clips {
			ref := ClipRef{TrackID: track.ID, ClipID: clip.ID}
			if _, ok := set[ref]; ok { ordered = append(ordered, ref) }
		}
	}
	return ordered
}
