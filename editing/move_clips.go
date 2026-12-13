package editing

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// MoveClips moves a set of clips by the same timeline delta as one atomic edit.
// The relative timing and track assignment of the clips are preserved. If any
// reference is stale, any source track is locked, the result goes before zero,
// or any affected track violates its overlap policy, the original document is
// returned unchanged with an error.
func MoveClips(doc timeline.Document, refs []ClipRef, delta timeline.Time) (timeline.Document, error) {
	if len(refs) == 0 {
		return timeline.Document{}, errors.New("at least one clip is required")
	}
	expanded, err := ExpandRelatedClips(doc, refs)
	if err != nil { return timeline.Document{}, err }
	refs = expanded
	out := cloneDocument(doc)
	seen := make(map[ClipRef]struct{}, len(refs))
	affected := make(map[string]struct{})
	for _, ref := range refs {
		if _, ok := seen[ref]; ok {
			return timeline.Document{}, fmt.Errorf("duplicate clip reference %q", ref.ClipID)
		}
		seen[ref] = struct{}{}
		track, clip, err := findClip(&out, ref.TrackID, ref.ClipID)
		if err != nil {
			return timeline.Document{}, err
		}
		if track.Locked {
			return timeline.Document{}, fmt.Errorf("track %q is locked", ref.TrackID)
		}
		start := new(big.Int).Add(big.NewInt(int64(clip.Start)), big.NewInt(int64(delta)))
		if !start.IsInt64() || start.Sign() < 0 {
			return timeline.Document{}, fmt.Errorf("moving clip %q produces an invalid start time", ref.ClipID)
		}
		clip.Start = timeline.Time(start.Int64())
		affected[ref.TrackID] = struct{}{}
	}
	for i := range out.Tracks {
		if _, ok := affected[out.Tracks[i].ID]; !ok {
			continue
		}
		sortTrackClips(&out.Tracks[i])
	}
	if err := out.Validate(); err != nil {
		return timeline.Document{}, err
	}
	for i := range out.Tracks {
		if _, ok := affected[out.Tracks[i].ID]; !ok {
			continue
		}
		if err := validateTrackOverlap(out.Tracks[i]); err != nil {
			return timeline.Document{}, err
		}
	}
	return out, nil
}
