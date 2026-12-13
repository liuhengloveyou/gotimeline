package mygo

import (
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

type viewActions struct {
	fitSelection, fitAll func()
	splitSelectedAtPlayhead func()
	selectAll, clearSelection func()
	nudgeSelected func(timeline.Time)
	nudgeLeft, nudgeRight, nudgeLeftLarge, nudgeRightLarge func()
	playPause, toggleLoop, clearLoopRegion, addMarkerAtPlayhead, addAnnotationAtPlayhead func()
	previousAnnotation, nextAnnotation func()
	linkAnnotation, unlinkAnnotation func()
	copySelected, cutSelected, pasteClipboard, duplicateSelected func()
	groupSelected, ungroupSelected, linkSelected, unlinkSelected func()
	rippleDeleteSelected, rippleDeleteAcrossTracks, rippleInsertLoopAtPlayhead func()
	toggleSelectedClipMute func()
	toggleSelectedTracks func(string)
	deleteSelected, undo, redo func()
}

func (v *viewRuntime) buildActions() *viewActions {
	actions := &viewActions{}
	actions.fitSelection = func() {
		doc:=v.state.Document.Peek()
		start,end,ok,err:=v.state.Selection.Peek().Bounds(doc)
		if err!=nil || !ok { return }
		fitTimelineRange(v.state, start, end, float64(v.surfaceWidth-headerWidth))
	}
	actions.fitAll = func() {
		doc:=v.state.Document.Peek()
		selection:=(editing.Selection{}).SelectAll(doc)
		start,end,ok,err:=selection.Bounds(doc)
		if err!=nil || !ok { return }
		fitTimelineRange(v.state,start,end,float64(v.surfaceWidth-headerWidth))
	}
	actions.splitSelectedAtPlayhead = func() {
		selection:=v.state.Selection.Peek()
		if len(selection.Clips)==0 { return }
		updated,created,err:=splitSelectedAt(v.state.Document.Peek(),selection.Clips,v.state.Playhead.Peek())
		if err!=nil { return }
		if err:=v.state.CommitDocument(updated);err!=nil { return }
		next:=selection.Prune(updated)
		for _,ref:=range created {
			if selected,err:=next.Add(updated,ref);err==nil { next=selected }
		}
		setSelection(v.state,v.options,next)
		if v.options.OnDocumentChange!=nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	actions.selectAll = func() {
		selection:=(editing.Selection{}).SelectAll(v.state.Document.Peek())
		setSelection(v.state,v.options,selection)
		v.el.Repaint()
	}
	actions.clearSelection = func() {
		setSelection(v.state,v.options,editing.Selection{})
		v.el.Repaint()
	}
	actions.nudgeSelected = func(delta timeline.Time) {
		selection:=v.state.Selection.Peek()
		if len(selection.Clips)==0 { return }
		updated,err:=editing.MoveClips(v.state.Document.Peek(),selection.Clips,delta)
		if err!=nil { return }
		if err:=v.state.CommitDocument(updated);err!=nil { return }
		if v.options.OnDocumentChange!=nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	actions.nudgeLeft = func() { actions.nudgeSelected(-10*timeline.Millisecond) }
	actions.nudgeRight = func() { actions.nudgeSelected(10*timeline.Millisecond) }
	actions.nudgeLeftLarge = func() { actions.nudgeSelected(-timeline.Second) }
	actions.nudgeRightLarge = func() { actions.nudgeSelected(timeline.Second) }
	actions.playPause = func() {
		if v.options.OnPlayPause!=nil { v.options.OnPlayPause() }
	}
	actions.toggleLoop = func() {
		if !v.state.LoopRegion.Peek().Valid() { return }
		next := !v.state.LoopEnabled.Peek()
		v.state.LoopEnabled.Set(next)
		if v.options.OnLoopEnabledChange != nil { v.options.OnLoopEnabledChange(next) }
	}
	actions.clearLoopRegion = func() {
		v.state.LoopRegion.Set(timeline.TimeRange{})
		v.state.LoopEnabled.Set(false)
		if v.options.OnLoopRegionChange != nil { v.options.OnLoopRegionChange(timeline.TimeRange{}) }
		if v.options.OnLoopEnabledChange != nil { v.options.OnLoopEnabledChange(false) }
		v.el.Repaint()
	}
	actions.linkAnnotation = func() {
		doc := v.state.Document.Peek()
		left, right, ok := adjacentAnnotationPair(doc, v.state.AnnotationSelection.Peek())
		if !ok { return }
		updated, err := editing.LinkAnnotationEndpoints(doc, left, right)
		if err != nil || v.state.CommitDocument(updated) != nil { return }
		if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	actions.unlinkAnnotation = func() {
		doc := v.state.Document.Peek()
		selected := v.state.AnnotationSelection.Peek()
		for _, annotation := range doc.Annotations {
			if annotation.ID != selected { continue }
			left, right := "", ""
			if annotation.EndLinkID != "" { left, right = annotation.ID, annotation.EndLinkID
			} else if annotation.StartLinkID != "" { left, right = annotation.StartLinkID, annotation.ID }
			if left == "" { return }
			updated, err := editing.UnlinkAnnotationEndpoints(doc, left, right)
			if err != nil || v.state.CommitDocument(updated) != nil { return }
			if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
			v.el.Repaint()
			return
		}
	}
	actions.previousAnnotation = func() {
		id := adjacentAnnotationID(v.state.Document.Peek(), v.state.AnnotationSelection.Peek(), -1)
		v.state.AnnotationSelection.Set(id)
		v.el.Repaint()
	}
	actions.nextAnnotation = func() {
		id := adjacentAnnotationID(v.state.Document.Peek(), v.state.AnnotationSelection.Peek(), 1)
		v.state.AnnotationSelection.Set(id)
		v.el.Repaint()
	}
	actions.addAnnotationAtPlayhead = func() {
		doc := v.state.Document.Peek()
		if len(doc.Tracks) == 0 { return }
		trackID := doc.Tracks[0].ID
		if selected := v.state.Selection.Peek(); len(selected.Clips) > 0 { trackID = selected.Clips[0].TrackID }
		start := v.state.Playhead.Peek()
		if start < 0 || start > timeline.Time(1<<63-1)-3*timeline.Second { return }
		id := nextTimelineAnnotationID(doc)
		updated, err := editing.AddAnnotation(doc, timeline.Annotation{ID:id, TrackID:trackID, Start:start, End:start+3*timeline.Second, Text:"New cue"})
		if err != nil || v.state.CommitDocument(updated) != nil { return }
		v.state.AnnotationSelection.Set(id)
		if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	actions.addMarkerAtPlayhead = func() {
		doc:=v.state.Document.Peek()
		id:=nextTimelineMarkerID(doc)
		updated,err:=editing.AddMarker(doc,timeline.Marker{ID:id,Position:v.state.Playhead.Peek(),Name:id})
		if err!=nil { return }
		if err:=v.state.CommitDocument(updated);err!=nil { return }
		v.state.MarkerSelection.Set(id)
		if v.options.OnDocumentChange!=nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	actions.copySelected = func() {
		selection:=v.state.Selection.Peek()
		if len(selection.Clips)==0 { return }
		copied,err:=editing.CopyClips(v.state.Document.Peek(),selection.Clips)
		if err==nil { v.clipboard=&copied }
	}
	actions.cutSelected = func() {
		selection:=v.state.Selection.Peek()
		if len(selection.Clips)==0 { return }
		updated,copied,err:=editing.CutClips(v.state.Document.Peek(),selection.Clips)
		if err!=nil || v.state.CommitDocument(updated)!=nil { return }
		v.clipboard=&copied
		setSelection(v.state,v.options,editing.Selection{})
		if v.options.OnDocumentChange!=nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	actions.pasteClipboard = func() {
		if v.clipboard==nil { return }
		updated,refs,err:=pasteTimelineClipboard(v.state.Document.Peek(),*v.clipboard,v.state.Playhead.Peek())
		if err!=nil || v.state.CommitDocument(updated)!=nil { return }
		next:=editing.Selection{}
		for _,ref:=range refs {
			if selected,err:=next.Add(updated,ref);err==nil { next=selected }
		}
		setSelection(v.state,v.options,next)
		if v.options.OnDocumentChange!=nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	actions.duplicateSelected = func() {
		v.automationPointSelection = nil
		selection := v.state.Selection.Peek()
		if len(selection.Clips)==0 { return }
		updated,refs,err:=duplicateSelectedClips(v.state.Document.Peek(),selection.Clips)
		if err!=nil { return }
		if err:=v.state.CommitDocument(updated);err!=nil { return }
		next:=editing.Selection{}
		for _,ref:=range refs {
			if selected,err:=next.Add(updated,ref);err==nil { next=selected }
		}
		setSelection(v.state,v.options,next)
		if v.options.OnDocumentChange!=nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	actions.groupSelected = func() {
		selection := v.state.Selection.Peek()
		if len(selection.Clips) < 2 { return }
		doc := v.state.Document.Peek()
		updated, err := editing.GroupClips(doc, selection.Clips, nextClipRelationID(doc, "group", selection.Clips))
		if err != nil || v.state.CommitDocument(updated) != nil { return }
		if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	actions.ungroupSelected = func() {
		selection := v.state.Selection.Peek()
		if len(selection.Clips) == 0 { return }
		updated, err := editing.UngroupClips(v.state.Document.Peek(), selection.Clips)
		if err != nil || v.state.CommitDocument(updated) != nil { return }
		if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	actions.linkSelected = func() {
		selection := v.state.Selection.Peek()
		if len(selection.Clips) < 2 { return }
		doc := v.state.Document.Peek()
		updated, err := editing.LinkClips(doc, selection.Clips, nextClipRelationID(doc, "link", selection.Clips))
		if err != nil || v.state.CommitDocument(updated) != nil { return }
		if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	actions.unlinkSelected = func() {
		selection := v.state.Selection.Peek()
		if len(selection.Clips) == 0 { return }
		updated, err := editing.UnlinkClips(v.state.Document.Peek(), selection.Clips)
		if err != nil || v.state.CommitDocument(updated) != nil { return }
		if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	actions.rippleDeleteSelected = func() {
		v.automationPointSelection = nil
		selection:=v.state.Selection.Peek()
		if len(selection.Clips)==0 { return }
		updated,err:=editing.RippleDeleteClips(v.state.Document.Peek(),selection.Clips)
		if err!=nil { return }
		if err:=v.state.CommitDocument(updated);err!=nil { return }
		setSelection(v.state,v.options,editing.Selection{})
		if v.options.OnDocumentChange!=nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	actions.rippleDeleteAcrossTracks = func() {
		v.automationPointSelection = nil
		selection := v.state.Selection.Peek()
		if len(selection.Clips) == 0 { return }
		updated, err := editing.RippleDeleteClipsAcrossTracks(v.state.Document.Peek(), selection.Clips)
		if err != nil { return }
		if err := v.state.CommitDocument(updated); err != nil { return }
		setSelection(v.state, v.options, editing.Selection{})
		if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	actions.rippleInsertLoopAtPlayhead = func() {
		v.automationPointSelection = nil
		region := v.state.LoopRegion.Peek()
		if !region.Valid() { return }
		duration, durationErr := region.Duration()
		if durationErr != nil || duration <= 0 { return }
		updated, err := rippleInsertAcrossTracks(v.state.Document.Peek(), v.state.Playhead.Peek(), duration)
		if err != nil { return }
		if err := v.state.CommitDocument(updated); err != nil { return }
		if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}

	actions.toggleSelectedClipMute = func() {
		selection := v.state.Selection.Peek()
		if len(selection.Clips) == 0 { return }
		doc := v.state.Document.Peek()
		allMuted := true
		for _, ref := range selection.Clips {
			found := false
			for _, track := range doc.Tracks {
				if track.ID != ref.TrackID { continue }
				for _, clip := range track.Clips {
					if clip.ID == ref.ClipID {
						found = true
						if !clip.Muted { allMuted = false }
						break
					}
				}
				break
			}
			if !found { return }
		}
		for _, ref := range selection.Clips {
			updated, err := editing.SetClipMuted(doc, ref.TrackID, ref.ClipID, !allMuted)
			if err != nil { return }
			doc = updated
		}
		if err := v.state.CommitDocument(doc); err != nil { return }
		if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(doc) }
		v.el.Repaint()
	}
	actions.toggleSelectedTracks = func(kind string) {
		selection := v.state.Selection.Peek()
		if len(selection.Clips) == 0 { return }
		doc := v.state.Document.Peek()
		trackIDs := make([]string, 0)
		seen := make(map[string]bool)
		for _, ref := range selection.Clips {
			if !seen[ref.TrackID] { seen[ref.TrackID] = true; trackIDs = append(trackIDs, ref.TrackID) }
		}
		allOn := true
		for _, id := range trackIDs {
			found := false
			for _, track := range doc.Tracks {
				if track.ID != id { continue }
				found = true
				switch kind {
				case "mute": allOn = allOn && track.Muted
				case "solo": allOn = allOn && track.Solo
				case "lock": allOn = allOn && track.Locked
				}
				break
			}
			if !found { return }
		}
		for _, id := range trackIDs {
			var updated timeline.Document
			var err error
			switch kind {
			case "mute": updated, err = editing.SetTrackMuted(doc, id, !allOn)
			case "solo": updated, err = editing.SetTrackSolo(doc, id, !allOn)
			case "lock": updated, err = editing.SetTrackLocked(doc, id, !allOn)
			}
			if err != nil { return }
			doc = updated
		}
		if err := v.state.CommitDocument(doc); err != nil { return }
		if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(doc) }
		v.el.Repaint()
	}
	actions.deleteSelected = func() {
		if v.state.AnnotationSelection.Peek() != "" {
			id := v.state.AnnotationSelection.Peek()
			v.state.AnnotationSelection.Set("")
			if updated, err := editing.DeleteAnnotations(v.state.Document.Peek(), []string{id}); err == nil && v.state.CommitDocument(updated) == nil {
				if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
				v.el.Repaint()
			}
			return
		}
		if v.state.MarkerSelection.Peek()!="" {
			id:=v.state.MarkerSelection.Peek()
			v.state.MarkerSelection.Set("")
			if updated,err:=editing.DeleteMarkers(v.state.Document.Peek(),[]string{id});err==nil && v.state.CommitDocument(updated)==nil {
				if v.options.OnDocumentChange!=nil { v.options.OnDocumentChange(updated) }
				v.el.Repaint()
			}
			return
		}
		if v.automationPointSelection != nil {
			ref := *v.automationPointSelection
			v.automationPointSelection = nil
			if updated, err := editing.DeleteClipGainPoint(v.state.Document.Peek(),ref.TrackID,ref.ClipID,ref.Index); err == nil && v.state.CommitDocument(updated) == nil {
				if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
				v.el.Repaint()
			}
			return
		}
		selection := v.state.Selection.Peek()
		if len(selection.Clips) == 0 { return }
		updated, err := editing.DeleteClips(v.state.Document.Peek(), selection.Clips)
		if err != nil { return }
		if err := v.state.CommitDocument(updated); err != nil { return }
		setSelection(v.state, v.options, editing.Selection{})
		if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	actions.undo = func() {
		v.automationPointSelection = nil
		if doc, ok := v.state.Undo(); ok {
			if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(doc) }
			v.el.Repaint()
		}
	}
	actions.redo = func() {
		v.automationPointSelection = nil
		if doc, ok := v.state.Redo(); ok {
			if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(doc) }
			v.el.Repaint()
		}
	}

	return actions
}
