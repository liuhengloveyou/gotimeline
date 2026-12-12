// Package engine contains framework-independent timeline geometry and queries.
package engine

import (
	"errors"
	"math"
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


// PanPixels shifts the visible timeline horizontally. A positive delta moves
// the content left (toward later timeline time), matching common editor behavior.
func (v Viewport) PanPixels(deltaX float64) (Viewport, error) {
	if err := v.Validate(); err != nil { return Viewport{}, err }
	if math.IsNaN(deltaX) || math.IsInf(deltaX, 0) { return Viewport{}, errors.New("pan delta must be finite") }
	deltaNS, err := pixelsToTime(deltaX, v.PixelsPerSecond)
	if err != nil { return Viewport{}, err }
	origin, err := addTime(v.Origin, deltaNS)
	if err != nil { return Viewport{}, err }
	v.Origin = origin
	return v, nil
}

// ZoomAt changes the horizontal scale while preserving the timeline time under
// anchorX. pixelsPerSecond is the new absolute scale, not a multiplier.
func (v Viewport) ZoomAt(anchorX, pixelsPerSecond float64) (Viewport, error) {
	if err := v.Validate(); err != nil { return Viewport{}, err }
	if math.IsNaN(anchorX) || math.IsInf(anchorX, 0) { return Viewport{}, errors.New("zoom anchor must be finite") }
	if math.IsNaN(pixelsPerSecond) || math.IsInf(pixelsPerSecond, 0) || pixelsPerSecond <= 0 {
		return Viewport{}, errors.New("pixels per second must be finite and positive")
	}
	anchorTime, err := v.TimeAt(anchorX)
	if err != nil { return Viewport{}, err }
	deltaNS, err := pixelsToTime(anchorX-v.OriginX, pixelsPerSecond)
	if err != nil { return Viewport{}, err }
	origin, err := subtractTime(anchorTime, deltaNS)
	if err != nil { return Viewport{}, err }
	v.Origin = origin
	v.PixelsPerSecond = pixelsPerSecond
	return v, nil
}

// VisibleRange returns the timeline interval intersecting the horizontal
// viewport span [leftX, rightX]. Coordinates use the same space as XAt.
func (v Viewport) VisibleRange(leftX, rightX float64) (timeline.Time, timeline.Time, error) {
	if rightX < leftX { return 0, 0, errors.New("visible range right edge precedes left edge") }
	start, err := v.TimeAt(leftX)
	if err != nil { return 0, 0, err }
	end, err := v.TimeAt(rightX)
	if err != nil { return 0, 0, err }
	return start, end, nil
}

// FitRange returns a viewport that fits [start, end] into width pixels.
func FitRange(start, end timeline.Time, width, originX float64) (Viewport, error) {
	if end <= start { return Viewport{}, errors.New("fit range end must follow start") }
	if math.IsNaN(width) || math.IsInf(width, 0) || width <= 0 { return Viewport{}, errors.New("fit width must be finite and positive") }
	if math.IsNaN(originX) || math.IsInf(originX, 0) { return Viewport{}, errors.New("origin X must be finite") }
	delta := new(big.Int).Sub(big.NewInt(int64(end)), big.NewInt(int64(start)))
	seconds, _ := new(big.Float).SetInt(delta).Quo(new(big.Float).SetInt(delta), new(big.Float).SetInt64(int64(timeline.Second))).Float64()
	pps := width / seconds
	v := Viewport{Origin:start, OriginX:originX, PixelsPerSecond:pps}
	if err := v.Validate(); err != nil { return Viewport{}, err }
	return v, nil
}

func pixelsToTime(pixels, pixelsPerSecond float64) (int64, error) {
	ns := pixels / pixelsPerSecond * float64(timeline.Second)
	if math.IsNaN(ns) || math.IsInf(ns, 0) { return 0, errors.New("time delta is not finite") }
	rounded := math.Round(ns)
	if rounded >= 9223372036854775808.0 || rounded < -9223372036854775808.0 {
		return 0, errors.New("time delta overflows int64")
	}
	return int64(rounded), nil
}

func addTime(t timeline.Time, delta int64) (timeline.Time, error) {
	if (delta > 0 && int64(t) > math.MaxInt64-delta) || (delta < 0 && int64(t) < math.MinInt64-delta) {
		return 0, errors.New("timeline time overflows int64")
	}
	return timeline.Time(int64(t)+delta), nil
}

func subtractTime(t timeline.Time, delta int64) (timeline.Time, error) {
	if delta == math.MinInt64 { return 0, errors.New("timeline time overflows int64") }
	return addTime(t, -delta)
}
