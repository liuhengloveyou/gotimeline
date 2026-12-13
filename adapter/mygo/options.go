package mygo

import (
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/timeline"
	"github.com/liuhengloveyou/gotimeline/waveform"
)

// Options configures host notifications from the editor.
type Options struct {
	// Keymap replaces the default keyboard shortcuts when non-nil. The MyGo
	// shortcut dispatcher respects text-input focus and platform modifiers.
	Keymap           map[Shortcut]Command
	SnapPixels       float64
	// GridInterval enables time-grid snapping when positive; zero disables it.
	GridInterval     timeline.Time
	OnPlayheadChange func(timeline.Time)
	OnDocumentChange func(timeline.Document)
	OnSelectionChange func(editing.Selection)
	OnLoopRegionChange func(timeline.TimeRange)
	OnLoopEnabledChange func(bool)
	OnPlayPause func()
	WaveformProvider waveform.Provider
}
