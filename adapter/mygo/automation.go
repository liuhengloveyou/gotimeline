package mygo

import (
	"math"

	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

type automationPointRef struct {
	TrackID string
	ClipID string
	Index int
}

type automationPointDragState struct {
	Ref automationPointRef
	Original timeline.AutomationPoint
	Preview timeline.AutomationPoint
	ClipStart timeline.Time
	ClipDuration timeline.Time
	Top float64
	Height float64
}

func hitAutomationPoint(doc timeline.Document, selection editing.Selection, viewport engine.Viewport, x, y, scrollY, rulerHeight, trackHeight, clipTop, clipHeight float32) (*automationPointDragState, bool) {
	for ti, track := range doc.Tracks {
		if track.Hidden || track.Locked { continue }
		top := float64(trackTopFor(doc,ti,scrollY,rulerHeight,nil)+clipTop)
		for _, clip := range track.Clips {
			if !selection.Contains(editing.ClipRef{TrackID:track.ID,ClipID:clip.ID}) { continue }
			duration, err := clip.Duration()
			if err != nil { continue }
			for pi, point := range clip.GainEnvelope {
				absTime := clip.Start+point.Offset
				px, err := viewport.XAt(absTime)
				if err != nil { continue }
				py := clipGainY(point.Value,top,float64(clipHeight))
				if math.Abs(float64(x)-px)<=8 && math.Abs(float64(y)-py)<=8 {
					return &automationPointDragState{
						Ref:automationPointRef{TrackID:track.ID,ClipID:clip.ID,Index:pi},
						Original:point,Preview:point,ClipStart:clip.Start,ClipDuration:duration,
						Top:top,Height:float64(clipHeight),
					},true
				}
			}
		}
	}
	return nil,false
}

func updateAutomationPointPreview(drag *automationPointDragState, viewport engine.Viewport, x,y float32, doc timeline.Document) {
	if drag==nil { return }
	if at,err:=viewport.TimeAt(float64(x)); err==nil {
		offset:=at-drag.ClipStart
		if offset<0 { offset=0 }
		if offset>drag.ClipDuration { offset=drag.ClipDuration }
		for _,track:=range doc.Tracks {
			if track.ID!=drag.Ref.TrackID { continue }
			for _,clip:=range track.Clips {
				if clip.ID!=drag.Ref.ClipID { continue }
				points:=clip.GainEnvelope
				if drag.Ref.Index>0 && offset<=points[drag.Ref.Index-1].Offset { offset=points[drag.Ref.Index-1].Offset+1 }
				if drag.Ref.Index+1<len(points) && offset>=points[drag.Ref.Index+1].Offset { offset=points[drag.Ref.Index+1].Offset-1 }
			}
		}
		drag.Preview.Offset=offset
	}
	drag.Preview.Value=clipGainFromY(float64(y),drag.Top,drag.Height)
}

func drawClipGainEnvelope(p *ui.Painter, viewport engine.Viewport, clip timeline.Clip, rect ui.Rect, bodyX float32, points []timeline.AutomationPoint, color styleColor) {
	if len(points)==0 || rect.W<8 { return }
	type vertex struct { x,y float32 }
	vertices:=make([]vertex,len(points))
	for i,point:=range points {
		x,err:=viewport.XAt(clip.Start+point.Offset)
		if err!=nil { continue }
		vertices[i]=vertex{x:bodyX+float32(x),y:float32(clipGainY(point.Value,float64(rect.Y),float64(rect.H)))}
	}
	for i:=0;i+1<len(points);i++ {
		left,right:=vertices[i],vertices[i+1]
		if points[i].Curve==timeline.AutomationHold {
			p.Line(left.x,left.y,right.x,left.y,1.5,color)
			p.Line(right.x,left.y,right.x,right.y,1.5,color)
		} else {
			p.Line(left.x,left.y,right.x,right.y,1.5,color)
		}
	}
	for _,v:=range vertices {
		if v.x>=rect.X-5 && v.x<=rect.X+rect.W+5 {
			p.Fill(ui.Rect{X:v.x-3,Y:v.y-3,W:6,H:6},color,3)
		}
	}
}

// styleColor is an alias kept local to avoid exposing UI style types in the core.
type styleColor = style.Color
