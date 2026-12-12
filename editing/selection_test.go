package editing

import (
	"reflect"
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestSelectionSingleAddAndToggle(t *testing.T) {
	doc := sampleDocument()
	a := ClipRef{TrackID:"track", ClipID:"a"}
	b := ClipRef{TrackID:"track", ClipID:"b"}

	s, err := (Selection{}).Select(doc, a)
	if err != nil { t.Fatal(err) }
	s, err = s.Add(doc, b)
	if err != nil { t.Fatal(err) }
	if !reflect.DeepEqual(s.Clips, []ClipRef{a,b}) { t.Fatalf("selection order = %#v", s.Clips) }
	if s.Anchor != a || !s.HasAnchor { t.Fatalf("unexpected anchor: %+v", s) }

	s, err = s.Toggle(doc, a)
	if err != nil { t.Fatal(err) }
	if !reflect.DeepEqual(s.Clips, []ClipRef{b}) { t.Fatalf("after toggle = %#v", s.Clips) }
	if s.Anchor != b { t.Fatalf("anchor = %+v, want b", s.Anchor) }

	s, err = s.Toggle(doc, b)
	if err != nil { t.Fatal(err) }
	if len(s.Clips) != 0 || s.HasAnchor { t.Fatalf("expected empty selection: %+v", s) }
}

func TestSelectionRangeAcrossTracksAndReverseEndpoints(t *testing.T) {
	doc := sampleDocument()
	doc.Tracks = append(doc.Tracks, doc.Tracks[0])
	doc.Tracks[1].ID = "track-2"
	doc.Tracks[1].Clips = append([]timeline.Clip(nil), doc.Tracks[0].Clips...)
	doc.Tracks[1].Clips[0].ID = "c"
	doc.Tracks[1].Clips[1].ID = "d"
	from := ClipRef{TrackID:"track-2", ClipID:"d"}
	to := ClipRef{TrackID:"track", ClipID:"a"}

	s, err := (Selection{}).SelectRange(doc, from, to)
	if err != nil { t.Fatal(err) }
	want := []ClipRef{
		{TrackID:"track", ClipID:"a"},
		{TrackID:"track", ClipID:"b"},
		{TrackID:"track-2", ClipID:"c"},
		{TrackID:"track-2", ClipID:"d"},
	}
	if !reflect.DeepEqual(s.Clips, want) { t.Fatalf("range = %#v, want %#v", s.Clips, want) }
	if s.Anchor != from { t.Fatalf("anchor = %+v, want original endpoint", s.Anchor) }
}

func TestSelectionPruneAfterDocumentEdit(t *testing.T) {
	doc := sampleDocument()
	a := ClipRef{TrackID:"track", ClipID:"a"}
	b := ClipRef{TrackID:"track", ClipID:"b"}
	s := Selection{Clips:[]ClipRef{b,a,b}, Anchor:b, HasAnchor:true}
	doc.Tracks[0].Clips = doc.Tracks[0].Clips[:1]
	got := s.Prune(doc)
	if !reflect.DeepEqual(got.Clips, []ClipRef{a}) { t.Fatalf("pruned = %#v", got.Clips) }
	if got.Anchor != a || !got.HasAnchor { t.Fatalf("unexpected fallback anchor: %+v", got) }
}

func TestSelectionRejectsUnknownClip(t *testing.T) {
	doc := sampleDocument()
	if _, err := (Selection{}).Select(doc, ClipRef{TrackID:"missing", ClipID:"x"}); err == nil {
		t.Fatal("expected unknown clip error")
	}
}

func TestSelectionSkipsHiddenTracks(t *testing.T) {
	doc := sampleDocument()
	doc.Tracks[0].Hidden = true
	all := (Selection{}).SelectAll(doc)
	if len(all.Clips) != 0 { t.Fatalf("SelectAll included hidden clips: %+v",all.Clips) }
	if _, err := (Selection{}).SelectRange(doc, ClipRef{TrackID:"track",ClipID:"a"}, ClipRef{TrackID:"track",ClipID:"b"}); err == nil {
		t.Fatal("range selection should not select hidden track clips")
	}
	if region, err := (Selection{}).SelectInRegion(doc,0,10*timeline.Second,nil); err != nil {
		t.Fatal(err)
	} else if len(region.Clips) != 0 {
		t.Fatalf("region selection included hidden clips: %+v",region.Clips)
	}
}

func TestSelectionBoundsAcrossTracks(t *testing.T) {
	doc:=sampleDocument()
	selection:=Selection{Clips:[]ClipRef{{TrackID:"track",ClipID:"a"},{TrackID:"track",ClipID:"b"}}}
	start,end,ok,err:=selection.Bounds(doc)
	if err!=nil { t.Fatal(err) }
	if !ok || start!=0 || end!=11*timeline.Second { t.Fatalf("bounds = %v,%v,%v",start,end,ok) }
	emptyStart,emptyEnd,emptyOK,err:=(Selection{}).Bounds(doc)
	if err!=nil || emptyOK || emptyStart!=0 || emptyEnd!=0 { t.Fatalf("empty bounds = %v,%v,%v,%v",emptyStart,emptyEnd,emptyOK,err) }
	doc.Tracks[0].Hidden=true
	if _,_,ok,err:=selection.Bounds(doc);err!=nil || ok { t.Fatalf("hidden selection bounds = ok:%v err:%v",ok,err) }
}
