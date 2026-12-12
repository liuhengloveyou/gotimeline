package mygo

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestSplitSelectedAtGeneratesUniqueIDs(t *testing.T) {
	doc:=fadeTestDocument()
	doc.Tracks[0].Clips[0].ID="voice"
	doc.Tracks[0].Clips=append(doc.Tracks[0].Clips,timeline.Clip{
		ID:"voice-right-1",MediaID:"voice",Start:15*timeline.Second,SourceIn:timeline.Second,SourceOut:2*timeline.Second,Rate:timeline.NormalRate(),Gain:1,
	})
	ref:=editing.ClipRef{TrackID:"voice-track",ClipID:"voice"}
	updated,created,err:=splitSelectedAt(doc,[]editing.ClipRef{ref},6*timeline.Second)
	if err!=nil { t.Fatal(err) }
	if len(created)!=1 || created[0].ClipID!="voice-right-2" { t.Fatalf("created refs = %+v",created) }
	if len(updated.Tracks[0].Clips)!=3 { t.Fatalf("split clips = %+v",updated.Tracks[0].Clips) }
}
