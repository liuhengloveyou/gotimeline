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

// MultiClipInspector edits common gain, fade and mute properties across the
// current clip selection. Mixed values are shown blank until explicitly set.
func MultiClipInspector(state *State, options MultiClipInspectorOptions) ui.Element {
	if state == nil || state.Document == nil || state.Selection == nil {
		panic("gotimeline: MultiClipInspector requires document and clip selection state")
	}
	gain := ui.NewSignal("")
	fadeIn := ui.NewSignal("")
	fadeOut := ui.NewSignal("")
	status := ui.NewSignal("Select two or more clips to edit common properties.")
	ready := ui.NewSignal(false)
	allMuted := ui.NewSignal(false)
	refresh := func() {
		doc, selection := state.Document.Peek(), state.Selection.Peek()
		if len(selection.Clips) < 2 {
			ready.Set(false)
			gain.Set("")
			fadeIn.Set("")
			fadeOut.Set("")
			status.Set("Select two or more clips to edit common properties.")
			return
		}
		var firstGain float64
		var firstFadeIn, firstFadeOut timeline.Time
		haveGain, mixedGain := false, false
		haveFadeIn, mixedFadeIn := false, false
		haveFadeOut, mixedFadeOut := false, false
		mutedCount := 0
		for _, ref := range selection.Clips {
			found := false
			for _, track := range doc.Tracks {
				if track.ID != ref.TrackID { continue }
				for _, clip := range track.Clips {
					if clip.ID != ref.ClipID { continue }
					found = true
					if !haveGain { firstGain, haveGain = clip.Gain, true
					} else if math.Abs(clip.Gain-firstGain) > 1e-9 { mixedGain = true }
					if !haveFadeIn { firstFadeIn, haveFadeIn = clip.FadeIn, true
					} else if clip.FadeIn != firstFadeIn { mixedFadeIn = true }
					if !haveFadeOut { firstFadeOut, haveFadeOut = clip.FadeOut, true
					} else if clip.FadeOut != firstFadeOut { mixedFadeOut = true }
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
		if mixedFadeIn { fadeIn.Set("") } else { fadeIn.Set(timeline.FormatTimecode(firstFadeIn)) }
		if mixedFadeOut { fadeOut.Set("") } else { fadeOut.Set(timeline.FormatTimecode(firstFadeOut)) }
		all := mutedCount == len(selection.Clips)
		allMuted.Set(all)
		status.Set(fmt.Sprintf("%d clips selected · %d muted", len(selection.Clips), mutedCount))
	}
	applyProperties := func() {
		if !ready.Peek() { return }
		refs := state.Selection.Peek().Clips
		updated := state.Document.Peek()
		changed := false
		if valueText := strings.TrimSpace(gain.Peek()); valueText != "" {
			value, err := strconv.ParseFloat(valueText, 64)
			if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
				status.Set("Gain must be a finite non-negative number.")
				return
			}
			batchUpdated, batchErr := editing.SetClipsGain(updated, refs, value)
			if batchErr != nil { status.Set(batchErr.Error()); return }
			updated = batchUpdated
			changed = true
		}
		var fadeInValue, fadeOutValue *timeline.Time
		if value := strings.TrimSpace(fadeIn.Peek()); value != "" {
			parsed, err := timeline.ParseTimecode(value)
			if err != nil { status.Set("Fade in: "+err.Error()); return }
			fadeInValue = &parsed
		}
		if value := strings.TrimSpace(fadeOut.Peek()); value != "" {
			parsed, err := timeline.ParseTimecode(value)
			if err != nil { status.Set("Fade out: "+err.Error()); return }
			fadeOutValue = &parsed
		}
		if fadeInValue != nil || fadeOutValue != nil {
			batchUpdated, batchErr := editing.SetClipsFadeDurations(updated, refs, fadeInValue, fadeOutValue)
			if batchErr != nil { status.Set(batchErr.Error()); return }
			updated = batchUpdated
			changed = true
		}
		if !changed { status.Set("Enter at least one common property value to apply."); return }
		if err := state.CommitDocument(updated); err != nil { status.Set(err.Error()); return }
		status.Set("Properties applied to selected clips.")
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
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
				ui.Text("Fade in")
				ui.TextInput(fadeIn).Placeholder("00:00:00.000000000 · mixed is blank").Disabled(func() bool { return !ready.Get() })
			})
			ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
				ui.Text("Fade out")
				ui.TextInput(fadeOut).Placeholder("00:00:00.000000000 · mixed is blank").Disabled(func() bool { return !ready.Get() })
			})
		})
		ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button("Reload").OnClick(refresh)
			ui.Button("Mute selected").Disabled(func() bool { return !ready.Get() || allMuted.Get() }).OnClick(toggleMute)
			ui.Button("Unmute selected").Disabled(func() bool { return !ready.Get() || !allMuted.Get() }).OnClick(toggleMute)
			ui.PrimaryButton("Apply properties").Disabled(func() bool { return !ready.Get() }).OnClick(applyProperties)
		})
	})
}
