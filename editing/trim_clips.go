package editing

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// TrimClipsStart applies one common timeline delta to the left edges of a
// selection. Positive values trim source from the beginning; negative values
// extend the clips when sufficient source media exists.
func TrimClipsStart(doc timeline.Document, refs []ClipRef, delta timeline.Time) (timeline.Document,error) {
	return trimClips(doc,refs,delta,true)
}

// TrimClipsEnd applies one common timeline delta to the right edges of a
// selection. Negative values trim the ends; positive values extend them.
func TrimClipsEnd(doc timeline.Document, refs []ClipRef, delta timeline.Time) (timeline.Document,error) {
	return trimClips(doc,refs,delta,false)
}

func trimClips(doc timeline.Document, refs []ClipRef, delta timeline.Time, startEdge bool) (timeline.Document,error) {
	if len(refs)==0 { return timeline.Document{},errors.New("at least one clip is required") }
	expanded, err := ExpandRelatedClips(doc, refs)
	if err != nil { return timeline.Document{}, err }
	refs = expanded
	out:=cloneDocument(doc)
	seen:=make(map[ClipRef]struct{},len(refs))
	affected:=make(map[string]struct{})
	for _,ref:=range refs {
		if _,ok:=seen[ref];ok { return timeline.Document{},fmt.Errorf("duplicate clip reference %q",ref.ClipID) }
		seen[ref]=struct{}{}
		track,clip,err:=findClip(&out,ref.TrackID,ref.ClipID)
		if err!=nil { return timeline.Document{},err }
		if track.Locked { return timeline.Document{},fmt.Errorf("track %q is locked",track.ID) }
		if err:=clip.Rate.Validate();err!=nil { return timeline.Document{},err }
		if startEdge {
			newStart:=new(big.Int).Add(big.NewInt(int64(clip.Start)),big.NewInt(int64(delta)))
			if !newStart.IsInt64() || newStart.Sign()<0 { return timeline.Document{},fmt.Errorf("trimming clip %q produces invalid start",clip.ID) }
			sourceDelta:=new(big.Int).Mul(big.NewInt(int64(delta)),new(big.Int).SetUint64(uint64(clip.Rate.Numerator)))
			sourceDelta=roundQuotient(sourceDelta,new(big.Int).SetUint64(uint64(clip.Rate.Denominator)))
			sourceIn:=new(big.Int).Add(big.NewInt(int64(clip.SourceIn)),sourceDelta)
			if !sourceIn.IsInt64() || sourceIn.Sign()<0 || sourceIn.Cmp(big.NewInt(int64(clip.SourceOut)))>=0 {
				return timeline.Document{},fmt.Errorf("trimming clip %q produces invalid source in-point",clip.ID)
			}
			clip.Start=timeline.Time(newStart.Int64())
			clip.SourceIn=timeline.Time(sourceIn.Int64())
		} else {
			oldEnd,err:=clip.End()
			if err!=nil { return timeline.Document{},err }
			newEnd:=new(big.Int).Add(big.NewInt(int64(oldEnd)),big.NewInt(int64(delta)))
			if !newEnd.IsInt64() || newEnd.Cmp(big.NewInt(int64(clip.Start)))<=0 {
				return timeline.Document{},fmt.Errorf("trimming clip %q removes its entire duration",clip.ID)
			}
			timelineDuration:=new(big.Int).Sub(newEnd,big.NewInt(int64(clip.Start)))
			sourceDuration:=new(big.Int).Mul(timelineDuration,new(big.Int).SetUint64(uint64(clip.Rate.Numerator)))
			sourceDuration=roundQuotient(sourceDuration,new(big.Int).SetUint64(uint64(clip.Rate.Denominator)))
			if sourceDuration.Sign()<=0 { return timeline.Document{},fmt.Errorf("trimming clip %q produces empty source range",clip.ID) }
			sourceOut:=new(big.Int).Add(big.NewInt(int64(clip.SourceIn)),sourceDuration)
			if !sourceOut.IsInt64() { return timeline.Document{},fmt.Errorf("trimming clip %q overflows source out-point",clip.ID) }
			clip.SourceOut=timeline.Time(sourceOut.Int64())
		}
		affected[track.ID]=struct{}{}
	}
	for i:=range out.Tracks {
		if _,ok:=affected[out.Tracks[i].ID];ok { sortTrackClips(&out.Tracks[i]) }
	}
	if err:=out.Validate();err!=nil { return timeline.Document{},err }
	for i:=range out.Tracks {
		if _,ok:=affected[out.Tracks[i].ID];ok {
			if err:=validateTrackOverlap(out.Tracks[i]);err!=nil { return timeline.Document{},err }
		}
	}
	return out,nil
}
