package editing

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestMarkerCommandsAddMoveAndDelete(t *testing.T) {
	doc:=sampleDocument()
	added,err:=AddMarker(doc,timeline.Marker{ID:"cue-1",Position:3*timeline.Second,Name:"Line 1",Color:"#ffcc00"})
	if err!=nil { t.Fatal(err) }
	if len(added.Markers)!=1 || doc.Markers!=nil { t.Fatalf("unexpected add result: %+v",added.Markers) }
	moved,err:=MoveMarker(added,"cue-1",5*timeline.Second)
	if err!=nil { t.Fatal(err) }
	if moved.Markers[0].Position!=5*timeline.Second { t.Fatalf("marker position = %v",moved.Markers[0].Position) }
	deleted,err:=DeleteMarkers(moved,[]string{"cue-1"})
	if err!=nil { t.Fatal(err) }
	if len(deleted.Markers)!=0 { t.Fatalf("markers remain after delete: %+v",deleted.Markers) }
	if len(doc.Markers)!=0 { t.Fatal("editing mutated original document") }
}

func TestMarkerCommandsRejectInvalidAndStaleReferences(t *testing.T) {
	doc:=sampleDocument()
	if _,err:=AddMarker(doc,timeline.Marker{ID:"",Position:0});err==nil { t.Fatal("missing marker ID should fail") }
	if _,err:=AddMarker(doc,timeline.Marker{ID:"bad",Position:-1});err==nil { t.Fatal("negative marker position should fail") }
	added,err:=AddMarker(doc,timeline.Marker{ID:"m",Position:timeline.Second})
	if err!=nil { t.Fatal(err) }
	if _,err:=AddMarker(added,timeline.Marker{ID:"m",Position:2*timeline.Second});err==nil { t.Fatal("duplicate marker ID should fail") }
	if _,err:=MoveMarker(added,"missing",timeline.Second);err==nil { t.Fatal("stale marker ID should fail") }
	if _,err:=DeleteMarkers(added,[]string{"m","missing"});err==nil { t.Fatal("atomic marker delete should reject stale ID") }
	if len(added.Markers)!=1 { t.Fatal("failed delete mutated input") }
}
