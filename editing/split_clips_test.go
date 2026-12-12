package editing

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestSplitClipsAcrossTracksIsAtomicAndSorted(t *testing.T) {
	doc:=sampleDocument()
	doc.Tracks=append(doc.Tracks,timeline.Track{ID:"track-2",Kind:timeline.TrackAudio,Volume:1,Clips:[]timeline.Clip{
		{ID:"c",MediaID:"media",Start:0,SourceIn:10*timeline.Second,SourceOut:15*timeline.Second,Rate:timeline.NormalRate(),Gain:1},
	}})
	refs:=[]ClipRef{{TrackID:"track",ClipID:"a"},{TrackID:"track-2",ClipID:"c"}}
	ids:=map[ClipRef]string{refs[0]:"a-right",refs[1]:"c-right"}
	updated,err:=SplitClips(doc,refs,2*timeline.Second,ids)
	if err!=nil { t.Fatal(err) }
	if len(updated.Tracks[0].Clips)!=3 || updated.Tracks[0].Clips[1].ID!="a-right" { t.Fatalf("first track not sorted after split: %+v",updated.Tracks[0].Clips) }
	if len(updated.Tracks[1].Clips)!=2 || updated.Tracks[1].Clips[1].ID!="c-right" { t.Fatalf("second track not sorted after split: %+v",updated.Tracks[1].Clips) }
	if len(doc.Tracks[0].Clips)!=2 || len(doc.Tracks[1].Clips)!=1 { t.Fatal("input document was mutated") }
}

func TestSplitClipsRejectsPartialGroupFailure(t *testing.T) {
	doc:=sampleDocument()
	refs:=[]ClipRef{{TrackID:"track",ClipID:"a"},{TrackID:"track",ClipID:"b"}}
	ids:=map[ClipRef]string{refs[0]:"a-right",refs[1]:"b-right"}
	if _,err:=SplitClips(doc,refs,2*timeline.Second,ids);err==nil { t.Fatal("playhead outside second selected clip should reject entire split") }
	if len(doc.Tracks[0].Clips)!=2 { t.Fatal("failed group split mutated input") }
	if _,err:=SplitClips(doc,refs,2*timeline.Second,map[ClipRef]string{refs[0]:"a-right"});err==nil { t.Fatal("missing right-side ID should fail") }
}
