// Package interaction translates pointer gestures into validated edit previews.
package interaction

import (
	"errors"
	"math/big"

	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

type Mode uint8

const (
	ModeIdle Mode = iota
	ModeScrub
	ModeMove
	ModeTrimStart
	ModeTrimEnd
)

// ClipPreview is the immutable-origin preview for one member of a group move.
type ClipPreview struct {
	Ref ClipRef
	OriginalStart timeline.Time
	OriginalEnd timeline.Time
	Start timeline.Time
	End timeline.Time
}

// ClipRef aliases the editing package reference for convenient interaction APIs.
type ClipRef = editing.ClipRef

// Gesture is one pointer gesture. Begin captures its anchor and original clip
// bounds; Update changes only the preview; Commit applies one atomic edit.
type Gesture struct {
	Mode Mode
	TrackID string
	ClipID string
	AnchorTime timeline.Time
	OriginalStart timeline.Time
	OriginalEnd timeline.Time
	PreviewStart timeline.Time
	PreviewEnd timeline.Time
	Playhead timeline.Time
	MoveDelta timeline.Time
	MultiClips []ClipPreview
}

// Begin identifies the operation at the pointer-down location.
func Begin(doc timeline.Document, viewport engine.Viewport, layout engine.HitLayout, x, y float64) (Gesture, error) {
	return BeginIndexed(doc,engine.BuildHitIndex(doc),viewport,layout,x,y)
}

// BeginIndexed reuses a document's prebuilt clip index for pointer-down hit testing.
func BeginIndexed(doc timeline.Document,index *engine.HitIndex,viewport engine.Viewport,layout engine.HitLayout,x,y float64)(Gesture,error) {
	hit, err := engine.HitTestIndexed(doc,index,viewport,x,y,layout)
	if err != nil { return Gesture{}, err }
	at, err := viewport.TimeAt(x)
	if err != nil { return Gesture{}, err }
	g := Gesture{Mode: ModeIdle, Playhead: at}
	switch hit.Kind {
	case engine.HitRuler:
		g.Mode = ModeScrub
	case engine.HitClip, engine.HitClipStart, engine.HitClipEnd:
		clip, ok := findClip(doc, hit.TrackID, hit.ClipID)
		if !ok { return Gesture{}, errors.New("hit-test returned an unknown clip") }
		end, err := clip.End()
		if err != nil { return Gesture{}, err }
		g.TrackID, g.ClipID = hit.TrackID, hit.ClipID
		g.AnchorTime = at
		g.OriginalStart, g.OriginalEnd = clip.Start, end
		g.PreviewStart, g.PreviewEnd = clip.Start, end
		if trackIsLocked(doc, hit.TrackID) {
			// Keep the hit reference so the UI can still select locked clips,
			// but leave the gesture idle so no arrangement edit can begin.
			return g, nil
		}
		switch hit.Kind {
		case engine.HitClipStart: g.Mode = ModeTrimStart
		case engine.HitClipEnd: g.Mode = ModeTrimEnd
		default: g.Mode = ModeMove
		}
	}
	return g, nil
}

// BeginSelected extends a move gesture to the current multi-selection when the
// pointer starts on one of its selected clips. Trim gestures remain single-clip.
func BeginSelected(doc timeline.Document, viewport engine.Viewport, layout engine.HitLayout, x, y float64, selection editing.Selection) (Gesture, error) {
	return BeginSelectedIndexed(doc,engine.BuildHitIndex(doc),viewport,layout,x,y,selection)
}

// BeginSelectedIndexed reuses a prebuilt clip index for group gestures.
func BeginSelectedIndexed(doc timeline.Document, index *engine.HitIndex, viewport engine.Viewport, layout engine.HitLayout, x, y float64, selection editing.Selection) (Gesture, error) {
	g, err := BeginIndexed(doc, index, viewport, layout, x, y)
	if err != nil || (g.Mode != ModeMove && g.Mode != ModeTrimStart && g.Mode != ModeTrimEnd) {
		return g, err
	}
	primary := editing.ClipRef{TrackID: g.TrackID, ClipID: g.ClipID}
	refs := []editing.ClipRef{primary}
	if selection.Contains(primary) { refs = append([]editing.ClipRef(nil), selection.Clips...) }
	expanded, err := editing.ExpandRelatedClips(doc, refs)
	if err != nil { return Gesture{}, err }
	if len(expanded) < 2 { return g, nil }
	previews := make([]ClipPreview, 0, len(expanded))
	for _, ref := range expanded {
		if trackIsLocked(doc, ref.TrackID) {
			return Gesture{}, errors.New("cannot edit a group or linked selection containing a locked track")
		}
		clip, ok := findClip(doc, ref.TrackID, ref.ClipID)
		if !ok { return Gesture{}, errors.New("selection contains a stale clip reference") }
		end, err := clip.End()
		if err != nil { return Gesture{}, err }
		previews = append(previews, ClipPreview{Ref: ref, OriginalStart: clip.Start, OriginalEnd: end, Start: clip.Start, End: end})
	}
	g.MultiClips = previews
	return g, nil
}

// PreviewFor returns the current timeline bounds for a clip in this gesture.
func (g Gesture) PreviewFor(trackID, clipID string) (start, end timeline.Time, ok bool) {
	for _, clip := range g.MultiClips {
		if clip.Ref.TrackID == trackID && clip.Ref.ClipID == clipID {
			return clip.Start, clip.End, true
		}
	}
	if g.TrackID == trackID && g.ClipID == clipID && g.Mode != ModeIdle {
		return g.PreviewStart, g.PreviewEnd, true
	}
	return 0, 0, false
}

// Update recalculates a preview from the original gesture anchor. Candidates
// are host-supplied snap points; pass nil or zero tolerance to disable snapping.
func (g *Gesture) Update(viewport engine.Viewport, x float64, candidates []engine.SnapPoint, tolerance timeline.Time) error {
	if g == nil { return errors.New("gesture is nil") }
	at, err := viewport.TimeAt(x)
	if err != nil { return err }
	if at < 0 { at = 0 }
	switch g.Mode {
	case ModeIdle:
		return nil
	case ModeScrub:
		g.Playhead = at
	case ModeMove:
		delta := new(big.Int).Sub(big.NewInt(int64(at)), big.NewInt(int64(g.AnchorTime)))
		start, err := addTime(g.OriginalStart, delta)
		if err != nil { return err }
		if start < 0 { start = 0 }
		if snap, ok := engine.Snap(start, tolerance, candidates); ok {
			start = snap.Time
		}
		shift := new(big.Int).Sub(big.NewInt(int64(start)), big.NewInt(int64(g.OriginalStart)))
		if !shift.IsInt64() { return errors.New("move delta overflows int64") }
		g.MoveDelta = timeline.Time(shift.Int64())
		end, err := addTime(g.OriginalEnd, shift)
		if err != nil { return err }
		g.PreviewStart, g.PreviewEnd = start, end
		if len(g.MultiClips) > 0 {
			for i := range g.MultiClips {
				preview := &g.MultiClips[i]
				preview.Start, err = addTime(preview.OriginalStart, shift)
				if err != nil || preview.Start < 0 {
					return errors.New("group move would place a clip before timeline zero or overflow")
				}
				preview.End, err = addTime(preview.OriginalEnd, shift)
				if err != nil { return err }
			}
		}
	case ModeTrimStart:
		if snap, ok := engine.Snap(at, tolerance, candidates); ok { at = snap.Time }
		if at < 0 { at = 0 }
		if at >= g.OriginalEnd { return errors.New("trim start must remain before clip end") }
		g.PreviewStart, g.PreviewEnd = at, g.OriginalEnd
		if len(g.MultiClips)>0 {
			delta:=new(big.Int).Sub(big.NewInt(int64(at)),big.NewInt(int64(g.OriginalStart)))
			if !delta.IsInt64() { return errors.New("group trim delta overflows") }
			g.MoveDelta=timeline.Time(delta.Int64())
			for i:=range g.MultiClips {
				preview:=&g.MultiClips[i]
				preview.Start,err=addTime(preview.OriginalStart,delta)
				if err!=nil || preview.Start<0 || preview.Start>=preview.OriginalEnd { return errors.New("group trim start would create an invalid clip range") }
				preview.End=preview.OriginalEnd
			}
		}
	case ModeTrimEnd:
		if snap, ok := engine.Snap(at, tolerance, candidates); ok { at = snap.Time }
		if at <= g.OriginalStart { return errors.New("trim end must remain after clip start") }
		g.PreviewStart, g.PreviewEnd = g.OriginalStart, at
		if len(g.MultiClips)>0 {
			delta:=new(big.Int).Sub(big.NewInt(int64(at)),big.NewInt(int64(g.OriginalEnd)))
			if !delta.IsInt64() { return errors.New("group trim delta overflows") }
			g.MoveDelta=timeline.Time(delta.Int64())
			for i:=range g.MultiClips {
				preview:=&g.MultiClips[i]
				preview.Start=preview.OriginalStart
				preview.End,err=addTime(preview.OriginalEnd,delta)
				if err!=nil || preview.End<=preview.OriginalStart { return errors.New("group trim end would create an invalid clip range") }
			}
		}
	}
	return nil
}

// Commit applies the gesture as one validated operation. Scrubbing leaves the
// document unchanged and returns the new playhead with hasPlayhead=true.
func (g Gesture) Commit(doc timeline.Document) (updated timeline.Document, playhead timeline.Time, hasPlayhead bool, err error) {
	switch g.Mode {
	case ModeIdle:
		return doc, 0, false, nil
	case ModeScrub:
		return doc, g.Playhead, true, nil
	case ModeMove:
		if len(g.MultiClips) > 0 {
			refs := make([]editing.ClipRef, 0, len(g.MultiClips))
			for _, clip := range g.MultiClips { refs = append(refs, clip.Ref) }
			updated, err = editing.MoveClips(doc, refs, g.MoveDelta)
		} else {
			updated, err = editing.MoveClip(doc, g.TrackID, g.ClipID, g.PreviewStart)
		}
	case ModeTrimStart:
		if len(g.MultiClips)>0 {
			refs:=make([]editing.ClipRef,0,len(g.MultiClips))
			for _,clip:=range g.MultiClips { refs=append(refs,clip.Ref) }
			updated,err=editing.TrimClipsStart(doc,refs,g.MoveDelta)
		} else {
			updated, err = editing.TrimClipStart(doc, g.TrackID, g.ClipID, g.PreviewStart)
		}
	case ModeTrimEnd:
		if len(g.MultiClips)>0 {
			refs:=make([]editing.ClipRef,0,len(g.MultiClips))
			for _,clip:=range g.MultiClips { refs=append(refs,clip.Ref) }
			updated,err=editing.TrimClipsEnd(doc,refs,g.MoveDelta)
		} else {
			updated, err = editing.TrimClipEnd(doc, g.TrackID, g.ClipID, g.PreviewEnd)
		}
	default:
		err = errors.New("unknown gesture mode")
	}
	return updated, 0, false, err
}

func findClip(doc timeline.Document, trackID, clipID string) (timeline.Clip, bool) {
	for _, track := range doc.Tracks {
		if track.ID != trackID { continue }
		for _, clip := range track.Clips {
			if clip.ID == clipID { return clip, true }
		}
	}
	return timeline.Clip{}, false
}

func addTime(t timeline.Time, delta *big.Int) (timeline.Time, error) {
	result := new(big.Int).Add(big.NewInt(int64(t)), delta)
	if !result.IsInt64() { return 0, errors.New("gesture time overflows int64") }
	return timeline.Time(result.Int64()), nil
}

func trackIsLocked(doc timeline.Document, trackID string) bool {
	for _, track := range doc.Tracks {
		if track.ID == trackID {
			return track.Locked
		}
	}
	return false
}
