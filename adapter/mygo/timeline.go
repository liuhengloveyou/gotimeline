// Package mygo provides a native UI adapter for GoTimeline.
package mygo

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/interaction"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

const (
	rulerHeight = float32(28)
	headerWidth = float32(168)
	trackHeight = float32(72)
	clipTop = 29.0
	clipHeight = 34.0
)

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/interaction"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

// View builds a native custom-painted, interactive timeline editor.
// It supports playhead scrubbing, clip movement, and left/right edge trimming.
func View(v.state *State, v.options Options) ui.Element {
	if v.state == nil || v.state.Document == nil || v.state.Viewport == nil || v.state.TrackScroll == nil || v.state.Playhead == nil || v.state.Selection == nil || v.state.WaveformWidth == nil {
		panic("gotimeline: View requires a non-nil State and signals")
	}

	v.layout = engine.HitLayout{
		RulerHeight: float64(rulerHeight),
		TrackHeight: float64(trackHeight),
		ClipTop: clipTop,
		ClipHeight: clipHeight,
		EdgeTolerance: 6,
	}

	v.el = ui.Box().
		Style(s.Width(s.Fill), s.Height(260), s.Background(s.Palette.Surface)).
		Focusable()

	v.v.el = v.v.el.Draw(v.draw)

	v.v.el = v.v.el.OnPointer(v.onPointer)

	v.v.el = v.v.el.OnScroll(v.onScroll)

	fitSelection := func() {
		doc:=v.state.Document.Peek()
		start,end,ok,err:=v.state.Selection.Peek().Bounds(doc)
		if err!=nil || !ok { return }
		fitTimelineRange(v.state, start, end, float64(surfaceWidth-headerWidth))
	}
	fitAll := func() {
		doc:=v.state.Document.Peek()
		selection:=(editing.Selection{}).SelectAll(doc)
		start,end,ok,err:=selection.Bounds(doc)
		if err!=nil || !ok { return }
		fitTimelineRange(v.state,start,end,float64(surfaceWidth-headerWidth))
	}
	splitSelectedAtPlayhead := func() {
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
	selectAll := func() {
		selection:=(editing.Selection{}).SelectAll(v.state.Document.Peek())
		setSelection(v.state,v.options,selection)
		v.el.Repaint()
	}
	clearSelection := func() {
		setSelection(v.state,v.options,editing.Selection{})
		v.el.Repaint()
	}
	nudgeSelected := func(delta timeline.Time) {
		selection:=v.state.Selection.Peek()
		if len(selection.Clips)==0 { return }
		updated,err:=editing.MoveClips(v.state.Document.Peek(),selection.Clips,delta)
		if err!=nil { return }
		if err:=v.state.CommitDocument(updated);err!=nil { return }
		if v.options.OnDocumentChange!=nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	nudgeLeft := func() { nudgeSelected(-10*timeline.Millisecond) }
	nudgeRight := func() { nudgeSelected(10*timeline.Millisecond) }
	nudgeLeftLarge := func() { nudgeSelected(-timeline.Second) }
	nudgeRightLarge := func() { nudgeSelected(timeline.Second) }
	playPause := func() {
		if v.options.OnPlayPause!=nil { v.options.OnPlayPause() }
	}
	toggleLoop := func() {
		if !v.state.LoopRegion.Peek().Valid() { return }
		next := !v.state.LoopEnabled.Peek()
		v.state.LoopEnabled.Set(next)
		if v.options.OnLoopEnabledChange != nil { v.options.OnLoopEnabledChange(next) }
	}
	clearLoopRegion := func() {
		v.state.LoopRegion.Set(timeline.TimeRange{})
		v.state.LoopEnabled.Set(false)
		if v.options.OnLoopRegionChange != nil { v.options.OnLoopRegionChange(timeline.TimeRange{}) }
		if v.options.OnLoopEnabledChange != nil { v.options.OnLoopEnabledChange(false) }
		v.el.Repaint()
	}
	addMarkerAtPlayhead := func() {
		doc:=v.state.Document.Peek()
		id:=nextTimelineMarkerID(doc)
		updated,err:=editing.AddMarker(doc,timeline.Marker{ID:id,Position:v.state.Playhead.Peek(),Name:id})
		if err!=nil { return }
		if err:=v.state.CommitDocument(updated);err!=nil { return }
		selectedMarkerID=id
		if v.options.OnDocumentChange!=nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	copySelected := func() {
		selection:=v.state.Selection.Peek()
		if len(selection.Clips)==0 { return }
		copied,err:=editing.CopyClips(v.state.Document.Peek(),selection.Clips)
		if err==nil { clipboard=&copied }
	}
	cutSelected := func() {
		selection:=v.state.Selection.Peek()
		if len(selection.Clips)==0 { return }
		updated,copied,err:=editing.CutClips(v.state.Document.Peek(),selection.Clips)
		if err!=nil || v.state.CommitDocument(updated)!=nil { return }
		clipboard=&copied
		setSelection(v.state,v.options,editing.Selection{})
		if v.options.OnDocumentChange!=nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	pasteClipboard := func() {
		if clipboard==nil { return }
		updated,refs,err:=pasteTimelineClipboard(v.state.Document.Peek(),*clipboard,v.state.Playhead.Peek())
		if err!=nil || v.state.CommitDocument(updated)!=nil { return }
		next:=editing.Selection{}
		for _,ref:=range refs {
			if selected,err:=next.Add(updated,ref);err==nil { next=selected }
		}
		setSelection(v.state,v.options,next)
		if v.options.OnDocumentChange!=nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	duplicateSelected := func() {
		automationPointSelection = nil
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
	groupSelected := func() {
		selection := v.state.Selection.Peek()
		if len(selection.Clips) < 2 { return }
		doc := v.state.Document.Peek()
		updated, err := editing.GroupClips(doc, selection.Clips, nextClipRelationID(doc, "group", selection.Clips))
		if err != nil || v.state.CommitDocument(updated) != nil { return }
		if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	ungroupSelected := func() {
		selection := v.state.Selection.Peek()
		if len(selection.Clips) == 0 { return }
		updated, err := editing.UngroupClips(v.state.Document.Peek(), selection.Clips)
		if err != nil || v.state.CommitDocument(updated) != nil { return }
		if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	linkSelected := func() {
		selection := v.state.Selection.Peek()
		if len(selection.Clips) < 2 { return }
		doc := v.state.Document.Peek()
		updated, err := editing.LinkClips(doc, selection.Clips, nextClipRelationID(doc, "link", selection.Clips))
		if err != nil || v.state.CommitDocument(updated) != nil { return }
		if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	unlinkSelected := func() {
		selection := v.state.Selection.Peek()
		if len(selection.Clips) == 0 { return }
		updated, err := editing.UnlinkClips(v.state.Document.Peek(), selection.Clips)
		if err != nil || v.state.CommitDocument(updated) != nil { return }
		if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	rippleDeleteSelected := func() {
		automationPointSelection = nil
		selection:=v.state.Selection.Peek()
		if len(selection.Clips)==0 { return }
		updated,err:=editing.RippleDeleteClips(v.state.Document.Peek(),selection.Clips)
		if err!=nil { return }
		if err:=v.state.CommitDocument(updated);err!=nil { return }
		setSelection(v.state,v.options,editing.Selection{})
		if v.options.OnDocumentChange!=nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	rippleDeleteAcrossTracks := func() {
		automationPointSelection = nil
		selection := v.state.Selection.Peek()
		if len(selection.Clips) == 0 { return }
		updated, err := editing.RippleDeleteClipsAcrossTracks(v.state.Document.Peek(), selection.Clips)
		if err != nil { return }
		if err := v.state.CommitDocument(updated); err != nil { return }
		setSelection(v.state, v.options, editing.Selection{})
		if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
		v.el.Repaint()
	}
	rippleInsertLoopAtPlayhead := func() {
		automationPointSelection = nil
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

	toggleSelectedClipMute := func() {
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
	toggleSelectedTracks := func(kind string) {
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
	deleteSelected := func() {
		if selectedMarkerID!="" {
			id:=selectedMarkerID
			selectedMarkerID=""
			if updated,err:=editing.DeleteMarkers(v.state.Document.Peek(),[]string{id});err==nil && v.state.CommitDocument(updated)==nil {
				if v.options.OnDocumentChange!=nil { v.options.OnDocumentChange(updated) }
				v.el.Repaint()
			}
			return
		}
		if automationPointSelection != nil {
			ref := *automationPointSelection
			automationPointSelection = nil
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
	undo := func() {
		automationPointSelection = nil
		if doc, ok := v.state.Undo(); ok {
			if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(doc) }
			v.el.Repaint()
		}
	}
	redo := func() {
		automationPointSelection = nil
		if doc, ok := v.state.Redo(); ok {
			if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(doc) }
			v.el.Repaint()
		}
	}
	keyHandlers := map[Command]func(){
		CommandAddMarker: addMarkerAtPlayhead,
		CommandSelectAll: selectAll,
		CommandClearSelection: clearSelection,
		CommandNudgeLeft: nudgeLeft,
		CommandNudgeRight: nudgeRight,
		CommandNudgeLeftLarge: nudgeLeftLarge,
		CommandNudgeRightLarge: nudgeRightLarge,
		CommandPlayPause: playPause,
		CommandToggleLoop: toggleLoop,
		CommandClearLoop: clearLoopRegion,
		CommandSplitAtPlayhead: splitSelectedAtPlayhead,
		CommandCopy: copySelected,
		CommandCut: cutSelected,
		CommandPaste: pasteClipboard,
		CommandDelete: deleteSelected,
		CommandRippleDelete: rippleDeleteSelected,
		CommandRippleDeleteAcrossTracks: rippleDeleteAcrossTracks,
		CommandRippleInsertLoop: rippleInsertLoopAtPlayhead,
		CommandDuplicate: duplicateSelected,
		CommandUndo: undo,
		CommandRedo: redo,
		CommandFitSelection: fitSelection,
		CommandFitAll: fitAll,
		CommandGroup: groupSelected,
		CommandUngroup: ungroupSelected,
		CommandLink: linkSelected,
		CommandUnlink: unlinkSelected,
	}
	v.el = applyKeymap(v.el, v.options.Keymap, keyHandlers)
	v.el = v.el.ContextMenu(func(m *ui.Menu) {
			selection := v.state.Selection.Peek()
			if v.state.LoopRegion.Peek().Valid() {
				m.Item("Ripple Insert Loop at Playhead").OnClick(rippleInsertLoopAtPlayhead)
			}
			if len(selection.Clips) > 0 {
				m.Item("Split at Playhead").OnClick(splitSelectedAtPlayhead)
				m.Item("Duplicate").OnClick(duplicateSelected)
				m.Item("Copy").OnClick(copySelected)
				m.Item("Cut").OnClick(cutSelected)
				m.Item("Mute Clips").OnClick(toggleSelectedClipMute)
				m.Item("Group Clips").OnClick(groupSelected)
				m.Item("Ungroup Clips").OnClick(ungroupSelected)
				m.Item("Link Clips").OnClick(linkSelected)
				m.Item("Unlink Clips").OnClick(unlinkSelected)
				m.Separator()
				m.Item("Mute Selected Tracks").OnClick(func() { toggleSelectedTracks("mute") })
				m.Item("Solo Selected Tracks").OnClick(func() { toggleSelectedTracks("solo") })
				m.Item("Lock Selected Tracks").OnClick(func() { toggleSelectedTracks("lock") })
				m.Separator()
				m.Item("Ripple Delete").OnClick(rippleDeleteSelected)
				m.Item("Ripple Delete Across Tracks").OnClick(rippleDeleteAcrossTracks)
				m.Item("Delete").Danger().OnClick(deleteSelected)
			}
			if clipboard != nil {
				if len(selection.Clips) > 0 { m.Separator() }
				m.Item("Paste at Playhead").OnClick(pasteClipboard)
			}
		})

	// Row and clip hit targets are transparent native elements layered over the
	// custom-painted surface. Their ContextMenu handlers receive the actual
	// right-click target while ordinary pointer gestures continue to bubble to
	// the timeline surface below.
	v.el = v.el.Children(func() {
		ui.ForStore(func() []trackContextTarget {
			return buildTrackContextTargets(v.state.Document.Get(), v.state.TrackScroll.Get(), rulerHeight, trackResize)
		}, func(target trackContextTarget) string { return target.TrackID }, func(row *ui.Store[trackContextTarget]) {
			top := row.Select(func(target *trackContextTarget) float32 { return target.Top })
			height := row.Select(func(target *trackContextTarget) float32 { return target.Height })
			ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(top), s.Width(s.Fill), s.Height(height)).ContextMenu(func(m *ui.Menu) {
				target := row.Peek()
				doc := v.state.Document.Peek()
				track, ok := findTrackValue(doc, target.TrackID)
				if !ok { return }
				m.Item("Select Clips on Track").OnClick(func() {
					current := v.state.Document.Peek()
					selection := editing.Selection{}
					for _, clip := range trackClipsByID(current, target.TrackID) {
						if next, err := selection.Add(current, editing.ClipRef{TrackID: target.TrackID, ClipID: clip.ID}); err == nil { selection = next }
					}
					setSelection(v.state, v.options, selection)
					v.el.Repaint()
				})
				m.Separator()
				m.Item("Mute Track").Checked(track.Muted).OnClick(func() { toggleTrackContextState(v.state, v.options, v.el, target.TrackID, "mute") })
				m.Item("Solo Track").Checked(track.Solo).OnClick(func() { toggleTrackContextState(v.state, v.options, v.el, target.TrackID, "solo") })
				m.Item("Lock Track").Checked(track.Locked).OnClick(func() { toggleTrackContextState(v.state, v.options, v.el, target.TrackID, "lock") })
				m.Item("Hide Track").Checked(track.Hidden).OnClick(func() { toggleTrackContextState(v.state, v.options, v.el, target.TrackID, "hide") })
			})
		})

		ui.ForStore(func() []clipContextTarget {
			return buildClipContextTargets(v.state.Document.Get(), v.state.Viewport.Get(), v.state.TrackScroll.Get(), v.state.WaveformWidth.Get(), headerWidth, rulerHeight, clipTop, clipHeight, trackResize)
		}, func(target clipContextTarget) string { return target.Ref.TrackID + "/" + target.Ref.ClipID }, func(item *ui.Store[clipContextTarget]) {
			left := item.Select(func(target *clipContextTarget) float32 { return target.Left })
			top := item.Select(func(target *clipContextTarget) float32 { return target.Top })
			width := item.Select(func(target *clipContextTarget) float32 { return target.Width })
			height := item.Select(func(target *clipContextTarget) float32 { return target.Height })
			ui.Box().Style(s.Position(s.Absolute), s.Left(left), s.Top(top), s.Width(width), s.Height(height)).ContextMenu(func(m *ui.Menu) {
				target := item.Peek()
				doc := v.state.Document.Peek()
				selection := v.state.Selection.Peek()
				if !selection.Contains(target.Ref) {
					if next, err := (editing.Selection{}).Select(doc, target.Ref); err == nil { setSelection(v.state, v.options, next) }
				}
				m.Item("Split at Playhead").OnClick(splitSelectedAtPlayhead)
				m.Item("Duplicate").OnClick(duplicateSelected)
				m.Item("Copy").OnClick(copySelected)
				m.Item("Cut").OnClick(cutSelected)
				m.Item("Mute Clips").OnClick(toggleSelectedClipMute)
				m.Item("Group Clips").OnClick(groupSelected)
				m.Item("Ungroup Clips").OnClick(ungroupSelected)
				m.Item("Link Clips").OnClick(linkSelected)
				m.Item("Unlink Clips").OnClick(unlinkSelected)
				m.Separator()
				m.Item("Ripple Delete").OnClick(rippleDeleteSelected)
				m.Item("Ripple Delete Across Tracks").OnClick(rippleDeleteAcrossTracks)
				m.Item("Delete").Danger().OnClick(deleteSelected)
			})
		})
	})

	ui.Effect(func() {
		v.state.Document.Get()
		v.state.Viewport.Get()
		v.state.TrackScroll.Get()
		v.state.Playhead.Get()
		v.state.Selection.Get()
		v.state.LoopRegion.Get()
		v.state.LoopEnabled.Get()
		if waveforms != nil { waveforms.Get() }
		v.el.Repaint()
	})
	return v.el
}


