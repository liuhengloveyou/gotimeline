// Package engine contains framework-independent timeline geometry and queries.
package engine

import (
	"errors"
	"math"
	"math/big"
	"math/big"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// Viewport maps timeline time to horizontal logical pixels.
// Origin is the timeline time at OriginX. PixelsPerSecond must be finite and > 0.
type Viewport struct {
	Origin   timeline.Time
	OriginX  float64
	PixelsPerSecond float64
}

func (v Viewport) Validate() error {
	if math.IsNaN(v.OriginX) || math.IsInf(v.OriginX, 0) {
		return errors.New("viewport origin X must be finite")
	}
	if math.IsNaN(v.PixelsPerSecond) || math.IsInf(v.PixelsPerSecond, 0) || v.PixelsPerSecond <= 0 {
		return errors.New("pixels per second must be finite and positive")
	}
	return nil
}

// XAt converts an absolute timeline time to a logical X coordinate.
// Subtracting the integer origin before conversion limits precision loss.
func (v Viewport) XAt(t timeline.Time) (float64, error) {
	if err := v.Validate(); err != nil { return 0, err }
	deltaInt := new(big.Int).Sub(big.NewInt(int64(t)), big.NewInt(int64(v.Origin)))
	delta, _ := deltaInt.Float64()
	x := v.OriginX + delta / float64(timeline.Second) * v.PixelsPerSecond
	if math.IsInf(x, 0) || math.IsNaN(x) { return 0, errors.New("coordinate is not finite") }
	return x, nil
}

// TimeAt converts a logical X coordinate to timeline time, rounding to the
// nearest nanosecond. Values outside int64 time range are rejected.
func (v Viewport) TimeAt(x float64) (timeline.Time, error) {
	if err := v.Validate(); err != nil { return 0, err }
	if math.IsNaN(x) || math.IsInf(x, 0) { return 0, errors.New("X coordinate must be finite") }
	deltaNS := (x - v.OriginX) / v.PixelsPerSecond * float64(timeline.Second)
	if math.IsNaN(deltaNS) || math.IsInf(deltaNS, 0) { return 0, errors.New("time delta is not finite") }
	rounded := math.Round(deltaNS)
	// Use a strict bound before converting float64 to int64.
	if rounded >= 9223372036854775808.0 || rounded < -9223372036854775808.0 {
		return 0, errors.New("time delta overflows int64")
	}
	delta := int64(rounded)
	if (delta > 0 && int64(v.Origin) > math.MaxInt64-delta) ||
		(delta < 0 && int64(v.Origin) < math.MinInt64-delta) {
		return 0, errors.New("timeline time overflows int64")
	}
	return timeline.Time(int64(v.Origin) + delta), nil
}
