package editing

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// RippleInsertTimeAcrossTracks inserts an empty timeline interval at position
// and shifts every clip starting at or after that position on every track.
// A clip crossing the insertion point is rejected: splitting media requires a
// caller-supplied ID and an explicit linked-clip policy, so silently moving or
// stretching it would be unsafe. Markers at/after the insertion point move too.
func RippleInsertTimeAcrossTracks(doc timeline.Document, position, duration timeline.Time) (timeline.Document, error) {
	if position < 0 { return timeline.Document{}, errors.New("insert position cannot be negative") }
	if duration <= 0 { return timeline.Document{}, errors.New("insert duration must be positive") }
	if err := doc.Validate(); err != nil { return timeline.Document{}, err }

	out := cloneDocument(doc)
	for ti := range out.Tracks {
		track := &out.Tracks[ti]
		needsShift := false
		for _, clip := range track.Clips {
			end, err := clip.End()
			if err != nil { return timeline.Document{}, err }
			if clip.Start < position && end > position {
				return timeline.Document{}, fmt.Errorf("insert position crosses clip %q on track %q", clip.ID, track.ID)
			}
			if clip.Start >= position { needsShift = true }
		}
		if needsShift && track.Locked {
			return timeline.Document{}, fmt.Errorf("track %q is locked and contains clips that must move", track.ID)
		}
		if !needsShift { continue }
		for ci := range track.Clips {
			clip := &track.Clips[ci]
			if clip.Start < position { continue }
			start := new(big.Int).Add(big.NewInt(int64(clip.Start)), big.NewInt(int64(duration)))
			if !start.IsInt64() || start.Sign() < 0 {
				return timeline.Document{}, fmt.Errorf("insert overflows start of clip %q", clip.ID)
			}
			clip.Start = timeline.Time(start.Int64())
			if _, err := clip.End(); err != nil { return timeline.Document{}, err }
		}
		sortTrackClips(track)
	}
	for i := range out.Markers {
		if out.Markers[i].Position >= position {
			next := new(big.Int).Add(big.NewInt(int64(out.Markers[i].Position)), big.NewInt(int64(duration)))
			if !next.IsInt64() || next.Sign() < 0 { return timeline.Document{}, fmt.Errorf("insert overflows marker %q", out.Markers[i].ID) }
			out.Markers[i].Position = timeline.Time(next.Int64())
		}
	}
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	return out, nil
}

// RippleInsertTime inserts time only on one track, leaving other tracks fixed.
func RippleInsertTime(doc timeline.Document, trackID string, position, duration timeline.Time) (timeline.Document, error) {
	if position < 0 { return timeline.Document{}, errors.New("insert position cannot be negative") }
	if duration <= 0 { return timeline.Document{}, errors.New("insert duration must be positive") }
	out := cloneDocument(doc)
	var track *timeline.Track
	for i := range out.Tracks {
		if out.Tracks[i].ID == trackID {
			track = &out.Tracks[i]
			break
		}
	}
	if track == nil { return timeline.Document{}, fmt.Errorf("track %q not found", trackID) }
	if track.Locked { return timeline.Document{}, fmt.Errorf("track %q is locked", trackID) }
	for _, clip := range track.Clips {
		end, endErr := clip.End()
		if endErr != nil { return timeline.Document{}, endErr }
		if clip.Start < position && end > position {
			return timeline.Document{}, fmt.Errorf("insert position crosses clip %q on track %q", clip.ID, trackID)
		}
	}
	for i := range track.Clips {
		if track.Clips[i].Start < position { continue }
		next := new(big.Int).Add(big.NewInt(int64(track.Clips[i].Start)), big.NewInt(int64(duration)))
		if !next.IsInt64() { return timeline.Document{}, fmt.Errorf("insert overflows clip %q", track.Clips[i].ID) }
		track.Clips[i].Start = timeline.Time(next.Int64())
	}
	sortTrackClips(track)
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	if err := validateTrackOverlap(*track); err != nil { return timeline.Document{}, err }
	return out, nil
}
