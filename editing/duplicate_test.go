package editing

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestDuplicateClipsPreservesGroupOffsetsAndAutomation(t *testing.T) {
	doc:=sampleDocument()
	doc.Tracks[0].Clips[0].GainEnvelope=[]timeline.AutomationPoint{{Offset:timeline.Second,Value:0.5}}
	refs:=[]ClipRef{{TrackID:"track",ClipID:"a"},{TrackID:"track",ClipID:"b"}}
	ids:=map[ClipRef]string{refs[0]:"a-copy",refs[1]:"b-copy"}
	updated,created,err:=DuplicateClips(doc,refs,11*timeline.Second,ids)
	if err!=nil { t.Fatal(err) }
	if len(created)!=2 || created[0].ClipID!="a-copy" || created[1].ClipID!="b-copy" { t.Fatalf("created refs = %+v",created) }
	if got:=clipStart(updated.Tracks[0],"a-copy"); got!=11*timeline.Second { t.Fatalf("a-copy start = %v",got) }
	if got:=clipStart(updated.Tracks[0],"b-copy"); got!=17*timeline.Second { t.Fatalf("b-copy start = %v",got) }
	if len(updated.Tracks[0].Clips[2].GainEnvelope)!=1 { t.Fatal("duplicate did not preserve automation envelope") }
	if len(doc.Tracks[0].Clips)!=2 { t.Fatal("input document was mutated") }
}

func TestDuplicateClipsRejectsInvalidIDsLockedTracksAndOverlap(t *testing.T) {
	doc:=sampleDocument()
	ref:=ClipRef{TrackID:"track",ClipID:"a"}
	if _,_,err:=DuplicateClips(doc,[]ClipRef{ref},timeline.Second,nil); err==nil { t.Fatal("missing new ID should fail") }
	if _,_,err:=DuplicateClips(doc,[]ClipRef{ref},timeline.Second,map[ClipRef]string{ref:"a"}); err==nil { t.Fatal("duplicate ID should fail") }
	doc.Tracks[0].Locked=true
	if _,_,err:=DuplicateClips(doc,[]ClipRef{ref},11*timeline.Second,map[ClipRef]string{ref:"a-copy"}); err==nil { t.Fatal("locked track should reject duplicate") }
	doc.Tracks[0].Locked=false
	if _,_,err:=DuplicateClips(doc,[]ClipRef{ref},timeline.Second,map[ClipRef]string{ref:"a-copy"}); err==nil { t.Fatal("overlap should reject duplicate") }
	if _,_,err:=DuplicateClips(doc,[]ClipRef{ref},0,map[ClipRef]string{ref:"a-copy"}); err==nil { t.Fatal("non-positive delta should fail") }
}
