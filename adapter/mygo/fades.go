package mygo

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

type fadeDragState struct {
	TrackID, ClipID string
	FadeIn          bool
	OriginalIn      timeline.Time
	OriginalOut     timeline.Time
	PreviewIn       timeline.Time
	PreviewOut      timeline.Time
}

func hitFadeHandle(doc timeline.Document, viewport engine.Viewport, pointerX, pointerY, trackScroll, rulerHeight, trackHeight, clipTop, clipHeight float32) (*fadeDragState, bool) {
	const hitRadius = 7.0
	for trackIndex, track := range doc.Tracks {
		if track.Locked {
			continue
		}
		rowY := rulerHeight + float32(trackIndex)*trackHeight - trackScroll
		for _, clip := range track.Clips {
			end, err := clip.End()
			if err != nil {
				continue
			}
			startX, err1 := viewport.XAt(clip.Start)
			endX, err2 := viewport.XAt(end)
			if err1 != nil || err2 != nil || endX-startX < 12 {
				continue
			}
			hitTop := rowY + float32(clipTop) + 1
			hitBottom := hitTop + 13
			if pointerY < hitTop || pointerY > hitBottom {
				continue
			}
			fadeInX := startX + float64(clip.FadeIn)*viewport.PixelsPerSecond/float64(timeline.Second)
			if clip.FadeIn == 0 {
				fadeInX = startX + math.Min(8, (endX-startX)/4)
			}
			fadeOutX := endX - float64(clip.FadeOut)*viewport.PixelsPerSecond/float64(timeline.Second)
			if clip.FadeOut == 0 {
				fadeOutX = endX - math.Min(8, (endX-startX)/4)
			}
			if math.Abs(float64(pointerX)-fadeInX) <= hitRadius {
				return &fadeDragState{TrackID: track.ID, ClipID: clip.ID, FadeIn: true,
					OriginalIn: clip.FadeIn, OriginalOut: clip.FadeOut,
					PreviewIn: clip.FadeIn, PreviewOut: clip.FadeOut}, true
			}
			if math.Abs(float64(pointerX)-fadeOutX) <= hitRadius {
				return &fadeDragState{TrackID: track.ID, ClipID: clip.ID,
					OriginalIn: clip.FadeIn, OriginalOut: clip.FadeOut,
					PreviewIn: clip.FadeIn, PreviewOut: clip.FadeOut}, true
			}
		}
	}
	return nil, false
}

func updateFadePreview(drag *fadeDragState, doc timeline.Document, viewport engine.Viewport, pointerX float64) {
	if drag == nil {
		return
	}
	for _, track := range doc.Tracks {
		if track.ID != drag.TrackID {
			continue
		}
		for _, clip := range track.Clips {
			if clip.ID != drag.ClipID {
				continue
			}
			end, err := clip.End()
			if err != nil {
				return
			}
			at, err := viewport.TimeAt(pointerX)
			if err != nil {
				return
			}
			duration := end - clip.Start
			if drag.FadeIn {
				value := at - clip.Start
				if value < 0 { value = 0 }
				if value > duration-drag.OriginalOut { value = duration-drag.OriginalOut }
				drag.PreviewIn = value
			} else {
				value := end - at
				if value < 0 { value = 0 }
				if value > duration-drag.OriginalIn { value = duration-drag.OriginalIn }
				drag.PreviewOut = value
			}
			return
		}
	}
}

func drawClipFades(p *ui.Painter, viewport engine.Viewport, start, end, fadeIn, fadeOut timeline.Time, rect ui.Rect, bodyX float32, color style.Color) {
	if fadeIn > 0 {
		fadeEnd, err := viewport.XAt(start + fadeIn)
		if err == nil {
			x0 := bodyX + float32(mustX(viewport, start))
			x1 := bodyX + float32(fadeEnd)
			p.Line(x0, rect.Y+rect.H-2, x1, rect.Y+3, 2, color)
			p.Fill(ui.Rect{X:x1-4,Y:rect.Y-1,W:8,H:8}, color, 2)
		}
	}
	if fadeOut > 0 {
		fadeStart, err := viewport.XAt(end - fadeOut)
		if err == nil {
			x0 := bodyX + float32(fadeStart)
			x1 := bodyX + float32(mustX(viewport, end))
			p.Line(x0, rect.Y+3, x1, rect.Y+rect.H-2, 2, color)
			p.Fill(ui.Rect{X:x0-4,Y:rect.Y-1,W:8,H:8}, color, 2)
		}
	}
}

func mustX(viewport engine.Viewport, at timeline.Time) float64 {
	x, _ := viewport.XAt(at)
	return x
}
