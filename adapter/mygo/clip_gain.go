package mygo

import (
	"math"

	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

const (
	clipGainMinDB = -60.0
	clipGainMaxDB = 12.0
)

type clipGainDragState struct {
	TrackID string
	ClipID string
	Original float64
	Preview float64
	Top float64
	Height float64
}

func clipGainY(gain float64, top, height float64) float64 {
	db := clipGainMinDB
	if gain > 0 { db = 20 * math.Log10(gain) }
	db = math.Max(clipGainMinDB, math.Min(clipGainMaxDB, db))
	ratio := (db-clipGainMinDB)/(clipGainMaxDB-clipGainMinDB)
	return top + height - 5 - ratio*(height-10)
}

func clipGainFromY(y, top, height float64) float64 {
	if height <= 10 { return 1 }
	ratio := (top+height-5-y)/(height-10)
	ratio = math.Max(0, math.Min(1, ratio))
	db := clipGainMinDB + ratio*(clipGainMaxDB-clipGainMinDB)
	return math.Pow(10, db/20)
}

func updateClipGainPreview(drag *clipGainDragState, y float32) {
	if drag == nil { return }
	drag.Preview = clipGainFromY(float64(y), drag.Top, drag.Height)
}

func hitClipGainHandle(doc timeline.Document, selection editing.Selection, viewport engine.Viewport, x, y, scrollY, rulerHeight, trackHeight, clipTop, clipHeight float32) (*clipGainDragState, bool) {
	for ti, track := range doc.Tracks {
		if track.Hidden || track.Locked { continue }
		rowY := rulerHeight + float32(ti)*trackHeight - scrollY
		top := rowY + clipTop
		for _, clip := range track.Clips {
			if !selection.Contains(editing.ClipRef{TrackID:track.ID, ClipID:clip.ID}) { continue }
			startX, err := viewport.XAt(clip.Start)
			if err != nil { continue }
			end, err := clip.End()
			if err != nil { continue }
			endX, err := viewport.XAt(end)
			if err != nil { continue }
			centerX := (startX+endX)/2
			handleY := clipGainY(clip.Gain, float64(top), float64(clipHeight))
			if math.Abs(float64(x)-centerX) <= 8 && math.Abs(float64(y)-handleY) <= 8 {
				return &clipGainDragState{TrackID:track.ID, ClipID:clip.ID, Original:clip.Gain, Preview:clip.Gain, Top:float64(top), Height:float64(clipHeight)}, true
			}
		}
	}
	return nil, false
}

func drawClipGain(p *ui.Painter, rect ui.Rect, handleX float32, gain float64, color style.Color) {
	if rect.W < 12 || rect.H <= 10 { return }
	y := float32(clipGainY(gain, float64(rect.Y), float64(rect.H)))
	p.Line(rect.X+4, y, rect.X+rect.W-4, y, 1.5, color.Alpha(0.9))
	if handleX >= rect.X && handleX <= rect.X+rect.W {
		p.Fill(ui.Rect{X:handleX-4,Y:y-4,W:8,H:8}, color, 4)
	}
}
