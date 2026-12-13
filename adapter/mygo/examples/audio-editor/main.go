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
		Markers: []timeline.Marker{{ID: "intro", Position: 6 * timeline.Second, Name: "Intro", Color: "#E6A23C"}},
		Annotations: []timeline.Annotation{
			{ID: "cue-a", TrackID: "track-a", Start: timeline.Second, End: 3 * timeline.Second, Text: "Hello, welcome back.", Speaker: "Speaker A", Color: "#4F8EF7", EndLinkID: "cue-b"},
			{ID: "cue-b", TrackID: "track-a", Start: 3 * timeline.Second, End: 5 * timeline.Second, Text: "Let us begin.", Speaker: "Speaker A", Color: "#4F8EF7", StartLinkID: "cue-a"},
		},
		Tracks: []timeline.Track{
			{ID: "track-a", Name: "Speaker A", Color: "#4F8EF7", Kind: timeline.TrackAudio, Volume: 1, Clips: []timeline.Clip{
				{ID: "take-01", MediaID: "voice-a", Start: timeline.Second, SourceIn: 0, SourceOut: 5 * timeline.Second, Rate: timeline.NormalRate(), Gain: 1},
				{ID: "take-02", MediaID: "voice-a", Start: 8 * timeline.Second, SourceIn: 5 * timeline.Second, SourceOut: 11 * timeline.Second, Rate: timeline.NormalRate(), Gain: 1},
			}},
			{ID: "track-b", Name: "Speaker B", Color: "#31A879", Kind: timeline.TrackAudio, Volume: 1, Clips: []timeline.Clip{
				{ID: "take-03", MediaID: "voice-b", Start: 4 * timeline.Second, SourceIn: 0, SourceOut: 6 * timeline.Second, Rate: timeline.NormalRate(), Gain: 1},
			}},
		},
	}

	var state *timelineui.State
	var transport *hostPlayback
	var inspectorMode *ui.Signal[string]
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:  "GoTimeline — Audio Editor",
			Width:  1100,
			Height: 420,
			Content: ui.View(func() {
				if state == nil {
					state = timelineui.NewState(doc, engine.Viewport{PixelsPerSecond: 80})
					transport = newHostPlayback(state, 30*timeline.Second)
					inspectorMode = ui.NewSignal("clip")
				}
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.Button("Play / Pause").OnClick(transport.Toggle)
						ui.Button("Stop").OnClick(transport.Stop)
						ui.Text("Host clock demo · no audio output").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(11))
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
							ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8)).Children(func() {
								ui.Row().Style(s.Gap(4)).Children(func() {
									ui.Button("Clip").OnClick(func() { inspectorMode.Set("clip") })
									ui.Button("Cue").OnClick(func() { inspectorMode.Set("cue") })
									ui.Button("Marker").OnClick(func() { inspectorMode.Set("marker") })
									ui.Button("Track").OnClick(func() { inspectorMode.Set("track") })
									ui.Button("Multi").OnClick(func() { inspectorMode.Set("multi") })
								})
								switch inspectorMode.Get() {
								case "cue": timelineui.AnnotationInspector(state, timelineui.AnnotationInspectorOptions{})
								case "marker": timelineui.MarkerInspector(state, timelineui.MarkerInspectorOptions{})
								case "track": timelineui.TrackInspector(state, timelineui.TrackInspectorOptions{})
								case "multi": timelineui.MultiClipInspector(state, timelineui.MultiClipInspectorOptions{})
								default: timelineui.ClipInspector(state, timelineui.InspectorOptions{})
								}
							})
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
