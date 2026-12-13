package mygo

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

// MultiClipInspectorOptions configures host notification for batch property edits.
type MultiClipInspectorOptions struct {
	OnDocumentChange func(timeline.Document)
}

// MultiClipInspector edits common gain and mute properties across the current
// clip selection. A mixed gain is shown blank until the user enters a value.
func MultiClipInspector(state *State, options MultiClipInspectorOptions) ui.Element {
	if state == nil || state.Document == nil || state.Selection == nil {
		panic("gotimeline: MultiClipInspector requires document and clip selection state")
	}
	gain := ui.NewSignal("")
	status := ui.NewSignal("Select two or more clips to edit common properties.")
	ready := ui.NewSignal(false)
	muteLabel := ui.NewSignal("Mute selected")
	allMuted := ui.NewSignal(false)
	refresh := func() {
		doc, selection := state.Document.Peek(), state.Selection.Peek()
		if len(selection.Clips) < 2 {
			ready.Set(false)
			gain.Set("")
			muteLabel.Set("Mute selected")
			status.Set("Select two or more clips to edit common properties.")
			return
		}
		var firstGain float64
		haveGain, mixedGain, mutedCount := false, false, 0
		for _, ref := range selection.Clips {
			found := false
			for _, track := range doc.Tracks {
				if track.ID != ref.TrackID { continue }
				for _, clip := range track.Clips {
					if clip.ID != ref.ClipID { continue }
					found = true
					if !haveGain { firstGain, haveGain = clip.Gain, true
					} else if math.Abs(clip.Gain-firstGain) > 1e-9 { mixedGain = true }
					if clip.Muted { mutedCount++ }
					break
				}
			}
			if !found {
				ready.Set(false)
				status.Set("Selection contains a stale clip reference.")
				return
			}
		}
		ready.Set(true)
		if mixedGain { gain.Set("") } else { gain.Set(strconv.FormatFloat(firstGain, 'g', -1, 64)) }
		all := mutedCount == len(selection.Clips)
		allMuted.Set(all)
		if all { muteLabel.Set("Unmute selected") } else { muteLabel.Set("Mute selected") }
		status.Set(fmt.Sprintf("%d clips selected · %d muted", len(selection.Clips), mutedCount))
	}
	applyGain := func() {
		if !ready.Peek() { return }
		valueText := strings.TrimSpace(gain.Peek())
		if valueText == "" { status.Set("Enter a common linear gain value."); return }
		value, err := strconv.ParseFloat(valueText, 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
			status.Set("Gain must be a finite non-negative number.")
			return
		}
		updated, err := editing.SetClipsGain(state.Document.Peek(), state.Selection.Peek().Clips, value)
		if err != nil { status.Set(err.Error()); return }
		if err := state.CommitDocument(updated); err != nil { status.Set(err.Error()); return }
		status.Set("Gain applied to selected clips.")
		if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
	}
	toggleMute := func() {
		if !ready.Peek() { return }
		updated, err := editing.SetClipsMuted(state.Document.Peek(), state.Selection.Peek().Clips, !allMuted.Peek())
		if err != nil { status.Set(err.Error()); return }
		if err := state.CommitDocument(updated); err != nil { status.Set(err.Error()); return }
		if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
		refresh()
	}
	ui.Effect(func() {
		state.Document.Get()
		state.Selection.Get()
		refresh()
	})
	return ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(12)).Children(func() {
		ui.Text("Multi-clip properties").Style(s.FontWeight(s.Bold), s.FontSize(14))
		ui.Text(func() string { return status.Get() }).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(11))
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text("Common gain (linear)")
			ui.TextInput(gain).Placeholder("e.g. 0.8 · blank means mixed").Disabled(func() bool { return !ready.Get() })
		})
		ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button("Reload").OnClick(refresh)
			ui.Button(func() string { return muteLabel.Get() }).Disabled(func() bool { return !ready.Get() }).OnClick(toggleMute)
			ui.PrimaryButton("Apply gain").Disabled(func() bool { return !ready.Get() }).OnClick(applyGain)
		})
	})
}
