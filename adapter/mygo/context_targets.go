package mygo

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

type trackContextTarget struct {
	TrackID string
	Top float32
	Height float32
}

type clipContextTarget struct {
	Ref editing.ClipRef
	Left float32
	Top float32
	Width float32
	Height float32
}

func buildTrackContextTargets(doc timeline.Document, scroll, rulerHeight float32, resize *trackResizeDragState) []trackContextTarget {
	out := make([]trackContextTarget, 0, len(doc.Tracks))
	top := rulerHeight - scroll
	for i, track := range doc.Tracks {
		height := trackHeightFor(doc, i, resize)
		out = append(out, trackContextTarget{TrackID: track.ID, Top: top, Height: height})
		top += height
	}
	return out
}

func buildClipContextTargets(doc timeline.Document, viewport engine.Viewport, scroll, surfaceWidth, headerWidth, rulerHeight float32, clipTop, clipHeight float64, resize *trackResizeDragState) []clipContextTarget {
	out := make([]clipContextTarget, 0)
	available := float64(surfaceWidth - headerWidth)
	if available <= 0 { return out }
	top := rulerHeight - scroll
	for i, track := range doc.Tracks {
		rowHeight := trackHeightFor(doc, i, resize)
		if !track.Hidden {
			for _, clip := range track.Clips {
				end, err := clip.End()
				if err != nil { continue }
				x0, err0 := viewport.XAt(clip.Start)
				x1, err1 := viewport.XAt(end)
				if err0 != nil || err1 != nil || x1 <= 0 || x0 >= available { continue }
				left := max(0.0, x0)
				right := min(available, x1)
				if right <= left { continue }
				out = append(out, clipContextTarget{
					Ref: editing.ClipRef{TrackID: track.ID, ClipID: clip.ID},
					Left: headerWidth + float32(left),
					Top: top + float32(clipTop),
					Width: float32(right-left),
					Height: float32(clipHeight),
				})
			}
		}
		top += rowHeight
	}
	return out
}

func findTrackValue(doc timeline.Document, trackID string) (timeline.Track, bool) {
	for _, track := range doc.Tracks { if track.ID == trackID { return track, true } }
	return timeline.Track{}, false
}

func trackClipsByID(doc timeline.Document, trackID string) []timeline.Clip {
	for _, track := range doc.Tracks { if track.ID == trackID { return track.Clips } }
	return nil
}

func toggleTrackContextState(state *State, options Options, el ui.Element, trackID, kind string) {
	if state == nil || state.Document == nil { return }
	doc := state.Document.Peek()
	track, ok := findTrackValue(doc, trackID)
	if !ok { return }
	var updated timeline.Document
	var err error
	switch kind {
	case "mute": updated, err = editing.SetTrackMuted(doc, trackID, !track.Muted)
	case "solo": updated, err = editing.SetTrackSolo(doc, trackID, !track.Solo)
	case "lock": updated, err = editing.SetTrackLocked(doc, trackID, !track.Locked)
	case "hide": updated, err = editing.SetTrackHidden(doc, trackID, !track.Hidden)
	default: return
	}
	if err != nil { return }
	if err := state.CommitDocument(updated); err != nil { return }
	if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
	el.Repaint()
}


