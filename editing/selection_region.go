package editing

import (
	"errors"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// SelectAll selects every clip in document order. The first clip becomes the
// anchor; an empty document produces an empty selection.
func (s Selection) SelectAll(doc timeline.Document) Selection {
	out := Selection{Clips: make([]ClipRef, 0)}
	for _, track := range doc.Tracks {
		if track.Hidden { continue }
		for _, clip := range track.Clips {
			out.Clips = append(out.Clips, ClipRef{TrackID: track.ID, ClipID: clip.ID})
		}
	}
	if len(out.Clips) > 0 {
		out.Anchor, out.HasAnchor = out.Clips[0], true
	}
	return out
}

// SelectInRegion replaces the selection with clips intersecting the inclusive
// timeline interval on the supplied tracks. A nil trackIDs slice means all
// tracks. The returned order is document order, not time or paint order.
func (s Selection) SelectInRegion(doc timeline.Document, start, end timeline.Time, trackIDs []string) (Selection, error) {
	if start < 0 || end < 0 {
		return Selection{}, errors.New("selection range cannot be negative")
	}
	if start > end {
		start, end = end, start
	}
	allowed := make(map[string]struct{}, len(trackIDs))
	for _, id := range trackIDs {
		if id == "" {
			return Selection{}, errors.New("track ID cannot be empty")
		}
		allowed[id] = struct{}{}
	}
	out := Selection{Clips: make([]ClipRef, 0)}
	for _, track := range doc.Tracks {
		if track.Hidden { continue }
		if len(trackIDs) > 0 {
			if _, ok := allowed[track.ID]; !ok {
				continue
			}
		}
		for _, clip := range track.Clips {
			clipEnd, err := clip.End()
			if err != nil {
				return Selection{}, err
			}
			if clip.Start <= end && clipEnd >= start {
				out.Clips = append(out.Clips, ClipRef{TrackID: track.ID, ClipID: clip.ID})
			}
		}
	}
	if len(out.Clips) > 0 {
		out.Anchor, out.HasAnchor = out.Clips[0], true
	}
	return out, nil
}
