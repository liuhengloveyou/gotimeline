// Package editing contains framework-independent, validated editing operations.
package editing

import (
	"errors"
	"fmt"
	"math/big"
	"sort"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// MoveClip returns an edited copy of doc with the identified clip at newStart.
// The input document and its slices are never mutated.
func MoveClip(doc timeline.Document, trackID, clipID string, newStart timeline.Time) (timeline.Document, error) {
	if newStart < 0 { return timeline.Document{}, errors.New("clip start cannot be negative") }
	out := cloneDocument(doc)
	track, clip, err := findClip(&out, trackID, clipID)
	if err != nil { return timeline.Document{}, err }
	if track.Locked { return timeline.Document{}, fmt.Errorf("track %q is locked", trackID) }
	clip.Start = newStart
	sortTrackClips(track)
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	if err := validateTrackOverlap(*track); err != nil { return timeline.Document{}, err }
	return out, nil
}

// TrimClipEnd returns an edited copy with the clip's right edge moved to newEnd.
// The source out-point is quantized to the nearest nanosecond using the clip's
// rational playback rate; the resulting end can therefore differ by <1 ns.
// TrimClipStart returns an edited copy with the clip's left edge moved to newStart.
// The source in-point moves by the corresponding amount at the clip's playback
// rate; the right edge remains fixed within one nanosecond of quantization.
func TrimClipStart(doc timeline.Document, trackID, clipID string, newStart timeline.Time) (timeline.Document, error) {
	out := cloneDocument(doc)
	track, clip, err := findClip(&out, trackID, clipID)
	if err != nil { return timeline.Document{}, err }
	if track.Locked { return timeline.Document{}, fmt.Errorf("track %q is locked", trackID) }
	if newStart < 0 { return timeline.Document{}, errors.New("clip start cannot be negative") }
	oldEnd, err := clip.End()
	if err != nil { return timeline.Document{}, err }
	if newStart >= oldEnd { return timeline.Document{}, errors.New("trim would remove the entire clip") }
	if err := clip.Rate.Validate(); err != nil { return timeline.Document{}, err }

	delta := int64(newStart - clip.Start)
	n := new(big.Int).Mul(big.NewInt(delta), new(big.Int).SetUint64(uint64(clip.Rate.Numerator)))
	d := new(big.Int).SetUint64(uint64(clip.Rate.Denominator))
	sourceDelta := roundQuotient(n, d)
	sourceIn := new(big.Int).Add(big.NewInt(int64(clip.SourceIn)), sourceDelta)
	if !sourceIn.IsInt64() || sourceIn.Sign() < 0 || sourceIn.Cmp(big.NewInt(int64(clip.SourceOut))) >= 0 {
		return timeline.Document{}, errors.New("trim produces an invalid source in-point")
	}
	clip.Start = newStart
	clip.SourceIn = timeline.Time(sourceIn.Int64())
	sortTrackClips(track)
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	if err := validateTrackOverlap(*track); err != nil { return timeline.Document{}, err }
	return out, nil
}

func TrimClipEnd(doc timeline.Document, trackID, clipID string, newEnd timeline.Time) (timeline.Document, error) {
	out := cloneDocument(doc)
	track, clip, err := findClip(&out, trackID, clipID)
	if err != nil { return timeline.Document{}, err }
	if track.Locked { return timeline.Document{}, fmt.Errorf("track %q is locked", trackID) }
	if newEnd <= clip.Start { return timeline.Document{}, errors.New("clip end must be after clip start") }
	if err := clip.Rate.Validate(); err != nil { return timeline.Document{}, err }

	timelineDuration := int64(newEnd - clip.Start)
	n := new(big.Int).Mul(big.NewInt(timelineDuration), new(big.Int).SetUint64(uint64(clip.Rate.Numerator)))
	d := new(big.Int).SetUint64(uint64(clip.Rate.Denominator))
	sourceDuration := roundQuotient(n, d)
	if !sourceDuration.IsInt64() || sourceDuration.Sign() <= 0 {
		return timeline.Document{}, errors.New("trim produces an invalid source duration")
	}
	sourceOut := new(big.Int).Add(big.NewInt(int64(clip.SourceIn)), sourceDuration)
	if !sourceOut.IsInt64() { return timeline.Document{}, errors.New("source out-point overflows") }
	clip.SourceOut = timeline.Time(sourceOut.Int64())
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	if err := validateTrackOverlap(*track); err != nil { return timeline.Document{}, err }
	return out, nil
}

func roundQuotient(n, d *big.Int) *big.Int {
	q, r := new(big.Int), new(big.Int)
	q.QuoRem(n, d, r)
	absR := new(big.Int).Abs(new(big.Int).Set(r))
	if new(big.Int).Lsh(absR, 1).Cmp(d) >= 0 {
		if n.Sign() < 0 { q.Sub(q, big.NewInt(1)) } else { q.Add(q, big.NewInt(1)) }
	}
	return q
}

func findClip(doc *timeline.Document, trackID, clipID string) (*timeline.Track, *timeline.Clip, error) {
	for ti := range doc.Tracks {
		t := &doc.Tracks[ti]
		if t.ID != trackID { continue }
		for ci := range t.Clips {
			if t.Clips[ci].ID == clipID { return t, &t.Clips[ci], nil }
		}
		return nil, nil, fmt.Errorf("clip %q not found in track %q", clipID, trackID)
	}
	return nil, nil, fmt.Errorf("track %q not found", trackID)
}

func sortTrackClips(track *timeline.Track) {
	sort.SliceStable(track.Clips, func(i, j int) bool {
		return track.Clips[i].Start < track.Clips[j].Start
	})
}

func validateTrackOverlap(track timeline.Track) error {
	if track.AllowOverlap { return nil }
	type interval struct { id string; start, end timeline.Time }
	items := make([]interval, 0, len(track.Clips))
	for _, c := range track.Clips {
		end, err := c.End()
		if err != nil { return fmt.Errorf("clip %q: %w", c.ID, err) }
		items = append(items, interval{c.ID, c.Start, end})
	}
	// Insertion sort avoids an extra dependency and keeps equal starts stable.
	for i := 1; i < len(items); i++ {
		for j := i; j > 0 && items[j].start < items[j-1].start; j-- {
			items[j], items[j-1] = items[j-1], items[j]
		}
	}
	if len(items) > 1 {
		maxEnd := items[0].end
		maxEndID := items[0].id
		for i := 1; i < len(items); i++ {
			if items[i].start < maxEnd {
				return fmt.Errorf("clip %q overlaps clip %q on track %q", items[i].id, maxEndID, track.ID)
			}
			if items[i].end > maxEnd {
				maxEnd, maxEndID = items[i].end, items[i].id
			}
		}
	}
	return nil
}

func cloneDocument(doc timeline.Document) timeline.Document {
	out := doc
	out.Media = append([]timeline.Media(nil), doc.Media...)
	out.Markers = append([]timeline.Marker(nil), doc.Markers...)
	out.Annotations = append([]timeline.Annotation(nil), doc.Annotations...)
	out.Tracks = make([]timeline.Track, len(doc.Tracks))
	for i, t := range doc.Tracks {
		out.Tracks[i] = t
		out.Tracks[i].Clips = append([]timeline.Clip(nil), t.Clips...)
		for ci := range out.Tracks[i].Clips {
			out.Tracks[i].Clips[ci].GainEnvelope = append([]timeline.AutomationPoint(nil), t.Clips[ci].GainEnvelope...)
		}
	}
	return out
}
