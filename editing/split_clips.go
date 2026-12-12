package editing

import (
	"errors"
	"fmt"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// SplitClips splits every selected clip at one absolute playhead position.
// The right-side IDs are supplied by the caller and keyed by source reference.
// The operation is atomic: if any selected clip cannot be split, no result is
// returned and the input document remains untouched.
func SplitClips(doc timeline.Document, refs []ClipRef, at timeline.Time, rightIDs map[ClipRef]string) (timeline.Document,error) {
	if len(refs)==0 { return timeline.Document{},errors.New("at least one clip is required") }
	seen:=make(map[ClipRef]struct{},len(refs))
	out:=doc
	for _,ref:=range refs {
		if _,ok:=seen[ref];ok { return timeline.Document{},fmt.Errorf("duplicate clip reference %q",ref.ClipID) }
		seen[ref]=struct{}{}
		id:=rightIDs[ref]
		if id=="" { return timeline.Document{},fmt.Errorf("right clip ID is required for %q",ref.ClipID) }
		updated,err:=SplitClip(out,ref.TrackID,ref.ClipID,at,id)
		if err!=nil { return timeline.Document{},err }
		out=updated
	}
	return out,nil
}
