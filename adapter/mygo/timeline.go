// Package mygo provides a native UI adapter for GoTimeline.
package mygo

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	s "github.com/egoist/mygo/style"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

// Options configures host notifications from the timeline surface.
type Options struct {
	OnPlayheadChange func(timeline.Time)
}

// View builds a native, custom-painted timeline surface.
//
// The first prototype intentionally focuses on layout, painting, pointer
// capture, and playhead scrubbing. Clip editing gestures will be layered onto
// the same explicit interaction state machine in subsequent increments.
func View(doc timeline.Document, viewport engine.Viewport, options Options) ui.Element {
	playhead := ui.NewSignal(timeline.Time(0))
	dragging := false
	el := ui.Box().
		Style(s.Width(s.Fill), s.Height(260), s.Background(s.Palette.Surface)).
		Focusable()

	el = el.Draw(func(p *ui.Painter, r ui.Rect) {
		const rulerHeight = float32(28)
		const trackHeight = float32(56)
		p.Fill(r, s.Palette.Surface, 0)
		p.Fill(ui.Rect{X:r.X, Y:r.Y, W:r.W, H:rulerHeight}, s.Palette.SurfaceVariant, 0)
		p.Line(r.X, r.Y+rulerHeight, r.X+r.W, r.Y+rulerHeight, 1, s.Palette.Border)

		// Tick spacing adapts to zoom so labels remain legible.
		step := tickStep(viewport.PixelsPerSecond)
		first, err := viewport.TimeAt(0)
		if err == nil {
			first = timeline.Time(math.Floor(float64(first)/float64(step))) * step
			for t := first; ; t += step {
				x, err := viewport.XAt(t)
				if err != nil || x > float64(r.W)+float64(step)*viewport.PixelsPerSecond/float64(timeline.Second) {
					break
				}
				if x >= 0 {
					px := r.X + float32(x)
					p.Line(px, r.Y+rulerHeight-7, px, r.Y+rulerHeight, 1, s.Palette.TextMuted)
					label := p.ShapeText(formatTime(t), s.FontSize(10), 0)
					p.Text(label, px+3, r.Y+5, s.Palette.TextMuted)
				}
				if t > timeline.Time(math.MaxInt64)-step { break }
			}
		}

		for i, track := range doc.Tracks {
			y := r.Y + rulerHeight + float32(i)*trackHeight
			if y >= r.Y+r.H { break }
			p.Line(r.X, y, r.X+r.W, y, 1, s.Palette.Border)
			label := p.ShapeText(track.Name, s.FontSize(11), 0)
			p.Text(label, r.X+8, y+7, s.Palette.Text)
			for _, clip := range track.Clips {
				x0, err0 := viewport.XAt(clip.Start)
				end, err1 := clip.End()
				if err0 != nil || err1 != nil { continue }
				x1, err := viewport.XAt(end)
				if err != nil || x1 < 0 || x0 > float64(r.W) { continue }
				left := max(r.X, r.X+float32(x0))
				right := min(r.X+r.W, r.X+float32(x1))
				if right <= left { continue }
				rect := ui.Rect{X:left, Y:y+22, W:right-left, H:27}
				p.Fill(rect, s.Palette.Accent.Alpha(0.24), 4)
				p.Border(rect, s.Palette.Accent, 1, 4)
				name := p.ShapeText(clip.ID, s.FontSize(10), 0)
				p.Text(name, left+6, y+29, s.Palette.Text)
			}
		}

		px, err := viewport.XAt(playhead.Peek())
		if err == nil && px >= 0 && px <= float64(r.W) {
			x := r.X + float32(px)
			p.Line(x, r.Y, x, r.Y+r.H, 1.5, s.Palette.Accent)
			p.Fill(ui.Rect{X:x-4, Y:r.Y, W:8, H:8}, s.Palette.Danger, 2)
		}
	})

	el = el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			dragging = ev.Button == 0
		case ui.PointerMove:
			if !dragging { return }
		case ui.PointerRelease, ui.PointerCancel:
			dragging = false
			return
		default:
			return
		}
		if ev.X < 0 { return }
		at, err := viewport.TimeAt(float64(ev.X))
			if err != nil { return }
			if at < 0 { at = 0 }
			playhead.Set(at)
			el.Repaint()
			if options.OnPlayheadChange != nil { options.OnPlayheadChange(at) }
		}
	})
	return el
}

func tickStep(pixelsPerSecond float64) timeline.Time {
	for _, seconds := range []int64{1, 2, 5, 10, 15, 30, 60, 120, 300, 600} {
		if float64(seconds)*pixelsPerSecond >= 64 { return timeline.Time(seconds)*timeline.Second }
	}
	return 600*timeline.Second
}

func formatTime(t timeline.Time) string {
	if t < 0 { t = 0 }
	total := int64(t / timeline.Second)
	return fmt.Sprintf("%02d:%02d", total/60, total%60)
}
