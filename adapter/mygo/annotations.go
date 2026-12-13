package mygo

import (
	"fmt"
	"math"
	"sort"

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

func nextTimelineAnnotationID(doc timeline.Document) string {
	used := make(map[string]struct{}, len(doc.Annotations))
	for _, annotation := range doc.Annotations { used[annotation.ID] = struct{}{} }
	for i := 1; ; i++ {
		id := fmt.Sprintf("cue-%d", i)
		if _, exists := used[id]; !exists { return id }
	}
}


// adjacentAnnotationID returns the neighboring cue in chronological order.
// The first/last cue is selected when the current selection is empty; navigation
// clamps at the ends instead of unexpectedly wrapping around.
func adjacentAnnotationID(doc timeline.Document, current string, delta int) string {
	if len(doc.Annotations) == 0 || delta == 0 { return "" }
	annotations := append([]timeline.Annotation(nil), doc.Annotations...)
	sort.Slice(annotations, func(i, j int) bool {
		if annotations[i].Start != annotations[j].Start { return annotations[i].Start < annotations[j].Start }
		if annotations[i].End != annotations[j].End { return annotations[i].End < annotations[j].End }
		return annotations[i].ID < annotations[j].ID
	})
	index := -1
	for i := range annotations { if annotations[i].ID == current { index = i; break } }
	if index < 0 {
		if delta > 0 { return annotations[0].ID }
		return annotations[len(annotations)-1].ID
	}
	index += delta
	if index < 0 { index = 0 }
	if index >= len(annotations) { index = len(annotations)-1 }
	return annotations[index].ID
}


// adjacentAnnotationPair chooses the selected cue and its chronological
// successor; when the selected cue is last, it chooses its predecessor.
func adjacentAnnotationPair(doc timeline.Document, selected string) (leftID, rightID string, ok bool) {
	annotations := append([]timeline.Annotation(nil), doc.Annotations...)
	sort.Slice(annotations, func(i, j int) bool {
		if annotations[i].Start != annotations[j].Start { return annotations[i].Start < annotations[j].Start }
		if annotations[i].End != annotations[j].End { return annotations[i].End < annotations[j].End }
		return annotations[i].ID < annotations[j].ID
	})
	for i := range annotations {
		if annotations[i].ID != selected { continue }
		if i+1 < len(annotations) { return annotations[i].ID, annotations[i+1].ID, true }
		if i > 0 { return annotations[i-1].ID, annotations[i].ID, true }
	}
	return "", "", false
}
