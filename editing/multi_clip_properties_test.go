package editing

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestSetClipsGainAndMutedAtomically(t *testing.T) {
	doc := sampleDocument()
	doc.Tracks = append(doc.Tracks, timeline.Track{ID:"track-2",Name:"B",Kind:timeline.TrackAudio,Volume:1,Clips:[]timeline.Clip{{ID:"c",MediaID:"media",Start:3*timeline.Second,SourceIn:0,SourceOut:timeline.Second,Rate:timeline.NormalRate(),Gain:1}}})
	refs := []ClipRef{{TrackID:"track",ClipID:"a"},{TrackID:"track-2",ClipID:"c"}}
	updated, err := SetClipsGain(doc, refs, 0.5)
	if err != nil { t.Fatal(err) }
	if updated.Tracks[0].Clips[0].Gain != 0.5 || updated.Tracks[1].Clips[0].Gain != 0.5 { t.Fatalf("gain not applied to all clips: %+v",updated.Tracks) }
	muted, err := SetClipsMuted(updated, refs, true)
	if err != nil { t.Fatal(err) }
	if !muted.Tracks[0].Clips[0].Muted || !muted.Tracks[1].Clips[0].Muted { t.Fatal("mute not applied to all clips") }
	if doc.Tracks[0].Clips[0].Gain != 1 || doc.Tracks[0].Clips[0].Muted { t.Fatal("input document mutated") }
}

func TestMultiClipPropertyCommandsRejectPartialUpdates(t *testing.T) {
	doc := sampleDocument()
	refs := []ClipRef{{TrackID:"track",ClipID:"a"},{TrackID:"missing",ClipID:"b"}}
	if _, err := SetClipsGain(doc, refs, 0.4); err == nil { t.Fatal("stale second ref should fail") }
	if _, err := SetClipsMuted(doc, refs, true); err == nil { t.Fatal("stale second ref should fail") }
	if doc.Tracks[0].Clips[0].Gain != 1 || doc.Tracks[0].Clips[0].Muted { t.Fatal("failed batch mutated input") }
	locked := doc
	locked.Tracks = append([]timeline.Track(nil), doc.Tracks...)
	locked.Tracks[0].Locked = true
	if _, err := SetClipsGain(locked, []ClipRef{{TrackID:"track",ClipID:"a"}}, 0.5); err == nil { t.Fatal("gain edit on locked track should fail") }
	if _, err := SetClipsGain(doc, []ClipRef{{TrackID:"track",ClipID:"a"},{TrackID:"track",ClipID:"a"}}, 0.5); err == nil { t.Fatal("duplicate refs should fail") }
}
