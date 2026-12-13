package editing

import (
	"errors"
	"fmt"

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

// SetClipGainEnvelope replaces the complete clip-relative gain envelope.
func SetClipGainEnvelope(doc timeline.Document, trackID, clipID string, points []timeline.AutomationPoint) (timeline.Document, error) {
	out := cloneDocument(doc)
	track, clip, err := findClip(&out, trackID, clipID)
	if err != nil { return timeline.Document{}, err }
	if track.Locked { return timeline.Document{}, fmt.Errorf("track %q is locked", trackID) }
	clip.GainEnvelope = append([]timeline.AutomationPoint(nil), points...)
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	return out, nil
}

// InsertClipGainPoint inserts a new point at a clip-relative timeline offset.
func InsertClipGainPoint(doc timeline.Document, trackID, clipID string, point timeline.AutomationPoint) (timeline.Document, error) {
	out := cloneDocument(doc)
	track, clip, err := findClip(&out, trackID, clipID)
	if err != nil { return timeline.Document{}, err }
	if track.Locked { return timeline.Document{}, fmt.Errorf("track %q is locked", trackID) }
	for _, existing := range clip.GainEnvelope {
		if existing.Offset == point.Offset { return timeline.Document{}, errors.New("gain-envelope point already exists at offset") }
	}
	clip.GainEnvelope = append(clip.GainEnvelope, point)
	sort.Slice(clip.GainEnvelope, func(i,j int) bool { return clip.GainEnvelope[i].Offset < clip.GainEnvelope[j].Offset })
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	return out, nil
}

// MoveClipGainPoint moves one existing point. Crossing a neighboring point is
// rejected rather than silently changing the point's identity/order.
func MoveClipGainPoint(doc timeline.Document, trackID, clipID string, index int, offset timeline.Time, value float64) (timeline.Document, error) {
	out := cloneDocument(doc)
	track, clip, err := findClip(&out, trackID, clipID)
	if err != nil { return timeline.Document{}, err }
	if track.Locked { return timeline.Document{}, fmt.Errorf("track %q is locked", trackID) }
	if index < 0 || index >= len(clip.GainEnvelope) { return timeline.Document{}, errors.New("gain-envelope point index is out of range") }
	if index > 0 && offset <= clip.GainEnvelope[index-1].Offset || index+1 < len(clip.GainEnvelope) && offset >= clip.GainEnvelope[index+1].Offset {
		return timeline.Document{}, errors.New("gain-envelope point cannot cross its neighbors")
	}
	clip.GainEnvelope[index].Offset = offset
	clip.GainEnvelope[index].Value = value
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	return out, nil
}

// DeleteClipGainPoint removes one existing point.
func DeleteClipGainPoint(doc timeline.Document, trackID, clipID string, index int) (timeline.Document, error) {
	out := cloneDocument(doc)
	track, clip, err := findClip(&out, trackID, clipID)
	if err != nil { return timeline.Document{}, err }
	if track.Locked { return timeline.Document{}, fmt.Errorf("track %q is locked", trackID) }
	if index < 0 || index >= len(clip.GainEnvelope) { return timeline.Document{}, errors.New("gain-envelope point index is out of range") }
	clip.GainEnvelope = append(clip.GainEnvelope[:index], clip.GainEnvelope[index+1:]...)
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	return out, nil
}
