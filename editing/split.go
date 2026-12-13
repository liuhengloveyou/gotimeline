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
		leftPoints, rightPoints, splitErr := splitGainEnvelope(originalEnvelope, splitOffset)
		if splitErr != nil { return timeline.Document{}, splitErr }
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
func splitGainEnvelope(points []timeline.AutomationPoint, offset timeline.Time) ([]timeline.AutomationPoint, []timeline.AutomationPoint, error) {
	if len(points)==0 { return nil,nil,nil }
	left:=make([]timeline.AutomationPoint,0,len(points)+1)
	right:=make([]timeline.AutomationPoint,0,len(points)+1)
	for i,point:=range points {
		if point.Offset<offset { left=append(left,point); continue }
		if point.Offset==offset {
			left=append(left,point)
			copyPoint:=point
			copyPoint.Offset=0
			copyPoint.InHandle=timeline.AutomationHandle{}
			copyPoint.HasInHandle=false
			right=append(right,copyPoint)
			for _,later:=range points[i+1:] { later.Offset-=offset; right=append(right,later) }
			return left,right,nil
		}
		// The split lies before this point. If it is inside a Bezier segment,
		// subdivide the original cubic rather than approximating it linearly.
		if i>0 {
			previous:=points[i-1]
			if previous.Curve==timeline.AutomationBezier && offset>previous.Offset {
				leftSegment,mid,rightSegment,err:=timeline.SplitAutomationSegment(previous,point,offset)
				if err!=nil { return nil,nil,err }
				left[len(left)-1]=leftSegment
				left=append(left,mid)
				rightMid:=mid
				rightMid.Offset=0
				rightMid.InHandle=timeline.AutomationHandle{}
				rightMid.HasInHandle=false
				right=append(right,rightMid,rightSegment)
				right=append(right,points[i+1:]...)
				for j:=1;j<len(right);j++ { right[j].Offset-=offset }
				return left,right,nil
			}
		}
		// Outside an animated segment, hold the nearest endpoint value.
		value:=points[0].Value
		curve:=points[0].Curve
		if i>0 {
			previous:=points[i-1]
			value=previous.Value
			curve=previous.Curve
			if previous.Curve==timeline.AutomationLinear {
				ratio:=float64(offset-previous.Offset)/float64(point.Offset-previous.Offset)
				value=previous.Value+(point.Value-previous.Value)*ratio
			}
		}
		left=append(left,timeline.AutomationPoint{Offset:offset,Value:value,Curve:timeline.AutomationLinear})
		first:=timeline.AutomationPoint{Offset:0,Value:value,Curve:curve}
		right=append(right,first)
		copyPoint:=point
		copyPoint.Offset-=offset
		copyPoint.InHandle=timeline.AutomationHandle{}
		copyPoint.HasInHandle=false
		right=append(right,copyPoint)
		for _,later:=range points[i+1:] { later.Offset-=offset; right=append(right,later) }
		return left,right,nil
	}
	// Split after the final automation point: the right clip keeps a constant
	// endpoint value; the left side retains the original curve.
	last:=points[len(points)-1]
	left=append(left,timeline.AutomationPoint{Offset:offset,Value:last.Value,Curve:timeline.AutomationLinear})
	right=append(right,timeline.AutomationPoint{Offset:0,Value:last.Value,Curve:timeline.AutomationLinear})
	return left,right,nil
}
