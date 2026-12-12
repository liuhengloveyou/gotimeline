package mygo

import (
	"fmt"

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
