package mygo

import (
	"fmt"

	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func splitSelectedAt(doc timeline.Document, refs []editing.ClipRef, at timeline.Time) (timeline.Document,[]editing.ClipRef,error) {
	ids:=make(map[editing.ClipRef]string,len(refs))
	used:=make(map[string]struct{})
	clips:=make(map[editing.ClipRef]timeline.Clip)
	for _,track:=range doc.Tracks {
		for _,clip:=range track.Clips {
			used[clip.ID]=struct{}{}
			clips[editing.ClipRef{TrackID:track.ID,ClipID:clip.ID}]=clip
		}
	}
	created:=make([]editing.ClipRef,0,len(refs))
	for _,ref:=range refs {
		clip,ok:=clips[ref]
		if !ok { return timeline.Document{},nil,fmt.Errorf("selected clip %q no longer exists",ref.ClipID) }
		for suffix:=1;;suffix++ {
			id:=fmt.Sprintf("%s-right-%d",clip.ID,suffix)
			if _,exists:=used[id];exists { continue }
			used[id]=struct{}{}
			ids[ref]=id
			created=append(created,editing.ClipRef{TrackID:ref.TrackID,ClipID:id})
			break
		}
	}
	updated,err:=editing.SplitClips(doc,refs,at,ids)
	return updated,created,err
}
