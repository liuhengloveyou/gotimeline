package editing

import (
	"errors"
	"fmt"
	"math"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// SetClipFades changes a clip's fade-in and fade-out durations atomically.
// Fade durations are timeline-time values and may not overlap.
func SetClipFades(doc timeline.Document, trackID, clipID string, fadeIn, fadeOut timeline.Time) (timeline.Document, error) {
	if fadeIn < 0 || fadeOut < 0 {
		return timeline.Document{}, errors.New("fade durations cannot be negative")
	}
	out := cloneDocument(doc)
	track, clip, err := findClip(&out, trackID, clipID)
	if err != nil {
		return timeline.Document{}, err
	}
	if track.Locked {
		return timeline.Document{}, fmt.Errorf("track %q is locked", trackID)
	}
	duration, err := clip.Duration()
	if err != nil {
		return timeline.Document{}, err
	}
	if fadeIn > duration || fadeOut > duration || fadeIn > duration-fadeOut {
		return timeline.Document{}, errors.New("fade durations exceed clip duration")
	}
	clip.FadeIn, clip.FadeOut = fadeIn, fadeOut
	if err := out.Validate(); err != nil {
		return timeline.Document{}, err
	}
	return out, nil
}

// SetClipGain changes the linear gain multiplier of one clip.
// The value must be finite and non-negative; zero is silence.
func SetClipGain(doc timeline.Document, trackID, clipID string, gain float64) (timeline.Document, error) {
	if math.IsNaN(gain) || math.IsInf(gain, 0) || gain < 0 {
		return timeline.Document{}, errors.New("clip gain must be finite and non-negative")
	}
	out := cloneDocument(doc)
	track, clip, err := findClip(&out, trackID, clipID)
	if err != nil {
		return timeline.Document{}, err
	}
	if track.Locked {
		return timeline.Document{}, fmt.Errorf("track %q is locked", trackID)
	}
	clip.Gain = gain
	if err := out.Validate(); err != nil {
		return timeline.Document{}, err
	}
	return out, nil
}
