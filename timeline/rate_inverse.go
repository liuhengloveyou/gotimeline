package timeline

import (
	"errors"
	"math/big"
)

// SourceDurationForTimeline returns the smallest source duration whose
// timeline duration at rate r is at least the requested timeline duration.
// This inverse is useful for numeric editors: source media is quantized to
// nanoseconds, and TimelineDuration rounds up to avoid shortening source.
func (r Rate) SourceDurationForTimeline(duration Time) (Time, error) {
	if err := r.Validate(); err != nil { return 0, err }
	if duration < 0 { return 0, errors.New("timeline duration cannot be negative") }
	if duration == 0 { return 0, nil }
	// TimelineDuration(source) = ceil(source * denominator / numerator).
	// Invert that ceiling exactly: floor((duration-1)*numerator/denominator)+1.
	n := new(big.Int).Mul(big.NewInt(int64(duration)-1), new(big.Int).SetUint64(uint64(r.Numerator)))
	d := new(big.Int).SetUint64(uint64(r.Denominator))
	q := new(big.Int).Quo(n, d)
	q.Add(q, big.NewInt(1))
	if !q.IsInt64() || q.Sign() < 0 { return 0, errors.New("source duration overflows int64") }
	return Time(q.Int64()), nil
}
