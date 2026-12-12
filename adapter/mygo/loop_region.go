package mygo

import (
	"math"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// updateLoopRegionDrag applies a pointer-time update while preserving a valid,
// non-empty half-open range and preventing int64 overflow.
func updateLoopRegionDrag(drag *loopRegionDragState, at timeline.Time) {
	if drag == nil { return }
	if at < 0 { at = 0 }
	switch drag.Mode {
	case loopRegionCreate:
		if at < drag.Anchor {
			drag.Preview = timeline.TimeRange{Start:at,End:drag.Anchor}
		} else {
			drag.Preview = timeline.TimeRange{Start:drag.Anchor,End:at}
		}
	case loopRegionResizeStart:
		if at >= drag.Preview.End { at = drag.Preview.End-1 }
		drag.Preview.Start = at
	case loopRegionResizeEnd:
		if at <= drag.Preview.Start { at = drag.Preview.Start+1 }
		drag.Preview.End = at
	case loopRegionMove:
		length := drag.Original.End-drag.Original.Start
		maxStart := timeline.Time(math.MaxInt64)-length
		delta := at-drag.Anchor
		minDelta := -drag.Original.Start
		maxDelta := maxStart-drag.Original.Start
		if delta < minDelta { delta = minDelta }
		if delta > maxDelta { delta = maxDelta }
		start := drag.Original.Start+delta
		drag.Preview = timeline.TimeRange{Start:start,End:start+length}
	}
}
