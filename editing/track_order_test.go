package editing

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestMoveTrackReordersWithoutChangingTrackContent(t *testing.T) {
	doc:=sampleDocument()
	doc.Tracks=append(doc.Tracks,timeline.Track{ID:"track-2",Name:"Music",Kind:timeline.TrackAudio,Volume:1})
	updated,err:=MoveTrack(doc,"track-2",0)
	if err!=nil { t.Fatal(err) }
	if updated.Tracks[0].ID!="track-2" || updated.Tracks[1].ID!="track" { t.Fatalf("track order = %+v",updated.Tracks) }
	if updated.Tracks[1].Clips[0].ID!="a" || doc.Tracks[0].ID!="track" { t.Fatal("track reorder changed clip content or input") }
	updated,err=MoveTrack(updated,"track",0)
	if err!=nil { t.Fatal(err) }
	if updated.Tracks[0].ID!="track" { t.Fatalf("reverse track order = %+v",updated.Tracks) }
}

func TestMoveTrackRejectsUnknownTrackAndInvalidIndex(t *testing.T) {
	doc:=sampleDocument()
	if _,err:=MoveTrack(doc,"missing",0);err==nil { t.Fatal("unknown track should fail") }
	if _,err:=MoveTrack(doc,"track",-1);err==nil { t.Fatal("negative destination should fail") }
	if _,err:=MoveTrack(doc,"track",1);err==nil { t.Fatal("out of range destination should fail") }
}
