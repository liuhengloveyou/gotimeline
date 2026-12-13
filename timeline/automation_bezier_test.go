package timeline

import (
	"math"
	"testing"
)

func TestBezierAutomationEvaluationAndSubdivision(t *testing.T) {
	left:=AutomationPoint{Offset:0,Value:0.2,Curve:AutomationBezier,OutHandle:AutomationHandle{TimeOffset:2*Second,ValueOffset:0.7},HasOutHandle:true}
	right:=AutomationPoint{Offset:10*Second,Value:0.4,InHandle:AutomationHandle{TimeOffset:-2*Second,ValueOffset:0.5},HasInHandle:true}
	for _,at:=range []Time{0,Second,2*Second,4*Second,6*Second,8*Second,10*Second} {
		if _,err:=EvaluateAutomationSegment(left,right,at);err!=nil { t.Fatalf("evaluate at %d: %v",at,err) }
	}
	leftPart,mid,rightPart,err:=SplitAutomationSegment(left,right,4*Second)
	if err!=nil { t.Fatal(err) }
	for _,at:=range []Time{0,Second,2*Second,3*Second,4*Second,5*Second,6*Second,8*Second,10*Second} {
		original,err:=EvaluateAutomationSegment(left,right,at); if err!=nil { t.Fatal(err) }
		var divided float64
		if at<=4*Second { divided,err=EvaluateAutomationSegment(leftPart,mid,at) } else { divided,err=EvaluateAutomationSegment(mid,rightPart,at) }
		if err!=nil { t.Fatalf("evaluate subdivided at %d: %v",at,err) }
		if math.Abs(original-divided)>1e-7 { t.Fatalf("split changed curve at %d: original=%g divided=%g",at,original,divided) }
	}
}

func TestBezierAutomationRejectsNonMonotoneHandles(t *testing.T) {
	doc:=Document{ID:"doc",Media:[]Media{{ID:"media",Duration:10*Second}},Tracks:[]Track{{ID:"track",Kind:TrackAudio,Volume:1,Clips:[]Clip{{
		ID:"clip",MediaID:"media",SourceIn:0,SourceOut:10*Second,Rate:NormalRate(),Gain:1,
		GainEnvelope:[]AutomationPoint{
			{Offset:0,Value:0.5,Curve:AutomationBezier,OutHandle:AutomationHandle{TimeOffset:8*Second,ValueOffset:0},HasOutHandle:true},
			{Offset:10*Second,Value:0.5,InHandle:AutomationHandle{TimeOffset:-8*Second,ValueOffset:0},HasInHandle:true},
		},
	}}}}}
	if err:=doc.Validate();err==nil { t.Fatal("crossing Bezier handles should be rejected") }
}
