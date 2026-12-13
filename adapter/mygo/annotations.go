package mygo

import (
	"fmt"
	"math"

	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

type annotationDragMode uint8
const (
	annotationMove annotationDragMode = iota + 1
	annotationResizeStart
	annotationResizeEnd
)

type annotationDragState struct {
	ID string
	Mode annotationDragMode
	Anchor timeline.Time
	OriginalStart timeline.Time
	OriginalEnd timeline.Time
	PreviewStart timeline.Time
	PreviewEnd timeline.Time
}

func hitTimelineAnnotation(doc timeline.Document, viewportX float64, y, trackScroll float32, viewport engine.Viewport) (*annotationDragState, bool) {
	const edgeTolerance = 7.0
	const verticalInset = float32(4)
	for ti, track := range doc.Tracks {
		if track.Hidden { continue }
		top := trackTopFor(doc, ti, trackScroll, rulerHeight, nil)
		if y < top+verticalInset || y > top+26 { continue }
		for _, annotation := range doc.Annotations {
			if annotation.TrackID != track.ID { continue }
			x0, err0 := viewport.XAt(annotation.Start)
			x1, err1 := viewport.XAt(annotation.End)
			if err0 != nil || err1 != nil || viewportX < x0-edgeTolerance || viewportX > x1+edgeTolerance { continue }
			mode := annotationMove
			if math.Abs(viewportX-x0) <= edgeTolerance { mode = annotationResizeStart
			} else if math.Abs(viewportX-x1) <= edgeTolerance { mode = annotationResizeEnd }
			return &annotationDragState{ID:annotation.ID,Mode:mode,OriginalStart:annotation.Start,OriginalEnd:annotation.End,PreviewStart:annotation.Start,PreviewEnd:annotation.End}, true
		}
	}
	return nil, false
}

func updateAnnotationDragPreview(drag *annotationDragState, viewport engine.Viewport, pointerX float32) {
	if drag == nil { return }
	at, err := viewport.TimeAt(float64(pointerX))
	if err != nil { return }
	if at < 0 { at = 0 }
	switch drag.Mode {
	case annotationMove:
		duration := drag.OriginalEnd-drag.OriginalStart
		start := at
		if start > drag.OriginalStart { // pointer position is the new left edge
			// no-op; the pointer anchor is captured by the drag start in Anchor.
		}
		delta := at-drag.Anchor
		if delta < -drag.OriginalStart { delta = -drag.OriginalStart }
		drag.PreviewStart = drag.OriginalStart+delta
		drag.PreviewEnd = drag.PreviewStart+duration
	case annotationResizeStart:
		if at >= drag.PreviewEnd { at = drag.PreviewEnd-1 }
		drag.PreviewStart = at
	case annotationResizeEnd:
		if at <= drag.PreviewStart { at = drag.PreviewStart+1 }
		drag.PreviewEnd = at
	}
}

func annotationDragAnchor(doc timeline.Document, id string) (timeline.Time, error) {
	for _, a := range doc.Annotations {
		if a.ID == id { return a.Start, nil }
	}
	return 0, fmt.Errorf("annotation %q not found", id)
}
