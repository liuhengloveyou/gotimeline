package timeline

import (
	"math"
	"testing"
)

func TestRateTimelineDuration(t *testing.T) {
	tests := []struct{ rate Rate; source, want Time }{
		{NormalRate(), 10, 10},
		{Rate{Numerator: 2, Denominator: 1}, 10, 5},
		{Rate{Numerator: 1, Denominator: 2}, 10, 20},
		{Rate{Numerator: 3, Denominator: 2}, 10, 7}, // ceil(6.66...)
	}
	for _, tt := range tests {
		got, err := tt.rate.TimelineDuration(tt.source)
		if err != nil { t.Fatalf("TimelineDuration: %v", err) }
		if got != tt.want { t.Errorf("got %d, want %d", got, tt.want) }
	}
}

func TestRateTimelineDurationOverflow(t *testing.T) {
	_, err := (Rate{Numerator: 1, Denominator: math.MaxUint32}).TimelineDuration(Time(math.MaxInt64))
	if err == nil { t.Fatal("expected overflow error") }
}

func TestDocumentValidate(t *testing.T) {
	d := Document{
		ID: "doc",
		Media: []Media{{ID:"media", Duration: 10*Second, SampleRate: 48000, Channels: 2}},
		Tracks: []Track{{ID:"track", Kind:TrackAudio, Volume:1, Clips:[]Clip{{
			ID:"clip", MediaID:"media", Start:Second, SourceIn:0, SourceOut:2*Second,
			Rate:NormalRate(), Gain:1, FadeIn:100*Millisecond,
		}}}},
	}
	if err := d.Validate(); err != nil { t.Fatalf("valid document rejected: %v", err) }
	d.Tracks[0].Clips[0].MediaID = "missing"
	if err := d.Validate(); err == nil { t.Fatal("expected missing media reference error") }
}

func TestClipEndOverflow(t *testing.T) {
	c := Clip{Start:Time(math.MaxInt64-1), SourceIn:0, SourceOut:10, Rate:NormalRate()}
	if _, err := c.End(); err == nil { t.Fatal("expected overflow error") }
}

func TestDocumentValidateRejectsOverlappingFades(t *testing.T) {
	d := Document{
		ID: "doc",
		Media: []Media{{ID: "media", Duration: 10 * Second}},
		Tracks: []Track{{ID: "track", Kind: TrackAudio, Volume: 1, Clips: []Clip{{
			ID: "clip", MediaID: "media", Start: 0, SourceIn: 0, SourceOut: 2 * Second,
			Rate: NormalRate(), Gain: 1, FadeIn: 1500 * Millisecond, FadeOut: 1 * Second,
		}}}},
	}
	if err := d.Validate(); err == nil {
		t.Fatal("expected overlapping fade ranges to be rejected")
	}
}

func TestClipGainAtEvaluatesLinearAndHoldEnvelope(t *testing.T) {
	clip := Clip{
		SourceIn:0, SourceOut:4*Second, Rate:NormalRate(), Gain:0.5,
		GainEnvelope: []AutomationPoint{
			{Offset:0,Value:0,Curve:AutomationLinear},
			{Offset:2*Second,Value:1,Curve:AutomationHold},
			{Offset:4*Second,Value:0.25,Curve:AutomationLinear},
		},
	}
	tests := []struct{ offset Time; want float64 }{
		{0,0},
		{Second,0.25},
		{2*Second,0.5},
		{3*Second,0.5},
		{4*Second,0.125},
	}
	for _,tc:=range tests {
		got,err:=clip.GainAt(tc.offset)
		if err!=nil { t.Fatal(err) }
		if math.Abs(got-tc.want)>1e-9 { t.Fatalf("GainAt(%v)=%v want %v",tc.offset,got,tc.want) }
	}
	if _,err:=clip.GainAt(-1); err==nil { t.Fatal("negative offset should fail") }
	if _,err:=clip.GainAt(5*Second); err==nil { t.Fatal("offset beyond clip should fail") }
}

func TestClipGainAtWithoutEnvelopeUsesBaseGain(t *testing.T) {
	clip:=Clip{SourceIn:0,SourceOut:Second,Rate:NormalRate(),Gain:0.75}
	got,err:=clip.GainAt(500*Millisecond)
	if err!=nil { t.Fatal(err) }
	if got!=0.75 { t.Fatalf("GainAt()=%v want 0.75",got) }
}

func TestClipGainAtHoldChangesAtNextPoint(t *testing.T) {
	clip:=Clip{
		SourceIn:0,SourceOut:2*Second,Rate:NormalRate(),Gain:1,
		GainEnvelope:[]AutomationPoint{
			{Offset:0,Value:0.25,Curve:AutomationHold},
			{Offset:Second,Value:0.75,Curve:AutomationLinear},
			{Offset:2*Second,Value:1,Curve:AutomationLinear},
		},
	}
	before,err:=clip.GainAt(Second-Nanosecond)
	if err!=nil { t.Fatal(err) }
	at,err:=clip.GainAt(Second)
	if err!=nil { t.Fatal(err) }
	if before!=0.25 || at!=0.75 { t.Fatalf("hold boundary values before=%v at=%v",before,at) }
}

func TestDocumentValidatesMarkerIDsAndPositions(t *testing.T) {
	doc:=Document{ID:"doc"}
	doc.Markers=[]Marker{{ID:"marker-a",Position:Second,Name:"Verse"}}
	if err:=doc.Validate();err!=nil { t.Fatal(err) }
	doc.Markers=append(doc.Markers,Marker{ID:"marker-a",Position:2*Second})
	if err:=doc.Validate();err==nil { t.Fatal("duplicate marker ID should fail") }
	doc.Markers=[]Marker{{ID:"negative",Position:-1}}
	if err:=doc.Validate();err==nil { t.Fatal("negative marker position should fail") }
}

func TestDocumentRejectsInvalidTrackHeight(t *testing.T) {
	doc:=Document{ID:"doc",Media:[]Media{{ID:"media",Duration:Second}},Tracks:[]Track{{ID:"track",Kind:TrackAudio,Volume:1}}}
	for _,height:=range []float64{-1,MinTrackHeight-0.1,MaxTrackHeight+0.1,math.NaN(),math.Inf(1)} {
		doc.Tracks[0].Height=height
		if err:=doc.Validate();err==nil { t.Fatalf("height %v should be rejected",height) }
	}
	doc.Tracks[0].Height=0
	if err:=doc.Validate();err!=nil { t.Fatalf("zero height should use default: %v",err) }
}
