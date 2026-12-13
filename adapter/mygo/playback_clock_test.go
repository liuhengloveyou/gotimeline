package mygo

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func playbackTestDocument() timeline.Document {
	return timeline.Document{
		ID: "playback-test",
		Tracks: []timeline.Track{
			{ID: "track", Name: "Voice", Kind: timeline.TrackAudio, Volume: 1},
		},
	}
}

func TestUpdatePlaybackPositionDoesNotCreateHistory(t *testing.T) {
	state := NewState(playbackTestDocument(), engine.Viewport{PixelsPerSecond: 100})
	if err := state.UpdatePlaybackPosition(3 * timeline.Second); err != nil {
		t.Fatal(err)
	}
	if got := state.Playhead.Peek(); got != 3*timeline.Second {
		t.Fatalf("playhead = %v, want %v", got, 3*timeline.Second)
	}
	if _, ok := state.Undo(); ok {
		t.Fatal("playback clock update must not create an undo entry")
	}
}

func TestUpdatePlaybackPositionRejectsNegativeTime(t *testing.T) {
	state := NewState(playbackTestDocument(), engine.Viewport{PixelsPerSecond: 100})
	if err := state.UpdatePlaybackPosition(-timeline.Second); err == nil {
		t.Fatal("expected negative playback position to fail")
	}
	if got := state.Playhead.Peek(); got != 0 {
		t.Fatalf("playhead changed after invalid update: %v", got)
	}
}

func TestPlaybackFollowKeepsLookAhead(t *testing.T) {
	state := NewState(playbackTestDocument(), engine.Viewport{PixelsPerSecond: 100})
	state.WaveformWidth.Set(1168) // 1000 px timeline body
	state.SetPlaybackFollow(true)

	if err := state.UpdatePlaybackPosition(9 * timeline.Second); err != nil {
		t.Fatal(err)
	}
	x, err := state.Viewport.Peek().XAt(state.Playhead.Peek())
	if err != nil {
		t.Fatal(err)
	}
	if x < 690 || x > 710 {
		t.Fatalf("followed playhead x = %.2f, want approximately 700", x)
	}
}

func TestPlaybackFollowCanBeDisabled(t *testing.T) {
	state := NewState(playbackTestDocument(), engine.Viewport{PixelsPerSecond: 100})
	state.WaveformWidth.Set(1168)
	before := state.Viewport.Peek()
	state.SetPlaybackFollow(false)
	if err := state.UpdatePlaybackPosition(9 * timeline.Second); err != nil {
		t.Fatal(err)
	}
	if got := state.Viewport.Peek(); got != before {
		t.Fatalf("viewport changed with follow disabled: got %+v, want %+v", got, before)
	}
}
