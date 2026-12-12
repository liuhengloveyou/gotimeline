package mygo

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestDuplicateSelectedClipsCreatesAdjacentCopies(t *testing.T) {
	doc:=fadeTestDocument()
	ref:=editing.ClipRef{TrackID:"voice-track",ClipID:"clip"}
	updated,created,err:=duplicateSelectedClips(doc,[]editing.ClipRef{ref})
	if err!=nil { t.Fatal(err) }
	if len(created)!=1 { t.Fatalf("created refs = %+v",created) }
	if created[0].ClipID!="clip-copy-1" { t.Fatalf("duplicate ID = %q",created[0].ClipID) }
	if got:=updated.Tracks[0].Clips[1].Start; got!=12*timeline.Second+100*timeline.Millisecond {
		t.Fatalf("duplicate start = %v",got)
	}
	if len(doc.Tracks[0].Clips)!=1 { t.Fatal("input document was mutated") }
}

func TestDuplicateSelectedClipsAvoidsExistingGeneratedIDs(t *testing.T) {
	doc:=fadeTestDocument()
	doc.Tracks[0].Clips=append(doc.Tracks[0].Clips,timeline.Clip{
		ID:"clip-copy-1",MediaID:"voice",Start:25*timeline.Second,
		SourceIn:0,SourceOut:timeline.Second,Rate:timeline.NormalRate(),Gain:1,
	})
	ref:=editing.ClipRef{TrackID:"voice-track",ClipID:"clip"}
	_,created,err:=duplicateSelectedClips(doc,[]editing.ClipRef{ref})
	if err!=nil { t.Fatal(err) }
	if created[0].ClipID!="clip-copy-2" { t.Fatalf("duplicate ID = %q",created[0].ClipID) }
}
