package waveform

import (
	"errors"
	"math"
	"math/big"

	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

// VisibleClipRequest maps the visible part of a timeline clip back to its
// source-media sample range. The returned range is half-open and rounded
// outward so rendering never drops a partially visible source sample.
// SamplesPerPixel accounts for the clip's playback rate and is used to choose
// an appropriate waveform pyramid level.
func VisibleClipRequest(
	clip timeline.Clip,
	media timeline.Media,
	revision uint64,
	viewport engine.Viewport,
	leftX, rightX float64,
	samplesPerPeak uint64,
) (Request, float64, error) {
	if media.ID == "" || clip.MediaID != media.ID {
		return Request{}, 0, errors.New("clip and media identity do not match")
	}
	if media.SampleRate == 0 {
		return Request{}, 0, errors.New("media sample rate must be positive")
	}
	if samplesPerPeak == 0 {
		return Request{}, 0, errors.New("samples per peak must be positive")
	}
	if err := clip.Rate.Validate(); err != nil {
		return Request{}, 0, err
	}
	if clip.SourceIn < 0 || clip.SourceOut <= clip.SourceIn || clip.Start < 0 {
		return Request{}, 0, errors.New("clip source or timeline range is invalid")
	}
	if media.Duration > 0 && clip.SourceOut > media.Duration {
		return Request{}, 0, errors.New("clip source range exceeds media duration")
	}
	if err := viewport.Validate(); err != nil {
		return Request{}, 0, err
	}
	if rightX <= leftX {
		return Request{}, 0, errors.New("visible pixel range must have positive width")
	}

	clipEnd, err := clip.End()
	if err != nil {
		return Request{}, 0, err
	}
	visibleStart, visibleEnd, err := viewport.VisibleRange(leftX, rightX)
	if err != nil {
		return Request{}, 0, err
	}
	start := max(clip.Start, visibleStart)
	end := min(clipEnd, visibleEnd)
	if end <= start {
		return Request{}, 0, errors.New("clip does not intersect the visible range")
	}

	startSample := sourceSampleBoundary(clip, start, media.SampleRate, false)
	endSample := sourceSampleBoundary(clip, end, media.SampleRate, true)
	sourceEndSample := timeToSampleBoundary(clip.SourceOut, media.SampleRate, true)
	if endSample > sourceEndSample {
		endSample = sourceEndSample
	}
	if endSample <= startSample {
		return Request{}, 0, errors.New("visible clip range contains no source samples")
	}

	samplesPerPixel := float64(media.SampleRate) * float64(clip.Rate.Numerator) /
		(viewport.PixelsPerSecond * float64(clip.Rate.Denominator))
	if samplesPerPixel <= 0 || math.IsNaN(samplesPerPixel) || math.IsInf(samplesPerPixel, 0) {
		return Request{}, 0, errors.New("samples per pixel is not finite and positive")
	}

	return Request{
		MediaID: media.ID,
		Revision: revision,
		SamplesPerPeak: samplesPerPeak,
		StartSample: startSample,
		EndSample: endSample,
	}, samplesPerPixel, nil
}

// sourceSampleBoundary converts a timeline boundary to an absolute source
// sample index using exact integer arithmetic. start rounds down; end rounds up.
func sourceSampleBoundary(clip timeline.Clip, at timeline.Time, sampleRate uint32, roundUp bool) uint64 {
	delta := new(big.Int).Sub(big.NewInt(int64(at)), big.NewInt(int64(clip.Start)))
	numerator := new(big.Int).Mul(big.NewInt(int64(clip.SourceIn)), new(big.Int).SetUint64(uint64(clip.Rate.Denominator)))
	numerator.Add(numerator, new(big.Int).Mul(delta, new(big.Int).SetUint64(uint64(clip.Rate.Numerator))))
	numerator.Mul(numerator, new(big.Int).SetUint64(uint64(sampleRate)))
	denominator := new(big.Int).SetUint64(uint64(clip.Rate.Denominator) * uint64(timeline.Second))
	return quotientUint64(numerator, denominator, roundUp)
}

func timeToSampleBoundary(at timeline.Time, sampleRate uint32, roundUp bool) uint64 {
	numerator := new(big.Int).Mul(big.NewInt(int64(at)), new(big.Int).SetUint64(uint64(sampleRate)))
	denominator := big.NewInt(int64(timeline.Second))
	return quotientUint64(numerator, denominator, roundUp)
}

func quotientUint64(numerator, denominator *big.Int, roundUp bool) uint64 {
	q, remainder := new(big.Int), new(big.Int)
	q.QuoRem(numerator, denominator, remainder)
	if roundUp && remainder.Sign() > 0 {
		q.Add(q, big.NewInt(1))
	}
	if q.Sign() <= 0 {
		return 0
	}
	if !q.IsUint64() {
		return math.MaxUint64
	}
	return q.Uint64()
}
