package mygo

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/interaction"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func (v *viewRuntime) onPointerCancel(ev ui.PointerEvent) {
if v.loopRegionDrag != nil {
				if v.loopRegionDrag.HasOriginal { v.state.LoopRegion.Set(v.loopRegionDrag.Original) } else { v.state.LoopRegion.Set(timeline.TimeRange{}) }
				v.loopRegionDrag = nil
			}
			v.trackResize = nil
			v.trackReorder = nil
			v.markerDrag = nil
			v.volumeDrag = nil
			v.gainDrag = nil
			v.automationDrag = nil
			v.fadeDrag = nil
			v.gesture, v.dragging = nil, false
			v.marqueeActive, v.marqueeMoved = false, false
			v.el.Repaint()
}
