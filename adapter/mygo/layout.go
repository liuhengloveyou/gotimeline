package mygo

import (
	"math"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func effectiveTrackHeight(track timeline.Track) float32 {
	height:=track.Height
	if height<=0 { height=timeline.DefaultTrackHeight }
	return float32(height)
}

func trackHeightFor(doc timeline.Document,index int,resize *trackResizeDragState) float32 {
	if index<0||index>=len(doc.Tracks) { return float32(timeline.DefaultTrackHeight) }
	if resize!=nil && resize.TrackID==doc.Tracks[index].ID { return resize.Preview }
	return effectiveTrackHeight(doc.Tracks[index])
}

func trackTopFor(doc timeline.Document,index int,scroll,ruler float32,resize *trackResizeDragState) float32 {
	top:=ruler-scroll
	limit:=index
	if limit<0 { limit=0 }
	if limit>len(doc.Tracks) { limit=len(doc.Tracks) }
	for i:=0;i<limit;i++ { top+=trackHeightFor(doc,i,resize) }
	return top
}

func trackIndexAtY(doc timeline.Document,y,scroll,ruler float32,resize *trackResizeDragState) int {
	contentY:=y+scroll-ruler
	if contentY<0 { return -1 }
	top:=float32(0)
	for i:=range doc.Tracks {
		height:=trackHeightFor(doc,i,resize)
		if contentY<top+height { return i }
		top+=height
	}
	return -1
}

func totalTrackHeight(doc timeline.Document,resize *trackResizeDragState) float32 {
	total:=float32(0)
	for i:=range doc.Tracks { total+=trackHeightFor(doc,i,resize) }
	return total
}

func trackHeightList(doc timeline.Document) []float64 {
	out:=make([]float64,len(doc.Tracks))
	for i,track:=range doc.Tracks { out[i]=float64(effectiveTrackHeight(track)) }
	return out
}

func clampTrackHeight(height float32) float32 {
	return float32(math.Max(timeline.MinTrackHeight,math.Min(timeline.MaxTrackHeight,float64(height))))
}

func trackIndexNearBottom(doc timeline.Document,y,scroll,ruler,tolerance float32) int {
	contentY:=y+scroll-ruler
	top:=float32(0)
	for i:=range doc.Tracks {
		bottom:=top+effectiveTrackHeight(doc.Tracks[i])
		if math.Abs(float64(contentY-bottom))<=float64(tolerance) { return i }
		top=bottom
	}
	return -1
}
