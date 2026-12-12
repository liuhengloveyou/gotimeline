package editing

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestTrimClipsStartAppliesCommonDeltaAtomically(t *testing.T) {
	doc:=sampleDocument()
	refs:=[]ClipRef{{TrackID:"track",ClipID:"a"},{TrackID:"track",ClipID:"b"}}
	updated,err:=TrimClipsStart(doc,refs,timeline.Second)
	if err!=nil { t.Fatal(err) }
	a,b:=updated.Tracks[0].Clips[0],updated.Tracks[0].Clips[1]
	if a.Start!=timeline.Second || a.SourceIn!=timeline.Second || b.Start!=7*timeline.Second || b.SourceIn!=6*timeline.Second {
		t.Fatalf("unexpected batch left trim: a=%+v b=%+v",a,b)
	}
	if doc.Tracks[0].Clips[0].Start!=0 || doc.Tracks[0].Clips[0].SourceIn!=0 { t.Fatal("input document was mutated") }
}

func TestTrimClipsEndAppliesCommonDelta(t *testing.T) {
	doc:=sampleDocument()
	refs:=[]ClipRef{{TrackID:"track",ClipID:"a"},{TrackID:"track",ClipID:"b"}}
	updated,err:=TrimClipsEnd(doc,refs,-timeline.Second)
	if err!=nil { t.Fatal(err) }
	if updated.Tracks[0].Clips[0].SourceOut!=4*timeline.Second || updated.Tracks[0].Clips[1].SourceOut!=9*timeline.Second {
		t.Fatalf("unexpected batch right trim: %+v",updated.Tracks[0].Clips)
	}
}

func TestBatchTrimSupportsExtensionAndRejectsInvalidAtomicEdits(t *testing.T) {
	doc:=sampleDocument()
	ref:=ClipRef{TrackID:"track",ClipID:"b"}
	extended,err:=TrimClipsStart(doc,[]ClipRef{ref},-timeline.Second)
	if err!=nil { t.Fatal(err) }
	if extended.Tracks[0].Clips[1].Start!=5*timeline.Second || extended.Tracks[0].Clips[1].SourceIn!=4*timeline.Second { t.Fatalf("unexpected left extension: %+v",extended.Tracks[0].Clips[1]) }
	extended,err=TrimClipsEnd(doc,[]ClipRef{ref},timeline.Second)
	if err!=nil { t.Fatal(err) }
	if extended.Tracks[0].Clips[1].SourceOut!=11*timeline.Second { t.Fatalf("unexpected right extension: %+v",extended.Tracks[0].Clips[1]) }
	doc.Tracks[0].Locked=true
	if _,err:=TrimClipsStart(doc,[]ClipRef{ref},timeline.Second);err==nil { t.Fatal("locked track should reject batch trim") }
	doc=sampleDocument()
	if _,err:=TrimClipsStart(doc,[]ClipRef{{TrackID:"track",ClipID:"a"},ref},-timeline.Second);err==nil { t.Fatal("invalid source extension should fail atomically") }
	if doc.Tracks[0].Clips[0].Start!=0 { t.Fatal("failed batch trim mutated input") }
}
