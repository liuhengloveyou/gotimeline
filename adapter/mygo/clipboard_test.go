package mygo

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestPasteTimelineClipboardGeneratesUniqueIDs(t *testing.T) {
	doc:=fadeTestDocument()
	ref:=editing.ClipRef{TrackID:"voice-track",ClipID:"clip"}
	clipboard,err:=editing.CopyClips(doc,[]editing.ClipRef{ref})
	if err!=nil { t.Fatal(err) }
	doc.Tracks[0].Clips=append(doc.Tracks[0].Clips,timeline.Clip{
		ID:"clip-paste-1",MediaID:"voice",Start:15*timeline.Second,
		SourceIn:0,SourceOut:timeline.Second,Rate:timeline.NormalRate(),Gain:1,
	})
	updated,created,err:=pasteTimelineClipboard(doc,clipboard,20*timeline.Second)
	if err!=nil { t.Fatal(err) }
	if len(created)!=1 || created[0].ClipID!="clip-paste-2" { t.Fatalf("created = %+v",created) }
	if got:=updated.Tracks[0].Clips[2].Start;got!=20*timeline.Second { t.Fatalf("pasted start = %v",got) }
}
