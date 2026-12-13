package mygo

import (
	"math"

	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

type automationPointRef struct { TrackID, ClipID string; Index int }
type automationPointDragState struct {
	Ref automationPointRef
	Original, Preview timeline.AutomationPoint
	ClipStart, ClipDuration timeline.Time
	Top, Height float64
}
type automationHandleSide uint8
const (
	automationIncoming automationHandleSide = iota+1
	automationOutgoing
)
type automationHandleDragState struct {
	Ref automationPointRef
	Side automationHandleSide
	Original, Preview timeline.AutomationHandle
	Enabled bool
	AnchorOffset timeline.Time
	ClipStart timeline.Time
	AnchorValue float64
	SegmentSpan timeline.Time
	Top, Height float64
}
func hitAutomationPoint(doc timeline.Document, selection editing.Selection, viewport engine.Viewport, x,y,scrollY,rulerHeight,trackHeight,clipTop,clipHeight float32) (*automationPointDragState,bool) {
	for ti,track:=range doc.Tracks {
		if track.Hidden||track.Locked {continue}
		top:=float64(trackTopFor(doc,ti,scrollY,rulerHeight,nil)+clipTop)
		for _,clip:=range track.Clips {
			if !selection.Contains(editing.ClipRef{TrackID:track.ID,ClipID:clip.ID}) {continue}
			duration,err:=clip.Duration();if err!=nil {continue}
			for pi,point:=range clip.GainEnvelope {
				px,err:=viewport.XAt(clip.Start+point.Offset);if err!=nil {continue}
				py:=clipGainY(point.Value,top,float64(clipHeight))
				if math.Abs(float64(x)-px)<=8&&math.Abs(float64(y)-py)<=8 {
					return &automationPointDragState{Ref:automationPointRef{track.ID,clip.ID,pi},Original:point,Preview:point,ClipStart:clip.Start,ClipDuration:duration,Top:top,Height:float64(clipHeight)},true
				}
			}
		}
	}
	return nil,false
}

func hitAutomationHandle(doc timeline.Document, selection editing.Selection, viewport engine.Viewport, x,y,scrollY,rulerHeight,clipTop,clipHeight float32) (*automationHandleDragState,bool) {
	for ti,track:=range doc.Tracks {
		if track.Hidden||track.Locked {continue}
		top:=float64(trackTopFor(doc,ti,scrollY,rulerHeight,nil)+clipTop)
		for _,clip:=range track.Clips {
			if !selection.Contains(editing.ClipRef{TrackID:track.ID,ClipID:clip.ID}) {continue}
			points:=clip.GainEnvelope
			for i,point:=range points {
				if i>0&&points[i-1].Curve==timeline.AutomationBezier {
					h:=point.InHandle
					if !point.HasInHandle {h=timeline.AutomationHandle{TimeOffset:-(point.Offset-points[i-1].Offset)/3,ValueOffset:(points[i-1].Value-point.Value)/3}}
					px,err:=viewport.XAt(clip.Start+point.Offset+h.TimeOffset);if err==nil {
						py:=clipGainY(point.Value+h.ValueOffset,top,float64(clipHeight))
						if math.Abs(float64(x)-px)<=8&&math.Abs(float64(y)-py)<=8 {
							return &automationHandleDragState{Ref:automationPointRef{track.ID,clip.ID,i},Side:automationIncoming,Original:h,Preview:h,Enabled:point.HasInHandle,AnchorOffset:point.Offset,ClipStart:clip.Start,AnchorValue:point.Value,SegmentSpan:point.Offset-points[i-1].Offset,Top:top,Height:float64(clipHeight)},true
						}
					}
				}
				if i+1<len(points)&&point.Curve==timeline.AutomationBezier {
					h:=point.OutHandle
					if !point.HasOutHandle {h=timeline.AutomationHandle{TimeOffset:(points[i+1].Offset-point.Offset)/3,ValueOffset:(points[i+1].Value-point.Value)/3}}
					px,err:=viewport.XAt(clip.Start+point.Offset+h.TimeOffset);if err==nil {
						py:=clipGainY(point.Value+h.ValueOffset,top,float64(clipHeight))
						if math.Abs(float64(x)-px)<=8&&math.Abs(float64(y)-py)<=8 {
							return &automationHandleDragState{Ref:automationPointRef{track.ID,clip.ID,i},Side:automationOutgoing,Original:h,Preview:h,Enabled:point.HasOutHandle,AnchorOffset:point.Offset,ClipStart:clip.Start,AnchorValue:point.Value,SegmentSpan:points[i+1].Offset-point.Offset,Top:top,Height:float64(clipHeight)},true
						}
					}
				}
			}
		}
	}
	return nil,false
}

func updateAutomationHandlePreview(drag *automationHandleDragState, viewport engine.Viewport, x,y float32, doc timeline.Document) {
	if drag==nil{return}
	at,err:=viewport.TimeAt(float64(x));if err!=nil{return}
	delta:=at-(drag.ClipStart+drag.AnchorOffset)
	minimum,maximum:= -drag.SegmentSpan,drag.SegmentSpan
	for _,track:=range doc.Tracks { if track.ID!=drag.Ref.TrackID {continue}; for _,clip:=range track.Clips { if clip.ID!=drag.Ref.ClipID {continue}
		points:=clip.GainEnvelope
		if drag.Ref.Index>=0&&drag.Ref.Index<len(points) {
			if drag.Side==automationIncoming&&drag.Ref.Index>0 {
				previous:=points[drag.Ref.Index-1]
				out:=previous.OutHandle.TimeOffset
				if !previous.HasOutHandle {out=(drag.AnchorOffset-previous.Offset)/3}
				minimum=out-drag.SegmentSpan
			}
			if drag.Side==automationOutgoing&&drag.Ref.Index+1<len(points) {
				next:=points[drag.Ref.Index+1]
				in:=next.InHandle.TimeOffset
				if !next.HasInHandle {in=-(next.Offset-drag.AnchorOffset)/3}
				maximum=drag.SegmentSpan+in
			}
		}
	} } 
	if drag.Side==automationIncoming { if delta>=0 {delta=-1}; if delta<minimum {delta=minimum} } else { if delta<=0 {delta=1}; if delta>maximum {delta=maximum} }
	value:=clipGainFromY(float64(y),drag.Top,drag.Height)
	drag.Preview=timeline.AutomationHandle{TimeOffset:delta,ValueOffset:value-drag.AnchorValue}
}

func updateAutomationPointPreview(drag *automationPointDragState, viewport engine.Viewport, x,y float32, doc timeline.Document) {
	if drag==nil{return}
	if at,err:=viewport.TimeAt(float64(x));err==nil {
		offset:=at-drag.ClipStart
		if offset<0{offset=0};if offset>drag.ClipDuration{offset=drag.ClipDuration}
		for _,track:=range doc.Tracks{if track.ID!=drag.Ref.TrackID{continue};for _,clip:=range track.Clips{if clip.ID!=drag.Ref.ClipID{continue};points:=clip.GainEnvelope
			if drag.Ref.Index>0&&offset<=points[drag.Ref.Index-1].Offset{offset=points[drag.Ref.Index-1].Offset+1}
			if drag.Ref.Index+1<len(points)&&offset>=points[drag.Ref.Index+1].Offset{offset=points[drag.Ref.Index+1].Offset-1}
		}}
		drag.Preview.Offset=offset
	}
	drag.Preview.Value=clipGainFromY(float64(y),drag.Top,drag.Height)
}

func drawClipGainEnvelope(p *ui.Painter, viewport engine.Viewport, clip timeline.Clip, rect ui.Rect, bodyX float32, points []timeline.AutomationPoint, color styleColor) {
	if len(points)==0||rect.W<8{return}
	type vertex struct{x,y float32}
	vertices:=make([]vertex,len(points))
	for i,point:=range points {x,err:=viewport.XAt(clip.Start+point.Offset);if err==nil{vertices[i]=vertex{bodyX+float32(x),float32(clipGainY(point.Value,float64(rect.Y),float64(rect.H)))}}}
	for i:=0;i+1<len(points);i++ {
		left,right:=vertices[i],vertices[i+1]
		switch points[i].Curve {
		case timeline.AutomationHold:
			p.Line(left.x,left.y,right.x,left.y,1.5,color);p.Line(right.x,left.y,right.x,right.y,1.5,color)
		case timeline.AutomationBezier:
			const samples=32
			prev:=left
			for n:=1;n<=samples;n++ {
				at:=points[i].Offset+timeline.Time(int64(points[i+1].Offset-points[i].Offset)*int64(n)/samples)
				value,err:=timeline.EvaluateAutomationSegment(points[i],points[i+1],at);if err!=nil{continue}
				x,err:=viewport.XAt(clip.Start+at);if err!=nil{continue}
				next:=vertex{bodyX+float32(x),float32(clipGainY(value,float64(rect.Y),float64(rect.H)))}
				p.Line(prev.x,prev.y,next.x,next.y,1.5,color);prev=next
			}
		default:p.Line(left.x,left.y,right.x,right.y,1.5,color)
		}
	}
	for i,point:=range points {
		anchorX,err:=viewport.XAt(clip.Start+point.Offset);if err!=nil{continue}
		ax:=bodyX+float32(anchorX);ay:=float32(clipGainY(point.Value,float64(rect.Y),float64(rect.H)))
		if i>0&&points[i-1].Curve==timeline.AutomationBezier {
			h:=point.InHandle;if !point.HasInHandle{h=timeline.AutomationHandle{TimeOffset:-(point.Offset-points[i-1].Offset)/3,ValueOffset:(points[i-1].Value-point.Value)/3}}
			drawAutomationHandle(p,viewport,clip.Start,point.Offset,point.Value,h,bodyX,rect,color)
		}
		if i+1<len(points)&&point.Curve==timeline.AutomationBezier {
			h:=point.OutHandle;if !point.HasOutHandle{h=timeline.AutomationHandle{TimeOffset:(points[i+1].Offset-point.Offset)/3,ValueOffset:(points[i+1].Value-point.Value)/3}}
			drawAutomationHandle(p,viewport,clip.Start,point.Offset,point.Value,h,bodyX,rect,color)
		}
		if ax>=rect.X-5&&ax<=rect.X+rect.W+5{p.Fill(ui.Rect{X:ax-3,Y:ay-3,W:6,H:6},color,3)}
	}
}
func drawAutomationHandle(p *ui.Painter,viewport engine.Viewport,clipStart,offset timeline.Time,value float64,h timeline.AutomationHandle,bodyX float32,rect ui.Rect,color styleColor){
	x,err:=viewport.XAt(clipStart+offset+h.TimeOffset);if err!=nil{return}
	ax,err:=viewport.XAt(clipStart+offset);if err!=nil{return}
	px,py:=bodyX+float32(x),float32(clipGainY(value+h.ValueOffset,float64(rect.Y),float64(rect.H)))
	anchorX,anchorY:=bodyX+float32(ax),float32(clipGainY(value,float64(rect.Y),float64(rect.H)))
	p.Line(anchorX,anchorY,px,py,1,color.Alpha(0.65))
	p.Fill(ui.Rect{X:px-3,Y:py-3,W:6,H:6},color,3)
}

// styleColor is an alias kept local to avoid exposing UI style types in the core.
type styleColor = style.Color
