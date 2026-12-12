package mygo

import (
	"context"
	"encoding/json"
	"errors"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
	"github.com/liuhengloveyou/gotimeline/waveform"
)

type waveformLevelChooser interface {
	ChooseLevel(samplesPerPixel float64) (uint64, error)
}

type waveformQueryItem struct {
	TrackID string
	ClipID  string
	Clip    timeline.Clip
	Media   timeline.Media
	Request waveform.Request
}

type ClipWaveform struct {
	TrackID string
	ClipID  string
	Block   waveform.Block
	Err     string
}

func newWaveformAsync(state *State, provider waveform.Provider, headerWidth float64) *ui.Async[[]ClipWaveform] {
	chooser, hasChooser := provider.(waveformLevelChooser)
	return ui.NewAsync[string, []ClipWaveform](
		func() string {
			doc := state.Document.Get()
			viewport := state.Viewport.Get()
			width := float64(state.WaveformWidth.Get()) - headerWidth
			if width <= 1 {
				return ""
			}
			mediaByID := make(map[string]timeline.Media, len(doc.Media))
			for _, media := range doc.Media {
				mediaByID[media.ID] = media
			}
			items := make([]waveformQueryItem, 0)
			for _, track := range doc.Tracks {
				if track.Kind != timeline.TrackAudio || track.Muted {
					continue
				}
				for _, clip := range track.Clips {
					media, ok := mediaByID[clip.MediaID]
					if !ok || clip.Muted {
						continue
					}
					level := uint64(64)
					_, samplesPerPixel, err := waveform.VisibleClipRequest(
						clip, media, media.Revision, viewport, 0, width, level,
					)
					if err != nil {
						continue
					}
					if hasChooser {
						if selected, chooseErr := chooser.ChooseLevel(samplesPerPixel); chooseErr == nil && selected > 0 {
							level = selected
						}
					}
					request, _, err := waveform.VisibleClipRequest(
						clip, media, media.Revision, viewport, 0, width, level,
					)
					if err != nil {
						continue
					}
					items = append(items, waveformQueryItem{
						TrackID: track.ID, ClipID: clip.ID, Clip: clip, Media: media, Request: request,
					})
				}
			}
			encoded, err := json.Marshal(items)
			if err != nil {
				return ""
			}
			return string(encoded)
		},
		func(ctx context.Context, encoded string) ([]ClipWaveform, error) {
			if encoded == "" {
				return nil, nil
			}
			var items []waveformQueryItem
			if err := json.Unmarshal([]byte(encoded), &items); err != nil {
				return nil, err
			}
			out := make([]ClipWaveform, 0, len(items))
			for _, item := range items {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
				block, err := provider.ReadPeaks(ctx, item.Request)
				result := ClipWaveform{TrackID: item.TrackID, ClipID: item.ClipID, Block: block}
				if err != nil {
					if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
						return nil, err
					}
					result.Err = err.Error()
				}
				out = append(out, result)
			}
			return out, nil
		},
	)
}

// drawClipWaveform maps source-sample peak centers back to timeline positions.
// This deliberately uses the clip's source range and rational playback rate;
// stretching the complete source waveform across the visible clip is wrong
// for trimmed or speed-adjusted clips.
func drawClipWaveform(
	p *ui.Painter,
	viewport engine.Viewport,
	clip timeline.Clip,
	start timeline.Time,
	sampleRate uint32,
	block waveform.Block,
	rect ui.Rect,
	contentOriginX float32,
	color style.Color,
) {
	if sampleRate == 0 || block.SamplesPerPeak == 0 || len(block.Channels) == 0 {
		return
	}
	if err := clip.Rate.Validate(); err != nil {
		return
	}
	sourceStart := float64(clip.SourceIn) * float64(sampleRate) / float64(timeline.Second)
	sourceEnd := float64(clip.SourceOut) * float64(sampleRate) / float64(timeline.Second)
	channelHeight := rect.H / float32(len(block.Channels))
	if channelHeight <= 2 {
		return
	}
	for channelIndex, peaks := range block.Channels {
		centerY := rect.Y + float32(channelIndex)*channelHeight + channelHeight/2
		amplitude := channelHeight * 0.43
		for i, peak := range peaks {
			peakIndex := block.FirstPeak + uint64(i)
			peakStart := float64(peakIndex) * float64(block.SamplesPerPeak)
			peakEnd := peakStart + float64(block.SamplesPerPeak)
			if peakEnd <= sourceStart || peakStart >= sourceEnd {
				continue
			}
			// The first and last bins may only partly overlap the clip's
			// source range. Center those bins on the portion we actually use.
			sampleCenter := (max(peakStart, sourceStart) + min(peakEnd, sourceEnd)) / 2
			sourceDeltaSamples := sampleCenter - sourceStart
			timelineDelta := sourceDeltaSamples * float64(timeline.Second) /
				float64(sampleRate) * float64(clip.Rate.Denominator) / float64(clip.Rate.Numerator)
			timelineAt := timeline.Time(float64(start) + timelineDelta)
			x, err := viewport.XAt(timelineAt)
			if err != nil || math.IsNaN(x) || math.IsInf(x, 0) {
				continue
			}
			px := contentOriginX + float32(x)
			if px < rect.X || px > rect.X+rect.W {
				continue
			}
			minimum := max(-1, min(1, float64(peak.Min)))
			maximum := max(-1, min(1, float64(peak.Max)))
			y0 := centerY - float32(maximum)*amplitude
			y1 := centerY - float32(minimum)*amplitude
			p.Line(px, y0, px, y1, 1, color)
		}
	}
}

func mediaByID(doc timeline.Document, id string) (timeline.Media, bool) {
	for _, media := range doc.Media {
		if media.ID == id {
			return media, true
		}
	}
	return timeline.Media{}, false
}
