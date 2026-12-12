package engine

import (
	"errors"
	"math"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// HitLayout describes the timeline surface's vertical geometry in DIPs.
type HitLayout struct {
	RulerHeight   float64
	TrackHeight   float64
	ClipTop       float64
	ClipHeight    float64
	EdgeTolerance float64
}

type HitKind uint8

const (
	HitNone HitKind = iota
	HitRuler
	HitTrack
	HitClip
	HitClipStart
	HitClipEnd
)

// Hit identifies the foremost editable object under a pointer.
type Hit struct {
	Kind    HitKind
	TrackID string
	ClipID  string
}

// HitTest resolves a pointer location relative to the timeline surface.
// Clips are tested in reverse paint order, so the last overlapping clip wins.
func HitTest(doc timeline.Document, viewport Viewport, x, y float64, layout HitLayout) (Hit, error) {
	if err := viewport.Validate(); err != nil { return Hit{}, err }
	if math.IsNaN(x) || math.IsInf(x, 0) || math.IsNaN(y) || math.IsInf(y, 0) {
		return Hit{}, errors.New("pointer coordinates must be finite")
	}
	if layout.RulerHeight < 0 || layout.TrackHeight <= 0 || layout.ClipHeight <= 0 ||
		layout.ClipTop < 0 || layout.EdgeTolerance < 0 {
		return Hit{}, errors.New("invalid hit-test layout")
	}
	if y < 0 { return Hit{}, nil }
	if y < layout.RulerHeight { return Hit{Kind: HitRuler}, nil }
	trackIndex := int((y-layout.RulerHeight)/layout.TrackHeight)
	if trackIndex < 0 || trackIndex >= len(doc.Tracks) { return Hit{}, nil }
	track := doc.Tracks[trackIndex]
	if track.Hidden { return Hit{Kind: HitTrack, TrackID: track.ID}, nil }
	withinTrackY := math.Mod(y-layout.RulerHeight, layout.TrackHeight)
	if withinTrackY < layout.ClipTop || withinTrackY > layout.ClipTop+layout.ClipHeight {
		return Hit{Kind: HitTrack, TrackID: track.ID}, nil
	}

	for i := len(track.Clips)-1; i >= 0; i-- {
		clip := track.Clips[i]
		startX, err := viewport.XAt(clip.Start)
		if err != nil { continue }
		end, err := clip.End()
		if err != nil { continue }
		endX, err := viewport.XAt(end)
		if err != nil { continue }
		if x < startX-layout.EdgeTolerance || x > endX+layout.EdgeTolerance { continue }
		hit := Hit{Kind: HitClip, TrackID: track.ID, ClipID: clip.ID}
		if math.Abs(x-startX) <= layout.EdgeTolerance {
			hit.Kind = HitClipStart
		} else if math.Abs(x-endX) <= layout.EdgeTolerance {
			hit.Kind = HitClipEnd
		}
		return hit, nil
	}
	return Hit{Kind: HitTrack, TrackID: track.ID}, nil
}
