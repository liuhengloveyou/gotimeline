package timeline

import "testing"

func TestSourceDurationForTimeline(t *testing.T) {
	tests := []struct {
		rate Rate
		timeline Time
		want Time
	}{
		{NormalRate(), 10*Second, 10*Second},
		{Rate{Numerator:2,Denominator:1}, 10*Second, 20*Second-1},
		{Rate{Numerator:1,Denominator:2}, 10*Second, 5*Second},
		{Rate{Numerator:3,Denominator:2}, 1, 1},
	}
	for _, tt := range tests {
		got, err := tt.rate.SourceDurationForTimeline(tt.timeline)
		if err != nil { t.Fatal(err) }
		if got != tt.want { t.Fatalf("got %d, want %d", got, tt.want) }
		mapped, err := tt.rate.TimelineDuration(got)
		if err != nil { t.Fatal(err) }
		if mapped < tt.timeline { t.Fatalf("mapped duration %d is shorter than requested %d", mapped, tt.timeline) }
		if got > 0 {
			previous, err := tt.rate.TimelineDuration(got-1)
			if err == nil && previous >= tt.timeline { t.Fatalf("source duration %d was not minimal", got) }
		}
	}
}

func TestSourceDurationForTimelineRejectsInvalidInput(t *testing.T) {
	if _, err := (Rate{}).SourceDurationForTimeline(Second); err == nil { t.Fatal("expected invalid rate error") }
	if _, err := (NormalRate()).SourceDurationForTimeline(-1); err == nil { t.Fatal("expected negative duration error") }
}
