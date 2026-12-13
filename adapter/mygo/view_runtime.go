package mygo

import (
	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/interaction"
)

const (
	rulerHeight = float32(28)
	headerWidth = float32(168)
	trackHeight = float32(72)
	clipTop = 29.0
	clipHeight = 34.0
)

type viewRuntime struct {
	state *State
	options Options
	el ui.Element
	layout engine.HitLayout

	gesture *interaction.Gesture
	fadeDrag *fadeDragState
	gainDrag *clipGainDragState
	automationDrag *automationPointDragState
	automationHandleDrag *automationHandleDragState
	automationPointSelection *automationPointRef
	volumeDrag *trackVolumeDragState
	dragging bool
	marqueeActive, marqueeMoved bool
	marqueeStartX, marqueeStartY, marqueeCurrentX, marqueeCurrentY float32
	surfaceWidth, surfaceHeight float32
	clipboard *editing.Clipboard
	markerDrag *markerDragState
	selectedMarkerID string
	annotationDrag *annotationDragState
	addAnnotationAtPlayhead func()
	selectedAnnotationID string
	trackReorder *trackReorderDragState
	trackResize *trackResizeDragState
	loopRegionDrag *loopRegionDragState
	waveforms *ui.Async[[]ClipWaveform]
}

// View builds a native custom-painted, interactive timeline editor.
func View(state *State, options Options) ui.Element {
	if state == nil || state.Document == nil || state.Viewport == nil || state.TrackScroll == nil || state.Playhead == nil || state.Selection == nil || state.WaveformWidth == nil {
		panic("gotimeline: View requires a non-nil State and signals")
	}
	return (&viewRuntime{state: state, options: options}).build()
}
