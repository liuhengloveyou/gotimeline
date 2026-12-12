package editing

import (
	"fmt"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// MoveTrack changes the document order of a track without changing any clip
// identity, timeline position, or track settings. toIndex is zero-based.
func MoveTrack(doc timeline.Document, trackID string, toIndex int) (timeline.Document,error) {
	out:=cloneDocument(doc)
	if toIndex<0 || toIndex>=len(out.Tracks) { return timeline.Document{},fmt.Errorf("track destination index %d is out of range",toIndex) }
	from:=-1
	for i:=range out.Tracks { if out.Tracks[i].ID==trackID { from=i; break } }
	if from<0 { return timeline.Document{},fmt.Errorf("track %q not found",trackID) }
	if from==toIndex { return out,nil }
	track:=out.Tracks[from]
	if from<toIndex {
		copy(out.Tracks[from:toIndex],out.Tracks[from+1:toIndex+1])
	} else {
		copy(out.Tracks[toIndex+1:from+1],out.Tracks[toIndex:from])
	}
	out.Tracks[toIndex]=track
	if err:=out.Validate();err!=nil { return timeline.Document{},err }
	return out,nil
}
