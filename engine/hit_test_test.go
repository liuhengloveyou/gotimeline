package engine

import (
	"fmt"
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestHitTestClipRegions(t *testing.T) {
	doc := timeline.Document{
		Tracks: []timeline.Track{{ID:"voice", Kind:timeline.TrackAudio, Clips:[]timeline.Clip{
			{ID:"clip", Start:2*timeline.Second, SourceIn:0, SourceOut:4*timeline.Second, Rate:timeline.NormalRate()},
		}}},
	}
	vp := Viewport{PixelsPerSecond:100}
	layout := HitLayout{RulerHeight:24, TrackHeight:60, ClipTop:12, ClipHeight:32, EdgeTolerance:5}
	tests := []struct{x,y float64; kind HitKind}{
		{200, 45, HitClipStart},
		{300, 45, HitClip},
		{600, 45, HitClipEnd},
		{700, 45, HitTrack},
		{50, 10, HitRuler},
	}
	for _, tt := range tests {
		got, err := HitTest(doc, vp, tt.x, tt.y, layout)
		if err != nil { t.Fatal(err) }
		if got.Kind != tt.kind { t.Errorf("HitTest(%v,%v) = %v, want %v", tt.x, tt.y, got.Kind, tt.kind) }
	}
}

func TestHitTestSkipsHiddenTrackClips(t *testing.T) {
	doc := timeline.Document{Tracks: []timeline.Track{{ID:"hidden", Kind:timeline.TrackAudio, Hidden:true, Clips:[]timeline.Clip{{ID:"clip",Start:timeline.Second,SourceIn:0,SourceOut:4*timeline.Second,Rate:timeline.NormalRate()}}}}}
	doc.Tracks[0].Hidden = true
	hit, err := HitTest(doc, Viewport{PixelsPerSecond:100}, 150, 40, HitLayout{RulerHeight:24,TrackHeight:60,ClipTop:10,ClipHeight:30,EdgeTolerance:4})
	if err != nil { t.Fatal(err) }
	if hit.Kind == HitClip || hit.Kind == HitClipStart || hit.Kind == HitClipEnd {
		t.Fatalf("hidden track clip should not be hittable: %+v",hit)
	}
}

func TestHitTestIndexedMatchesReversePaintOrderForOverlappingClips(t *testing.T) {
	doc:=timeline.Document{Tracks:[]timeline.Track{{ID:"track",Kind:timeline.TrackAudio,Clips:[]timeline.Clip{
		{ID:"later-paint",Start:timeline.Second,SourceIn:0,SourceOut:4*timeline.Second,Rate:timeline.NormalRate()},
		{ID:"earlier-paint",Start:2*timeline.Second,SourceIn:0,SourceOut:4*timeline.Second,Rate:timeline.NormalRate()},
	}}}}
	vp:=Viewport{PixelsPerSecond:100}
	layout:=HitLayout{RulerHeight:24,TrackHeight:60,ClipTop:10,ClipHeight:30,EdgeTolerance:4}
	index:=BuildHitIndex(doc)
	got,err:=HitTestIndexed(doc,index,vp,350,45,layout)
	if err!=nil { t.Fatal(err) }
	if got.ClipID!="earlier-paint" { t.Fatalf("topmost overlapping clip = %+v",got) }
}

func TestHitIndexFindsClipsAcrossLargeTrack(t *testing.T) {
	clips:=make([]timeline.Clip,10000)
	for i:=range clips {
		start:=timeline.Time(i)*2*timeline.Second
		clips[i]=timeline.Clip{ID:fmt.Sprintf("clip-%05d",i),Start:start,SourceIn:0,SourceOut:timeline.Second,Rate:timeline.NormalRate()}
	}
	doc:=timeline.Document{Tracks:[]timeline.Track{{ID:"track",Kind:timeline.TrackAudio,Clips:clips}}}
	index:=BuildHitIndex(doc)
	got,err:=HitTestIndexed(doc,index,Viewport{PixelsPerSecond:1},19998.5,45,HitLayout{RulerHeight:24,TrackHeight:60,ClipTop:10,ClipHeight:30,EdgeTolerance:3})
	if err!=nil { t.Fatal(err) }
	if got.ClipID!="clip-09999" { t.Fatalf("hit = %+v",got) }
}

func BenchmarkHitTestIndexed10K(b *testing.B) {
	clips:=make([]timeline.Clip,10000)
	for i:=range clips {
		start:=timeline.Time(i)*2*timeline.Second
		clips[i]=timeline.Clip{ID:fmt.Sprintf("clip-%05d",i),Start:start,SourceIn:0,SourceOut:timeline.Second,Rate:timeline.NormalRate()}
	}
	doc:=timeline.Document{Tracks:[]timeline.Track{{ID:"track",Kind:timeline.TrackAudio,Clips:clips}}}
	vp:=Viewport{PixelsPerSecond:1}
	layout:=HitLayout{RulerHeight:24,TrackHeight:60,ClipTop:10,ClipHeight:30,EdgeTolerance:3}
	index:=BuildHitIndex(doc)
	b.ResetTimer()
	for i:=0;i<b.N;i++ { _,_ = HitTestIndexed(doc,index,vp,19999*1000,45,layout) }
}

func BenchmarkBuildHitIndex10K(b *testing.B) {
	clips:=make([]timeline.Clip,10000)
	for i:=range clips {
		start:=timeline.Time(i)*2*timeline.Second
		clips[i]=timeline.Clip{ID:fmt.Sprintf("clip-%05d",i),Start:start,SourceIn:0,SourceOut:timeline.Second,Rate:timeline.NormalRate()}
	}
	doc:=timeline.Document{Tracks:[]timeline.Track{{ID:"track",Kind:timeline.TrackAudio,Clips:clips}}}
	b.ResetTimer()
	for i:=0;i<b.N;i++ { _=BuildHitIndex(doc) }
}

func TestHitIndexVisibleClipsReturnsIntersectingClipsInPaintOrder(t *testing.T) {
	doc:=timeline.Document{Tracks:[]timeline.Track{{ID:"track",Kind:timeline.TrackAudio,Clips:[]timeline.Clip{
		{ID:"first",Start:timeline.Second,SourceIn:0,SourceOut:2*timeline.Second,Rate:timeline.NormalRate()},
		{ID:"offscreen",Start:10*timeline.Second,SourceIn:0,SourceOut:timeline.Second,Rate:timeline.NormalRate()},
		{ID:"overlap-top",Start:2*timeline.Second,SourceIn:0,SourceOut:2*timeline.Second,Rate:timeline.NormalRate()},
	}}}}
	index:=BuildHitIndex(doc)
	got:=index.VisibleClips("track",2*timeline.Second,3*timeline.Second)
	if len(got)!=2 || got[0].ID!="first" || got[1].ID!="overlap-top" {
		t.Fatalf("visible clips = %+v",got)
	}
}

func BenchmarkVisibleClipQuery10K(b *testing.B) {
	clips:=make([]timeline.Clip,10000)
	for i:=range clips {
		start:=timeline.Time(i)*2*timeline.Second
		clips[i]=timeline.Clip{ID:fmt.Sprintf("clip-%05d",i),Start:start,SourceIn:0,SourceOut:timeline.Second,Rate:timeline.NormalRate()}
	}
	doc:=timeline.Document{Tracks:[]timeline.Track{{ID:"track",Kind:timeline.TrackAudio,Clips:clips}}}
	index:=BuildHitIndex(doc)
	b.ResetTimer()
	for i:=0;i<b.N;i++ { _=index.VisibleClips("track",19998*timeline.Second,19999*timeline.Second) }
}

func TestHitTestSupportsVariableTrackHeights(t *testing.T) {
	doc:=timeline.Document{Tracks:[]timeline.Track{
		{ID:"short",Kind:timeline.TrackAudio},
		{ID:"tall",Kind:timeline.TrackAudio,Clips:[]timeline.Clip{{ID:"clip",Start:timeline.Second,SourceIn:0,SourceOut:4*timeline.Second,Rate:timeline.NormalRate()}}},
	}}
	layout:=HitLayout{RulerHeight:28,TrackHeight:72,TrackHeights:[]float64{72,120},ClipTop:29,ClipHeight:34,EdgeTolerance:4}
	got,err:=HitTestIndexed(doc,BuildHitIndex(doc),Viewport{PixelsPerSecond:100},150,28+72+35,layout)
	if err!=nil { t.Fatal(err) }
	if got.Kind!=HitClip || got.TrackID!="tall" || got.ClipID!="clip" { t.Fatalf("variable-height hit = %+v",got) }
	layout.TrackHeights=[]float64{72}
	if _,err:=HitTestIndexed(doc,BuildHitIndex(doc),Viewport{PixelsPerSecond:100},150,135,layout);err==nil { t.Fatal("mismatched track height list should fail") }
}


func benchmarkTimelineDocument(clipCount int) timeline.Document {
	clips := make([]timeline.Clip, clipCount)
	for i := range clips {
		start := timeline.Time(i) * 2 * timeline.Second
		clips[i] = timeline.Clip{ID:fmt.Sprintf("clip-%06d", i), Start:start, SourceIn:0, SourceOut:timeline.Second, Rate:timeline.NormalRate()}
	}
	return timeline.Document{Tracks:[]timeline.Track{{ID:"track",Kind:timeline.TrackAudio,Clips:clips}}}
}

func BenchmarkBuildHitIndex100K(b *testing.B) {
	doc := benchmarkTimelineDocument(100_000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ { _ = BuildHitIndex(doc) }
}

func BenchmarkVisibleClipQuery100K(b *testing.B) {
	index := BuildHitIndex(benchmarkTimelineDocument(100_000))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ { _ = index.VisibleClips("track", 199_998*timeline.Second, 199_999*timeline.Second) }
}
