package engine

import (
	"math"
	"math/big"
	"sort"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// SnapKind identifies the origin of a snap candidate.
type SnapKind uint8

const (
	SnapPlayhead SnapKind = iota + 1
	SnapClipStart
	SnapClipEnd
	SnapMarker
	SnapGrid
)

// SnapPoint is a time that an edit may align to.
type SnapPoint struct {
	Time timeline.Time
	Kind SnapKind
	ID   string
}

// SnapResult describes the chosen snap. Delta is Target-Time minus requested.
type SnapResult struct {
	Time   timeline.Time
	Target SnapPoint
	Delta  timeline.Time
}

// Snap returns the closest candidate within tolerance. Ties are resolved by
// candidate time, then kind, then ID, making results deterministic regardless
// of input order. A non-positive tolerance disables snapping.
func Snap(at, tolerance timeline.Time, candidates []SnapPoint) (SnapResult, bool) {
	if tolerance <= 0 || len(candidates) == 0 { return SnapResult{}, false }
	type ranked struct { point SnapPoint; distance *big.Int }
	var best *ranked
	limit := big.NewInt(int64(tolerance))
	for _, p := range candidates {
		d := new(big.Int).Sub(big.NewInt(int64(p.Time)), big.NewInt(int64(at)))
		d.Abs(d)
		if d.Cmp(limit) > 0 { continue }
		if best == nil || d.Cmp(best.distance) < 0 ||
			(d.Cmp(best.distance) == 0 && lessSnap(p, best.point)) {
			best = &ranked{point:p, distance:d}
		}
	}
	if best == nil { return SnapResult{}, false }
	delta := new(big.Int).Sub(big.NewInt(int64(best.point.Time)), big.NewInt(int64(at)))
	if !delta.IsInt64() { return SnapResult{}, false }
	return SnapResult{Time:best.point.Time, Target:best.point, Delta:timeline.Time(delta.Int64())}, true
}

func lessSnap(a, b SnapPoint) bool {
	if a.Time != b.Time { return a.Time < b.Time }
	if a.Kind != b.Kind { return a.Kind < b.Kind }
	return a.ID < b.ID
}

// GridSnapCandidates returns the adjacent grid lines around at. The exact
// line is returned only once. Integer arithmetic keeps grid positions stable
// at long project times and for sub-frame intervals.
func GridSnapCandidates(at, interval timeline.Time) []SnapPoint {
	if interval <= 0 { return nil }
	n := big.NewInt(int64(at))
	d := big.NewInt(int64(interval))
	q, rem := new(big.Int), new(big.Int)
	q.QuoRem(n, d, rem)
	if rem.Sign() < 0 { q.Sub(q, big.NewInt(1)) }
	lower := new(big.Int).Mul(q, d)
	if lower.Cmp(n) == 0 {
		if !lower.IsInt64() { return nil }
		return []SnapPoint{{Time: timeline.Time(lower.Int64()), Kind: SnapGrid}}
	}
	upper := new(big.Int).Add(lower, d)
	out := make([]SnapPoint, 0, 2)
	if lower.IsInt64() { out = append(out, SnapPoint{Time: timeline.Time(lower.Int64()), Kind: SnapGrid}) }
	if upper.IsInt64() { out = append(out, SnapPoint{Time: timeline.Time(upper.Int64()), Kind: SnapGrid}) }
	return out
}

// SortSnapPoints sorts candidates using the same stable ordering used by Snap.
func SortSnapPoints(points []SnapPoint) {
	sort.Slice(points, func(i,j int) bool { return lessSnap(points[i], points[j]) })
}

// PixelsToTolerance converts a pixel snap radius to a time radius.
func PixelsToTolerance(pixels, pixelsPerSecond float64) timeline.Time {
	if pixels <= 0 || pixelsPerSecond <= 0 || math.IsNaN(pixels) ||
		math.IsNaN(pixelsPerSecond) || math.IsInf(pixels,0) || math.IsInf(pixelsPerSecond,0) {
		return 0
	}
	ns := math.Ceil(pixels / pixelsPerSecond * float64(timeline.Second))
	if ns >= float64(math.MaxInt64) { return timeline.Time(math.MaxInt64) }
	return timeline.Time(ns)
}
