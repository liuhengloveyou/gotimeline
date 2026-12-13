package mygo

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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
		CommandAddAnnotation: actions.addAnnotationAtPlayhead,
		CommandPreviousAnnotation: actions.previousAnnotation,
		CommandNextAnnotation: actions.nextAnnotation,
		CommandLinkAnnotation: actions.linkAnnotation,
		CommandUnlinkAnnotation: actions.unlinkAnnotation,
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
	v.installContextMenus(actions)

	ui.Effect(func() {
		v.state.Document.Get()
		v.state.Viewport.Get()
		v.state.TrackScroll.Get()
		v.state.Playhead.Get()
		v.state.Selection.Get()
		v.state.AnnotationSelection.Get()
		v.state.MarkerSelection.Get()
		v.state.LoopRegion.Get()
		v.state.LoopEnabled.Get()
		if v.waveforms != nil { v.waveforms.Get() }
		v.el.Repaint()
	})
	return v.el
}


