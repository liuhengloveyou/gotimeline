package mygo

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/engine"
)

func (v *viewRuntime) onPointerMove(ev ui.PointerEvent) {
if v.loopRegionDrag != nil {
				at, err := v.state.Viewport.Peek().TimeAt(float64(ev.X-headerWidth))
				if err == nil {
					if at < 0 { at = 0 }
					updateLoopRegionDrag(v.loopRegionDrag,at)
				}
				v.el.Repaint()
				return
			}
			if v.marqueeActive {
				v.marqueeCurrentX, v.marqueeCurrentY = ev.X-headerWidth, ev.Y
				if math.Abs(float64(v.marqueeCurrentX-v.marqueeStartX)) >= 3 || math.Abs(float64(v.marqueeCurrentY-v.marqueeStartY)) >= 3 {
					v.marqueeMoved = true
				}
				v.el.Repaint()
				return
			}
			if v.trackResize!=nil {
				doc:=v.state.Document.Peek()
				rowY:=trackTopFor(doc,v.trackResize.Index,v.state.TrackScroll.Peek(),rulerHeight,nil)
				v.trackResize.Preview=clampTrackHeight(ev.Y-rowY)
				v.el.Repaint()
				return
			}
			if v.trackReorder!=nil {
				target:=trackIndexAtY(v.state.Document.Peek(),ev.Y,v.state.TrackScroll.Peek(),rulerHeight,nil)
				if target<0 { target=0 }
				if target>=len(v.state.Document.Peek().Tracks) { target=len(v.state.Document.Peek().Tracks)-1 }
				v.trackReorder.TargetIndex=target
				v.el.Repaint()
				return
			}
			if v.annotationDrag != nil {
				updateAnnotationDragPreview(v.annotationDrag, v.state.Viewport.Peek(), ev.X-headerWidth)
				v.el.Repaint()
				return
			}
			if v.markerDrag!=nil {
				if at,err:=v.state.Viewport.Peek().TimeAt(float64(ev.X-headerWidth));err==nil {
					if at<0 { at=0 }
					v.markerDrag.Preview=at
				}
				v.el.Repaint()
				return
			}
			if v.volumeDrag != nil {
				if v.volumeDrag.IsPan { v.volumeDrag.Preview = trackPanFromX(float64(ev.X), 8, 52) } else { v.volumeDrag.Preview = trackVolumeFromX(float64(ev.X), 8, 52) }
				v.el.Repaint()
				return
			}
			if v.automationHandleDrag != nil {
				updateAutomationHandlePreview(v.automationHandleDrag,v.state.Viewport.Peek(),ev.X-headerWidth,ev.Y,v.state.Document.Peek())
				v.el.Repaint()
				return
			}
			if v.automationDrag != nil {
				updateAutomationPointPreview(v.automationDrag,v.state.Viewport.Peek(),ev.X-headerWidth,ev.Y,v.state.Document.Peek())
				v.el.Repaint()
				return
			}
			if v.gainDrag != nil {
				updateClipGainPreview(v.gainDrag, ev.Y)
				v.el.Repaint()
				return
			}
			if v.fadeDrag != nil {
				updateFadePreview(v.fadeDrag, v.state.Document.Peek(), v.state.Viewport.Peek(), float64(ev.X-headerWidth))
				v.el.Repaint()
				return
			}
			if !v.dragging || v.gesture == nil { return }
			viewport := v.state.Viewport.Peek()
			candidates := snapCandidates(v.state.Document.Peek(), v.state.Playhead.Peek(), v.gesture)
			if v.options.GridInterval > 0 {
				if pointerTime, err := viewport.TimeAt(float64(ev.X-headerWidth)); err == nil {
					if gridAt, ok := gridSnapAnchor(v.gesture, pointerTime); ok {
						candidates = append(candidates, engine.GridSnapCandidates(gridAt, v.options.GridInterval)...)
					}
				}
			}
			snapPixels := v.options.SnapPixels
			if snapPixels == 0 { snapPixels = 8 }
			tolerance := engine.PixelsToTolerance(snapPixels, viewport.PixelsPerSecond)
			if snapPixels < 0 { tolerance = 0 }
			if err := v.gesture.Update(viewport, float64(ev.X-headerWidth), candidates, tolerance); err != nil { return }
			v.el.Repaint()

}
