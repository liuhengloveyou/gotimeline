package mygo

import (
	"math"
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestLoopRegionDragCreateAndResize(t *testing.T) {
	drag := &loopRegionDragState{Mode:loopRegionCreate,Anchor:5*timeline.Second}
	updateLoopRegionDrag(drag,2*timeline.Second)
	if want:= (timeline.TimeRange{Start:2*timeline.Second,End:5*timeline.Second}); drag.Preview!=want { t.Fatalf("create=%#v want %#v",drag.Preview,want) }
	drag.Mode=loopRegionResizeStart
	drag.Preview=timeline.TimeRange{Start:2*timeline.Second,End:5*timeline.Second}
	updateLoopRegionDrag(drag,9*timeline.Second)
	if drag.Preview != (timeline.TimeRange{Start:5*timeline.Second-1,End:5*timeline.Second}) { t.Fatalf("start resize crossed end: %#v",drag.Preview) }
	drag.Mode=loopRegionResizeEnd
	updateLoopRegionDrag(drag,0)
	if drag.Preview != (timeline.TimeRange{Start:5*timeline.Second-1,End:5*timeline.Second}) { t.Fatalf("end resize crossed start: %#v",drag.Preview) }
}

func TestLoopRegionDragMovePreservesLengthAndBounds(t *testing.T) {
	original:=timeline.TimeRange{Start:2*timeline.Second,End:5*timeline.Second}
	drag:=&loopRegionDragState{Mode:loopRegionMove,Anchor:3*timeline.Second,Original:original,Preview:original}
	updateLoopRegionDrag(drag,4*timeline.Second)
	if drag.Preview != (timeline.TimeRange{Start:3*timeline.Second,End:6*timeline.Second}) { t.Fatalf("move=%#v",drag.Preview) }
	updateLoopRegionDrag(drag,0)
	if drag.Preview != (timeline.TimeRange{Start:0,End:3*timeline.Second}) { t.Fatalf("negative move should clamp: %#v",drag.Preview) }
	drag.Original=timeline.TimeRange{Start:math.MaxInt64-10,End:math.MaxInt64}
	drag.Anchor=0
	updateLoopRegionDrag(drag,math.MaxInt64)
	if !drag.Preview.Valid() || drag.Preview.End > timeline.Time(math.MaxInt64) { t.Fatalf("overflowed move: %#v",drag.Preview) }
}
