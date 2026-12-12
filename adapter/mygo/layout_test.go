package mygo

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestVariableTrackLayoutCoordinates(t *testing.T) {
	doc:=timeline.Document{Tracks:[]timeline.Track{
		{ID:"a",Height:72},
		{ID:"b",Height:120},
		{ID:"c"},
	}}
	if got:=trackTopFor(doc,2,10,28,nil);got!=210 { t.Fatalf("third row top = %v, want 210",got) }
	if got:=trackIndexAtY(doc,100,10,28,nil);got!=1 { t.Fatalf("track at y=100 = %d, want 1",got) }
	if got:=trackIndexAtY(doc,225,10,28,nil);got!=2 { t.Fatalf("track at y=225 = %d, want 2",got) }
	resize:=&trackResizeDragState{TrackID:"b",Index:1,Preview:160}
	if got:=trackTopFor(doc,2,10,28,resize);got!=250 { t.Fatalf("preview third row top = %v, want 250",got) }
	if got:=trackIndexNearBottom(doc,198,10,28,5);got!=1 { t.Fatalf("resize boundary index = %d, want 1",got) }
}
