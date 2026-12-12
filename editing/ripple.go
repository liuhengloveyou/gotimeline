package editing

import (
	"errors"
	"fmt"
	"math/big"
	"sort"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

type timeInterval struct { start, end timeline.Time }

// RippleDeleteClips removes selected clips and closes their timeline gaps on
// each affected track. Clips on other tracks are not moved. Selected intervals
// are unioned before shifting, so overlapping selections never double-count
// removed time. The operation is atomic across all referenced tracks.
func RippleDeleteClips(doc timeline.Document, refs []ClipRef) (timeline.Document, error) {
	if len(refs)==0 { return timeline.Document{}, errors.New("at least one clip is required") }
	out:=cloneDocument(doc)
	selected:=make(map[ClipRef]struct{},len(refs))
	intervals:=make(map[string][]timeInterval)
	affected:=make(map[string]struct{})
	for _,ref:=range refs {
		if _,ok:=selected[ref];ok { continue }
		selected[ref]=struct{}{}
		track,clip,err:=findClip(&out,ref.TrackID,ref.ClipID)
		if err!=nil { return timeline.Document{},err }
		if track.Locked { return timeline.Document{},fmt.Errorf("track %q is locked",track.ID) }
		end,err:=clip.End()
		if err!=nil { return timeline.Document{},err }
		intervals[track.ID]=append(intervals[track.ID],timeInterval{clip.Start,end})
		affected[track.ID]=struct{}{}
	}
	for trackID,ranges:=range intervals {
		sort.Slice(ranges,func(i,j int)bool{return ranges[i].start<ranges[j].start})
		merged:=make([]timeInterval,0,len(ranges))
		for _,current:=range ranges {
			if len(merged)==0 || current.start>merged[len(merged)-1].end {
				merged=append(merged,current)
				continue
			}
			if current.end>merged[len(merged)-1].end { merged[len(merged)-1].end=current.end }
		}
		intervals[trackID]=merged
		for _,track:=range out.Tracks {
			if track.ID!=trackID { continue }
			for _,clip:=range track.Clips {
				if _,remove:=selected[ClipRef{TrackID:trackID,ClipID:clip.ID}];remove { continue }
				end,err:=clip.End()
				if err!=nil { return timeline.Document{},err }
				for _,cut:=range merged {
					if clip.Start<cut.end && end>cut.start {
						return timeline.Document{},fmt.Errorf("ripple range overlaps unselected clip %q on track %q",clip.ID,trackID)
					}
				}
			}
		}
	}
	for ti:=range out.Tracks {
		track:=&out.Tracks[ti]
		ranges,ok:=intervals[track.ID]
		if !ok { continue }
		kept:=make([]timeline.Clip,0,len(track.Clips))
		for _,clip:=range track.Clips {
			if _,remove:=selected[ClipRef{TrackID:track.ID,ClipID:clip.ID}];remove { continue }
			var shift big.Int
			for _,cut:=range ranges {
				if cut.end>clip.Start { break }
				shift.Add(&shift,big.NewInt(int64(cut.end-cut.start)))
			}
			if shift.Sign()>0 {
				start:=new(big.Int).Sub(big.NewInt(int64(clip.Start)),&shift)
				if !start.IsInt64() || start.Sign()<0 { return timeline.Document{},fmt.Errorf("ripple shift makes clip %q start invalid",clip.ID) }
				clip.Start=timeline.Time(start.Int64())
			}
			kept=append(kept,clip)
		}
		track.Clips=kept
		sortTrackClips(track)
	}
	if err:=out.Validate();err!=nil { return timeline.Document{},err }
	for _,track:=range out.Tracks {
		if _,ok:=affected[track.ID];ok {
			if err:=validateTrackOverlap(track);err!=nil { return timeline.Document{},err }
		}
	}
	return out,nil
}
