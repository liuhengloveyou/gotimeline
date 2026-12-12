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
