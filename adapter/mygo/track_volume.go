package mygo

import (
	"fmt"
	"math"

	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type trackVolumeDragState struct {
	TrackID string
	Original float64
	Preview float64
}

func trackVolumeFromX(x, start, width float64) float64 {
	if width <= 0 { return 0 }
	ratio := (x-start)/width
	ratio = math.Max(0, math.Min(1, ratio))
	return ratio * 2
}

func drawTrackVolume(p *ui.Painter, volume float64, startX, y, endX, labelX float32, active, muted style.Color) {
	width := endX-startX
	if width <= 0 { return }
	value := math.Max(0, math.Min(2, volume))
	knobX := startX + float32(value/2)*width
	p.Line(startX, y, endX, y, 2, muted.Alpha(0.7))
	if knobX > startX {
		p.Line(startX, y, knobX, y, 3, active)
	}
	p.Fill(ui.Rect{X:knobX-4,Y:y-4,W:8,H:8}, active, 4)
	label := "-inf dB"
	if value > 0 {
		label = fmt.Sprintf("%+.0f dB", 20*math.Log10(value))
	}
	shaped := p.ShapeText(label, style.FontSize(9), 0)
	p.Text(shaped, labelX, y-6, muted)
}
