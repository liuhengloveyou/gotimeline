package waveform

import (
	"context"
	"math"
	"reflect"
	"testing"
)

func TestBuildCreatesMultiresolutionMinMaxPyramid(t *testing.T) {
	p, err := Build("voice", 7, 48000, [][]float32{
		{0, 1, -1, 0.5, -0.5},
		{0.2, -0.2, 0.8, -0.8, 0.1},
	}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if p.TotalSamples() != 5 || p.SampleRate() != 48000 {
		t.Fatalf("unexpected metadata: samples=%d rate=%d", p.TotalSamples(), p.SampleRate())
	}
	levels := p.Levels()
	want := []LevelInfo{{1, 5}, {2, 3}, {4, 2}, {8, 1}}
	if !reflect.DeepEqual(levels, want) {
		t.Fatalf("levels = %#v, want %#v", levels, want)
	}
}

func TestReadPeaksReturnsAlignedCopiedRange(t *testing.T) {
	p, err := Build("voice", 3, 48000, [][]float32{{0, 1, -1, 0.5, -0.5}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	block, err := p.ReadPeaks(context.Background(), Request{
		MediaID: "voice", Revision: 3, SamplesPerPeak: 2, StartSample: 1, EndSample: 5,
	})
	if err != nil {
		t.Fatal(err)
	}
	if block.FirstPeak != 0 || block.SamplesPerPeak != 2 {
		t.Fatalf("unexpected block metadata: %+v", block)
	}
	want := []Peak{{Min: -1, Max: 1}, {Min: -0.5, Max: 0.5}, {Min: -0.5, Max: -0.5}}
	if !reflect.DeepEqual(block.Channels[0], want) {
		t.Fatalf("peaks = %#v, want %#v", block.Channels[0], want)
	}
	block.Channels[0][0].Min = 100
	again, err := p.ReadPeaks(context.Background(), Request{
		MediaID: "voice", Revision: 3, SamplesPerPeak: 2, StartSample: 0, EndSample: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if again.Channels[0][0].Min != 0 {
		t.Fatal("returned block aliases internal pyramid memory")
	}
}

func TestChooseLevelForZoom(t *testing.T) {
	p, err := Build("voice", 1, 44100, [][]float32{{0, 1, 0, -1, 0, 1, 0, -1}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ samplesPerPixel float64; want uint64 }{
		{0.5, 1}, {1, 1}, {3, 2}, {4, 4}, {100, 8},
	} {
		got, err := p.ChooseLevel(tt.samplesPerPixel)
		if err != nil {
			t.Fatal(err)
		}
		if got != tt.want {
			t.Errorf("ChooseLevel(%v) = %d, want %d", tt.samplesPerPixel, got, tt.want)
		}
	}
}

func TestBuildRejectsInvalidPCM(t *testing.T) {
	tests := []struct{name string; channels [][]float32; base uint64}{
		{"no channels", nil, 1},
		{"empty channel", [][]float32{{}}, 1},
		{"unequal channels", [][]float32{{0, 1}, {0}}, 1},
		{"zero base", [][]float32{{0}}, 0},
		{"nan sample", [][]float32{{float32(math.NaN())}}, 1},
		{"infinite sample", [][]float32{{float32(math.Inf(1))}}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Build("voice", 1, 48000, tt.channels, tt.base); err == nil {
				t.Fatal("expected invalid input error")
			}
		})
	}
}

func TestReadPeaksRejectsStaleAndCancelledRequests(t *testing.T) {
	p, err := Build("voice", 2, 48000, [][]float32{{0, 1, -1}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.ReadPeaks(context.Background(), Request{MediaID: "voice", Revision: 1, SamplesPerPeak: 1, StartSample: 0, EndSample: 1}); err == nil {
		t.Fatal("expected stale revision error")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := p.ReadPeaks(ctx, Request{MediaID: "voice", Revision: 2, SamplesPerPeak: 1, StartSample: 0, EndSample: 1}); err == nil {
		t.Fatal("expected cancellation error")
	}
}
