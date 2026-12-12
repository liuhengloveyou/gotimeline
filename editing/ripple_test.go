package editing

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestRippleDeleteClipsClosesOnlyAffectedTrackGaps(t *testing.T) {
	doc:=sampleDocument()
	doc.Tracks=append(doc.Tracks,timeline.Track{
		ID:"track-2",Kind:timeline.TrackAudio,Volume:1,
		Clips:[]timeline.Clip{{ID:"other",MediaID:"media",Start:12*timeline.Second,SourceIn:0,SourceOut:2*timeline.Second,Rate:timeline.NormalRate(),Gain:1}},
	})
	updated,err:=RippleDeleteClips(doc,[]ClipRef{{TrackID:"track",ClipID:"a"}})
	if err!=nil { t.Fatal(err) }
	if len(updated.Tracks[0].Clips)!=1 || updated.Tracks[0].Clips[0].ID!="b" { t.Fatalf("remaining clips = %+v",updated.Tracks[0].Clips) }
	if got:=updated.Tracks[0].Clips[0].Start;got!=2*timeline.Second { t.Fatalf("rippled clip start = %v, want 2s",got) }
	if got:=updated.Tracks[1].Clips[0].Start;got!=12*timeline.Second { t.Fatalf("unaffected track moved to %v",got) }
	if len(doc.Tracks[0].Clips)!=2 { t.Fatal("input document was mutated") }
}

func TestRippleDeleteClipsMergesOverlappingSelectedIntervals(t *testing.T) {
	doc:=sampleDocument()
	doc.Tracks[0].AllowOverlap=true
	doc.Tracks[0].Clips=append(doc.Tracks[0].Clips,timeline.Clip{
		ID:"c",MediaID:"media",Start:3*timeline.Second,SourceIn:0,SourceOut:2*timeline.Second,Rate:timeline.NormalRate(),Gain:1,
	})
	doc.Tracks[0].Clips=append(doc.Tracks[0].Clips,timeline.Clip{
		ID:"d",MediaID:"media",Start:10*timeline.Second,SourceIn:0,SourceOut:2*timeline.Second,Rate:timeline.NormalRate(),Gain:1,
	})
	updated,err:=RippleDeleteClips(doc,[]ClipRef{{TrackID:"track",ClipID:"a"},{TrackID:"track",ClipID:"c"}})
	if err!=nil { t.Fatal(err) }
	var d timeline.Clip
	for _,clip:=range updated.Tracks[0].Clips { if clip.ID=="d" { d=clip } }
	if d.Start!=6*timeline.Second { t.Fatalf("overlapping selected intervals should remove their union only; d starts at %v",d.Start) }
}

func TestRippleDeleteRejectsLockedTracksAndUnselectedOverlap(t *testing.T) {
	doc:=sampleDocument()
	doc.Tracks[0].Locked=true
	if _,err:=RippleDeleteClips(doc,[]ClipRef{{TrackID:"track",ClipID:"a"}});err==nil { t.Fatal("locked track should reject ripple delete") }
	doc=sampleDocument()
	doc.Tracks[0].AllowOverlap=true
	doc.Tracks[0].Clips=append(doc.Tracks[0].Clips,timeline.Clip{
		ID:"overlap",MediaID:"media",Start:timeline.Second,SourceIn:0,SourceOut:timeline.Second,Rate:timeline.NormalRate(),Gain:1,
	})
	if _,err:=RippleDeleteClips(doc,[]ClipRef{{TrackID:"track",ClipID:"a"}});err==nil { t.Fatal("ripple delete should reject unselected clips intersecting removed interval") }
}
