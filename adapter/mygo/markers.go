package mygo

import (
	"fmt"

	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func nextTimelineMarkerID(doc timeline.Document) string {
	used:=make(map[string]struct{},len(doc.Markers))
	for _,marker:=range doc.Markers { used[marker.ID]=struct{}{} }
	for i:=1;;i++ {
		id:=fmt.Sprintf("marker-%d",i)
		if _,exists:=used[id];!exists { return id }
	}
}

type markerDragState struct {
	ID string
	Original timeline.Time
	Preview timeline.Time
}

func hitTimelineMarker(doc timeline.Document, viewportX float64, viewport engine.Viewport) (*markerDragState,bool) {
	const radius=7.0
	var best *markerDragState
	bestDistance:=radius+1
	for _,marker:=range doc.Markers {
		x,err:=viewport.XAt(marker.Position)
		if err!=nil { continue }
		distance:=x-viewportX
		if distance<0 { distance=-distance }
		if distance<=radius && distance<bestDistance {
			best=&markerDragState{ID:marker.ID,Original:marker.Position,Preview:marker.Position}
			bestDistance=distance
		}
	}
	return best,best!=nil
}
