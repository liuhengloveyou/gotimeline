package editing

import (
	"errors"
	"fmt"
	"math/big"
	"sort"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

type ClipboardItem struct {
	SourceTrackID string
	Clip timeline.Clip
}

// Clipboard is a self-contained snapshot of selected clips. Media references
// remain IDs and must exist in the destination document when pasted.
type Clipboard struct {
	Origin timeline.Time
	Items []ClipboardItem
}

func CopyClips(doc timeline.Document, refs []ClipRef) (Clipboard,error) {
	if len(refs)==0 { return Clipboard{},errors.New("at least one clip is required") }
	ordered:=orderSelection(doc,refs)
	if len(ordered)!=len(refs) { return Clipboard{},errors.New("selection contains a stale clip reference") }
	clipboard:=Clipboard{Items:make([]ClipboardItem,0,len(ordered))}
	clipboard.Origin=timeline.Time(1<<63-1)
	for _,ref:=range ordered {
		_,clip,err:=findClipInDocument(doc,ref.TrackID,ref.ClipID)
		if err!=nil { return Clipboard{},err }
		if clip.Start<clipboard.Origin { clipboard.Origin=clip.Start }
		copyClip:=clip
		copyClip.GainEnvelope=append([]timeline.AutomationPoint(nil),clip.GainEnvelope...)
		clipboard.Items=append(clipboard.Items,ClipboardItem{SourceTrackID:ref.TrackID,Clip:copyClip})
	}
	return clipboard,nil
}

func CutClips(doc timeline.Document, refs []ClipRef) (timeline.Document,Clipboard,error) {
	clipboard,err:=CopyClips(doc,refs)
	if err!=nil { return timeline.Document{},Clipboard{},err }
	updated,err:=DeleteClips(doc,refs)
	if err!=nil { return timeline.Document{},Clipboard{},err }
	return updated,clipboard,nil
}

// PasteClips pastes a clipboard snapshot at an absolute timeline time.
// targetTrackIDs optionally maps source track IDs to destination track IDs;
// omitted entries retain their original track. Every pasted clip needs a fresh
// ID keyed by its original source ClipRef.
func PasteClips(doc timeline.Document, clipboard Clipboard, at timeline.Time, targetTrackIDs map[string]string, newIDs map[ClipRef]string) (timeline.Document,[]ClipRef,error) {
	if len(clipboard.Items)==0 { return timeline.Document{},nil,errors.New("clipboard is empty") }
	if at<0 { return timeline.Document{},nil,errors.New("paste position cannot be negative") }
	out:=cloneDocument(doc)
	trackIndexes:=make(map[string]int,len(out.Tracks))
	existingIDs:=make(map[string]struct{})
	for i,track:=range out.Tracks {
		trackIndexes[track.ID]=i
		for _,clip:=range track.Clips { existingIDs[clip.ID]=struct{}{} }
	}
	created:=make([]ClipRef,0,len(clipboard.Items))
	affected:=make(map[string]struct{})
	for _,item:=range clipboard.Items {
		targetID:=item.SourceTrackID
		if mapped:=targetTrackIDs[item.SourceTrackID];mapped!="" { targetID=mapped }
		index,ok:=trackIndexes[targetID]
		if !ok { return timeline.Document{},nil,fmt.Errorf("paste target track %q not found",targetID) }
		if out.Tracks[index].Locked { return timeline.Document{},nil,fmt.Errorf("paste target track %q is locked",targetID) }
		sourceRef:=ClipRef{TrackID:item.SourceTrackID,ClipID:item.Clip.ID}
		id:=newIDs[sourceRef]
		if id=="" { return timeline.Document{},nil,fmt.Errorf("new ID is required for clip %q",item.Clip.ID) }
		if _,exists:=existingIDs[id];exists { return timeline.Document{},nil,fmt.Errorf("clip ID %q already exists",id) }
		existingIDs[id]=struct{}{}
		offset:=int64(item.Clip.Start-clipboard.Origin)
		start:=new(big.Int).Add(big.NewInt(int64(at)),big.NewInt(offset))
		if !start.IsInt64() || start.Sign()<0 { return timeline.Document{},nil,fmt.Errorf("pasting clip %q produces invalid start time",item.Clip.ID) }
		clip:=item.Clip
		clip.ID=id
		// Pasted clips are independent; grouping/linking is an explicit edit.
		clip.GroupID, clip.LinkID = "", ""
		clip.Start=timeline.Time(start.Int64())
		clip.GainEnvelope=append([]timeline.AutomationPoint(nil),item.Clip.GainEnvelope...)
		out.Tracks[index].Clips=append(out.Tracks[index].Clips,clip)
		created=append(created,ClipRef{TrackID:targetID,ClipID:id})
		affected[targetID]=struct{}{}
	}
	for i:=range out.Tracks {
		if _,ok:=affected[out.Tracks[i].ID];!ok { continue }
		sort.SliceStable(out.Tracks[i].Clips,func(a,b int)bool{return out.Tracks[i].Clips[a].Start<out.Tracks[i].Clips[b].Start})
		if err:=validateTrackOverlap(out.Tracks[i]);err!=nil { return timeline.Document{},nil,err }
	}
	if err:=out.Validate();err!=nil { return timeline.Document{},nil,err }
	return out,created,nil
}

func findClipInDocument(doc timeline.Document, trackID, clipID string) (timeline.Track,timeline.Clip,error) {
	for _,track:=range doc.Tracks {
		if track.ID!=trackID { continue }
		for _,clip:=range track.Clips {
			if clip.ID==clipID { return track,clip,nil }
		}
		return timeline.Track{},timeline.Clip{},fmt.Errorf("clip %q not found in track %q",clipID,trackID)
	}
	return timeline.Track{},timeline.Clip{},fmt.Errorf("track %q not found",trackID)
}
