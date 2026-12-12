package main

import (
	"context"
	"fmt"
	"math"

	"github.com/liuhengloveyou/gotimeline/waveform"
)

// demoWaveformProvider supplies synthetic stereo PCM peaks so the example
// visibly exercises the adapter's asynchronous waveform path. Real hosts
// should implement waveform.Provider over their decoded media/peak files.
type demoWaveformProvider struct {
	media map[string]*waveform.Pyramid
}

func newDemoWaveformProvider() (*demoWaveformProvider, error) {
	const sampleRate = 48000
	const sampleCount = 12 * sampleRate
	provider := &demoWaveformProvider{media: make(map[string]*waveform.Pyramid)}
	for mediaIndex, mediaID := range []string{"voice-a", "voice-b"} {
		left := make([]float32, sampleCount)
		right := make([]float32, sampleCount)
		for i := 0; i < sampleCount; i++ {
			t := float64(i) / sampleRate
			envelope := 0.18 + 0.72*math.Abs(math.Sin(t*0.43+float64(mediaIndex)))
			left[i] = float32(envelope * (0.72*math.Sin(2*math.Pi*(180+float64(mediaIndex)*55)*t) + 0.18*math.Sin(2*math.Pi*510*t)))
			right[i] = float32(envelope * (0.68*math.Sin(2*math.Pi*(195+float64(mediaIndex)*45)*t+0.3) + 0.2*math.Sin(2*math.Pi*620*t)))
		}
		pyramid, err := waveform.Build(mediaID, 1, sampleRate, [][]float32{left, right}, 128)
		if err != nil {
			return nil, fmt.Errorf("build demo waveform for %s: %w", mediaID, err)
		}
		provider.media[mediaID] = pyramid
	}
	return provider, nil
}

func (p *demoWaveformProvider) ReadPeaks(ctx context.Context, request waveform.Request) (waveform.Block, error) {
	media := p.media[request.MediaID]
	if media == nil {
		return waveform.Block{}, fmt.Errorf("demo media %q not found", request.MediaID)
	}
	return media.ReadPeaks(ctx, request)
}

func (p *demoWaveformProvider) ChooseLevel(samplesPerPixel float64) (uint64, error) {
	for _, media := range p.media {
		return media.ChooseLevel(samplesPerPixel)
	}
	return 0, fmt.Errorf("demo waveform provider has no media")
}
