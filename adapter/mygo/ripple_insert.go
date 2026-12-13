package mygo

import (
	"fmt"

	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

// rippleInsertAcrossTracks applies a host-independent identity policy for
// right-hand clip segments created when the insertion point crosses clips.
func rippleInsertAcrossTracks(doc timeline.Document, position, duration timeline.Time) (timeline.Document, error) {
	used := make(map[string]struct{})
	for _, track := range doc.Tracks {
		for _, clip := range track.Clips {
			used[clip.ID] = struct{}{}
		}
	}
	rightIDs := make(map[editing.ClipRef]string)
	for _, track := range doc.Tracks {
		for _, clip := range track.Clips {
			end, err := clip.End()
			if err != nil {
				return timeline.Document{}, err
			}
			if clip.Start >= position || end <= position {
				continue
			}
			for suffix := 1; ; suffix++ {
				id := fmt.Sprintf("%s-ripple-right-%d", clip.ID, suffix)
				if _, exists := used[id]; exists {
					continue
				}
				used[id] = struct{}{}
				rightIDs[editing.ClipRef{TrackID: track.ID, ClipID: clip.ID}] = id
				break
			}
		}
	}
	return editing.RippleInsertTimeAcrossTracksWithSplit(doc, position, duration, rightIDs)
}
