package mygo

import (
	"fmt"
	"math"

	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func duplicateSelectedClips(doc timeline.Document, refs []editing.ClipRef) (timeline.Document, []editing.ClipRef, error) {
	if len(refs)==0 { return timeline.Document{},nil,fmt.Errorf("no clips selected") }
	minStart:=timeline.Time(math.MaxInt64)
	maxEnd:=timeline.Time(0)
	newIDs:=make(map[editing.ClipRef]string,len(refs))
	existing:=make(map[string]struct{})
	for _,track:=range doc.Tracks {
		for _,clip:=range track.Clips { existing[clip.ID]=struct{}{} }
	}
	for _,ref:=range refs {
		var found *timeline.Clip
		for ti:=range doc.Tracks {
			if doc.Tracks[ti].ID!=ref.TrackID { continue }
			for ci:=range doc.Tracks[ti].Clips {
				if doc.Tracks[ti].Clips[ci].ID==ref.ClipID { found=&doc.Tracks[ti].Clips[ci]; break }
			}
		}
		if found==nil { return timeline.Document{},nil,fmt.Errorf("selected clip %q no longer exists",ref.ClipID) }
		end,err:=found.End()
		if err!=nil { return timeline.Document{},nil,err }
		if found.Start<minStart { minStart=found.Start }
		if end>maxEnd { maxEnd=end }
		for suffix:=1;;suffix++ {
			id:=fmt.Sprintf("%s-copy-%d",found.ID,suffix)
			if _,used:=existing[id];used { continue }
			existing[id]=struct{}{}
			newIDs[ref]=id
			break
		}
	}
	delta:=maxEnd-minStart+100*timeline.Millisecond
	return editing.DuplicateClips(doc,refs,delta,newIDs)
}
