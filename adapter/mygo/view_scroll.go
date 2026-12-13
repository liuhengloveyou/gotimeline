package mygo

import (
	"math"

	"github.com/egoist/mygo/ui"
)

func (v *viewRuntime) onScroll(ev ui.ScrollEvent) bool {
		dx, dy := ev.Distance()
		if dx == 0 && dy == 0 {
			return false
		}

		// Ctrl/Cmd + wheel zooms around the pointer; ordinary wheel and
		// touchpad gestures pan horizontally and scroll track rows vertically.
		if ev.Mods&(ui.Ctrl|ui.Super) != 0 && dy != 0 {
			bodyWidth := math.Max(1, float64(v.surfaceWidth-headerWidth))
			anchorX := math.Max(0, math.Min(float64(ev.X-headerWidth), bodyWidth))
			scale := v.state.Viewport.Peek().PixelsPerSecond * math.Exp(float64(-dy)*0.002)
			scale = math.Max(5, math.Min(scale, 2000))
			if next, err := v.state.Viewport.Peek().ZoomAt(anchorX, scale); err == nil {
				v.state.Viewport.Set(next)
			}
			return true
		}

		panX := float64(dx)
		if ev.Mods&ui.Shift != 0 && panX == 0 {
			panX = float64(dy)
			dy = 0
		}
		if panX != 0 {
			if next, err := v.state.Viewport.Peek().PanPixels(panX); err == nil {
				v.state.Viewport.Set(next)
			}
		}
		if dy != 0 {
			maxScroll := math.Max(0, float64(totalTrackHeight(v.state.Document.Peek(),nil))-float64(v.surfaceHeight-rulerHeight))
			next := math.Max(0, math.Min(float64(v.state.TrackScroll.Peek())+float64(dy), maxScroll))
			v.state.TrackScroll.Set(float32(next))
		}
		return true
}
