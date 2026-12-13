package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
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
		var transport *hostPlayback
		mygo.NewWindow(mygo.WindowOptions{
			Title:  "GoTimeline — Audio Editor",
			Width:  1100,
			Height: 420,
			Content: ui.View(func() {
				if state == nil {
					state = timelineui.NewState(doc, engine.Viewport{PixelsPerSecond: 80})
					transport = newHostPlayback(state, 30*timeline.Second)
				}
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.Button("Play / Pause").OnClick(transport.Toggle)
						ui.Button("Stop").OnClick(transport.Stop)
						ui.Text(func() string { if transport.IsPlaying() { return "Playing · host clock demo (no audio output)" }; return "Paused · host clock demo (no audio output)" }).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(11))
					})
					ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8)).Children(func() {
						ui.Box().Style(s.Grow(1), s.Height(s.Fill)).Children(func() {
							timelineui.View(state, timelineui.Options{
								WaveformProvider: waveformProvider,
								OnPlayPause: transport.Toggle,
								OnPlayheadChange: transport.Seek,
							})
						})
						ui.Box().Style(s.Width(320), s.Height(s.Fill)).Children(func() {
							timelineui.ClipInspector(state, timelineui.InspectorOptions{})
						})
					})
				})
			}),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
	if transport != nil { transport.Close() }
}
