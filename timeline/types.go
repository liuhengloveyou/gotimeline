// Package timeline defines GoTimeline's framework-independent document model.
package timeline

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
)

// Time is an absolute timeline or media time in nanoseconds.
type Time int64

const (
	Zero Time = 0
	Nanosecond Time = 1
	Millisecond Time = 1_000_000
	Second Time = 1_000_000_000
)

// Rate is a positive rational playback rate. 1/1 is normal speed.
// Rational values avoid accumulating floating-point drift in edit operations.
type Rate struct {
	Numerator   uint32
	Denominator uint32
}

func NormalRate() Rate { return Rate{Numerator: 1, Denominator: 1} }

func (r Rate) Validate() error {
	if r.Numerator == 0 || r.Denominator == 0 {
		return errors.New("playback rate numerator and denominator must be positive")
	}
	return nil
}

// TimelineDuration returns the timeline duration for a source interval.
// The result is rounded up to the next nanosecond so the source interval is
// never shortened by conversion.
func (r Rate) TimelineDuration(sourceDuration Time) (Time, error) {
	if err := r.Validate(); err != nil {
		return 0, err
	}
	if sourceDuration < 0 {
		return 0, errors.New("source duration cannot be negative")
	}
	n := new(big.Int).Mul(big.NewInt(int64(sourceDuration)), new(big.Int).SetUint64(uint64(r.Denominator)))
	d := new(big.Int).SetUint64(uint64(r.Numerator))
	q, rem := new(big.Int), new(big.Int)
	q.QuoRem(n, d, rem)
	if rem.Sign() != 0 {
		q.Add(q, big.NewInt(1))
	}
	if !q.IsInt64() {
		return 0, errors.New("timeline duration overflows int64")
	}
	return Time(q.Int64()), nil
}

type Media struct {
	ID         string
	Duration   Time
	SampleRate uint32
	Channels   uint16
	Revision   uint64
}

const (
	DefaultTrackHeight = 72.0
	MinTrackHeight = 72.0
	MaxTrackHeight = 240.0
)

type Track struct {
	ID      string
	Name    string
	Color   string
	Muted   bool
	Solo    bool
	Hidden  bool
	Volume  float64
	Pan     float64
	Clips   []Clip
	Locked  bool
	Kind    TrackKind
	AllowOverlap bool
	Height float64
}

type TrackKind uint8

const (
	TrackAudio TrackKind = iota + 1
	TrackVideo
	TrackSubtitle
	TrackMarker
)

type AutomationCurve uint8

const (
	AutomationLinear AutomationCurve = iota
	AutomationHold
	AutomationBezier
)

// AutomationPoint is a clip-relative gain value. Curve controls interpolation
// from this point to the next point.
type AutomationHandle struct {
	// TimeOffset is relative to the owning point. Outgoing handles are
	// positive; incoming handles are negative.
	TimeOffset Time
	ValueOffset float64
}

type AutomationPoint struct {
	Offset Time
	Value float64
	Curve AutomationCurve
	InHandle AutomationHandle
	OutHandle AutomationHandle
	HasInHandle bool
	HasOutHandle bool
}

type Clip struct {
	ID          string
	// GroupID keeps clips in an editable group; LinkID keeps their edits linked.
	// Empty values mean the clip is not a member of that relation.
	GroupID     string
	LinkID      string
	MediaID     string
	Start       Time
	SourceIn    Time
	SourceOut   Time
	Rate        Rate
	Gain        float64
	Muted       bool
	FadeIn      Time
	FadeOut     Time
	GainEnvelope []AutomationPoint
}

// GainAt returns the effective linear gain at a clip-relative timeline offset.
// Envelope points multiply the clip's base Gain. Values outside the point range
// use the nearest endpoint; an empty envelope uses the base gain unchanged.
func (c Clip) GainAt(offset Time) (float64, error) {
	duration, err := c.Duration()
	if err != nil { return 0, err }
	if offset < 0 || offset > duration { return 0, errors.New("gain offset is outside clip duration") }
	if len(c.GainEnvelope) == 0 { return c.Gain, nil }
	points := c.GainEnvelope
	if offset <= points[0].Offset { return c.Gain * points[0].Value, nil }
	last := points[len(points)-1]
	if offset >= last.Offset { return c.Gain * last.Value, nil }
	for i := 0; i+1 < len(points); i++ {
		left, right := points[i], points[i+1]
		if offset >= right.Offset { continue }
		value, evalErr := EvaluateAutomationSegment(left, right, offset)
		if evalErr != nil { return 0, evalErr }
		return c.Gain * value, nil
	}
	return c.Gain * last.Value, nil
}

func (c Clip) SourceDuration() Time { return c.SourceOut - c.SourceIn }

func (c Clip) Duration() (Time, error) {
	if c.SourceOut < c.SourceIn {
		return 0, errors.New("source out precedes source in")
	}
	return c.Rate.TimelineDuration(c.SourceDuration())
}

func (c Clip) End() (Time, error) {
	d, err := c.Duration()
	if err != nil { return 0, err }
	if (d > 0 && c.Start > Time(math.MaxInt64)-d) || (d < 0 && c.Start < Time(math.MinInt64)-d) {
		return 0, errors.New("clip end overflows int64")
	}
	return c.Start + d, nil
}

type Marker struct {
	ID string
	Position Time
	Name string
	Color string
}

// Annotation is a labeled half-open timeline range, suitable for dialogue cues,
// subtitles, transcript segments, and review notes. It is document data so edits
// participate in persistence and undo/redo.
type Annotation struct {
	ID string
	// TrackID assigns the annotation to a visual timeline row. Empty means global.
	TrackID string
	// StartLinkID and EndLinkID identify reciprocal links to adjacent cue endpoints.
	StartLinkID string
	EndLinkID string
	Start Time
	End Time
	Text string
	Speaker string
	Color string
}

// Cue is an equivalent domain name for an annotation used by audio editors.
type Cue = Annotation

type Document struct {
	ID     string
	Tracks []Track
	Media  []Media
	Markers []Marker
	Annotations []Annotation
}

func (d Document) Validate() error {
	if d.ID == "" { return errors.New("document ID is required") }
	annotationIDs := make(map[string]struct{}, len(d.Annotations))
	for _, annotation := range d.Annotations {
		if annotation.ID == "" { return errors.New("annotation ID is required") }
		if _, exists := annotationIDs[annotation.ID]; exists { return fmt.Errorf("duplicate annotation ID %q", annotation.ID) }
		annotationIDs[annotation.ID] = struct{}{}
		if annotation.Start < 0 || annotation.End <= annotation.Start { return fmt.Errorf("annotation %q has invalid time range", annotation.ID) }
	}
	markerIDs:=make(map[string]struct{},len(d.Markers))
	for _,marker:=range d.Markers {
		if marker.ID=="" { return errors.New("marker ID is required") }
		if _,exists:=markerIDs[marker.ID];exists { return fmt.Errorf("duplicate marker ID %q",marker.ID) }
		markerIDs[marker.ID]=struct{}{}
		if marker.Position<0 { return fmt.Errorf("marker %q has negative position",marker.ID) }
	}
	media := make(map[string]Media, len(d.Media))
	for _, m := range d.Media {
		if m.ID == "" { return errors.New("media ID is required") }
		if _, exists := media[m.ID]; exists { return fmt.Errorf("duplicate media ID %q", m.ID) }
		if m.Duration < 0 { return fmt.Errorf("media %q has negative duration", m.ID) }
		media[m.ID] = m
	}
	trackIDs := make(map[string]struct{}, len(d.Tracks))
	clipIDs := make(map[string]struct{})
	for _, t := range d.Tracks {
		if t.ID == "" { return errors.New("track ID is required") }
		if _, exists := trackIDs[t.ID]; exists { return fmt.Errorf("duplicate track ID %q", t.ID) }
		trackIDs[t.ID] = struct{}{}
		if t.Color != "" && !validHexColor(t.Color) { return fmt.Errorf("track %q has invalid color", t.ID) }
		if t.Kind < TrackAudio || t.Kind > TrackMarker { return fmt.Errorf("track %q has invalid kind", t.ID) }
		if !finite(t.Volume) || t.Volume < 0 { return fmt.Errorf("track %q has invalid volume", t.ID) }
		if !finite(t.Pan) || t.Pan < -1 || t.Pan > 1 { return fmt.Errorf("track %q has invalid pan", t.ID) }
		if t.Height != 0 && (!finite(t.Height) || t.Height < MinTrackHeight || t.Height > MaxTrackHeight) { return fmt.Errorf("track %q has invalid height", t.ID) }
		for _, c := range t.Clips {
			if c.ID == "" { return fmt.Errorf("track %q contains clip without ID", t.ID) }
			if _, exists := clipIDs[c.ID]; exists { return fmt.Errorf("duplicate clip ID %q", c.ID) }
			clipIDs[c.ID] = struct{}{}
			m, ok := media[c.MediaID]
			if !ok { return fmt.Errorf("clip %q references unknown media %q", c.ID, c.MediaID) }
			if c.Start < 0 || c.SourceIn < 0 || c.SourceOut <= c.SourceIn { return fmt.Errorf("clip %q has invalid time range", c.ID) }
			if m.Duration > 0 && c.SourceOut > m.Duration { return fmt.Errorf("clip %q exceeds media duration", c.ID) }
			if err := c.Rate.Validate(); err != nil { return fmt.Errorf("clip %q: %w", c.ID, err) }
			if !finite(c.Gain) || c.Gain < 0 { return fmt.Errorf("clip %q has invalid gain", c.ID) }
			dur, err := c.Duration()
			if err != nil { return fmt.Errorf("clip %q: %w", c.ID, err) }
			if c.Start > Time(math.MaxInt64)-dur { return fmt.Errorf("clip %q end overflows", c.ID) }
			if c.FadeIn < 0 || c.FadeOut < 0 || c.FadeIn > dur || c.FadeOut > dur || c.FadeIn > dur-c.FadeOut {
				return fmt.Errorf("clip %q has invalid or overlapping fade durations", c.ID)
			}
			previousOffset := Time(-1)
			for pointIndex, point := range c.GainEnvelope {
				if point.Offset < 0 || point.Offset > dur || point.Offset <= previousOffset {
					return fmt.Errorf("clip %q has invalid gain-envelope point %d offset", c.ID, pointIndex)
				}
				if !finite(point.Value) || point.Value < 0 {
					return fmt.Errorf("clip %q has invalid gain-envelope point %d value", c.ID, pointIndex)
				}
				if point.Curve > AutomationBezier {
					return fmt.Errorf("clip %q has invalid gain-envelope point %d curve", c.ID, pointIndex)
				}
				if point.HasInHandle && (!finite(point.InHandle.ValueOffset) || point.InHandle.TimeOffset >= 0) {
					return fmt.Errorf("clip %q has invalid gain-envelope point %d incoming handle", c.ID, pointIndex)
				}
				if point.HasOutHandle && (!finite(point.OutHandle.ValueOffset) || point.OutHandle.TimeOffset <= 0) {
					return fmt.Errorf("clip %q has invalid gain-envelope point %d outgoing handle", c.ID, pointIndex)
				}
				if point.Curve == AutomationBezier && pointIndex+1 < len(c.GainEnvelope) {
					next := c.GainEnvelope[pointIndex+1]
					span := next.Offset-point.Offset
					outTime := span/3
					inTime := -span/3
					if point.HasOutHandle { outTime = point.OutHandle.TimeOffset }
					if next.HasInHandle { inTime = next.InHandle.TimeOffset }
					if outTime < 0 || inTime > 0 || outTime > span || -inTime > span || outTime-inTime > span {
						return fmt.Errorf("clip %q has non-monotone bezier time handles at point %d", c.ID, pointIndex)
					}
					outValue := point.Value+(next.Value-point.Value)/3
					inValue := point.Value+2*(next.Value-point.Value)/3
					if point.HasOutHandle { outValue = point.Value+point.OutHandle.ValueOffset }
					if next.HasInHandle { inValue = next.Value+next.InHandle.ValueOffset }
					if outValue < 0 || inValue < 0 { return fmt.Errorf("clip %q has negative bezier control value at point %d", c.ID, pointIndex) }
				}
				previousOffset = point.Offset
			}
		}
	}
	annotationByID := make(map[string]Annotation, len(d.Annotations))
	for _, annotation := range d.Annotations { annotationByID[annotation.ID] = annotation }
	for _, annotation := range d.Annotations {
		if annotation.TrackID != "" {
			if _, ok := trackIDs[annotation.TrackID]; !ok { return fmt.Errorf("annotation %q references unknown track %q", annotation.ID, annotation.TrackID) }
		}
		if annotation.StartLinkID != "" {
			if annotation.StartLinkID == annotation.ID { return fmt.Errorf("annotation %q cannot link its start to itself", annotation.ID) }
			peer, ok := annotationByID[annotation.StartLinkID]
			if !ok || peer.EndLinkID != annotation.ID || peer.End != annotation.Start { return fmt.Errorf("annotation %q has an invalid start endpoint link", annotation.ID) }
		}
		if annotation.EndLinkID != "" {
			if annotation.EndLinkID == annotation.ID { return fmt.Errorf("annotation %q cannot link its end to itself", annotation.ID) }
			peer, ok := annotationByID[annotation.EndLinkID]
			if !ok || peer.StartLinkID != annotation.ID || peer.Start != annotation.End { return fmt.Errorf("annotation %q has an invalid end endpoint link", annotation.ID) }
		}
	}
	return nil
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func validHexColor(value string) bool {
	if len(value) != 7 || value[0] != '#' { return false }
	for _, r := range value[1:] {
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) { return false }
	}
	return true
}
