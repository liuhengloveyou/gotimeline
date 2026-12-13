package editing

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// DuplicateClips creates copies of the referenced clips shifted by one common
// timeline delta. IDs are supplied by the caller so the core remains
// deterministic and does not own an ID-generation policy.
func DuplicateClips(doc timeline.Document, refs []ClipRef, delta timeline.Time, newIDs map[ClipRef]string) (timeline.Document, []ClipRef, error) {
	if len(refs)==0 { return timeline.Document{},nil,errors.New("at least one clip is required") }
	if delta<=0 { return timeline.Document{},nil,errors.New("duplicate offset must be positive") }
	out:=cloneDocument(doc)
	seen:=make(map[ClipRef]struct{},len(refs))
	affected:=make(map[string]struct{})
	created:=make([]ClipRef,0,len(refs))
	duplicates:=make([]struct{trackID string; clip timeline.Clip},0,len(refs))
	existingIDs:=make(map[string]struct{})
	for _,track:=range out.Tracks { for _,clip:=range track.Clips { existingIDs[clip.ID]=struct{}{} } }
	for _,ref:=range refs {
		if _,ok:=seen[ref];ok { return timeline.Document{},nil,fmt.Errorf("duplicate clip reference %q",ref.ClipID) }
		seen[ref]=struct{}{}
		track,clip,err:=findClip(&out,ref.TrackID,ref.ClipID)
		if err!=nil { return timeline.Document{},nil,err }
		if track.Locked { return timeline.Document{},nil,fmt.Errorf("track %q is locked",track.ID) }
		id:=newIDs[ref]
		if id=="" { return timeline.Document{},nil,fmt.Errorf("new ID is required for clip %q",clip.ID) }
		if _,exists:=existingIDs[id];exists { return timeline.Document{},nil,fmt.Errorf("clip ID %q already exists",id) }
		existingIDs[id]=struct{}{}
		start:=new(big.Int).Add(big.NewInt(int64(clip.Start)),big.NewInt(int64(delta)))
		if !start.IsInt64() || start.Sign()<0 { return timeline.Document{},nil,fmt.Errorf("duplicating clip %q overflows timeline",clip.ID) }
		copyClip:=*clip
		copyClip.ID=id
		// A duplicate is independent of the source group/link until explicitly regrouped.
		copyClip.GroupID, copyClip.LinkID = "", ""
		copyClip.Start=timeline.Time(start.Int64())
		copyClip.GainEnvelope=append([]timeline.AutomationPoint(nil),clip.GainEnvelope...)
		duplicates=append(duplicates,struct{trackID string; clip timeline.Clip}{track.ID,copyClip})
		affected[track.ID]=struct{}{}
		created=append(created,ClipRef{TrackID:track.ID,ClipID:id})
	}
	for _,item:=range duplicates {
		for i:=range out.Tracks {
			if out.Tracks[i].ID==item.trackID {
				out.Tracks[i].Clips=append(out.Tracks[i].Clips,item.clip)
				break
			}
		}
	}
	for i:=range out.Tracks {
		if _,ok:=affected[out.Tracks[i].ID];!ok { continue }
		sortTrackClips(&out.Tracks[i])
		if err:=validateTrackOverlap(out.Tracks[i]);err!=nil { return timeline.Document{},nil,err }
	}
	if err:=out.Validate();err!=nil { return timeline.Document{},nil,err }
	return out,created,nil
}
