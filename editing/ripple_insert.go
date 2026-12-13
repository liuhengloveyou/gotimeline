package editing

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// RippleInsertTimeAcrossTracks inserts an empty interval at position and
// shifts downstream content on every track. A clip crossing the insertion
// point is rejected unless the caller uses RippleInsertTimeAcrossTracksWithSplit
// and supplies a fresh ID for its right-hand segment.
func RippleInsertTimeAcrossTracks(doc timeline.Document, position, duration timeline.Time) (timeline.Document, error) {
	return RippleInsertTimeAcrossTracksWithSplit(doc, position, duration, nil)
}

// RippleInsertTimeAcrossTracksWithSplit inserts an interval across the whole
// arrangement. Clips crossing the insertion point are split at that point;
// their right segments move after the inserted gap. rightIDs must contain one
// fresh ID for every crossing clip, keyed by its original ClipRef. The
// operation is atomic: invalid IDs, locked tracks, impossible source splits,
// overflow, or overlap return no modified document.
//
// The left segment retains the original fade-in and the right segment retains
// the original fade-out. No artificial fade is introduced at the split.
// Clip-relative gain automation is divided at the split boundary.
func RippleInsertTimeAcrossTracksWithSplit(doc timeline.Document, position, duration timeline.Time, rightIDs map[ClipRef]string) (timeline.Document, error) {
	if position < 0 {
		return timeline.Document{}, errors.New("insert position cannot be negative")
	}
	if duration <= 0 {
		return timeline.Document{}, errors.New("insert duration must be positive")
	}
	if err := doc.Validate(); err != nil {
		return timeline.Document{}, fmt.Errorf("invalid input document: %w", err)
	}

	insertEnd := new(big.Int).Add(big.NewInt(int64(position)), big.NewInt(int64(duration)))
	if !insertEnd.IsInt64() {
		return timeline.Document{}, errors.New("insert interval end overflows")
	}

	out := cloneDocument(doc)
	usedIDs := make(map[string]struct{})
	for _, track := range doc.Tracks {
		for _, clip := range track.Clips {
			usedIDs[clip.ID] = struct{}{}
		}
	}
	consumed := make(map[ClipRef]struct{}, len(rightIDs))

	for ti := range out.Tracks {
		track := &out.Tracks[ti]
		crossing := make(map[string]struct{})
		needsShift := false
		for _, clip := range track.Clips {
			end, err := clip.End()
			if err != nil {
				return timeline.Document{}, err
			}
			if clip.Start < position && end > position {
				crossing[clip.ID] = struct{}{}
				needsShift = true
			} else if clip.Start >= position {
				needsShift = true
			}
		}
		if needsShift && track.Locked {
			return timeline.Document{}, fmt.Errorf("track %q is locked and contains clips that must move or split", track.ID)
		}

		updated := make([]timeline.Clip, 0, len(track.Clips)+len(crossing))
		for _, clip := range track.Clips {
			if _, split := crossing[clip.ID]; split {
				ref := ClipRef{TrackID: track.ID, ClipID: clip.ID}
				rightID := rightIDs[ref]
				if rightID == "" {
					return timeline.Document{}, fmt.Errorf("right clip ID is required for crossing clip %q on track %q", clip.ID, track.ID)
				}
				if _, exists := usedIDs[rightID]; exists {
					return timeline.Document{}, fmt.Errorf("right clip ID %q is not fresh", rightID)
				}
				usedIDs[rightID] = struct{}{}
				consumed[ref] = struct{}{}

				left, right, err := splitClipValue(clip, position, rightID)
				if err != nil {
					return timeline.Document{}, fmt.Errorf("split clip %q: %w", clip.ID, err)
				}
				right.Start = timeline.Time(insertEnd.Int64())
				if _, err := right.End(); err != nil {
					return timeline.Document{}, fmt.Errorf("shift right segment of clip %q: %w", clip.ID, err)
				}
				updated = append(updated, left, right)
				continue
			}

			if clip.Start >= position {
				next := new(big.Int).Add(big.NewInt(int64(clip.Start)), big.NewInt(int64(duration)))
				if !next.IsInt64() {
					return timeline.Document{}, fmt.Errorf("insert overflows start of clip %q", clip.ID)
				}
				clip.Start = timeline.Time(next.Int64())
				if _, err := clip.End(); err != nil {
					return timeline.Document{}, fmt.Errorf("shift clip %q: %w", clip.ID, err)
				}
			}
			updated = append(updated, clip)
		}
		track.Clips = updated
		sortTrackClips(track)
		if err := validateTrackOverlap(*track); err != nil {
			return timeline.Document{}, err
		}
	}

	for ref := range rightIDs {
		if _, ok := consumed[ref]; !ok {
			return timeline.Document{}, fmt.Errorf("right clip ID supplied for non-crossing or unknown clip %q", ref.ClipID)
		}
	}
	for i := range out.Markers {
		if out.Markers[i].Position >= position {
			next := new(big.Int).Add(big.NewInt(int64(out.Markers[i].Position)), big.NewInt(int64(duration)))
			if !next.IsInt64() {
				return timeline.Document{}, fmt.Errorf("insert overflows marker %q", out.Markers[i].ID)
			}
			out.Markers[i].Position = timeline.Time(next.Int64())
		}
	}
	// Inserting exactly at a linked boundary intentionally opens a gap, so
	// the former adjacency relation must be removed rather than left dangling.
	for i := range out.Annotations {
		a := &out.Annotations[i]
		if a.EndLinkID != "" && a.End == position {
			if peer := annotationByID(out.Annotations, a.EndLinkID); peer >= 0 && out.Annotations[peer].StartLinkID == a.ID && out.Annotations[peer].Start == position {
				a.EndLinkID = ""
				out.Annotations[peer].StartLinkID = ""
			}
		}
	}
	for i := range out.Annotations {
		a := &out.Annotations[i]
		if a.Start >= position {
			start := new(big.Int).Add(big.NewInt(int64(a.Start)), big.NewInt(int64(duration)))
			if !start.IsInt64() { return timeline.Document{}, fmt.Errorf("insert overflows annotation %q start", a.ID) }
			a.Start = timeline.Time(start.Int64())
		}
		if a.End > position {
			end := new(big.Int).Add(big.NewInt(int64(a.End)), big.NewInt(int64(duration)))
			if !end.IsInt64() { return timeline.Document{}, fmt.Errorf("insert overflows annotation %q end", a.ID) }
			a.End = timeline.Time(end.Int64())
		}
	}
	if err := out.Validate(); err != nil {
		return timeline.Document{}, err
	}
	return out, nil
}

// splitClipValue divides a clip while preserving source mapping, outer fades,
// and the clip-relative automation curve on both sides.
func splitClipValue(clip timeline.Clip, at timeline.Time, rightID string) (timeline.Clip, timeline.Clip, error) {
	end, err := clip.End()
	if err != nil {
		return timeline.Clip{}, timeline.Clip{}, err
	}
	if at <= clip.Start || at >= end {
		return timeline.Clip{}, timeline.Clip{}, errors.New("split position must be inside the clip")
	}
	if err := clip.Rate.Validate(); err != nil {
		return timeline.Clip{}, timeline.Clip{}, err
	}

	offset := int64(at - clip.Start)
	n := new(big.Int).Mul(big.NewInt(offset), new(big.Int).SetUint64(uint64(clip.Rate.Numerator)))
	d := new(big.Int).SetUint64(uint64(clip.Rate.Denominator))
	sourceOffset := roundQuotient(n, d)
	sourceSplit := new(big.Int).Add(big.NewInt(int64(clip.SourceIn)), sourceOffset)
	if !sourceSplit.IsInt64() || sourceSplit.Cmp(big.NewInt(int64(clip.SourceIn))) <= 0 ||
		sourceSplit.Cmp(big.NewInt(int64(clip.SourceOut))) >= 0 {
		return timeline.Clip{}, timeline.Clip{}, errors.New("split position cannot produce two non-empty source ranges")
	}

	left := clip
	right := clip
	right.ID = rightID
	right.Start = at
	right.SourceIn = timeline.Time(sourceSplit.Int64())
	left.SourceOut = timeline.Time(sourceSplit.Int64())
	left.FadeOut = 0
	right.FadeIn = 0

	if len(clip.GainEnvelope) > 0 {
		leftPoints, rightPoints, splitErr := splitGainEnvelope(clip.GainEnvelope, at-clip.Start)
		if splitErr != nil { return timeline.Clip{}, timeline.Clip{}, splitErr }
		left.GainEnvelope = leftPoints
		right.GainEnvelope = rightPoints
	}
	return left, right, nil
}

// RippleInsertTime inserts time only on one track, leaving other tracks fixed.
// A clip crossing the insertion point is rejected; use the cross-track split
// variant when an explicit split identity policy is available.
func RippleInsertTime(doc timeline.Document, trackID string, position, duration timeline.Time) (timeline.Document, error) {
	if position < 0 {
		return timeline.Document{}, errors.New("insert position cannot be negative")
	}
	if duration <= 0 {
		return timeline.Document{}, errors.New("insert duration must be positive")
	}
	if err := doc.Validate(); err != nil {
		return timeline.Document{}, fmt.Errorf("invalid input document: %w", err)
	}
	out := cloneDocument(doc)
	var track *timeline.Track
	for i := range out.Tracks {
		if out.Tracks[i].ID == trackID {
			track = &out.Tracks[i]
			break
		}
	}
	if track == nil {
		return timeline.Document{}, fmt.Errorf("track %q not found", trackID)
	}

	needsShift := false
	for _, clip := range track.Clips {
		end, err := clip.End()
		if err != nil {
			return timeline.Document{}, err
		}
		if clip.Start < position && end > position {
			return timeline.Document{}, fmt.Errorf("insert position crosses clip %q on track %q", clip.ID, trackID)
		}
		if clip.Start >= position {
			needsShift = true
		}
	}
	if needsShift && track.Locked {
		return timeline.Document{}, fmt.Errorf("track %q is locked", trackID)
	}

	for i := range track.Clips {
		if track.Clips[i].Start < position {
			continue
		}
		next := new(big.Int).Add(big.NewInt(int64(track.Clips[i].Start)), big.NewInt(int64(duration)))
		if !next.IsInt64() {
			return timeline.Document{}, fmt.Errorf("insert overflows clip %q", track.Clips[i].ID)
		}
		track.Clips[i].Start = timeline.Time(next.Int64())
		if _, err := track.Clips[i].End(); err != nil {
			return timeline.Document{}, fmt.Errorf("shift clip %q: %w", track.Clips[i].ID, err)
		}
	}
	sortTrackClips(track)
	if err := out.Validate(); err != nil {
		return timeline.Document{}, err
	}
	if err := validateTrackOverlap(*track); err != nil {
		return timeline.Document{}, err
	}
	return out, nil
}
