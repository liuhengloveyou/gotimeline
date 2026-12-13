package editing

import (
	"errors"
	"fmt"
	"sort"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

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


// SetClipGainPointCurve changes the outgoing interpolation mode of one point.
// The curve belongs to the segment from this point to the next point.
func SetClipGainPointCurve(doc timeline.Document, trackID, clipID string, index int, curve timeline.AutomationCurve) (timeline.Document, error) {
	if curve > timeline.AutomationBezier { return timeline.Document{}, errors.New("invalid gain-envelope curve") }
	out := cloneDocument(doc)
	track, clip, err := findClip(&out, trackID, clipID)
	if err != nil { return timeline.Document{}, err }
	if track.Locked { return timeline.Document{}, fmt.Errorf("track %q is locked", trackID) }
	if index < 0 || index >= len(clip.GainEnvelope) { return timeline.Document{}, errors.New("gain-envelope point index is out of range") }
	clip.GainEnvelope[index].Curve = curve
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	return out, nil
}


// SetClipGainPointOutHandle updates the outgoing Bezier control handle.
// The handle is stored relative to the selected point.
func SetClipGainPointOutHandle(doc timeline.Document, trackID, clipID string, index int, handle timeline.AutomationHandle, enabled bool) (timeline.Document, error) {
	out := cloneDocument(doc)
	track, clip, err := findClip(&out, trackID, clipID)
	if err != nil { return timeline.Document{}, err }
	if track.Locked { return timeline.Document{}, fmt.Errorf("track %q is locked", trackID) }
	if index < 0 || index >= len(clip.GainEnvelope) { return timeline.Document{}, errors.New("gain-envelope point index is out of range") }
	point := &clip.GainEnvelope[index]
	point.OutHandle, point.HasOutHandle = handle, enabled
	if enabled { point.Curve = timeline.AutomationBezier }
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	return out, nil
}

// SetClipGainPointInHandle updates the incoming Bezier control handle.
// The handle is stored relative to the selected point.
func SetClipGainPointInHandle(doc timeline.Document, trackID, clipID string, index int, handle timeline.AutomationHandle, enabled bool) (timeline.Document, error) {
	out := cloneDocument(doc)
	track, clip, err := findClip(&out, trackID, clipID)
	if err != nil { return timeline.Document{}, err }
	if track.Locked { return timeline.Document{}, fmt.Errorf("track %q is locked", trackID) }
	if index < 0 || index >= len(clip.GainEnvelope) { return timeline.Document{}, errors.New("gain-envelope point index is out of range") }
	point := &clip.GainEnvelope[index]
	point.InHandle, point.HasInHandle = handle, enabled
	if enabled && index > 0 { clip.GainEnvelope[index-1].Curve = timeline.AutomationBezier }
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	return out, nil
}
