package editing

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"sort"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// DeleteClips removes all referenced clips atomically. A stale reference or a
// locked track aborts the whole operation; the input document is never mutated.
func DeleteClips(doc timeline.Document, refs []ClipRef) (timeline.Document, error) {
	out := cloneDocument(doc)
	if len(refs) == 0 { return out, nil }
	wanted := make(map[ClipRef]struct{}, len(refs))
	for _, ref := range refs {
		if _, duplicate := wanted[ref]; duplicate { continue }
		wanted[ref] = struct{}{}
		found := false
		for _, track := range out.Tracks {
			if track.ID != ref.TrackID { continue }
			if track.Locked { return timeline.Document{}, fmt.Errorf("track %q is locked", ref.TrackID) }
			for _, clip := range track.Clips {
				if clip.ID == ref.ClipID { found = true; break }
			}
			break
		}
		if !found { return timeline.Document{}, fmt.Errorf("clip %q not found in track %q", ref.ClipID, ref.TrackID) }
	}
	for ti := range out.Tracks {
		track := &out.Tracks[ti]
		kept := track.Clips[:0]
		for _, clip := range track.Clips {
			if _, remove := wanted[ClipRef{TrackID: track.ID, ClipID: clip.ID}]; !remove {
				kept = append(kept, clip)
			}
		}
		track.Clips = kept
	}
	normalizeSingletonRelations(&out)
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	return out, nil
}

// SplitClip splits a clip at an absolute timeline position. rightClipID must be
// a fresh, non-empty ID. The source split point is quantized to the nearest
// nanosecond using the clip's rational playback rate.
func SplitClip(doc timeline.Document, trackID, clipID string, at timeline.Time, rightClipID string) (timeline.Document, error) {
	if rightClipID == "" { return timeline.Document{}, errors.New("right clip ID is required") }
	out := cloneDocument(doc)
	track, clip, err := findClip(&out, trackID, clipID)
	if err != nil { return timeline.Document{}, err }
	if track.Locked { return timeline.Document{}, fmt.Errorf("track %q is locked", trackID) }
	for _, t := range out.Tracks {
		for _, c := range t.Clips {
			if c.ID == rightClipID { return timeline.Document{}, fmt.Errorf("clip ID %q already exists", rightClipID) }
		}
	}
	end, err := clip.End()
	if err != nil { return timeline.Document{}, err }
	if at <= clip.Start || at >= end { return timeline.Document{}, errors.New("split position must be inside the clip") }
	if err := clip.Rate.Validate(); err != nil { return timeline.Document{}, err }

	offset := int64(at - clip.Start)
	n := new(big.Int).Mul(big.NewInt(offset), new(big.Int).SetUint64(uint64(clip.Rate.Numerator)))
	d := new(big.Int).SetUint64(uint64(clip.Rate.Denominator))
	sourceOffset := roundQuotient(n, d)
	sourceSplit := new(big.Int).Add(big.NewInt(int64(clip.SourceIn)), sourceOffset)
	if !sourceSplit.IsInt64() || sourceSplit.Cmp(big.NewInt(int64(clip.SourceIn))) <= 0 ||
		sourceSplit.Cmp(big.NewInt(int64(clip.SourceOut))) >= 0 {
		return timeline.Document{}, errors.New("split position cannot produce two non-empty source ranges")
	}

	splitOffset:=at-clip.Start
	originalEnvelope:=append([]timeline.AutomationPoint(nil),clip.GainEnvelope...)
	right := *clip
	right.ID = rightClipID
	right.Start = at
	right.SourceIn = timeline.Time(sourceSplit.Int64())
	right.FadeIn = 0
	clip.SourceOut = timeline.Time(sourceSplit.Int64())
	clip.FadeOut = 0
	if len(originalEnvelope)>0 {
		leftPoints,rightPoints:=splitGainEnvelope(originalEnvelope,splitOffset)
		clip.GainEnvelope=leftPoints
		right.GainEnvelope=rightPoints
	}
	track.Clips = append(track.Clips, right)
	sortTrackClips(track)
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	if err := validateTrackOverlap(*track); err != nil { return timeline.Document{}, err }
	return out, nil
}

// SetTrackSolo changes whether a track participates in solo monitoring.
func SetTrackSolo(doc timeline.Document, trackID string, solo bool) (timeline.Document, error) {
	return updateTrack(doc, trackID, func(track *timeline.Track) { track.Solo = solo })
}

// SetTrackPan sets a normalized stereo pan value in the range [-1, 1].
func SetTrackPan(doc timeline.Document, trackID string, pan float64) (timeline.Document, error) {
	if math.IsNaN(pan) || math.IsInf(pan, 0) || pan < -1 || pan > 1 {
		return timeline.Document{}, errors.New("track pan must be finite and between -1 and 1")
	}
	return updateTrack(doc, trackID, func(track *timeline.Track) { track.Pan = pan })
}

// SetTrackHeight changes a track's vertical row height in logical pixels.
func SetTrackHeight(doc timeline.Document,trackID string,height float64)(timeline.Document,error) {
	if math.IsNaN(height)||math.IsInf(height,0)||height<timeline.MinTrackHeight||height>timeline.MaxTrackHeight {
		return timeline.Document{},fmt.Errorf("track height must be between %.0f and %.0f",timeline.MinTrackHeight,timeline.MaxTrackHeight)
	}
	return updateTrack(doc,trackID,func(track *timeline.Track){track.Height=height})
}

// SetTrackHidden controls whether clips on a track are shown in the arrangement.
// The track header remains visible so the user can restore visibility.
func SetTrackHidden(doc timeline.Document, trackID string, hidden bool) (timeline.Document, error) {
	return updateTrack(doc, trackID, func(track *timeline.Track) { track.Hidden = hidden })
}

func updateTrack(doc timeline.Document, trackID string, update func(*timeline.Track)) (timeline.Document, error) {
	if trackID == "" {
		return timeline.Document{}, errors.New("track ID is required")
	}
	out := cloneDocument(doc)
	for i := range out.Tracks {
		if out.Tracks[i].ID != trackID {
			continue
		}
		update(&out.Tracks[i])
		if err := out.Validate(); err != nil {
			return timeline.Document{}, err
		}
		return out, nil
	}
	return timeline.Document{}, fmt.Errorf("track %q not found", trackID)
}

// SetTrackLocked changes whether arrangement edits are allowed on a track.
// Lock state itself can always be changed, including to unlock a track.
func SetTrackLocked(doc timeline.Document, trackID string, locked bool) (timeline.Document, error) {
	if trackID == "" {
		return timeline.Document{}, errors.New("track ID is required")
	}
	out := cloneDocument(doc)
	for i := range out.Tracks {
		if out.Tracks[i].ID != trackID {
			continue
		}
		out.Tracks[i].Locked = locked
		if err := out.Validate(); err != nil {
			return timeline.Document{}, err
		}
		return out, nil
	}
	return timeline.Document{}, fmt.Errorf("track %q not found", trackID)
}

// SetTrackMuted returns a copy of the document with one track's mute state
// changed. Muting is a track-level edit and is allowed even when the track is
// locked against clip arrangement changes.
func SetTrackMuted(doc timeline.Document, trackID string, muted bool) (timeline.Document, error) {
	if trackID == "" {
		return timeline.Document{}, errors.New("track ID is required")
	}
	out := cloneDocument(doc)
	for i := range out.Tracks {
		if out.Tracks[i].ID != trackID {
			continue
		}
		out.Tracks[i].Muted = muted
		if err := out.Validate(); err != nil {
			return timeline.Document{}, err
		}
		return out, nil
	}
	return timeline.Document{}, fmt.Errorf("track %q not found", trackID)
}

// SetClipFades changes a clip's fade-in and fade-out durations atomically.
// Fade durations are timeline-time values and may not overlap.
func SetClipFades(doc timeline.Document, trackID, clipID string, fadeIn, fadeOut timeline.Time) (timeline.Document, error) {
	if fadeIn < 0 || fadeOut < 0 {
		return timeline.Document{}, errors.New("fade durations cannot be negative")
	}
	out := cloneDocument(doc)
	track, clip, err := findClip(&out, trackID, clipID)
	if err != nil {
		return timeline.Document{}, err
	}
	if track.Locked {
		return timeline.Document{}, fmt.Errorf("track %q is locked", trackID)
	}
	duration, err := clip.Duration()
	if err != nil {
		return timeline.Document{}, err
	}
	if fadeIn > duration || fadeOut > duration || fadeIn > duration-fadeOut {
		return timeline.Document{}, errors.New("fade durations exceed clip duration")
	}
	clip.FadeIn, clip.FadeOut = fadeIn, fadeOut
	if err := out.Validate(); err != nil {
		return timeline.Document{}, err
	}
	return out, nil
}

// SetClipGain changes the linear gain multiplier of one clip.
// The value must be finite and non-negative; zero is silence.
func SetClipGain(doc timeline.Document, trackID, clipID string, gain float64) (timeline.Document, error) {
	if math.IsNaN(gain) || math.IsInf(gain, 0) || gain < 0 {
		return timeline.Document{}, errors.New("clip gain must be finite and non-negative")
	}
	out := cloneDocument(doc)
	track, clip, err := findClip(&out, trackID, clipID)
	if err != nil {
		return timeline.Document{}, err
	}
	if track.Locked {
		return timeline.Document{}, fmt.Errorf("track %q is locked", trackID)
	}
	clip.Gain = gain
	if err := out.Validate(); err != nil {
		return timeline.Document{}, err
	}
	return out, nil
}

// SetClipGainEnvelope replaces the complete clip-relative gain envelope.
func SetClipGainEnvelope(doc timeline.Document, trackID, clipID string, points []timeline.AutomationPoint) (timeline.Document, error) {
	out := cloneDocument(doc)
	track, clip, err := findClip(&out, trackID, clipID)
	if err != nil { return timeline.Document{}, err }
	if track.Locked { return timeline.Document{}, fmt.Errorf("track %q is locked", trackID) }
	clip.GainEnvelope = append([]timeline.AutomationPoint(nil), points...)
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	return out, nil
}

// InsertClipGainPoint inserts a new point at a clip-relative timeline offset.
func InsertClipGainPoint(doc timeline.Document, trackID, clipID string, point timeline.AutomationPoint) (timeline.Document, error) {
	out := cloneDocument(doc)
	track, clip, err := findClip(&out, trackID, clipID)
	if err != nil { return timeline.Document{}, err }
	if track.Locked { return timeline.Document{}, fmt.Errorf("track %q is locked", trackID) }
	for _, existing := range clip.GainEnvelope {
		if existing.Offset == point.Offset { return timeline.Document{}, errors.New("gain-envelope point already exists at offset") }
	}
	clip.GainEnvelope = append(clip.GainEnvelope, point)
	sort.Slice(clip.GainEnvelope, func(i,j int) bool { return clip.GainEnvelope[i].Offset < clip.GainEnvelope[j].Offset })
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	return out, nil
}

// MoveClipGainPoint moves one existing point. Crossing a neighboring point is
// rejected rather than silently changing the point's identity/order.
func MoveClipGainPoint(doc timeline.Document, trackID, clipID string, index int, offset timeline.Time, value float64) (timeline.Document, error) {
	out := cloneDocument(doc)
	track, clip, err := findClip(&out, trackID, clipID)
	if err != nil { return timeline.Document{}, err }
	if track.Locked { return timeline.Document{}, fmt.Errorf("track %q is locked", trackID) }
	if index < 0 || index >= len(clip.GainEnvelope) { return timeline.Document{}, errors.New("gain-envelope point index is out of range") }
	if index > 0 && offset <= clip.GainEnvelope[index-1].Offset || index+1 < len(clip.GainEnvelope) && offset >= clip.GainEnvelope[index+1].Offset {
		return timeline.Document{}, errors.New("gain-envelope point cannot cross its neighbors")
	}
	clip.GainEnvelope[index].Offset = offset
	clip.GainEnvelope[index].Value = value
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	return out, nil
}

// DeleteClipGainPoint removes one existing point.
func DeleteClipGainPoint(doc timeline.Document, trackID, clipID string, index int) (timeline.Document, error) {
	out := cloneDocument(doc)
	track, clip, err := findClip(&out, trackID, clipID)
	if err != nil { return timeline.Document{}, err }
	if track.Locked { return timeline.Document{}, fmt.Errorf("track %q is locked", trackID) }
	if index < 0 || index >= len(clip.GainEnvelope) { return timeline.Document{}, errors.New("gain-envelope point index is out of range") }
	clip.GainEnvelope = append(clip.GainEnvelope[:index], clip.GainEnvelope[index+1:]...)
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	return out, nil
}

// SetTrackVolume changes the linear gain multiplier of one track.
// The value must be finite and non-negative; zero is silence.
func SetTrackVolume(doc timeline.Document, trackID string, volume float64) (timeline.Document, error) {
	if trackID == "" {
		return timeline.Document{}, errors.New("track ID is required")
	}
	if math.IsNaN(volume) || math.IsInf(volume, 0) || volume < 0 {
		return timeline.Document{}, errors.New("track volume must be finite and non-negative")
	}
	out := cloneDocument(doc)
	for i := range out.Tracks {
		if out.Tracks[i].ID != trackID {
			continue
		}
		out.Tracks[i].Volume = volume
		if err := out.Validate(); err != nil {
			return timeline.Document{}, err
		}
		return out, nil
	}
	return timeline.Document{}, fmt.Errorf("track %q not found", trackID)
}


// splitGainEnvelope divides clip-relative automation at a split offset while
// preserving the interpolated gain and outgoing curve on both sides.
func splitGainEnvelope(points []timeline.AutomationPoint, offset timeline.Time) ([]timeline.AutomationPoint,[]timeline.AutomationPoint) {
	value:=points[0].Value
	curve:=points[0].Curve
	if offset>=points[len(points)-1].Offset {
		value=points[len(points)-1].Value
		curve=points[len(points)-1].Curve
	} else if offset>points[0].Offset {
		for i:=0;i+1<len(points);i++ {
			left,right:=points[i],points[i+1]
			if offset>right.Offset { continue }
			curve=left.Curve
			if left.Curve==timeline.AutomationHold {
				value=left.Value
			} else {
				ratio:=float64(offset-left.Offset)/float64(right.Offset-left.Offset)
				value=left.Value+(right.Value-left.Value)*ratio
			}
			break
		}
	}
	left:=make([]timeline.AutomationPoint,0,len(points)+1)
	right:=make([]timeline.AutomationPoint,0,len(points)+1)
	exact:=false
	for _,point:=range points {
		if point.Offset<offset { left=append(left,point) }
		if point.Offset==offset {
			exact=true
			left=append(left,point)
			copyPoint:=point
			copyPoint.Offset=0
			right=append(right,copyPoint)
		}
		if point.Offset>offset {
			copyPoint:=point
			copyPoint.Offset-=offset
			right=append(right,copyPoint)
		}
	}
	if !exact {
		left=append(left,timeline.AutomationPoint{Offset:offset,Value:value,Curve:timeline.AutomationLinear})
		right=append([]timeline.AutomationPoint{{Offset:0,Value:value,Curve:curve}},right...)
	}
	return left,right
}

// normalizeSingletonRelations removes group/link metadata when deletion leaves
// only one surviving member. A one-clip relation has no editing semantics.
func normalizeSingletonRelations(doc *timeline.Document) {
	groupCounts := make(map[string]int)
	linkCounts := make(map[string]int)
	for _, track := range doc.Tracks {
		for _, clip := range track.Clips {
			if clip.GroupID != "" { groupCounts[clip.GroupID]++ }
			if clip.LinkID != "" { linkCounts[clip.LinkID]++ }
		}
	}
	for ti := range doc.Tracks {
		for ci := range doc.Tracks[ti].Clips {
			clip := &doc.Tracks[ti].Clips[ci]
			if clip.GroupID != "" && groupCounts[clip.GroupID] < 2 { clip.GroupID = "" }
			if clip.LinkID != "" && linkCounts[clip.LinkID] < 2 { clip.LinkID = "" }
		}
	}
}
