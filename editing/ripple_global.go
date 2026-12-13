package editing

import (
	"errors"
	"fmt"
	"math/big"
	"sort"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// RippleDeleteClipsAcrossTracks removes the selected clips and closes the
// union of their timeline intervals across every track. This is the linked
// timeline behavior used by editors when a deletion must keep all tracks in
// sync. Unselected clips intersecting a removed interval cause the entire
// operation to fail; clips are never silently truncated or deleted.
//
// The input document is not mutated. The returned document is validated and
// all affected tracks are shifted atomically.
func RippleDeleteClipsAcrossTracks(doc timeline.Document, refs []ClipRef) (timeline.Document, error) {
	if len(refs) == 0 {
		return timeline.Document{}, errors.New("at least one clip is required")
	}

	out := cloneDocument(doc)
	selected := make(map[ClipRef]struct{}, len(refs))
	ranges := make([]timeInterval, 0, len(refs))
	for _, ref := range refs {
		if _, exists := selected[ref]; exists {
			continue
		}
		selected[ref] = struct{}{}
		track, clip, err := findClip(&out, ref.TrackID, ref.ClipID)
		if err != nil {
			return timeline.Document{}, err
		}
		if track.Locked {
			return timeline.Document{}, fmt.Errorf("track %q is locked", track.ID)
		}
		end, err := clip.End()
		if err != nil {
			return timeline.Document{}, err
		}
		ranges = append(ranges, timeInterval{start: clip.Start, end: end})
	}
	if len(selected) == 0 {
		return timeline.Document{}, errors.New("at least one clip is required")
	}

	sort.Slice(ranges, func(i, j int) bool { return ranges[i].start < ranges[j].start })
	merged := make([]timeInterval, 0, len(ranges))
	for _, current := range ranges {
		if len(merged) == 0 || current.start > merged[len(merged)-1].end {
			merged = append(merged, current)
			continue
		}
		if current.end > merged[len(merged)-1].end {
			merged[len(merged)-1].end = current.end
		}
	}

	// Validate all tracks before changing any clip. An unselected clip that
	// crosses a deleted interval would need a split/trim policy, so reject it.
	for _, track := range out.Tracks {
		for _, clip := range track.Clips {
			if _, remove := selected[ClipRef{TrackID: track.ID, ClipID: clip.ID}]; remove {
				continue
			}
			end, err := clip.End()
			if err != nil {
				return timeline.Document{}, err
			}
			for _, cut := range merged {
				if clip.Start < cut.end && end > cut.start {
					return timeline.Document{}, fmt.Errorf(
						"global ripple range overlaps unselected clip %q on track %q",
						clip.ID, track.ID,
					)
				}
			}
		}
	}

	for ti := range out.Tracks {
		track := &out.Tracks[ti]
		kept := make([]timeline.Clip, 0, len(track.Clips))
		for _, clip := range track.Clips {
			if _, remove := selected[ClipRef{TrackID: track.ID, ClipID: clip.ID}]; remove {
				continue
			}
			var shift big.Int
			for _, cut := range merged {
				if cut.end > clip.Start {
					break
				}
				shift.Add(&shift, big.NewInt(int64(cut.end-cut.start)))
			}
			if shift.Sign() > 0 {
				start := new(big.Int).Sub(big.NewInt(int64(clip.Start)), &shift)
				if !start.IsInt64() || start.Sign() < 0 {
					return timeline.Document{}, fmt.Errorf("global ripple shift makes clip %q start invalid", clip.ID)
				}
				clip.Start = timeline.Time(start.Int64())
			}
			kept = append(kept, clip)
		}
		track.Clips = kept
		sortTrackClips(track)
	}

	shiftTimelineAnnotationsAfterRippleDelete(&out, merged)
	for i := range out.Markers {
		out.Markers[i].Position = mapTimeAfterRippleDelete(out.Markers[i].Position, merged)
	}

	if err := out.Validate(); err != nil {
		return timeline.Document{}, err
	}
	for _, track := range out.Tracks {
		if err := validateTrackOverlap(track); err != nil {
			return timeline.Document{}, err
		}
	}
	return out, nil
}


// mapTimeAfterRippleDelete maps an old timeline point into the compacted
// timeline. Points inside a removed interval collapse to that interval's new
// boundary; points after it lose the removed duration.
func mapTimeAfterRippleDelete(at timeline.Time, removed []timeInterval) timeline.Time {
	var shift timeline.Time
	for _, cut := range removed {
		if at <= cut.start { break }
		if at < cut.end { return cut.start - shift }
		shift += cut.end - cut.start
	}
	return at - shift
}

// shiftTimelineAnnotationsAfterRippleDelete preserves the surviving portion
// of each range. A range fully consumed by deleted time is removed.
func shiftTimelineAnnotationsAfterRippleDelete(doc *timeline.Document, removed []timeInterval) {
	kept := make([]timeline.Annotation, 0, len(doc.Annotations))
	for _, annotation := range doc.Annotations {
		start := mapTimeAfterRippleDelete(annotation.Start, removed)
		end := mapTimeAfterRippleDelete(annotation.End, removed)
		if end <= start { continue }
		annotation.Start, annotation.End = start, end
		kept = append(kept, annotation)
	}
	keptIDs := make(map[string]struct{}, len(kept))
	for _, annotation := range kept { keptIDs[annotation.ID] = struct{}{} }
	for i := range kept {
		if _, ok := keptIDs[kept[i].StartLinkID]; !ok { kept[i].StartLinkID = "" }
		if _, ok := keptIDs[kept[i].EndLinkID]; !ok { kept[i].EndLinkID = "" }
	}
	doc.Annotations = kept
}
