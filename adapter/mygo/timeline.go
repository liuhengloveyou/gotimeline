package mygo

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/engine"
)
func (v *viewRuntime) build() ui.Element {

	v.layout = engine.HitLayout{
		RulerHeight: float64(rulerHeight),
		TrackHeight: float64(trackHeight),
		ClipTop: clipTop,
		ClipHeight: clipHeight,
		EdgeTolerance: 6,
	}

	if v.options.WaveformProvider != nil {
		v.waveforms = newWaveformAsync(v.state, v.options.WaveformProvider, float64(headerWidth))
	}

	v.el = ui.Box().
		Style(s.Width(s.Fill), s.Height(260), s.Background(s.Palette.Surface)).
		Focusable()

	v.el = v.el.Draw(v.draw)

	v.el = v.el.OnPointer(v.onPointer)

	v.el = v.el.OnScroll(v.onScroll)

	actions := v.buildActions()

	keyHandlers := map[Command]func(){
		CommandAddMarker: actions.addMarkerAtPlayhead,
		CommandSelectAll: actions.selectAll,
		CommandClearSelection: actions.clearSelection,
		CommandNudgeLeft: actions.nudgeLeft,
		CommandNudgeRight: actions.nudgeRight,
		CommandNudgeLeftLarge: actions.nudgeLeftLarge,
		CommandNudgeRightLarge: actions.nudgeRightLarge,
		CommandPlayPause: actions.playPause,
		CommandToggleLoop: actions.toggleLoop,
		CommandClearLoop: actions.clearLoopRegion,
		CommandSplitAtPlayhead: actions.splitSelectedAtPlayhead,
		CommandCopy: actions.copySelected,
		CommandCut: actions.cutSelected,
		CommandPaste: actions.pasteClipboard,
		CommandDelete: actions.deleteSelected,
		CommandRippleDelete: actions.rippleDeleteSelected,
		CommandRippleDeleteAcrossTracks: actions.rippleDeleteAcrossTracks,
		CommandRippleInsertLoop: actions.rippleInsertLoopAtPlayhead,
		CommandDuplicate: actions.duplicateSelected,
		CommandUndo: actions.undo,
		CommandRedo: actions.redo,
		CommandFitSelection: actions.fitSelection,
		CommandFitAll: actions.fitAll,
		CommandGroup: actions.groupSelected,
		CommandUngroup: actions.ungroupSelected,
		CommandLink: actions.linkSelected,
		CommandUnlink: actions.unlinkSelected,
	}
	v.el = applyKeymap(v.el, v.options.Keymap, keyHandlers)
	v.el = v.el.ContextMenu(func(m *ui.Menu) {
			selection := v.state.Selection.Peek()
			if v.state.LoopRegion.Peek().Valid() {
				m.Item("Ripple Insert Loop at Playhead").OnClick(actions.rippleInsertLoopAtPlayhead)
			}
			if len(selection.Clips) > 0 {
				m.Item("Split at Playhead").OnClick(actions.splitSelectedAtPlayhead)
				m.Item("Duplicate").OnClick(actions.duplicateSelected)
				m.Item("Copy").OnClick(actions.copySelected)
				m.Item("Cut").OnClick(actions.cutSelected)
				m.Item("Mute Clips").OnClick(actions.toggleSelectedClipMute)
				m.Item("Group Clips").OnClick(actions.groupSelected)
				m.Item("Ungroup Clips").OnClick(actions.ungroupSelected)
				m.Item("Link Clips").OnClick(actions.linkSelected)
				m.Item("Unlink Clips").OnClick(actions.unlinkSelected)
				m.Separator()
				m.Item("Mute Selected Tracks").OnClick(func() { actions.toggleSelectedTracks("mute") })
				m.Item("Solo Selected Tracks").OnClick(func() { actions.toggleSelectedTracks("solo") })
				m.Item("Lock Selected Tracks").OnClick(func() { actions.toggleSelectedTracks("lock") })
				m.Separator()
				m.Item("Ripple Delete").OnClick(actions.rippleDeleteSelected)
				m.Item("Ripple Delete Across Tracks").OnClick(actions.rippleDeleteAcrossTracks)
				m.Item("Delete").Danger().OnClick(actions.deleteSelected)
			}
			if v.clipboard != nil {
				if len(selection.Clips) > 0 { m.Separator() }
				m.Item("Paste at Playhead").OnClick(actions.pasteClipboard)
			}
		})

	// Row and clip hit targets are transparent native elements layered over the
	// custom-painted surface. Their ContextMenu handlers receive the actual
	// right-click target while ordinary pointer gestures continue to bubble to
	// the timeline surface below.
	v.el = v.el.Children(func() {
		ui.ForStore(func() []trackContextTarget {
			return buildTrackContextTargets(v.state.Document.Get(), v.state.TrackScroll.Get(), rulerHeight, v.trackResize)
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
			return buildClipContextTargets(v.state.Document.Get(), v.state.Viewport.Get(), v.state.TrackScroll.Get(), v.state.WaveformWidth.Get(), headerWidth, rulerHeight, clipTop, clipHeight, v.trackResize)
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
				m.Item("Split at Playhead").OnClick(actions.splitSelectedAtPlayhead)
				m.Item("Duplicate").OnClick(actions.duplicateSelected)
				m.Item("Copy").OnClick(actions.copySelected)
				m.Item("Cut").OnClick(actions.cutSelected)
				m.Item("Mute Clips").OnClick(actions.toggleSelectedClipMute)
				m.Item("Group Clips").OnClick(actions.groupSelected)
				m.Item("Ungroup Clips").OnClick(actions.ungroupSelected)
				m.Item("Link Clips").OnClick(actions.linkSelected)
				m.Item("Unlink Clips").OnClick(actions.unlinkSelected)
				m.Separator()
				m.Item("Ripple Delete").OnClick(actions.rippleDeleteSelected)
				m.Item("Ripple Delete Across Tracks").OnClick(actions.rippleDeleteAcrossTracks)
				m.Item("Delete").Danger().OnClick(actions.deleteSelected)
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
		if v.waveforms != nil { v.waveforms.Get() }
		v.el.Repaint()
	})
	return v.el
}


