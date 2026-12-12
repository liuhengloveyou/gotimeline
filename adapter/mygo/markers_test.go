package mygo

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/engine"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestNextTimelineMarkerID(t *testing.T) {
	doc:=timeline.Document{Markers:[]timeline.Marker{{ID:"marker-1"},{ID:"marker-3"}}}
	if got:=nextTimelineMarkerID(doc);got!="marker-2" { t.Fatalf("marker ID = %q",got) }
	doc.Markers=append(doc.Markers,timeline.Marker{ID:"marker-2"})
	if got:=nextTimelineMarkerID(doc);got!="marker-4" { t.Fatalf("marker ID = %q",got) }
}

func TestHitTimelineMarkerChoosesNearestVisibleMarker(t *testing.T) {
	doc:=timeline.Document{Markers:[]timeline.Marker{
		{ID:"one",Position:timeline.Second},
		{ID:"two",Position:2*timeline.Second},
	}}
	vp:=engine.Viewport{PixelsPerSecond:100}
	hit,ok:=hitTimelineMarker(doc,vp,198)
	if !ok || hit.ID!="two" { t.Fatalf("marker hit = %+v, %v",hit,ok) }
	if _,ok:=hitTimelineMarker(doc,vp,400);ok { t.Fatal("distant marker should not be hit") }
}
