package editing

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// SetTrackSolo changes whether a track participates in solo monitoring.
func SetTrackSolo(doc timeline.Document, trackID string, solo bool) (timeline.Document, error) {
	return updateTrack(doc, trackID, func(track *timeline.Track) { track.Solo = solo })
}

// SetTrackPan sets a normalized stereo pan value in the range [-1, 1].
func SetTrackPan(doc timeline.Document, trackID string, pan float64) (timeline.Document, error) {
	if math.IsNaN(pan) || math.IsInf(pan, 0) || pan < -1 || pan > 1 {
		return timeline.Document{}, errors.New("track pan must be finite and between -1 and 1")
	}
	return updateTrack(doc, trackID, func(track *timeline.Track) { track.Pan = pan })
}

// SetTrackHeight changes a track's vertical row height in logical pixels.
func SetTrackHeight(doc timeline.Document,trackID string,height float64)(timeline.Document,error) {
	if math.IsNaN(height)||math.IsInf(height,0)||height<timeline.MinTrackHeight||height>timeline.MaxTrackHeight {
		return timeline.Document{},fmt.Errorf("track height must be between %.0f and %.0f",timeline.MinTrackHeight,timeline.MaxTrackHeight)
	}
	return updateTrack(doc,trackID,func(track *timeline.Track){track.Height=height})
}

// SetTrackHidden controls whether clips on a track are shown in the arrangement.
// The track header remains visible so the user can restore visibility.
func SetTrackHidden(doc timeline.Document, trackID string, hidden bool) (timeline.Document, error) {
	return updateTrack(doc, trackID, func(track *timeline.Track) { track.Hidden = hidden })
}

func updateTrack(doc timeline.Document, trackID string, update func(*timeline.Track)) (timeline.Document, error) {
	if trackID == "" {
		return timeline.Document{}, errors.New("track ID is required")
	}
	out := cloneDocument(doc)
	for i := range out.Tracks {
		if out.Tracks[i].ID != trackID {
			continue
		}
		update(&out.Tracks[i])
		if err := out.Validate(); err != nil {
			return timeline.Document{}, err
		}
		return out, nil
	}
	return timeline.Document{}, fmt.Errorf("track %q not found", trackID)
}

// SetTrackLocked changes whether arrangement edits are allowed on a track.
// Lock state itself can always be changed, including to unlock a track.
func SetTrackLocked(doc timeline.Document, trackID string, locked bool) (timeline.Document, error) {
	if trackID == "" {
		return timeline.Document{}, errors.New("track ID is required")
	}
	out := cloneDocument(doc)
	for i := range out.Tracks {
		if out.Tracks[i].ID != trackID {
			continue
		}
		out.Tracks[i].Locked = locked
		if err := out.Validate(); err != nil {
			return timeline.Document{}, err
		}
		return out, nil
	}
	return timeline.Document{}, fmt.Errorf("track %q not found", trackID)
}

// SetTrackMuted returns a copy of the document with one track's mute state
// changed. Muting is a track-level edit and is allowed even when the track is
// locked against clip arrangement changes.
func SetTrackMuted(doc timeline.Document, trackID string, muted bool) (timeline.Document, error) {
	if trackID == "" {
		return timeline.Document{}, errors.New("track ID is required")
	}
	out := cloneDocument(doc)
	for i := range out.Tracks {
		if out.Tracks[i].ID != trackID {
			continue
		}
		out.Tracks[i].Muted = muted
		if err := out.Validate(); err != nil {
			return timeline.Document{}, err
		}
		return out, nil
	}
	return timeline.Document{}, fmt.Errorf("track %q not found", trackID)
}

// SetTrackVolume changes the linear gain multiplier of one track.
// The value must be finite and non-negative; zero is silence.
func SetTrackVolume(doc timeline.Document, trackID string, volume float64) (timeline.Document, error) {
	if trackID == "" {
		return timeline.Document{}, errors.New("track ID is required")
	}
	if math.IsNaN(volume) || math.IsInf(volume, 0) || volume < 0 {
		return timeline.Document{}, errors.New("track volume must be finite and non-negative")
	}
	out := cloneDocument(doc)
	for i := range out.Tracks {
		if out.Tracks[i].ID != trackID {
			continue
		}
		out.Tracks[i].Volume = volume
		if err := out.Validate(); err != nil {
			return timeline.Document{}, err
		}
		return out, nil
	}
	return timeline.Document{}, fmt.Errorf("track %q not found", trackID)
}


// SetTrackColor assigns a stable #RRGGBB color to a track. Empty clears the override.
func SetTrackColor(doc timeline.Document, trackID, color string) (timeline.Document, error) {
	if color != "" && !validTrackColor(color) {
		return timeline.Document{}, errors.New("track color must be a #RRGGBB hex value")
	}
	return updateTrack(doc, trackID, func(track *timeline.Track) { track.Color = color })
}

func validTrackColor(value string) bool {
	if len(value) != 7 || value[0] != '#' { return false }
	for _, r := range value[1:] {
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) { return false }
	}
	return true
}
