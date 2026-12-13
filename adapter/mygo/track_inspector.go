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

// TrackInspectorOptions configures host notification for track property edits.
type TrackInspectorOptions struct {
	OnDocumentChange func(timeline.Document)
}

// TrackInspector builds a standalone native inspector for the selected track.
// Name, color, volume, and pan are committed as one undoable document edit.
func TrackInspector(state *State, options TrackInspectorOptions) ui.Element {
	if state == nil || state.Document == nil || state.TrackSelection == nil {
		panic("gotimeline: TrackInspector requires document and track selection state")
	}
	name := ui.NewSignal("")
	color := ui.NewSignal("")
	volume := ui.NewSignal("")
	pan := ui.NewSignal("")
	status := ui.NewSignal("Select a track to edit its properties.")
	ready := ui.NewSignal(false)
	refresh := func() {
		id, doc := state.TrackSelection.Peek(), state.Document.Peek()
		for _, track := range doc.Tracks {
			if track.ID != id { continue }
			name.Set(track.Name)
			color.Set(track.Color)
			volume.Set(strconv.FormatFloat(track.Volume, 'g', -1, 64))
			pan.Set(strconv.FormatFloat(track.Pan, 'g', -1, 64))
			status.Set(fmt.Sprintf("Track · %s", track.ID))
			ready.Set(true)
			return
		}
		ready.Set(false)
		status.Set("Select a track from its header to edit its properties.")
	}
	apply := func() {
		id := state.TrackSelection.Peek()
		if id == "" { status.Set("Select a track before editing."); return }
		colorValue := strings.TrimSpace(color.Peek())
		if colorValue != "" { if _, err := s.ParseHex(colorValue); err != nil { status.Set("Color must be a #RRGGBB hex value."); return } }
		volumeValue, err := strconv.ParseFloat(strings.TrimSpace(volume.Peek()), 64)
		if err != nil { status.Set("Volume must be a finite non-negative number."); return }
		panValue, err := strconv.ParseFloat(strings.TrimSpace(pan.Peek()), 64)
		if err != nil { status.Set("Pan must be between -1 and 1."); return }
		doc := state.Document.Peek()
		updated, err := editing.RenameTrack(doc, id, strings.TrimSpace(name.Peek()))
		if err != nil { status.Set(err.Error()); return }
		updated, err = editing.SetTrackColor(updated, id, colorValue)
		if err != nil { status.Set(err.Error()); return }
		updated, err = editing.SetTrackVolume(updated, id, volumeValue)
		if err != nil { status.Set(err.Error()); return }
		updated, err = editing.SetTrackPan(updated, id, panValue)
		if err != nil { status.Set(err.Error()); return }
		if err := state.CommitDocument(updated); err != nil { status.Set(err.Error()); return }
		status.Set("Track properties applied.")
		if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
	}
	ui.Effect(func() {
		state.Document.Get()
		state.TrackSelection.Get()
		refresh()
	})
	return ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(12)).Children(func() {
		ui.Text("Track properties").Style(s.FontWeight(s.Bold), s.FontSize(14))
		ui.Text(func() string { return status.Get() }).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(11))
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text("Name")
			ui.TextInput(name).Placeholder("Track name").Disabled(func() bool { return !ready.Get() })
		})
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text("Color (#RRGGBB)")
			ui.TextInput(color).Placeholder("#4F8EF7").Disabled(func() bool { return !ready.Get() })
		})
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
				ui.Text("Volume (linear)")
				ui.TextInput(volume).Placeholder("1.0").Disabled(func() bool { return !ready.Get() })
			})
			ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
				ui.Text("Pan (-1 to 1)")
				ui.TextInput(pan).Placeholder("0").Disabled(func() bool { return !ready.Get() })
			})
		})
		ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button("Reload").OnClick(refresh)
			ui.PrimaryButton("Apply").Disabled(func() bool { return !ready.Get() }).OnClick(apply)
		})
	})
}
