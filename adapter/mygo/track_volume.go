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
	IsPan bool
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

func trackPanFromX(x, start, width float64) float64 {
	if width <= 0 { return 0 }
	ratio := (x-start)/width
	ratio = math.Max(0, math.Min(1, ratio))
	return ratio*2 - 1
}

func drawTrackPan(p *ui.Painter, pan float64, startX, y, endX, labelX float32, active, muted style.Color) {
	width := endX-startX
	if width <= 0 { return }
	value := math.Max(-1, math.Min(1, pan))
	center := startX+width/2
	knobX := startX+float32((value+1)/2)*width
	p.Line(startX, y, endX, y, 2, muted.Alpha(0.7))
	p.Line(center, y-3, center, y+3, 1, muted)
	if value < 0 { p.Line(knobX, y, center, y, 3, active) } else if value > 0 { p.Line(center, y, knobX, y, 3, active) }
	p.Fill(ui.Rect{X:knobX-4,Y:y-4,W:8,H:8}, active, 4)
	label := "C"
	if value < -0.02 { label = fmt.Sprintf("L%.0f", -value*100) } else if value > 0.02 { label = fmt.Sprintf("R%.0f", value*100) }
	shaped := p.ShapeText(label, style.FontSize(9), 0)
	p.Text(shaped, labelX, y-6, muted)
}
