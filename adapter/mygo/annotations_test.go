package mygo

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestHitTimelineAnnotationOnAssignedTrack(t *testing.T) {
	doc := timeline.Document{
		Tracks: []timeline.Track{
			{ID:"audio", Kind:timeline.TrackAudio, Height:72},
			{ID:"cues", Kind:timeline.TrackSubtitle, Height:72},
		},
		Annotations: []timeline.Annotation{{ID:"cue-1", TrackID:"cues", Start:timeline.Second, End:3*timeline.Second, Text:"hello"}},
	}
	vp := engine.Viewport{PixelsPerSecond:100}
	hit, ok := hitTimelineAnnotation(doc, 200, 110, 0, vp)
	if !ok || hit.ID != "cue-1" || hit.Mode != annotationMove { t.Fatalf("annotation body hit = %+v, %v", hit, ok) }
	hit, ok = hitTimelineAnnotation(doc, 102, 110, 0, vp)
	if !ok || hit.Mode != annotationResizeStart { t.Fatalf("start edge hit = %+v, %v", hit, ok) }
	if _, ok := hitTimelineAnnotation(doc, 200, 40, 0, vp); ok { t.Fatal("annotation should not hit outside its assigned row") }
}

func TestAnnotationDragPreviewMoveAndResize(t *testing.T) {
	vp := engine.Viewport{PixelsPerSecond:100}
	move := &annotationDragState{ID:"cue", Mode:annotationMove, Anchor:timeline.Second+timeline.Second/2, OriginalStart:timeline.Second, OriginalEnd:3*timeline.Second, PreviewStart:timeline.Second, PreviewEnd:3*timeline.Second}
	updateAnnotationDragPreview(move, vp, 200)
	if move.PreviewStart != timeline.Second+timeline.Second/2 || move.PreviewEnd != 3*timeline.Second+timeline.Second/2 { t.Fatalf("move preview = %+v", move) }

	resize := &annotationDragState{ID:"cue", Mode:annotationResizeEnd, OriginalStart:timeline.Second, OriginalEnd:3*timeline.Second, PreviewStart:timeline.Second, PreviewEnd:3*timeline.Second}
	updateAnnotationDragPreview(resize, vp, 250)
	if resize.PreviewStart != timeline.Second || resize.PreviewEnd != 5*timeline.Second/2 { t.Fatalf("resize preview = %+v", resize) }
}


func TestNextTimelineAnnotationID(t *testing.T) {
	doc := timeline.Document{Annotations: []timeline.Annotation{{ID:"cue-1"}, {ID:"cue-3"}}}
	if got := nextTimelineAnnotationID(doc); got != "cue-2" { t.Fatalf("cue ID = %q", got) }
}
