package editing

import (
	"errors"
	"fmt"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// ClipTiming is the complete set of timing fields edited together by a
// numeric inspector. Source bounds are media-time values; Start is timeline
// time. Rate maps source duration to timeline duration.
type ClipTiming struct {
	Start    timeline.Time
	SourceIn timeline.Time
	SourceOut timeline.Time
	Rate     timeline.Rate
}

// SetClipTiming atomically replaces a clip's timeline start, source interval,
// and playback rate. It validates the resulting document and track collision
// policy before returning a new immutable document.
func SetClipTiming(doc timeline.Document, trackID, clipID string, timing ClipTiming) (timeline.Document, error) {
	if timing.Start < 0 { return timeline.Document{}, errors.New("clip start cannot be negative") }
	if timing.SourceIn < 0 || timing.SourceOut <= timing.SourceIn {
		return timeline.Document{}, errors.New("source out must be after a non-negative source in")
	}
	if err := timing.Rate.Validate(); err != nil { return timeline.Document{}, err }
	out := cloneDocument(doc)
	track, clip, err := findClip(&out, trackID, clipID)
	if err != nil { return timeline.Document{}, err }
	if track.Locked { return timeline.Document{}, fmt.Errorf("track %q is locked", trackID) }
	clip.Start = timing.Start
	clip.SourceIn = timing.SourceIn
	clip.SourceOut = timing.SourceOut
	clip.Rate = timing.Rate
	sortTrackClips(track)
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	if err := validateTrackOverlap(*track); err != nil { return timeline.Document{}, err }
	return out, nil
}

// SetClipMuted changes a clip's mute state without changing its arrangement.
func SetClipMuted(doc timeline.Document, trackID, clipID string, muted bool) (timeline.Document, error) {
	out := cloneDocument(doc)
	track, clip, err := findClip(&out, trackID, clipID)
	if err != nil { return timeline.Document{}, err }
	clip.Muted = muted
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	_ = track
	return out, nil
}

// RenameTrack changes a track's display name. IDs remain stable for selection,
// automation, host references, and persisted links.
func RenameTrack(doc timeline.Document, trackID, name string) (timeline.Document, error) {
	if name == "" { return timeline.Document{}, errors.New("track name cannot be empty") }
	return updateTrack(doc, trackID, func(track *timeline.Track) { track.Name = name })
}
