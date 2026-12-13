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
	n := new(big.Int).Mul(big.NewInt(int64(duration)), new(big.Int).SetUint64(uint64(r.Numerator)))
	d := new(big.Int).SetUint64(uint64(r.Denominator))
	q, rem := new(big.Int), new(big.Int)
	q.QuoRem(n, d, rem)
	if rem.Sign() != 0 { q.Add(q, big.NewInt(1)) }
	if !q.IsInt64() || q.Sign() < 0 { return 0, errors.New("source duration overflows int64") }
	return Time(q.Int64()), nil
}
