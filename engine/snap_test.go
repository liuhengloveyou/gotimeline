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

func TestGridSnapCandidatesUseExactIntegerGridLines(t *testing.T) {
	got := GridSnapCandidates(15, 10)
	if len(got) != 2 || got[0].Time != 10 || got[1].Time != 20 || got[0].Kind != SnapGrid || got[1].Kind != SnapGrid {
		t.Fatalf("grid candidates = %+v", got)
	}
	got = GridSnapCandidates(20, 10)
	if len(got) != 1 || got[0].Time != 20 {
		t.Fatalf("exact grid candidates = %+v", got)
	}
	got = GridSnapCandidates(-1, 10)
	if len(got) != 2 || got[0].Time != -10 || got[1].Time != 0 {
		t.Fatalf("negative grid candidates = %+v", got)
	}
	if got := GridSnapCandidates(10, 0); len(got) != 0 {
		t.Fatalf("disabled grid candidates = %+v", got)
	}
}
