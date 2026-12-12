package engine

import (
	"sort"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

type clipInterval struct {
	start timeline.Time
	end timeline.Time
	clipID string
	paintIndex int
}

type intervalNode struct {
	center timeline.Time
	byStart []clipInterval
	byEnd []clipInterval
	left,right *intervalNode
}

type trackClipIndex struct {
	hidden bool
	root *intervalNode
	clipsByID map[string]timeline.Clip
}

// HitIndex is an immutable spatial index for clip hit testing. Rebuild it after
// changing track order, clip positions, durations, or visibility.
type HitIndex struct {
	tracks map[string]*trackClipIndex
}

func BuildHitIndex(doc timeline.Document) *HitIndex {
	index:=&HitIndex{tracks:make(map[string]*trackClipIndex,len(doc.Tracks))}
	for _,track:=range doc.Tracks {
		entries:=make([]clipInterval,0,len(track.Clips))
		clipsByID:=make(map[string]timeline.Clip,len(track.Clips))
		for i,clip:=range track.Clips {
			clipsByID[clip.ID]=clip
			end,err:=clip.End()
			if err!=nil { continue }
			entries=append(entries,clipInterval{start:clip.Start,end:end,clipID:clip.ID,paintIndex:i})
		}
		index.tracks[track.ID]=&trackClipIndex{hidden:track.Hidden,root:buildIntervalNode(entries),clipsByID:clipsByID}
	}
	return index
}

func buildIntervalNode(entries []clipInterval) *intervalNode {
	if len(entries)==0 { return nil }
	midpoints:=make([]timeline.Time,len(entries))
	for i,e:=range entries { midpoints[i]=e.start+(e.end-e.start)/2 }
	sort.Slice(midpoints,func(i,j int)bool{return midpoints[i]<midpoints[j]})
	center:=midpoints[len(midpoints)/2]
	node:=&intervalNode{center:center}
	left:=make([]clipInterval,0)
	right:=make([]clipInterval,0)
	for _,entry:=range entries {
		switch {
		case entry.end<center: left=append(left,entry)
		case entry.start>center: right=append(right,entry)
		default: node.byStart=append(node.byStart,entry); node.byEnd=append(node.byEnd,entry)
		}
	}
	sort.Slice(node.byStart,func(i,j int)bool{return node.byStart[i].start<node.byStart[j].start})
	sort.Slice(node.byEnd,func(i,j int)bool{return node.byEnd[i].end>node.byEnd[j].end})
	// A zero-duration or malformed set must not recurse without progress.
	if len(node.byStart)==0 {
		entry:=entries[len(entries)/2]
		node.byStart=[]clipInterval{entry}
		node.byEnd=[]clipInterval{entry}
		if entry.start==center { left=append(left,entries[:len(entries)/2]...); right=append(right,entries[len(entries)/2+1:]...) }
	}
	node.left=buildIntervalNode(left)
	node.right=buildIntervalNode(right)
	return node
}

func (n *intervalNode) query(start,end timeline.Time,out *[]clipInterval) {
	if n==nil { return }
	switch {
	case end<n.center:
		for _,entry:=range n.byStart {
			if entry.start>end { break }
			*out=append(*out,entry)
		}
		n.left.query(start,end,out)
	case start>n.center:
		for _,entry:=range n.byEnd {
			if entry.end<start { break }
			*out=append(*out,entry)
		}
		n.right.query(start,end,out)
	default:
		*out=append(*out,n.byStart...)
		n.left.query(start,n.center,out)
		n.right.query(n.center,end,out)
	}
}

func (i *HitIndex) candidates(trackID string,start,end timeline.Time) []clipInterval {
	if i==nil { return nil }
	track:=i.tracks[trackID]
	if track==nil || track.hidden { return nil }
	var found []clipInterval
	track.root.query(start,end,&found)
	sort.Slice(found,func(a,b int)bool{return found[a].paintIndex>found[b].paintIndex})
	return found
}


// VisibleClips returns clips intersecting the requested time range in original
// paint order. It is intended for viewport culling in renderers.
func (i *HitIndex) VisibleClips(trackID string,start,end timeline.Time) []timeline.Clip {
	if i==nil { return nil }
	track:=i.tracks[trackID]
	if track==nil || track.hidden { return nil }
	if start>end { start,end=end,start }
	var entries []clipInterval
	track.root.query(start,end,&entries)
	sort.Slice(entries,func(a,b int)bool{return entries[a].paintIndex<entries[b].paintIndex})
	clips:=make([]timeline.Clip,0,len(entries))
	for _,entry:=range entries {
		if clip,ok:=track.clipsByID[entry.clipID];ok { clips=append(clips,clip) }
	}
	return clips
}

// Clip returns a clip snapshot from the indexed document.
func (i *HitIndex) Clip(trackID,clipID string)(timeline.Clip,bool) {
	if i==nil { return timeline.Clip{},false }
	track:=i.tracks[trackID]
	if track==nil { return timeline.Clip{},false }
	clip,ok:=track.clipsByID[clipID]
	return clip,ok
}
