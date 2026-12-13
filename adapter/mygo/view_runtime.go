package mygo

import (
	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/interaction"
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
	automationPointSelection *automationPointRef
	volumeDrag *trackVolumeDragState
	dragging bool
	marqueeActive, marqueeMoved bool
	marqueeStartX, marqueeStartY, marqueeCurrentX, marqueeCurrentY float32
	surfaceWidth, surfaceHeight float32
	clipboard *editing.Clipboard
	markerDrag *markerDragState
	selectedMarkerID string
	trackReorder *trackReorderDragState
	trackResize *trackResizeDragState
	loopRegionDrag *loopRegionDragState
	waveforms *ui.Async[[]ClipWaveform]
}
