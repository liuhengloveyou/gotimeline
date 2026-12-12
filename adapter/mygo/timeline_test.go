package mygo

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestViewBuilds(t *testing.T) {
	doc := timeline.Document{
		ID:"demo",
		Media:[]timeline.Media{{ID:"voice", Duration:20*timeline.Second}},
		Tracks:[]timeline.Track{{ID:"voice-track", Name:"Voice", Kind:timeline.TrackAudio, Volume:1, Clips:[]timeline.Clip{
			{ID:"clip-1", MediaID:"voice", Start:timeline.Second, SourceIn:0, SourceOut:4*timeline.Second, Rate:timeline.NormalRate(), Gain:1},
		}}},
	}
	view := func() { View(NewState(doc, engine.Viewport{PixelsPerSecond:80}), Options{}) }
	tester := ui.NewTester(view, 800, 260)
	if tester == nil { t.Fatal("expected tester") }
}
