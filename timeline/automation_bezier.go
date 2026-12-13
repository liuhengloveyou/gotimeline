package timeline

import (
	"errors"
	"math"
)

// EvaluateAutomationSegment evaluates the outgoing segment from left to right.
// Bezier segments use time as their x-axis; a bounded inverse solve keeps the
// curve deterministic even when its x control points are not evenly spaced.
func EvaluateAutomationSegment(left, right AutomationPoint, at Time) (float64, error) {
	if right.Offset <= left.Offset || at < left.Offset || at > right.Offset {
		return 0, errors.New("automation evaluation is outside a valid segment")
	}
	if left.Curve == AutomationHold { return left.Value, nil }
	if left.Curve == AutomationLinear {
		u := float64(at-left.Offset)/float64(right.Offset-left.Offset)
		return left.Value+(right.Value-left.Value)*u, nil
	}
	if left.Curve != AutomationBezier { return 0, errors.New("invalid automation curve") }
	p0,p1,p2,p3 := automationControls(left,right)
	x := float64(at)
	lo,hi := 0.0,1.0
	for i:=0;i<64;i++ {
		u := (lo+hi)/2
		if cubic(p0.x,p1.x,p2.x,p3.x,u) < x { lo=u } else { hi=u }
	}
	return cubic(p0.y,p1.y,p2.y,p3.y,(lo+hi)/2),nil
}

type automationXY struct { x,y float64 }

func automationControls(left,right AutomationPoint) (automationXY,automationXY,automationXY,automationXY) {
	x0,x3:=float64(left.Offset),float64(right.Offset)
	y0,y3:=left.Value,right.Value
	span:=x3-x0
	p1:=automationXY{x:x0+span/3,y:y0+(y3-y0)/3}
	p2:=automationXY{x:x0+2*span/3,y:y0+2*(y3-y0)/3}
	if left.HasOutHandle { p1.x=x0+float64(left.OutHandle.TimeOffset); p1.y=y0+left.OutHandle.ValueOffset }
	if right.HasInHandle { p2.x=x3+float64(right.InHandle.TimeOffset); p2.y=y3+right.InHandle.ValueOffset }
	return automationXY{x0,y0},p1,p2,automationXY{x3,y3}
}

func cubic(a,b,c,d,u float64) float64 {
	v:=1-u
	return v*v*v*a+3*v*v*u*b+3*v*u*u*c+u*u*u*d
}

// SplitAutomationSegment performs De Casteljau subdivision at an exact
// timeline offset. Returned points describe the left segment, split point,
// and right segment while retaining the original cubic shape.
func SplitAutomationSegment(left,right AutomationPoint,at Time) (AutomationPoint,AutomationPoint,AutomationPoint,error) {
	if left.Curve!=AutomationBezier || right.Offset<=left.Offset || at<=left.Offset || at>=right.Offset {
		return AutomationPoint{},AutomationPoint{},AutomationPoint{},errors.New("invalid bezier split")
	}
	p0,p1,p2,p3:=automationControls(left,right)
	x:=float64(at)
	lo,hi:=0.0,1.0
	for i:=0;i<64;i++ { u:=(lo+hi)/2; if cubic(p0.x,p1.x,p2.x,p3.x,u)<x {lo=u} else {hi=u} }
	u:=(lo+hi)/2
	a:=lerpXY(p0,p1,u); b:=lerpXY(p1,p2,u); c:=lerpXY(p2,p3,u)
	d:=lerpXY(a,b,u); e:=lerpXY(b,c,u); m:=lerpXY(d,e,u)
	// Timeline positions are integer nanoseconds. Quantization is bounded to
	// one nanosecond and the requested split anchor remains authoritative.
	splitPoint:=AutomationPoint{Offset:at,Value:m.y,Curve:AutomationBezier}
	left.Curve=AutomationBezier
	left.OutHandle=AutomationHandle{TimeOffset:Time(math.Round(a.x-p0.x)),ValueOffset:a.y-p0.y}
	left.HasOutHandle=true
	splitPoint.InHandle=AutomationHandle{TimeOffset:Time(math.Round(d.x-m.x)),ValueOffset:d.y-m.y}
	splitPoint.OutHandle=AutomationHandle{TimeOffset:Time(math.Round(e.x-m.x)),ValueOffset:e.y-m.y}
	splitPoint.HasInHandle,splitPoint.HasOutHandle=true,true
	right.InHandle=AutomationHandle{TimeOffset:Time(math.Round(c.x-p3.x)),ValueOffset:c.y-p3.y}
	right.HasInHandle=true
	return left,splitPoint,right,nil
}

func lerpXY(a,b automationXY,u float64) automationXY {
	return automationXY{x:a.x+(b.x-a.x)*u,y:a.y+(b.y-a.y)*u}
}
