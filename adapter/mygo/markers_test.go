package mygo

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestNextTimelineMarkerID(t *testing.T) {
	doc:=timeline.Document{Markers:[]timeline.Marker{{ID:"marker-1"},{ID:"marker-3"}}}
	if got:=nextTimelineMarkerID(doc);got!="marker-2" { t.Fatalf("marker ID = %q",got) }
	doc.Markers=append(doc.Markers,timeline.Marker{ID:"marker-2"})
	if got:=nextTimelineMarkerID(doc);got!="marker-4" { t.Fatalf("marker ID = %q",got) }
}
