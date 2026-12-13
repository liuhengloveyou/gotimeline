package mygo

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestBezierAutomationHandleHitAndPreview(t *testing.T) {
	doc:=fadeTestDocument()
	clip:=&doc.Tracks[0].Clips[0]
	clip.GainEnvelope=[]timeline.AutomationPoint{
		{Offset:2*timeline.Second,Value:0.8,Curve:timeline.AutomationBezier},
		{Offset:8*timeline.Second,Value:0.3},
	}
	selection:=editing.Selection{Clips:[]editing.ClipRef{{TrackID:doc.Tracks[0].ID,ClipID:clip.ID}}}
	viewport:=engine.Viewport{PixelsPerSecond:100}
	top:=float64(57)
	out:=timeline.AutomationHandle{TimeOffset:2*timeline.Second,ValueOffset:0.2}
	clip.GainEnvelope[0].OutHandle=out
	clip.GainEnvelope[0].HasOutHandle=true
	x,_:=viewport.XAt(clip.Start+clip.GainEnvelope[0].Offset+out.TimeOffset)
	y:=float32(clipGainY(clip.GainEnvelope[0].Value+out.ValueOffset,top,34))
	drag,ok:=hitAutomationHandle(doc,selection,viewport,float32(x),y,0,28,29,34)
	if !ok||drag.Side!=automationOutgoing||drag.Ref.Index!=0 {t.Fatalf("expected outgoing handle hit, got %v %+v",ok,drag)}
	updateAutomationHandlePreview(drag,viewport,float32(x+30),y-6,doc)
	if drag.Preview.TimeOffset<=out.TimeOffset||drag.Preview.ValueOffset==out.ValueOffset {t.Fatalf("handle preview did not follow pointer: %+v",drag.Preview)}

	in:=timeline.AutomationHandle{TimeOffset:-timeline.Second,ValueOffset:-0.1}
	clip.GainEnvelope[1].InHandle=in
	clip.GainEnvelope[1].HasInHandle=true
	x,_=viewport.XAt(clip.Start+clip.GainEnvelope[1].Offset+in.TimeOffset)
	y=float32(clipGainY(clip.GainEnvelope[1].Value+in.ValueOffset,top,34))
	drag,ok=hitAutomationHandle(doc,selection,viewport,float32(x),y,0,28,29,34)
	if !ok||drag.Side!=automationIncoming||drag.Ref.Index!=1 {t.Fatalf("expected incoming handle hit, got %v %+v",ok,drag)}
	updateAutomationHandlePreview(drag,viewport,float32(x-20),y+5,doc)
	if drag.Preview.TimeOffset>=in.TimeOffset {t.Fatalf("incoming handle should remain before anchor: %+v",drag.Preview)}
}

func TestBezierDefaultHandlesAreHitTestable(t *testing.T) {
	doc:=fadeTestDocument()
	clip:=&doc.Tracks[0].Clips[0]
	clip.GainEnvelope=[]timeline.AutomationPoint{
		{Offset:2*timeline.Second,Value:0.7,Curve:timeline.AutomationBezier},
		{Offset:8*timeline.Second,Value:0.4},
	}
	selection:=editing.Selection{Clips:[]editing.ClipRef{{TrackID:doc.Tracks[0].ID,ClipID:clip.ID}}}
	viewport:=engine.Viewport{PixelsPerSecond:100}
	x,_:=viewport.XAt(clip.Start+clip.GainEnvelope[0].Offset+2*timeline.Second)
	y:=float32(clipGainY(0.7+(0.4-0.7)/3,57,34))
	if _,ok:=hitAutomationHandle(doc,selection,viewport,float32(x),y,0,28,29,34);!ok {t.Fatal("default outgoing Bezier handle should be visible and hit-testable")}
}
