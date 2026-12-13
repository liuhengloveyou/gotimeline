package editing

import (
	"math"
	"reflect"
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestDeleteClipsAcrossTracksIsAtomic(t *testing.T) {
	doc := sampleDocument()
	doc.Tracks = append(doc.Tracks, timeline.Track{
		ID: "track-2", Kind: timeline.TrackAudio, Volume: 1,
		Clips: []timeline.Clip{{ID:"c", MediaID:"media", Start:12*timeline.Second, SourceIn:10*timeline.Second, SourceOut:12*timeline.Second, Rate:timeline.NormalRate(), Gain:1}},
	})
	refs := []ClipRef{{TrackID:"track", ClipID:"a"},{TrackID:"track-2", ClipID:"c"}}
	updated, err := DeleteClips(doc, refs)
	if err != nil { t.Fatal(err) }
	if len(updated.Tracks[0].Clips) != 1 || updated.Tracks[0].Clips[0].ID != "b" { t.Fatalf("first track clips = %+v", updated.Tracks[0].Clips) }
	if len(updated.Tracks[1].Clips) != 0 { t.Fatalf("second track clips = %+v", updated.Tracks[1].Clips) }
	if len(doc.Tracks[0].Clips) != 2 || len(doc.Tracks[1].Clips) != 1 { t.Fatal("input document was mutated") }

	doc.Tracks[1].Locked = true
	if _, err := DeleteClips(doc, refs); err == nil { t.Fatal("expected locked track to abort delete") }
	if len(doc.Tracks[0].Clips) != 2 { t.Fatal("failed delete mutated input") }
}

func TestDeleteClipsRejectsStaleReference(t *testing.T) {
	doc := sampleDocument()
	if _, err := DeleteClips(doc, []ClipRef{{TrackID:"track", ClipID:"missing"}}); err == nil {
		t.Fatal("expected stale reference error")
	}
}

func TestSplitClipPreservesContiguousSourceAndTimelineRanges(t *testing.T) {
	doc := sampleDocument()
	updated, err := SplitClip(doc, "track", "a", 2*timeline.Second, "a-right")
	if err != nil { t.Fatal(err) }
	var left, right timeline.Clip
	for _,clip:=range updated.Tracks[0].Clips { if clip.ID=="a" { left=clip }; if clip.ID=="a-right" { right=clip } }
	if left.SourceOut != 2*timeline.Second || right.SourceIn != 2*timeline.Second {
		t.Fatalf("source ranges are not contiguous: left=%+v right=%+v", left, right)
	}
	leftEnd, err := left.End()
	if err != nil { t.Fatal(err) }
	if leftEnd != right.Start { t.Fatalf("timeline ranges are not contiguous: left end=%d right start=%d", leftEnd, right.Start) }
	if left.FadeOut != 0 || right.FadeIn != 0 { t.Fatal("split should not carry fades across the new cut") }
	if len(doc.Tracks[0].Clips) != 2 { t.Fatal("input document was mutated") }
}

func TestSplitClipRejectsInvalidPositionAndDuplicateID(t *testing.T) {
	doc := sampleDocument()
	for _, tc := range []struct{at timeline.Time; id string}{
		{0, "x"}, {5*timeline.Second, "x"}, {2*timeline.Second, "a"},
	} {
		if _, err := SplitClip(doc, "track", "a", tc.at, tc.id); err == nil {
			t.Fatalf("expected split error for at=%d id=%q", tc.at, tc.id)
		}
	}
}

func TestDeleteClipsNoopReturnsEquivalentDocument(t *testing.T) {
	doc := sampleDocument()
	got, err := DeleteClips(doc, nil)
	if err != nil { t.Fatal(err) }
	if !reflect.DeepEqual(got, doc) { t.Fatal("empty delete changed document") }
}

func TestSetTrackLockedCanLockAndUnlock(t *testing.T) {
	doc := sampleDocument()
	locked, err := SetTrackLocked(doc, "track", true)
	if err != nil {
		t.Fatal(err)
	}
	if !locked.Tracks[0].Locked || doc.Tracks[0].Locked {
		t.Fatal("track lock state was not updated immutably")
	}
	unlocked, err := SetTrackLocked(locked, "track", false)
	if err != nil {
		t.Fatal(err)
	}
	if unlocked.Tracks[0].Locked {
		t.Fatal("track should be unlocked")
	}
	if _, err := SetTrackLocked(doc, "missing", true); err == nil {
		t.Fatal("expected missing track error")
	}
}

func TestSetTrackMutedChangesOnlyTargetTrack(t *testing.T) {
	doc := sampleDocument()
	doc.Tracks = append(doc.Tracks, timeline.Track{ID: "track-2", Kind: timeline.TrackAudio, Volume: 1})
	doc.Tracks[0].Locked = true

	updated, err := SetTrackMuted(doc, "track", true)
	if err != nil {
		t.Fatal(err)
	}
	if !updated.Tracks[0].Muted || updated.Tracks[1].Muted {
		t.Fatalf("unexpected mute states: %+v", updated.Tracks)
	}
	if doc.Tracks[0].Muted {
		t.Fatal("input document was mutated")
	}
	if _, err := SetTrackMuted(doc, "missing", true); err == nil {
		t.Fatal("expected unknown track error")
	}
}

func TestSetClipFadesUpdatesClipAtomically(t *testing.T) {
	doc := sampleDocument()
	updated, err := SetClipFades(doc, "track", "a", timeline.Second, 2*timeline.Second)
	if err != nil {
		t.Fatal(err)
	}
	if got := updated.Tracks[0].Clips[0]; got.FadeIn != timeline.Second || got.FadeOut != 2*timeline.Second {
		t.Fatalf("unexpected fades: %+v", got)
	}
	if doc.Tracks[0].Clips[0].FadeIn != 0 || doc.Tracks[0].Clips[0].FadeOut != 0 {
		t.Fatal("input document was mutated")
	}
}
func TestSetClipFadesRejectsInvalidRangesAndLockedTracks(t *testing.T) {
	doc := sampleDocument()
	for _, tc := range []struct{ in, out timeline.Time }{
		{-1, 0}, {0, -1}, {4*timeline.Second, 2*timeline.Second},
	} {
		if _, err := SetClipFades(doc, "track", "a", tc.in, tc.out); err == nil {
			t.Fatalf("expected invalid fades to fail: %+v", tc)
		}
	}
	doc.Tracks[0].Locked = true
	if _, err := SetClipFades(doc, "track", "a", timeline.Second, 0); err == nil {
		t.Fatal("expected locked track to reject fade edit")
	}
	if _, err := SetClipFades(doc, "track", "missing", 0, 0); err == nil {
		t.Fatal("expected missing clip to fail")
	}
}

func TestSetClipGainChangesOnlyTargetClip(t *testing.T) {
	doc := sampleDocument()
	updated, err := SetClipGain(doc, "track", "a", 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Tracks[0].Clips[0].Gain != 0.5 || updated.Tracks[0].Clips[1].Gain != 1 {
		t.Fatalf("unexpected clip gains: %+v", updated.Tracks[0].Clips)
	}
	if doc.Tracks[0].Clips[0].Gain != 1 {
		t.Fatal("input document was mutated")
	}
}
func TestSetClipGainRejectsInvalidValueAndLockedTrack(t *testing.T) {
	doc := sampleDocument()
	for _, gain := range []float64{-1, math.NaN(), math.Inf(1)} {
		if _, err := SetClipGain(doc, "track", "a", gain); err == nil {
			t.Fatalf("expected invalid gain %v to fail", gain)
		}
	}
	doc.Tracks[0].Locked = true
	if _, err := SetClipGain(doc, "track", "a", 0.5); err == nil {
		t.Fatal("expected locked track to reject gain edit")
	}
}

func TestSetTrackVolumeChangesOnlyTargetTrack(t *testing.T) {
	doc := sampleDocument()
	doc.Tracks = append(doc.Tracks, timeline.Track{ID: "track-2", Kind: timeline.TrackAudio, Volume: 1})
	updated, err := SetTrackVolume(doc, "track-2", 0.25)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Tracks[0].Volume != 1 || updated.Tracks[1].Volume != 0.25 {
		t.Fatalf("unexpected track volumes: %+v", updated.Tracks)
	}
	if doc.Tracks[1].Volume != 1 {
		t.Fatal("input document was mutated")
	}
}
func TestSetTrackVolumeRejectsInvalidValues(t *testing.T) {
	doc := sampleDocument()
	for _, volume := range []float64{-1, math.NaN(), math.Inf(1)} {
		if _, err := SetTrackVolume(doc, "track", volume); err == nil {
			t.Fatalf("expected invalid volume %v to fail", volume)
		}
	}
	if _, err := SetTrackVolume(doc, "missing", 1); err == nil {
		t.Fatal("expected missing track to fail")
	}
}

func TestTrackSoloPanAndVisibilityCommands(t *testing.T) {
	doc := sampleDocument()
	solo, err := SetTrackSolo(doc, "track", true)
	if err != nil { t.Fatal(err) }
	if !solo.Tracks[0].Solo || doc.Tracks[0].Solo { t.Fatal("solo command did not update an immutable copy") }
	panned, err := SetTrackPan(solo, "track", -0.75)
	if err != nil { t.Fatal(err) }
	if panned.Tracks[0].Pan != -0.75 { t.Fatalf("pan = %v", panned.Tracks[0].Pan) }
	hidden, err := SetTrackHidden(panned, "track", true)
	if err != nil { t.Fatal(err) }
	if !hidden.Tracks[0].Hidden || doc.Tracks[0].Hidden { t.Fatal("visibility command did not update an immutable copy") }
	for _, pan := range []float64{-1.01, 1.01, math.NaN(), math.Inf(1)} {
		if _, err := SetTrackPan(doc, "track", pan); err == nil { t.Fatalf("expected invalid pan %v to fail", pan) }
	}
	if _, err := SetTrackSolo(doc, "missing", true); err == nil { t.Fatal("expected missing track error") }
}

func TestClipGainEnvelopeInsertMoveDelete(t *testing.T) {
	doc := sampleDocument()
	updated, err := InsertClipGainPoint(doc, "track", "a", timeline.AutomationPoint{Offset:2*timeline.Second, Value:0.5, Curve:timeline.AutomationLinear})
	if err != nil { t.Fatal(err) }
	updated, err = InsertClipGainPoint(updated, "track", "a", timeline.AutomationPoint{Offset:timeline.Second, Value:1, Curve:timeline.AutomationHold})
	if err != nil { t.Fatal(err) }
	points := updated.Tracks[0].Clips[0].GainEnvelope
	if len(points)!=2 || points[0].Offset!=timeline.Second || points[1].Offset!=2*timeline.Second {
		t.Fatalf("gain envelope was not sorted: %+v",points)
	}
	updated, err = MoveClipGainPoint(updated,"track","a",0,1500*timeline.Millisecond,0.75)
	if err != nil { t.Fatal(err) }
	if got:=updated.Tracks[0].Clips[0].GainEnvelope[0]; got.Offset!=1500*timeline.Millisecond || got.Value!=0.75 {
		t.Fatalf("point was not moved: %+v",got)
	}
	updated, err = DeleteClipGainPoint(updated,"track","a",1)
	if err != nil { t.Fatal(err) }
	if len(updated.Tracks[0].Clips[0].GainEnvelope)!=1 { t.Fatalf("remaining points = %+v",updated.Tracks[0].Clips[0].GainEnvelope) }
	if len(doc.Tracks[0].Clips[0].GainEnvelope)!=0 { t.Fatal("input document was mutated") }
}

func TestClipGainEnvelopeRejectsInvalidPoints(t *testing.T) {
	doc := sampleDocument()
	for _, points := range [][]timeline.AutomationPoint{
		{{Offset:-1,Value:1}},
		{{Offset:timeline.Second,Value:math.NaN()}},
		{{Offset:timeline.Second,Value:-1}},
		{{Offset:timeline.Second,Value:1},{Offset:timeline.Second,Value:2}},
		{{Offset:100*timeline.Second,Value:1}},
		{{Offset:timeline.Second,Value:1,Curve:99}},
	} {
		if _,err:=SetClipGainEnvelope(doc,"track","a",points); err==nil {
			t.Fatalf("expected invalid envelope to fail: %+v",points)
		}
	}
	withPoint,err:=InsertClipGainPoint(doc,"track","a",timeline.AutomationPoint{Offset:timeline.Second,Value:1})
	if err!=nil {
		t.Fatalf("valid point insertion failed: %v",err)
	}
	if _,err:=InsertClipGainPoint(withPoint,"track","a",timeline.AutomationPoint{Offset:timeline.Second,Value:1}); err==nil {
		t.Fatal("duplicate point offset should fail")
	}
	if _,err:=MoveClipGainPoint(doc,"track","a",9,timeline.Second,1); err==nil {
		t.Fatal("out-of-range point index should fail")
	}
	if _,err:=DeleteClipGainPoint(doc,"track","a",9); err==nil {
		t.Fatal("out-of-range delete should fail")
	}
	doc.Tracks[0].Locked=true
	if _,err:=InsertClipGainPoint(doc,"track","a",timeline.AutomationPoint{Offset:timeline.Second,Value:1}); err==nil {
		t.Fatal("locked track should reject envelope edit")
	}
}

func TestDocumentCloneDeepCopiesGainEnvelope(t *testing.T) {
	doc:=sampleDocument()
	doc.Tracks[0].Clips[0].GainEnvelope=[]timeline.AutomationPoint{{Offset:timeline.Second,Value:0.5}}
	updated,err:=SetTrackMuted(doc,"track",true)
	if err!=nil { t.Fatal(err) }
	updated.Tracks[0].Clips[0].GainEnvelope[0].Value=0.25
	if doc.Tracks[0].Clips[0].GainEnvelope[0].Value!=0.5 {
		t.Fatal("editing a copied envelope mutated the original document")
	}
}

func TestSplitClipPreservesGainEnvelopeAcrossBoundary(t *testing.T) {
	doc:=sampleDocument()
	doc.Tracks[0].Clips[0].GainEnvelope=[]timeline.AutomationPoint{
		{Offset:timeline.Second,Value:0.2,Curve:timeline.AutomationLinear},
		{Offset:3*timeline.Second,Value:0.8,Curve:timeline.AutomationHold},
	}
	updated,err:=SplitClip(doc,"track","a",2*timeline.Second,"a-right")
	if err!=nil { t.Fatal(err) }
	var left,right timeline.Clip
	for _,clip:=range updated.Tracks[0].Clips { if clip.ID=="a" { left=clip }; if clip.ID=="a-right" { right=clip } }
	if len(left.GainEnvelope)!=2 || left.GainEnvelope[1].Offset!=2*timeline.Second { t.Fatalf("left envelope = %+v",left.GainEnvelope) }
	if len(right.GainEnvelope)!=2 || right.GainEnvelope[0].Offset!=0 || right.GainEnvelope[1].Offset!=timeline.Second { t.Fatalf("right envelope = %+v",right.GainEnvelope) }
	if left.GainEnvelope[1].Value<0.499999 || left.GainEnvelope[1].Value>0.500001 || right.GainEnvelope[0].Value<0.499999 || right.GainEnvelope[0].Value>0.500001 {
		t.Fatalf("split boundary gain is discontinuous: left=%+v right=%+v",left.GainEnvelope,right.GainEnvelope)
	}
}

func TestSetTrackHeightValidatesAndCopies(t *testing.T) {
	doc:=sampleDocument()
	updated,err:=SetTrackHeight(doc,"track",120)
	if err!=nil { t.Fatal(err) }
	if updated.Tracks[0].Height!=120 || doc.Tracks[0].Height!=0 { t.Fatalf("height update = %v, original = %v",updated.Tracks[0].Height,doc.Tracks[0].Height) }
	for _,height:=range []float64{0,71.9,240.1,math.NaN(),math.Inf(1)} {
		if _,err:=SetTrackHeight(doc,"track",height);err==nil { t.Fatalf("height %v should be rejected",height) }
	}
	if _,err:=SetTrackHeight(doc,"missing",100);err==nil { t.Fatal("missing track should be rejected") }
}

func TestDeleteClipsCleansUpSingletonGroupAndLinkRelations(t *testing.T) {
	doc := sampleDocument()
	doc.Tracks[0].Clips[0].GroupID = "pair"
	doc.Tracks[0].Clips[1].GroupID = "pair"
	doc.Tracks[0].Clips[0].LinkID = "linked-pair"
	doc.Tracks[0].Clips[1].LinkID = "linked-pair"

	updated, err := DeleteClips(doc, []ClipRef{{TrackID: "track", ClipID: "a"}})
	if err != nil { t.Fatal(err) }
	if len(updated.Tracks[0].Clips) != 1 { t.Fatalf("remaining clips = %+v", updated.Tracks[0].Clips) }
	remaining := updated.Tracks[0].Clips[0]
	if remaining.GroupID != "" || remaining.LinkID != "" {
		t.Fatalf("singleton relation metadata was not cleaned: %+v", remaining)
	}
	if doc.Tracks[0].Clips[1].GroupID != "pair" || doc.Tracks[0].Clips[1].LinkID != "linked-pair" {
		t.Fatal("delete mutated the original document")
	}
}

func TestSetClipGainPointCurve(t *testing.T) {
	doc := sampleDocument()
	doc.Tracks[0].Clips[0].GainEnvelope = []timeline.AutomationPoint{
		{Offset: timeline.Second, Value: 1, Curve: timeline.AutomationLinear},
		{Offset: 3 * timeline.Second, Value: 0.5, Curve: timeline.AutomationLinear},
	}
	updated, err := SetClipGainPointCurve(doc, "track", "a", 0, timeline.AutomationHold)
	if err != nil { t.Fatal(err) }
	if updated.Tracks[0].Clips[0].GainEnvelope[0].Curve != timeline.AutomationHold { t.Fatal("curve mode was not updated") }
	if doc.Tracks[0].Clips[0].GainEnvelope[0].Curve != timeline.AutomationLinear { t.Fatal("input document was mutated") }
	if _, err := SetClipGainPointCurve(doc, "track", "a", 5, timeline.AutomationHold); err == nil { t.Fatal("expected invalid point index to fail") }
	if _, err := SetClipGainPointCurve(doc, "track", "a", 0, timeline.AutomationCurve(99)); err == nil { t.Fatal("expected invalid curve mode to fail") }
}
