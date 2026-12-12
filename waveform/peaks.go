// Package waveform defines immutable multiresolution waveform peaks and the
// provider contract used by timeline UI adapters. Media decoding remains owned
// by the host application; providers return peak data, never PCM buffers.
package waveform

import (
	"context"
	"errors"
	"fmt"
	"math"
)

type Peak struct {
	Min float32
	Max float32
}

type LevelInfo struct {
	SamplesPerPeak uint64
	PeakCount uint64
}

type Block struct {
	MediaID string
	Revision uint64
	SamplesPerPeak uint64
	FirstPeak uint64
	Channels [][]Peak
}

type Request struct {
	MediaID string
	Revision uint64
	SamplesPerPeak uint64
	StartSample uint64
	EndSample uint64
}

// Provider reads a visible sample range at a requested level of detail.
// Implementations should honor context cancellation and avoid decoding media
// on the UI/rendering thread.
type Provider interface {
	ReadPeaks(ctx context.Context, request Request) (Block, error)
}

type Pyramid struct {
	mediaID string
	revision uint64
	sampleRate uint32
	totalSamples uint64
	levels []level
}

type level struct {
	samplesPerPeak uint64
	channels [][]Peak
}

// Build constructs a min/max pyramid from interleaved-by-channel PCM slices.
// Each channel must contain the same non-zero number of samples. The input PCM
// is not retained after the pyramid has been built.
func Build(mediaID string, revision uint64, sampleRate uint32, channels [][]float32, baseSamplesPerPeak uint64) (*Pyramid, error) {
	if mediaID == "" {
		return nil, errors.New("media ID is required")
	}
	if sampleRate == 0 {
		return nil, errors.New("sample rate must be positive")
	}
	if len(channels) == 0 {
		return nil, errors.New("at least one channel is required")
	}
	if baseSamplesPerPeak == 0 {
		return nil, errors.New("base samples per peak must be positive")
	}
	total := len(channels[0])
	if total == 0 {
		return nil, errors.New("PCM channels cannot be empty")
	}
	for i, channel := range channels {
		if len(channel) != total {
			return nil, fmt.Errorf("channel %d has %d samples; expected %d", i, len(channel), total)
		}
		for sampleIndex, sample := range channel {
			if math.IsNaN(float64(sample)) || math.IsInf(float64(sample), 0) {
				return nil, fmt.Errorf("channel %d sample %d is not finite", i, sampleIndex)
			}
		}
	}

	base := level{samplesPerPeak: baseSamplesPerPeak, channels: make([][]Peak, len(channels))}
	for channelIndex, samples := range channels {
		count := (uint64(total)-1)/baseSamplesPerPeak + 1
		base.channels[channelIndex] = make([]Peak, count)
		for peakIndex := uint64(0); peakIndex < count; peakIndex++ {
			start := peakIndex * baseSamplesPerPeak
			end := start + min(baseSamplesPerPeak, uint64(total)-start)
			minimum, maximum := samples[start], samples[start]
			for i := start + 1; i < end; i++ {
				if samples[i] < minimum { minimum = samples[i] }
				if samples[i] > maximum { maximum = samples[i] }
			}
			base.channels[channelIndex][peakIndex] = Peak{Min: minimum, Max: maximum}
		}
	}

	p := &Pyramid{
		mediaID: mediaID,
		revision: revision,
		sampleRate: sampleRate,
		totalSamples: uint64(total),
		levels: []level{base},
	}
	for {
		previous := p.levels[len(p.levels)-1]
		if len(previous.channels[0]) <= 1 {
			break
		}
		if previous.samplesPerPeak > math.MaxUint64/2 {
			return nil, errors.New("waveform level size overflows")
		}
		next := level{
			samplesPerPeak: previous.samplesPerPeak * 2,
			channels: make([][]Peak, len(previous.channels)),
		}
		for channelIndex, peaks := range previous.channels {
			nextPeaks := make([]Peak, (len(peaks)+1)/2)
			for i := range nextPeaks {
				left := peaks[i*2]
				combined := left
				if rightIndex := i*2 + 1; rightIndex < len(peaks) {
					right := peaks[rightIndex]
					if right.Min < combined.Min { combined.Min = right.Min }
					if right.Max > combined.Max { combined.Max = right.Max }
				}
				nextPeaks[i] = combined
			}
			next.channels[channelIndex] = nextPeaks
		}
		p.levels = append(p.levels, next)
	}
	return p, nil
}

func (p *Pyramid) MediaID() string {
	if p == nil { return "" }
	return p.mediaID
}

func (p *Pyramid) Revision() uint64 {
	if p == nil { return 0 }
	return p.revision
}

func (p *Pyramid) SampleRate() uint32 {
	if p == nil { return 0 }
	return p.sampleRate
}

func (p *Pyramid) TotalSamples() uint64 {
	if p == nil { return 0 }
	return p.totalSamples
}

func (p *Pyramid) Levels() []LevelInfo {
	if p == nil { return nil }
	out := make([]LevelInfo, len(p.levels))
	for i, item := range p.levels {
		out[i] = LevelInfo{SamplesPerPeak: item.samplesPerPeak, PeakCount: uint64(len(item.channels[0]))}
	}
	return out
}

// ChooseLevel selects the coarsest level that does not exceed the number of
// source samples represented by one screen pixel. It returns the base level
// when the view is zoomed in far enough to show multiple peaks per pixel.
func (p *Pyramid) ChooseLevel(samplesPerPixel float64) (uint64, error) {
	if p == nil || len(p.levels) == 0 {
		return 0, errors.New("waveform pyramid is empty")
	}
	if samplesPerPixel <= 0 || math.IsNaN(samplesPerPixel) || math.IsInf(samplesPerPixel, 0) {
		return 0, errors.New("samples per pixel must be finite and positive")
	}
	chosen := p.levels[0].samplesPerPeak
	for _, item := range p.levels {
		if float64(item.samplesPerPeak) > samplesPerPixel {
			break
		}
		chosen = item.samplesPerPeak
	}
	return chosen, nil
}

// ReadPeaks returns a copied peak block covering [StartSample, EndSample).
// The requested samples-per-peak value must match a level in the pyramid.
func (p *Pyramid) ReadPeaks(ctx context.Context, request Request) (Block, error) {
	if p == nil || len(p.levels) == 0 {
		return Block{}, errors.New("waveform pyramid is empty")
	}
	if ctx == nil {
		return Block{}, errors.New("waveform request context is nil")
	}
	if err := ctx.Err(); err != nil {
		return Block{}, err
	}
	if request.MediaID != p.mediaID || request.Revision != p.revision {
		return Block{}, errors.New("waveform request media identity or revision does not match")
	}
	if request.StartSample >= request.EndSample || request.EndSample > p.totalSamples {
		return Block{}, errors.New("waveform request sample range is invalid")
	}
	var selected *level
	for i := range p.levels {
		if p.levels[i].samplesPerPeak == request.SamplesPerPeak {
			selected = &p.levels[i]
			break
		}
	}
	if selected == nil {
		return Block{}, errors.New("requested waveform level is unavailable")
	}
	first := request.StartSample / selected.samplesPerPeak
	last := request.EndSample / selected.samplesPerPeak
	if request.EndSample%selected.samplesPerPeak != 0 {
		last++
	}
	out := Block{
		MediaID: p.mediaID,
		Revision: p.revision,
		SamplesPerPeak: selected.samplesPerPeak,
		FirstPeak: first,
		Channels: make([][]Peak, len(selected.channels)),
	}
	for channelIndex, peaks := range selected.channels {
		if err := ctx.Err(); err != nil {
			return Block{}, err
		}
		out.Channels[channelIndex] = append([]Peak(nil), peaks[first:last]...)
	}
	return out, nil
}
