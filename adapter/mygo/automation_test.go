package mygo

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestHitAutomationPointAndDragPreview(t *testing.T) {
	doc:=fadeTestDocument()
	doc.Tracks[0].Clips[0].GainEnvelope=[]timeline.AutomationPoint{
		{Offset:2*timeline.Second,Value:1,Curve:timeline.AutomationLinear},
		{Offset:8*timeline.Second,Value:0.25,Curve:timeline.AutomationHold},
	}
	selection:=editing.Selection{Clips:[]editing.ClipRef{{TrackID:"voice-track",ClipID:"clip"}}}
	viewport:=engine.Viewport{PixelsPerSecond:100}
	y:=float32(clipGainY(1,57,34))
	drag,ok:=hitAutomationPoint(doc,selection,viewport,400,y,0,28,72,29,34)
	if !ok || drag.Ref.Index!=0 { t.Fatalf("expected first point hit, got %v %+v",ok,drag) }
	updateAutomationPointPreview(drag,viewport,600,y-8,doc)
	if drag.Preview.Offset<=2*timeline.Second || drag.Preview.Value<=1 {
		t.Fatalf("automation preview did not follow pointer: %+v",drag.Preview)
	}
}

func TestHitAutomationPointRequiresSelectedVisibleUnlockedClip(t *testing.T) {
	doc:=fadeTestDocument()
	doc.Tracks[0].Clips[0].GainEnvelope=[]timeline.AutomationPoint{{Offset:2*timeline.Second,Value:1}}
	viewport:=engine.Viewport{PixelsPerSecond:100}
	y:=float32(clipGainY(1,57,34))
	ref:=editing.ClipRef{TrackID:"voice-track",ClipID:"clip"}
	if _,ok:=hitAutomationPoint(doc,editing.Selection{},viewport,400,y,0,28,72,29,34);ok { t.Fatal("unselected clip point should not be hittable") }
	selection:=editing.Selection{Clips:[]editing.ClipRef{ref}}
	doc.Tracks[0].Locked=true
	if _,ok:=hitAutomationPoint(doc,selection,viewport,400,y,0,28,72,29,34);ok { t.Fatal("locked clip point should not be hittable") }
	doc.Tracks[0].Locked=false
	doc.Tracks[0].Hidden=true
	if _,ok:=hitAutomationPoint(doc,selection,viewport,400,y,0,28,72,29,34);ok { t.Fatal("hidden clip point should not be hittable") }
}
