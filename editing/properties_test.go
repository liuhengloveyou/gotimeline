package editing

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestSetClipTimingUpdatesAllTimingFieldsAtomically(t *testing.T) {
	doc := sampleDocument()
	updated, err := SetClipTiming(doc, "track", "a", ClipTiming{
		Start: 3*timeline.Second, SourceIn: timeline.Second,
		SourceOut: 4*timeline.Second, Rate: timeline.Rate{Numerator:2,Denominator:1},
	})
	if err != nil { t.Fatal(err) }
	got := updated.Tracks[0].Clips[0]
	if got.Start != 3*timeline.Second || got.SourceIn != timeline.Second || got.SourceOut != 4*timeline.Second || got.Rate != (timeline.Rate{Numerator:2,Denominator:1}) {
		t.Fatalf("timing fields not updated: %+v",got)
	}
	if doc.Tracks[0].Clips[0].Start != 0 { t.Fatal("input document mutated") }
}

func TestSetClipTimingRejectsInvalidOrCollidingChanges(t *testing.T) {
	doc:=sampleDocument()
	for _,tc:=range []ClipTiming{
		{Start:-1,SourceIn:0,SourceOut:timeline.Second,Rate:timeline.NormalRate()},
		{Start:0,SourceIn:timeline.Second,SourceOut:timeline.Second,Rate:timeline.NormalRate()},
		{Start:0,SourceIn:0,SourceOut:timeline.Second,Rate:timeline.Rate{}},
	} {
		if _,err:=SetClipTiming(doc,"track","a",tc);err==nil { t.Fatalf("invalid timing accepted: %+v",tc) }
	}
	// Move clip a into clip b's occupied interval on the non-overlapping track.
	if _,err:=SetClipTiming(doc,"track","a",ClipTiming{Start:5*timeline.Second,SourceIn:0,SourceOut:2*timeline.Second,Rate:timeline.NormalRate()});err==nil {
		t.Fatal("overlapping edit should be rejected")
	}
	doc.Tracks[0].Locked=true
	if _,err:=SetClipTiming(doc,"track","a",ClipTiming{Start:timeline.Second,SourceIn:0,SourceOut:timeline.Second,Rate:timeline.NormalRate()});err==nil {
		t.Fatal("locked track should reject timing edit")
	}
}

func TestSetClipMutedAndRenameTrack(t *testing.T) {
	doc:=sampleDocument()
	muted,err:=SetClipMuted(doc,"track","a",true)
	if err!=nil { t.Fatal(err) }
	if !muted.Tracks[0].Clips[0].Muted || doc.Tracks[0].Clips[0].Muted { t.Fatal("clip mute was not immutable") }
	renamed,err:=RenameTrack(doc,"track","Dialogue")
	if err!=nil { t.Fatal(err) }
	if renamed.Tracks[0].Name!="Dialogue" || doc.Tracks[0].Name=="Dialogue" { t.Fatal("track rename failed or mutated input") }
	if _,err:=RenameTrack(doc,"track","");err==nil { t.Fatal("empty track name should fail") }
}
