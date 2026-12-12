package timeline

import "errors"

// TimeRange is a half-open interval on the timeline [Start, End).
// It is editor state (such as a loop region), not part of the media document.
type TimeRange struct {
	Start Time
	End   Time
}

// Validate rejects empty, reversed, or negative ranges.
func (r TimeRange) Validate() error {
	if r.Start < 0 {
		return errors.New("time range start cannot be negative")
	}
	if r.End <= r.Start {
		return errors.New("time range end must be after start")
	}
	return nil
}

// Valid reports whether the range is non-empty and non-negative.
func (r TimeRange) Valid() bool { return r.Validate() == nil }

// Duration returns the range length.
func (r TimeRange) Duration() (Time, error) {
	if err := r.Validate(); err != nil { return 0, err }
	return r.End-r.Start, nil
}

// Contains reports whether t is inside the half-open interval.
func (r TimeRange) Contains(t Time) bool {
	return r.Valid() && t >= r.Start && t < r.End
}

// Intersect returns the overlap between two ranges. ok is false when they do
// not overlap; touching boundaries are not an intersection.
func (r TimeRange) Intersect(other TimeRange) (intersection TimeRange, ok bool) {
	if !r.Valid() || !other.Valid() { return TimeRange{}, false }
	start := r.Start
	if other.Start > start { start = other.Start }
	end := r.End
	if other.End < end { end = other.End }
	if end <= start { return TimeRange{}, false }
	return TimeRange{Start:start, End:end}, true
}
