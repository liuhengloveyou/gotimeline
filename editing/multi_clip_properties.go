package editing

import (
	"errors"
	"fmt"
	"math"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// SetClipsGain applies one linear gain value to a selection atomically.
// Every reference must exist and every owning track must be unlocked.
func SetClipsGain(doc timeline.Document, refs []ClipRef, gain float64) (timeline.Document, error) {
	if math.IsNaN(gain) || math.IsInf(gain, 0) || gain < 0 {
		return timeline.Document{}, errors.New("clip gain must be finite and non-negative")
	}
	if len(refs) == 0 { return timeline.Document{}, errors.New("at least one clip is required") }
	out := cloneDocument(doc)
	seen := make(map[ClipRef]struct{}, len(refs))
	for _, ref := range refs {
		if ref.TrackID == "" || ref.ClipID == "" { return timeline.Document{}, errors.New("clip reference requires track and clip IDs") }
		if _, exists := seen[ref]; exists { return timeline.Document{}, fmt.Errorf("duplicate clip reference %q", ref.ClipID) }
		seen[ref] = struct{}{}
		track, clip, err := findClip(&out, ref.TrackID, ref.ClipID)
		if err != nil { return timeline.Document{}, err }
		if track.Locked { return timeline.Document{}, fmt.Errorf("track %q is locked", ref.TrackID) }
		clip.Gain = gain
	}
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	return out, nil
}

// SetClipsMuted applies one mute state to a selection atomically.
func SetClipsMuted(doc timeline.Document, refs []ClipRef, muted bool) (timeline.Document, error) {
	if len(refs) == 0 { return timeline.Document{}, errors.New("at least one clip is required") }
	out := cloneDocument(doc)
	seen := make(map[ClipRef]struct{}, len(refs))
	for _, ref := range refs {
		if ref.TrackID == "" || ref.ClipID == "" { return timeline.Document{}, errors.New("clip reference requires track and clip IDs") }
		if _, exists := seen[ref]; exists { return timeline.Document{}, fmt.Errorf("duplicate clip reference %q", ref.ClipID) }
		seen[ref] = struct{}{}
		_, clip, err := findClip(&out, ref.TrackID, ref.ClipID)
		if err != nil { return timeline.Document{}, err }
		clip.Muted = muted
	}
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	return out, nil
}


// SetClipsFadeDurations updates either or both fade edges for every selected
// clip. Nil leaves that edge unchanged; all clips are validated atomically.
func SetClipsFadeDurations(doc timeline.Document, refs []ClipRef, fadeIn, fadeOut *timeline.Time) (timeline.Document, error) {
	if len(refs) == 0 { return timeline.Document{}, errors.New("at least one clip is required") }
	if fadeIn == nil && fadeOut == nil { return timeline.Document{}, errors.New("at least one fade edge must be provided") }
	if fadeIn != nil && *fadeIn < 0 || fadeOut != nil && *fadeOut < 0 {
		return timeline.Document{}, errors.New("fade durations cannot be negative")
	}
	out := cloneDocument(doc)
	seen := make(map[ClipRef]struct{}, len(refs))
	for _, ref := range refs {
		if ref.TrackID == "" || ref.ClipID == "" { return timeline.Document{}, errors.New("clip reference requires track and clip IDs") }
		if _, exists := seen[ref]; exists { return timeline.Document{}, fmt.Errorf("duplicate clip reference %q", ref.ClipID) }
		seen[ref] = struct{}{}
		track, clip, err := findClip(&out, ref.TrackID, ref.ClipID)
		if err != nil { return timeline.Document{}, err }
		if track.Locked { return timeline.Document{}, fmt.Errorf("track %q is locked", ref.TrackID) }
		if fadeIn != nil { clip.FadeIn = *fadeIn }
		if fadeOut != nil { clip.FadeOut = *fadeOut }
		duration, err := clip.Duration()
		if err != nil { return timeline.Document{}, err }
		if clip.FadeIn > duration || clip.FadeOut > duration || clip.FadeIn > duration-clip.FadeOut {
			return timeline.Document{}, fmt.Errorf("fade durations exceed clip %q duration", clip.ID)
		}
	}
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	return out, nil
}
