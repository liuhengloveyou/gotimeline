package timeline

import (
	"math"
	"testing"
)

func TestRateTimelineDuration(t *testing.T) {
	tests := []struct{ rate Rate; source, want Time }{
		{NormalRate(), 10, 10},
		{Rate{Numerator: 2, Denominator: 1}, 10, 5},
		{Rate{Numerator: 1, Denominator: 2}, 10, 20},
		{Rate{Numerator: 3, Denominator: 2}, 10, 7}, // ceil(6.66...)
	}
	for _, tt := range tests {
		got, err := tt.rate.TimelineDuration(tt.source)
		if err != nil { t.Fatalf("TimelineDuration: %v", err) }
		if got != tt.want { t.Errorf("got %d, want %d", got, tt.want) }
	}
}

func TestRateTimelineDurationOverflow(t *testing.T) {
	_, err := (Rate{Numerator: 1, Denominator: math.MaxUint32}).TimelineDuration(Time(math.MaxInt64))
	if err == nil { t.Fatal("expected overflow error") }
}

func TestDocumentValidate(t *testing.T) {
	d := Document{
		ID: "doc",
		Media: []Media{{ID:"media", Duration: 10*Second, SampleRate: 48000, Channels: 2}},
		Tracks: []Track{{ID:"track", Kind:TrackAudio, Volume:1, Clips:[]Clip{{
			ID:"clip", MediaID:"media", Start:Second, SourceIn:0, SourceOut:2*Second,
			Rate:NormalRate(), Gain:1, FadeIn:100*Millisecond,
		}}}},
	}
	if err := d.Validate(); err != nil { t.Fatalf("valid document rejected: %v", err) }
	d.Tracks[0].Clips[0].MediaID = "missing"
	if err := d.Validate(); err == nil { t.Fatal("expected missing media reference error") }
}

func TestClipEndOverflow(t *testing.T) {
	c := Clip{Start:Time(math.MaxInt64-1), SourceIn:0, SourceOut:10, Rate:NormalRate()}
	if _, err := c.End(); err == nil { t.Fatal("expected overflow error") }
}

func TestDocumentValidateRejectsOverlappingFades(t *testing.T) {
	d := Document{
		ID: "doc",
		Media: []Media{{ID: "media", Duration: 10 * Second}},
		Tracks: []Track{{ID: "track", Kind: TrackAudio, Volume: 1, Clips: []Clip{{
			ID: "clip", MediaID: "media", Start: 0, SourceIn: 0, SourceOut: 2 * Second,
			Rate: NormalRate(), Gain: 1, FadeIn: 1500 * Millisecond, FadeOut: 1 * Second,
		}}}},
	}
	if err := d.Validate(); err == nil {
		t.Fatal("expected overlapping fade ranges to be rejected")
	}
}
