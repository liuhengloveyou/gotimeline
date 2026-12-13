package editing

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// SplitClip splits a clip at an absolute timeline position. rightClipID must be
// a fresh, non-empty ID. The source split point is quantized to the nearest
// nanosecond using the clip's rational playback rate.
func SplitClip(doc timeline.Document, trackID, clipID string, at timeline.Time, rightClipID string) (timeline.Document, error) {
	if rightClipID == "" { return timeline.Document{}, errors.New("right clip ID is required") }
	out := cloneDocument(doc)
	track, clip, err := findClip(&out, trackID, clipID)
	if err != nil { return timeline.Document{}, err }
	if track.Locked { return timeline.Document{}, fmt.Errorf("track %q is locked", trackID) }
	for _, t := range out.Tracks { for _, c := range t.Clips { if c.ID == rightClipID { return timeline.Document{}, fmt.Errorf("clip ID %q already exists", rightClipID) } } }
	end, err := clip.End()
	if err != nil { return timeline.Document{}, err }
	if at <= clip.Start || at >= end { return timeline.Document{}, errors.New("split position must be inside the clip") }
	if err := clip.Rate.Validate(); err != nil { return timeline.Document{}, err }
	offset := int64(at - clip.Start)
	n := new(big.Int).Mul(big.NewInt(offset), new(big.Int).SetUint64(uint64(clip.Rate.Numerator)))
	d := new(big.Int).SetUint64(uint64(clip.Rate.Denominator))
	sourceOffset := roundQuotient(n, d)
	sourceSplit := new(big.Int).Add(big.NewInt(int64(clip.SourceIn)), sourceOffset)
	if !sourceSplit.IsInt64() || sourceSplit.Cmp(big.NewInt(int64(clip.SourceIn))) <= 0 || sourceSplit.Cmp(big.NewInt(int64(clip.SourceOut))) >= 0 {
		return timeline.Document{}, errors.New("split position cannot produce two non-empty source ranges")
	}
	splitOffset := at - clip.Start
	originalEnvelope := append([]timeline.AutomationPoint(nil), clip.GainEnvelope...)
	right := *clip
	right.ID = rightClipID
	right.Start = at
	right.SourceIn = timeline.Time(sourceSplit.Int64())
	right.FadeIn = 0
	clip.SourceOut = timeline.Time(sourceSplit.Int64())
	clip.FadeOut = 0
	if len(originalEnvelope) > 0 {
		leftPoints, rightPoints := splitGainEnvelope(originalEnvelope, splitOffset)
		clip.GainEnvelope = leftPoints
		right.GainEnvelope = rightPoints
	}
	track.Clips = append(track.Clips, right)
	sortTrackClips(track)
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	if err := validateTrackOverlap(*track); err != nil { return timeline.Document{}, err }
	return out, nil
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
