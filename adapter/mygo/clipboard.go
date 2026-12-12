package mygo

import (
	"fmt"

	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func pasteTimelineClipboard(doc timeline.Document, clipboard editing.Clipboard, at timeline.Time) (timeline.Document,[]editing.ClipRef,error) {
	ids:=make(map[editing.ClipRef]string,len(clipboard.Items))
	existing:=make(map[string]struct{})
	for _,track:=range doc.Tracks { for _,clip:=range track.Clips { existing[clip.ID]=struct{}{} } }
	for _,item:=range clipboard.Items {
		ref:=editing.ClipRef{TrackID:item.SourceTrackID,ClipID:item.Clip.ID}
		for suffix:=1;;suffix++ {
			id:=fmt.Sprintf("%s-paste-%d",item.Clip.ID,suffix)
			if _,used:=existing[id];used { continue }
			existing[id]=struct{}{}
			ids[ref]=id
			break
		}
	}
	return editing.PasteClips(doc,clipboard,at,nil,ids)
}
