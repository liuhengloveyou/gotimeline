package mygo

import (
	"errors"
	"math"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

const playbackTrackHeaderWidth = 168

// UpdatePlaybackPosition publishes a host playback-clock position without
// creating an undo entry. The host remains responsible for audio/video
// scheduling and for enforcing LoopRegion when LoopEnabled is true.
func (s *State) UpdatePlaybackPosition(position timeline.Time) error {
	if s == nil || s.Playhead == nil {
		return errors.New("gotimeline: playback state is not initialized")
	}
	if position < 0 {
		return errors.New("gotimeline: playback position cannot be negative")
	}
	s.Playhead.Set(position)
	s.followPlaybackPosition(position)
	return nil
}

// SetPlaybackFollow controls whether the viewport follows host playback.
// It is deliberately separate from transport state: pausing playback does not
// change this preference.
func (s *State) SetPlaybackFollow(enabled bool) {
	if s == nil || s.PlaybackFollow == nil {
		return
	}
	s.PlaybackFollow.Set(enabled)
}

func (s *State) followPlaybackPosition(position timeline.Time) {
	if s == nil || s.PlaybackFollow == nil || !s.PlaybackFollow.Peek() ||
		s.Viewport == nil || s.WaveformWidth == nil {
		return
	}
	width := float64(s.WaveformWidth.Peek()) - playbackTrackHeaderWidth
	if width <= 1 {
		return
	}
	viewport := s.Viewport.Peek()
	x, err := viewport.XAt(position)
	if err != nil {
		return
	}
	// Keep the playhead around 70% of the body width, giving the user
	// useful look-ahead space while avoiding a viewport shift every frame.
	target := width * 0.70
	if x >= width*0.82 || x < 0 {
		delta := x - target
		if math.Abs(delta) < 1 {
			return
		}
		if next, err := viewport.PanPixels(delta); err == nil {
			s.Viewport.Set(next)
		}
	}
}
