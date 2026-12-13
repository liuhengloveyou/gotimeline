package mygo

import (
	"math"

	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func fitTimelineRange(state *State, start, end timeline.Time, width float64) {
	if state==nil || width<=0 || end<=start { return }
	span:=end-start
	padding:=span/20
	if padding<250*timeline.Millisecond { padding=250*timeline.Millisecond }
	if start>padding { start-=padding } else { start=0 }
	if end<=timeline.Time(math.MaxInt64)-padding { end+=padding }
	if next,err:=engine.FitRange(start,end,width,0);err==nil {
		state.Viewport.Set(next)
	}
}

// setSelection updates editor-only selection state and notifies the host.
