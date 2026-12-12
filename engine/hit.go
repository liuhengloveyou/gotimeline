package engine

import (
	"errors"
	"math"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// HitLayout describes the timeline surface's vertical geometry in DIPs.
type HitLayout struct {
	RulerHeight   float64
	TrackHeight   float64
	TrackHeights []float64
	TrackHeights []float64
	ClipTop       float64
	ClipHeight    float64
	EdgeTolerance float64
}

type HitKind uint8

const (
	HitNone HitKind = iota
	HitRuler
	HitTrack
	HitClip
	HitClipStart
	HitClipEnd
)

// Hit identifies the foremost editable object under a pointer.
type Hit struct {
	Kind    HitKind
	TrackID string
	ClipID  string
}

// HitTest resolves a pointer location relative to the timeline surface.
// Clips are tested in reverse paint order, so the last overlapping clip wins.
func HitTest(doc timeline.Document, viewport Viewport, x, y float64, layout HitLayout) (Hit, error) {
	return HitTestIndexed(doc,BuildHitIndex(doc),viewport,x,y,layout)
}

// HitTestIndexed resolves a pointer using a prebuilt clip interval index.
func HitTestIndexed(doc timeline.Document,index *HitIndex,viewport Viewport,x,y float64,layout HitLayout)(Hit,error) {
	if err:=viewport.Validate();err!=nil{return Hit{},err}
	if math.IsNaN(x)||math.IsInf(x,0)||math.IsNaN(y)||math.IsInf(y,0){return Hit{},errors.New("pointer coordinates must be finite")}
	if layout.RulerHeight<0||layout.TrackHeight<=0||layout.ClipHeight<=0||layout.ClipTop<0||layout.EdgeTolerance<0{return Hit{},errors.New("invalid hit-test layout")}
	if len(layout.TrackHeights)>0&&len(layout.TrackHeights)!=len(doc.Tracks){return Hit{},errors.New("track height list must match document track count")}
	if y<0{return Hit{},nil}
	if y<layout.RulerHeight{return Hit{Kind:HitRuler},nil}
	trackIndex,withinTrackY:=trackAtY(y-layout.RulerHeight,layout)
	if trackIndex<0||trackIndex>=len(doc.Tracks){return Hit{},nil}
	track:=doc.Tracks[trackIndex]
	if track.Hidden{return Hit{Kind:HitTrack,TrackID:track.ID},nil}
	if withinTrackY<layout.ClipTop||withinTrackY>layout.ClipTop+layout.ClipHeight{return Hit{Kind:HitTrack,TrackID:track.ID},nil}
	leftTime,err:=viewport.TimeAt(x-layout.EdgeTolerance)
	if err!=nil{return Hit{},err}
	rightTime,err:=viewport.TimeAt(x+layout.EdgeTolerance)
	if err!=nil{return Hit{},err}
	if leftTime>rightTime{leftTime,rightTime=rightTime,leftTime}
	candidates:=index.candidates(track.ID,leftTime,rightTime)
	for _,candidate:=range candidates{
		startX,err:=viewport.XAt(candidate.start);if err!=nil{continue}
		endX,err:=viewport.XAt(candidate.end);if err!=nil{continue}
		if x<startX-layout.EdgeTolerance||x>endX+layout.EdgeTolerance{continue}
		hit:=Hit{Kind:HitClip,TrackID:track.ID,ClipID:candidate.clipID}
		if math.Abs(x-startX)<=layout.EdgeTolerance{hit.Kind=HitClipStart}else if math.Abs(x-endX)<=layout.EdgeTolerance{hit.Kind=HitClipEnd}
		return hit,nil
	}
	return Hit{Kind:HitTrack,TrackID:track.ID},nil
}


// trackAtY resolves variable-height track rows. TrackHeight remains the
// fallback for callers that use a uniform layout.
func trackAtY(y float64,layout HitLayout)(int,float64) {
	if len(layout.TrackHeights)==0 {
		index:=int(y/layout.TrackHeight)
		return index,math.Mod(y,layout.TrackHeight)
	}
	top:=0.0
	for i,height:=range layout.TrackHeights {
		if height<=0 { return -1,0 }
		if y<top+height { return i,y-top }
		top+=height
	}
	return -1,0
}
