package mygo

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestRippleInsertAcrossTracksGeneratesFreshSplitIDs(t *testing.T) {
	doc := timeline.Document{
		ID: "ripple-ui",
		Media: []timeline.Media{{ID: "media", Duration: 12 * timeline.Second}},
		Tracks: []timeline.Track{
			{ID: "a", Kind: timeline.TrackAudio, Volume: 1, Clips: []timeline.Clip{
				{ID: "voice", MediaID: "media", Start: 0, SourceIn: 0, SourceOut: 6 * timeline.Second, Rate: timeline.NormalRate(), Gain: 1},
				{ID: "voice-ripple-right-1", MediaID: "media", Start: 8 * timeline.Second, SourceIn: 0, SourceOut: timeline.Second, Rate: timeline.NormalRate(), Gain: 1},
			}},
			{ID: "b", Kind: timeline.TrackAudio, Volume: 1, Clips: []timeline.Clip{
				{ID: "music", MediaID: "media", Start: timeline.Second, SourceIn: 0, SourceOut: 5 * timeline.Second, Rate: timeline.NormalRate(), Gain: 1},
			}},
		},
	}
	if err := doc.Validate(); err != nil { t.Fatalf("fixture invalid: %v", err) }
	updated, err := rippleInsertAcrossTracks(doc, 2*timeline.Second, 3*timeline.Second)
	if err != nil { t.Fatal(err) }
	if got := updated.Tracks[0].Clips[1].ID; got != "voice-ripple-right-2" {
		t.Fatalf("generated right segment ID = %q", got)
	}
	if got := updated.Tracks[1].Clips[1].ID; got != "music-ripple-right-1" {
		t.Fatalf("second track right segment ID = %q", got)
	}
	if updated.Tracks[0].Clips[1].Start != 5*timeline.Second || updated.Tracks[1].Clips[1].Start != 5*timeline.Second {
		t.Fatalf("right segments not moved behind insertion: %+v / %+v", updated.Tracks[0].Clips, updated.Tracks[1].Clips)
	}
	if end, err := doc.Tracks[0].Clips[0].End(); err != nil || end != 6*timeline.Second { t.Fatal("input document was mutated") }
}

func TestRippleInsertAcrossTracksRejectsInvalidDocument(t *testing.T) {
	doc := timeline.Document{ID:"invalid", Tracks:[]timeline.Track{{ID:"track",Kind:timeline.TrackAudio,Volume:-1}}}
	if _, err := rippleInsertAcrossTracks(doc, 0, timeline.Second); err == nil {
		t.Fatal("expected invalid document error")
	}
}

func TestRippleInsertAdapterHelperCompilesWithStateAPI(t *testing.T) {
	doc := timeline.Document{
		ID:"state", Media:[]timeline.Media{{ID:"m",Duration:5*timeline.Second}},
		Tracks:[]timeline.Track{{ID:"t",Kind:timeline.TrackAudio,Volume:1,Clips:[]timeline.Clip{
			{ID:"c",MediaID:"m",Start:timeline.Second,SourceIn:0,SourceOut:2*timeline.Second,Rate:timeline.NormalRate(),Gain:1},
		}}},
	}
	state:=NewState(doc,engine.Viewport{PixelsPerSecond:80})
	updated,err:=rippleInsertAcrossTracks(state.Document.Peek(),timeline.Second, timeline.Second)
	if err!=nil { t.Fatal(err) }
	if got:=updated.Tracks[0].Clips[0].Start; got!=2*timeline.Second { t.Fatalf("clip start after insert = %v, want 2s",got) }
}
