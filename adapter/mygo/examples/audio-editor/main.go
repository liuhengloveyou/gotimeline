package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	timelineui "github.com/liuhengloveyou/gotimeline/adapter/mygo"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func main() {
	waveformProvider, err := newDemoWaveformProvider()
	if err != nil {
		log.Fatal(err)
	}
	doc := timeline.Document{
		ID: "demo",
		Media: []timeline.Media{
			{ID: "voice-a", Duration: 30 * timeline.Second, SampleRate: 48000, Channels: 2},
			{ID: "voice-b", Duration: 30 * timeline.Second, SampleRate: 48000, Channels: 2},
		},
		Tracks: []timeline.Track{
			{ID: "track-a", Name: "Speaker A", Kind: timeline.TrackAudio, Volume: 1, Clips: []timeline.Clip{
				{ID: "take-01", MediaID: "voice-a", Start: timeline.Second, SourceIn: 0, SourceOut: 5 * timeline.Second, Rate: timeline.NormalRate(), Gain: 1},
				{ID: "take-02", MediaID: "voice-a", Start: 8 * timeline.Second, SourceIn: 5 * timeline.Second, SourceOut: 11 * timeline.Second, Rate: timeline.NormalRate(), Gain: 1},
			}},
			{ID: "track-b", Name: "Speaker B", Kind: timeline.TrackAudio, Volume: 1, Clips: []timeline.Clip{
				{ID: "take-03", MediaID: "voice-b", Start: 4 * timeline.Second, SourceIn: 0, SourceOut: 6 * timeline.Second, Rate: timeline.NormalRate(), Gain: 1},
			}},
		},
	}

	mygo.App.WhenReady(func() {
		var state *timelineui.State
		mygo.NewWindow(mygo.WindowOptions{
			Title:  "GoTimeline — Audio Editor",
			Width:  1100,
			Height: 420,
			Content: ui.View(func() {
				if state == nil {
					state = timelineui.NewState(doc, engine.Viewport{PixelsPerSecond: 80})
				}
				timelineui.View(state, timelineui.Options{WaveformProvider: waveformProvider})
			}),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
