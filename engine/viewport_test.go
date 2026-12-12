package engine

import (
	"math"
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestViewportRoundTrip(t *testing.T) {
	v := Viewport{Origin: 3600 * timeline.Second, OriginX: 24, PixelsPerSecond: 120}
	for _, tm := range []timeline.Time{3600*timeline.Second, 3601*timeline.Second, 3612*timeline.Second + 1234567} {
		x, err := v.XAt(tm)
		if err != nil { t.Fatal(err) }
		got, err := v.TimeAt(x)
		if err != nil { t.Fatal(err) }
		if got != tm { t.Errorf("round trip: got %d, want %d", got, tm) }
	}
}

func TestViewportRejectsInvalidScale(t *testing.T) {
	v := Viewport{PixelsPerSecond: math.NaN()}
	if _, err := v.XAt(0); err == nil { t.Fatal("expected invalid scale error") }
}


func TestViewportZoomAtKeepsAnchorTime(t *testing.T) {
	v := Viewport{Origin: 12*timeline.Second, OriginX: 20, PixelsPerSecond: 100}
	anchorX := 170.0
	before, err := v.TimeAt(anchorX)
	if err != nil { t.Fatal(err) }
	zoomed, err := v.ZoomAt(anchorX, 250)
	if err != nil { t.Fatal(err) }
	after, err := zoomed.TimeAt(anchorX)
	if err != nil { t.Fatal(err) }
	if after != before { t.Fatalf("anchor moved in time: before=%d after=%d", before, after) }
	if zoomed.PixelsPerSecond != 250 { t.Fatalf("scale = %v", zoomed.PixelsPerSecond) }
}

func TestViewportPanPixels(t *testing.T) {
	v := Viewport{Origin: 5*timeline.Second, PixelsPerSecond: 100}
	panned, err := v.PanPixels(50)
	if err != nil { t.Fatal(err) }
	if panned.Origin != 5*timeline.Second+500*timeline.Millisecond {
		t.Fatalf("origin = %d", panned.Origin)
	}
}

func TestViewportVisibleRangeAndFit(t *testing.T) {
	v, err := FitRange(2*timeline.Second, 12*timeline.Second, 500, 10)
	if err != nil { t.Fatal(err) }
	start, end, err := v.VisibleRange(10, 510)
	if err != nil { t.Fatal(err) }
	if start != 2*timeline.Second || end != 12*timeline.Second {
		t.Fatalf("visible range = [%d,%d]", start, end)
	}
}

func TestViewportZoomRejectsInvalidScale(t *testing.T) {
	v := Viewport{PixelsPerSecond: 100}
	if _, err := v.ZoomAt(10, 0); err == nil { t.Fatal("expected invalid scale error") }
}

func TestViewportPanRejectsOverflow(t *testing.T) {
	v := Viewport{Origin: timeline.Time(math.MaxInt64-1), PixelsPerSecond: 1}
	if _, err := v.PanPixels(10); err == nil { t.Fatal("expected overflow error") }
}
