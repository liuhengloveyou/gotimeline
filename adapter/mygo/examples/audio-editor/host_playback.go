package main

import (
	"sync"
	"time"

	timelineui "github.com/liuhengloveyou/gotimeline/adapter/mygo"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

// hostPlayback is deliberately a clock-only host example: it demonstrates
// transport, seeking, end-of-document stop, and loop enforcement without
// pretending to decode or output audio.
type hostPlayback struct {
	mu sync.Mutex
	state *timelineui.State
	duration timeline.Time
	playing bool
	base timeline.Time
	anchor time.Time
	stop chan struct{}
	done chan struct{}
	closeOnce sync.Once
}

func newHostPlayback(state *timelineui.State, duration timeline.Time) *hostPlayback {
	p := &hostPlayback{
		state: state,
		duration: duration,
		anchor: time.Now(),
		stop: make(chan struct{}),
		done: make(chan struct{}),
	}
	go p.run()
	return p
}

func (p *hostPlayback) run() {
	defer close(p.done)
	ticker := time.NewTicker(16 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			p.tick()
		case <-p.stop:
			return
		}
	}
}

func (p *hostPlayback) positionLocked(now time.Time) timeline.Time {
	position := p.base
	if p.playing {
		position += timeline.Time(now.Sub(p.anchor).Nanoseconds())
	}
	if position < 0 { return 0 }
	return position
}

func (p *hostPlayback) Toggle() {
	p.mu.Lock()
	now := time.Now()
	if p.playing {
		p.base = p.positionLocked(now)
		p.playing = false
	} else {
		if p.base >= p.duration { p.base = 0 }
		p.anchor = now
		p.playing = true
	}
	position := p.base
	p.mu.Unlock()
	_ = p.state.UpdatePlaybackPosition(position)
}

func (p *hostPlayback) Seek(position timeline.Time) {
	if position < 0 { position = 0 }
	if position > p.duration { position = p.duration }
	p.mu.Lock()
	p.base = position
	p.anchor = time.Now()
	p.mu.Unlock()
	if !p.IsPlaying() { _ = p.state.UpdatePlaybackPosition(position) }
}

func (p *hostPlayback) Stop() {
	p.mu.Lock()
	p.playing = false
	p.base = 0
	p.anchor = time.Now()
	p.mu.Unlock()
	_ = p.state.UpdatePlaybackPosition(0)
}

func (p *hostPlayback) IsPlaying() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.playing
}

func (p *hostPlayback) tick() {
	p.mu.Lock()
	if !p.playing {
		p.mu.Unlock()
		return
	}
	now := time.Now()
	position := p.positionLocked(now)
	loop := p.state.LoopRegion.Peek()
	if p.state.LoopEnabled.Peek() && loop.Valid() && position >= loop.End {
		duration := loop.End - loop.Start
		if duration > 0 {
			position = loop.Start + (position-loop.Start)%duration
			p.base = position
			p.anchor = now
		}
	} else if position >= p.duration {
		position = p.duration
		p.base = position
		p.playing = false
	}
	p.mu.Unlock()
	_ = p.state.UpdatePlaybackPosition(position)
}

func (p *hostPlayback) Close() {
	p.closeOnce.Do(func() { close(p.stop) })
	<-p.done
}
