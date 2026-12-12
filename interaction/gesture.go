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
}

// Begin identifies the operation at the pointer-down location.
func Begin(doc timeline.Document, viewport engine.Viewport, layout engine.HitLayout, x, y float64) (Gesture, error) {
	hit, err := engine.HitTest(doc, viewport, x, y, layout)
	if err != nil { return Gesture{}, err }
	at, err := viewport.TimeAt(x)
	if err != nil { return Gesture{}, err }
	g := Gesture{Mode:ModeIdle, Playhead:at}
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
		switch hit.Kind {
		case engine.HitClipStart: g.Mode = ModeTrimStart
		case engine.HitClipEnd: g.Mode = ModeTrimEnd
		default: g.Mode = ModeMove
		}
	}
	return g, nil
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
		end, err := addTime(g.OriginalEnd, shift)
		if err != nil { return err }
		g.PreviewStart, g.PreviewEnd = start, end
	case ModeTrimStart:
		if snap, ok := engine.Snap(at, tolerance, candidates); ok { at = snap.Time }
		if at < 0 { at = 0 }
		if at >= g.OriginalEnd { return errors.New("trim start must remain before clip end") }
		g.PreviewStart, g.PreviewEnd = at, g.OriginalEnd
	case ModeTrimEnd:
		if snap, ok := engine.Snap(at, tolerance, candidates); ok { at = snap.Time }
		if at <= g.OriginalStart { return errors.New("trim end must remain after clip start") }
		g.PreviewStart, g.PreviewEnd = g.OriginalStart, at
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
		updated, err = editing.MoveClip(doc, g.TrackID, g.ClipID, g.PreviewStart)
	case ModeTrimStart:
		updated, err = editing.TrimClipStart(doc, g.TrackID, g.ClipID, g.PreviewStart)
	case ModeTrimEnd:
		updated, err = editing.TrimClipEnd(doc, g.TrackID, g.ClipID, g.PreviewEnd)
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
