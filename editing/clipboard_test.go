package editing

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestCopyPasteClipsPreservesOffsetsAndAutomation(t *testing.T) {
	doc:=sampleDocument()
	doc.Tracks[0].Clips[0].GainEnvelope=[]timeline.AutomationPoint{{Offset:timeline.Second,Value:0.5}}
	refs:=[]ClipRef{{TrackID:"track",ClipID:"a"},{TrackID:"track",ClipID:"b"}}
	clipboard,err:=CopyClips(doc,refs)
	if err!=nil { t.Fatal(err) }
	doc.Tracks=append(doc.Tracks,timeline.Track{ID:"track-2",Kind:timeline.TrackAudio,Volume:1})
	ids:=map[ClipRef]string{refs[0]:"a-paste",refs[1]:"b-paste"}
	targets:=map[string]string{"track":"track-2"}
	updated,created,err:=PasteClips(doc,clipboard,20*timeline.Second,targets,ids)
	if err!=nil { t.Fatal(err) }
	if len(created)!=2 || created[0].TrackID!="track-2" { t.Fatalf("created refs = %+v",created) }
	if got:=clipStart(updated.Tracks[1],"a-paste");got!=20*timeline.Second { t.Fatalf("first paste start = %v",got) }
	if got:=clipStart(updated.Tracks[1],"b-paste");got!=26*timeline.Second { t.Fatalf("second paste start = %v",got) }
	if len(updated.Tracks[1].Clips[0].GainEnvelope)!=1 { t.Fatal("clipboard did not preserve gain envelope") }
	if len(clipboard.Items)!=2 || clipboard.Origin!=0 { t.Fatalf("clipboard = %+v",clipboard) }
}

func TestCutClipsIsAtomicAndReturnsClipboard(t *testing.T) {
	doc:=sampleDocument()
	updated,clipboard,err:=CutClips(doc,[]ClipRef{{TrackID:"track",ClipID:"a"}})
	if err!=nil { t.Fatal(err) }
	if len(updated.Tracks[0].Clips)!=1 || updated.Tracks[0].Clips[0].ID!="b" { t.Fatalf("cut result = %+v",updated.Tracks[0].Clips) }
	if len(clipboard.Items)!=1 || clipboard.Items[0].Clip.ID!="a" { t.Fatalf("clipboard = %+v",clipboard) }
	doc.Tracks[0].Locked=true
	if _,_,err:=CutClips(doc,[]ClipRef{{TrackID:"track",ClipID:"a"}});err==nil { t.Fatal("locked track should reject cut") }
}

func TestPasteClipsRejectsInvalidTargetsIDsAndOverlaps(t *testing.T) {
	doc:=sampleDocument()
	ref:=ClipRef{TrackID:"track",ClipID:"a"}
	clipboard,err:=CopyClips(doc,[]ClipRef{ref})
	if err!=nil { t.Fatal(err) }
	if _,_,err:=PasteClips(doc,clipboard,10*timeline.Second,nil,map[ClipRef]string{ref:"a-paste"});err==nil { t.Fatal("paste should reject missing target track overlap") }
	if _,_,err:=PasteClips(doc,clipboard,11*timeline.Second,nil,nil);err==nil { t.Fatal("paste should require fresh ID") }
	if _,_,err:=PasteClips(doc,clipboard,-1,nil,map[ClipRef]string{ref:"a-paste"});err==nil { t.Fatal("negative paste position should fail") }
}
