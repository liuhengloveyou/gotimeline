package mygo

import (
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

// InspectorOptions configures the native numeric clip inspector.
type InspectorOptions struct {
	OnDocumentChange func(timeline.Document)
}

// ClipInspector builds a standalone native property inspector for exactly one
// selected clip. It intentionally stays separate from View so hosts can place
// it in a side panel. Timing fields use exact timecodes, never float seconds.
func ClipInspector(state *State, options InspectorOptions) ui.Element {
	if state == nil || state.Document == nil || state.Selection == nil {
		panic("gotimeline: ClipInspector requires a non-nil State")
	}
	start := ui.NewSignal("")
	endField := ui.NewSignal("")
	duration := ui.NewSignal("")
	baselineStart, baselineEnd, baselineDuration := "", "", ""
	sourceIn := ui.NewSignal("")
	sourceOut := ui.NewSignal("")
	rate := ui.NewSignal("")
	gain := ui.NewSignal("")
	fadeIn := ui.NewSignal("")
	fadeOut := ui.NewSignal("")
	status := ui.NewSignal("Select one clip to inspect its properties.")
	ready := ui.NewSignal(false)

	selectedClip := func() (timeline.Document, timeline.Track, timeline.Clip, bool) {
		doc := state.Document.Peek()
		selection := state.Selection.Peek()
		if len(selection.Clips) != 1 { return doc, timeline.Track{}, timeline.Clip{}, false }
		ref := selection.Clips[0]
		for _, track := range doc.Tracks {
			if track.ID != ref.TrackID { continue }
			for _, clip := range track.Clips {
				if clip.ID == ref.ClipID { return doc, track, clip, true }
			}
		}
		return doc, timeline.Track{}, timeline.Clip{}, false
	}
	refresh := func() {
		_, _, clip, ok := selectedClip()
		ready.Set(ok)
		if !ok {
			status.Set("Select exactly one clip. Multi-selection is not editable in this inspector.")
			return
		}
		end, err := clip.End()
		if err != nil { status.Set(err.Error()); return }
		baselineStart = timeline.FormatTimecode(clip.Start)
		baselineEnd = timeline.FormatTimecode(end)
		clipDuration := end - clip.Start
		baselineDuration = timeline.FormatTimecode(clipDuration)
		start.Set(baselineStart)
		endField.Set(baselineEnd)
		duration.Set(baselineDuration)
		sourceIn.Set(timeline.FormatTimecode(clip.SourceIn))
		sourceOut.Set(timeline.FormatTimecode(clip.SourceOut))
		rate.Set(fmt.Sprintf("%d/%d", clip.Rate.Numerator, clip.Rate.Denominator))
		gain.Set(strconv.FormatFloat(clip.Gain, 'g', -1, 64))
		fadeIn.Set(timeline.FormatTimecode(clip.FadeIn))
		fadeOut.Set(timeline.FormatTimecode(clip.FadeOut))
		status.Set(fmt.Sprintf("Duration %s · End %s", timeline.FormatTimecode(end-clip.Start), timeline.FormatTimecode(end)))
	}
	apply := func() {
		doc, track, clip, ok := selectedClip()
		if !ok { status.Set("Select exactly one clip before applying properties."); return }
		startTime, err := timeline.ParseTimecode(start.Peek())
		if err != nil { status.Set("Start: "+err.Error()); return }
		endTime, err := timeline.ParseTimecode(endField.Peek())
		if err != nil { status.Set("End: "+err.Error()); return }
		durationTime, err := timeline.ParseTimecode(duration.Peek())
		if err != nil { status.Set("Duration: "+err.Error()); return }
		inTime, err := timeline.ParseTimecode(sourceIn.Peek())
		if err != nil { status.Set("Source In: "+err.Error()); return }
		outTime, err := timeline.ParseTimecode(sourceOut.Peek())
		if err != nil { status.Set("Source Out: "+err.Error()); return }
		parts := strings.Split(strings.TrimSpace(rate.Peek()), "/")
		if len(parts) != 2 { status.Set("Rate must be a rational value, e.g. 1/1 or 3/2."); return }
		numerator, err := strconv.ParseUint(parts[0], 10, 32)
		if err != nil { status.Set("Invalid playback-rate numerator."); return }
		denominator, err := strconv.ParseUint(parts[1], 10, 32)
		if err != nil { status.Set("Invalid playback-rate denominator."); return }
		playbackRate := timeline.Rate{Numerator:uint32(numerator), Denominator:uint32(denominator)}
		if duration.Peek() != baselineDuration {
			sourceDuration, conversionErr := playbackRate.SourceDurationForTimeline(durationTime)
			if conversionErr != nil { status.Set(conversionErr.Error()); return }
			if inTime > timeline.Time(1<<63-1)-sourceDuration { status.Set("Source range overflows timeline time."); return }
			outTime = inTime + sourceDuration
		} else if endField.Peek() != baselineEnd && start.Peek() == baselineStart {
			currentSourceDuration := outTime - inTime
			currentDuration, conversionErr := playbackRate.TimelineDuration(currentSourceDuration)
			if conversionErr != nil { status.Set(conversionErr.Error()); return }
			if endTime < currentDuration { status.Set("End must be after the clip duration."); return }
			startTime = endTime - currentDuration
		}
		gainValue, err := strconv.ParseFloat(strings.TrimSpace(gain.Peek()), 64)
		if err != nil { status.Set("Gain must be a finite non-negative number."); return }
		fadeInValue, err := timeline.ParseTimecode(fadeIn.Peek())
		if err != nil { status.Set("Fade In: "+err.Error()); return }
		fadeOutValue, err := timeline.ParseTimecode(fadeOut.Peek())
		if err != nil { status.Set("Fade Out: "+err.Error()); return }

		updated, err := editing.SetClipTiming(doc, track.ID, clip.ID, editing.ClipTiming{
			Start: startTime, SourceIn: inTime, SourceOut: outTime,
			Rate: playbackRate,
		})
		if err != nil { status.Set(err.Error()); return }
		updated, err = editing.SetClipGain(updated, track.ID, clip.ID, gainValue)
		if err != nil { status.Set(err.Error()); return }
		updated, err = editing.SetClipFades(updated, track.ID, clip.ID, fadeInValue, fadeOutValue)
		if err != nil { status.Set(err.Error()); return }
		if err := state.CommitDocument(updated); err != nil { status.Set(err.Error()); return }
		status.Set("Properties applied.")
		if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
	}

	ui.Effect(func() {
		state.Document.Get()
		state.Selection.Get()
		refresh()
	})
	return ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(12)).Children(func() {
		ui.Text("Clip properties").Style(s.FontWeight(s.Bold), s.FontSize(14))
		ui.Text(func() string { return status.Get() }).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(11))
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
				ui.Text("Timeline start")
				ui.TextInput(start).Placeholder("00:00:00.000000000").Disabled(func() bool { return !ready.Get() })
			})
			ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
				ui.Text("Timeline end")
				ui.TextInput(endField).Placeholder("00:00:00.000000000").Disabled(func() bool { return !ready.Get() })
			})
			ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
				ui.Text("Duration")
				ui.TextInput(duration).Placeholder("00:00:00.000000000").Disabled(func() bool { return !ready.Get() })
			})
		})
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
				ui.Text("Playback rate")
				ui.TextInput(rate).Placeholder("1/1").Disabled(func() bool { return !ready.Get() })
			})
		})
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
				ui.Text("Source in")
				ui.TextInput(sourceIn).Placeholder("00:00:00").Disabled(func() bool { return !ready.Get() })
			})
			ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
				ui.Text("Source out")
				ui.TextInput(sourceOut).Placeholder("00:00:00").Disabled(func() bool { return !ready.Get() })
			})
		})
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
				ui.Text("Fade in")
				ui.TextInput(fadeIn).Placeholder("00:00:00").Disabled(func() bool { return !ready.Get() })
			})
			ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
				ui.Text("Fade out")
				ui.TextInput(fadeOut).Placeholder("00:00:00").Disabled(func() bool { return !ready.Get() })
			})
			ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
				ui.Text("Gain")
				ui.TextInput(gain).Placeholder("1.0").Disabled(func() bool { return !ready.Get() })
			})
		})
		ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button("Reload").OnClick(refresh)
			ui.PrimaryButton("Apply").Disabled(func() bool { return !ready.Get() }).OnClick(apply)
		})
	})
}
