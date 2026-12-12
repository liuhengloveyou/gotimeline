package engine

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestSnapNearestAndDeterministicTie(t *testing.T) {
	points := []SnapPoint{
		{Time: 110, Kind: SnapClipStart, ID: "b"},
		{Time: 90, Kind: SnapPlayhead, ID: "playhead"},
		{Time: 110, Kind: SnapClipStart, ID: "a"},
	}
	got, ok := Snap(100, 10, points)
	if !ok { t.Fatal("expected snap") }
	if got.Time != 90 || got.Target.Kind != SnapPlayhead || got.Delta != -10 {
		t.Fatalf("unexpected snap result: %+v", got)
	}
}

func TestSnapOutsideTolerance(t *testing.T) {
	if _, ok := Snap(0, 5, []SnapPoint{{Time:6}}); ok { t.Fatal("unexpected snap") }
	if _, ok := Snap(0, 0, []SnapPoint{{Time:0}}); ok { t.Fatal("zero tolerance should disable snapping") }
}

func TestSnapExtremeTimes(t *testing.T) {
	got, ok := Snap(timeline.Time(-1<<63), 10, []SnapPoint{{Time:timeline.Time(1<<63-1)}})
	if ok { t.Fatalf("unexpected snap across overflowing distance: %+v", got) }
}
