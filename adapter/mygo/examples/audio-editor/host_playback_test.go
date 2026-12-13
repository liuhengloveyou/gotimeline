package main

import (
	"testing"
	"time"

	timelineui "github.com/liuhengloveyou/gotimeline/adapter/mygo"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func playbackFixture(duration timeline.Time) *hostPlayback {
	state := timelineui.NewState(timeline.Document{ID:"host-clock-test"}, engine.Viewport{PixelsPerSecond:100})
	return &hostPlayback{state:state, duration:duration, anchor:time.Now()}
}

func TestHostPlaybackClockWrapsAtEnabledLoopBoundary(t *testing.T) {
	p := playbackFixture(20*timeline.Second)
	p.state.LoopRegion.Set(timeline.TimeRange{Start:5*timeline.Second, End:7*timeline.Second})
	p.state.LoopEnabled.Set(true)
	p.mu.Lock()
	p.playing = true
	p.base = 7*timeline.Second
	p.anchor = time.Now().Add(-500*time.Millisecond)
	p.mu.Unlock()

	p.tick()
	got := p.state.Playhead.Peek()
	if got < 5*timeline.Second || got >= 6*timeline.Second {
		t.Fatalf("looped playhead = %v, want within [5s, 6s)", got)
	}
	if !p.IsPlaying() { t.Fatal("looping playback should remain active") }
}

func TestHostPlaybackClockStopsAtDocumentEnd(t *testing.T) {
	p := playbackFixture(10*timeline.Second)
	p.mu.Lock()
	p.playing = true
	p.base = 9*timeline.Second
	p.anchor = time.Now().Add(-2*time.Second)
	p.mu.Unlock()

	p.tick()
	if got := p.state.Playhead.Peek(); got != 10*timeline.Second {
		t.Fatalf("playhead = %v, want document end", got)
	}
	if p.IsPlaying() { t.Fatal("playback should stop at document end") }
}

func TestHostPlaybackSeekAndStop(t *testing.T) {
	p := playbackFixture(10*timeline.Second)
	p.Seek(4*timeline.Second)
	if got := p.state.Playhead.Peek(); got != 4*timeline.Second { t.Fatalf("seek playhead = %v", got) }
	p.Stop()
	if got := p.state.Playhead.Peek(); got != 0 { t.Fatalf("stop playhead = %v, want zero", got) }
	if p.IsPlaying() { t.Fatal("stop should pause playback") }
}
