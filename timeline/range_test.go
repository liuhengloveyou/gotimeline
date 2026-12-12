package timeline

import "testing"

func TestTimeRange(t *testing.T) {
	r := TimeRange{Start: 2*Second, End: 5*Second}
	if err := r.Validate(); err != nil { t.Fatal(err) }
	if got, err := r.Duration(); err != nil || got != 3*Second { t.Fatalf("Duration()=%v, %v", got, err) }
	if !r.Contains(2*Second) || !r.Contains(4*Second) || r.Contains(5*Second) { t.Fatal("half-open containment is incorrect") }
	if _, ok := r.Intersect(TimeRange{Start:5*Second,End:6*Second}); ok { t.Fatal("touching ranges must not intersect") }
	got, ok := r.Intersect(TimeRange{Start:4*Second,End:7*Second})
	if !ok || got != (TimeRange{Start:4*Second,End:5*Second}) { t.Fatalf("unexpected intersection: %#v, %v",got,ok) }
}

func TestTimeRangeRejectsInvalidValues(t *testing.T) {
	for _, r := range []TimeRange{{Start:-1,End:1},{Start:1,End:1},{Start:2,End:1}} {
		if r.Validate() == nil { t.Fatalf("range %#v should be invalid",r) }
	}
	if (TimeRange{}).Valid() { t.Fatal("zero value must represent no active range") }
}
