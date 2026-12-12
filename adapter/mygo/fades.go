package mygo

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/editing"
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

func hitFadeHandle(doc timeline.Document, selection editing.Selection, viewport engine.Viewport, pointerX, pointerY, trackScroll, rulerHeight, trackHeight, clipTop, clipHeight float32) (*fadeDragState, bool) {
	const hitRadius = 7.0
	for trackIndex, track := range doc.Tracks {
		if track.Locked {
			continue
		}
		rowY := rulerHeight + float32(trackIndex)*trackHeight - trackScroll
		for _, clip := range track.Clips {
			if !selection.Contains(editing.ClipRef{TrackID: track.ID, ClipID: clip.ID}) {
				continue
			}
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

func drawClipFades(p *ui.Painter, viewport engine.Viewport, start, end, fadeIn, fadeOut timeline.Time, rect ui.Rect, bodyX float32, color style.Color, showHandles bool) {
	startX, startErr := viewport.XAt(start)
	endX, endErr := viewport.XAt(end)
	if startErr != nil || endErr != nil {
		return
	}
	width := endX - startX
	if width <= 0 {
		return
	}
	fadeInX := startX + float64(fadeIn)*viewport.PixelsPerSecond/float64(timeline.Second)
	if fadeIn == 0 {
		fadeInX = startX + math.Min(8, width/4)
	}
	fadeOutX := endX - float64(fadeOut)*viewport.PixelsPerSecond/float64(timeline.Second)
	if fadeOut == 0 {
		fadeOutX = endX - math.Min(8, width/4)
	}
	if fadeIn > 0 {
		p.Line(bodyX+float32(startX), rect.Y+rect.H-2, bodyX+float32(fadeInX), rect.Y+3, 2, color)
	}
	if fadeOut > 0 {
		p.Line(bodyX+float32(fadeOutX), rect.Y+3, bodyX+float32(endX), rect.Y+rect.H-2, 2, color)
	}
	p.Fill(ui.Rect{X:bodyX+float32(fadeInX)-4,Y:rect.Y-1,W:8,H:8}, color, 2)
	p.Fill(ui.Rect{X:bodyX+float32(fadeOutX)-4,Y:rect.Y-1,W:8,H:8}, color, 2)
}

func mustX(viewport engine.Viewport, at timeline.Time) float64 {
	x, _ := viewport.XAt(at)
	return x
}
