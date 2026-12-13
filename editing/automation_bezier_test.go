package editing

import (
	"math"
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestSplitClipPreservesBezierGainCurve(t *testing.T) {
	doc:=sampleDocument()
	doc.Tracks[0].Clips[0].GainEnvelope=[]timeline.AutomationPoint{
		{Offset:0,Value:0.2,Curve:timeline.AutomationBezier,OutHandle:timeline.AutomationHandle{TimeOffset:timeline.Second,ValueOffset:0.7},HasOutHandle:true},
		{Offset:5*timeline.Second,Value:0.4,InHandle:timeline.AutomationHandle{TimeOffset:-timeline.Second,ValueOffset:0.5},HasInHandle:true},
	}
	updated,err:=SplitClip(doc,"track","a",2*timeline.Second,"a-right")
	if err!=nil { t.Fatal(err) }
	var left,right timeline.Clip
	for _,clip:=range updated.Tracks[0].Clips { if clip.ID=="a" { left=clip }; if clip.ID=="a-right" { right=clip } }
	for at:=timeline.Time(0);at<=5*timeline.Second;at+=250*timeline.Millisecond {
		original,err:=doc.Tracks[0].Clips[0].GainAt(at); if err!=nil { t.Fatal(err) }
		var divided float64
		if at<=2*timeline.Second { divided,err=left.GainAt(at) } else { divided,err=right.GainAt(at-2*timeline.Second) }
		if err!=nil { t.Fatalf("gain at %d: %v",at,err) }
		if math.Abs(original-divided)>1e-7 { t.Fatalf("split changed automation at %d: original=%g divided=%g",at,original,divided) }
	}
	if len(doc.Tracks[0].Clips[0].GainEnvelope)!=2 { t.Fatal("input document was mutated") }
}

func TestSetClipGainPointBezierHandles(t *testing.T) {
	doc:=sampleDocument()
	doc.Tracks[0].Clips[0].GainEnvelope=[]timeline.AutomationPoint{
		{Offset:0,Value:0.5,Curve:timeline.AutomationLinear},
		{Offset:5*timeline.Second,Value:0.5},
	}
	updated,err:=SetClipGainPointOutHandle(doc,"track","a",0,timeline.AutomationHandle{TimeOffset:timeline.Second,ValueOffset:0.25},true)
	if err!=nil { t.Fatal(err) }
	updated,err=SetClipGainPointInHandle(updated,"track","a",1,timeline.AutomationHandle{TimeOffset:-timeline.Second,ValueOffset:-0.25},true)
	if err!=nil { t.Fatal(err) }
	points:=updated.Tracks[0].Clips[0].GainEnvelope
	if points[0].Curve!=timeline.AutomationBezier || !points[0].HasOutHandle || !points[1].HasInHandle { t.Fatalf("Bezier handles were not applied: %+v",points) }
	if doc.Tracks[0].Clips[0].GainEnvelope[0].HasOutHandle { t.Fatal("input document was mutated") }
}
