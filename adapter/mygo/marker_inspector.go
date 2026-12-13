package mygo

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

// MarkerInspectorOptions configures host notification for marker property edits.
type MarkerInspectorOptions struct {
	OnDocumentChange func(timeline.Document)
}

// MarkerInspector builds a standalone native inspector for the selected point marker.
func MarkerInspector(state *State, options MarkerInspectorOptions) ui.Element {
	if state == nil || state.Document == nil || state.MarkerSelection == nil {
		panic("gotimeline: MarkerInspector requires document and marker selection state")
	}
	name := ui.NewSignal("")
	color := ui.NewSignal("")
	status := ui.NewSignal("Select a marker to edit its properties.")
	ready := ui.NewSignal(false)
	refresh := func() {
		id, doc := state.MarkerSelection.Peek(), state.Document.Peek()
		for _, marker := range doc.Markers {
			if marker.ID != id { continue }
			name.Set(marker.Name)
			color.Set(marker.Color)
			status.Set(fmt.Sprintf("Marker · %s", marker.ID))
			ready.Set(true)
			return
		}
		ready.Set(false)
		status.Set("Select a marker to edit its properties.")
	}
	apply := func() {
		id := state.MarkerSelection.Peek()
		if id == "" { status.Set("Select a marker before editing."); return }
		if value := color.Peek(); value != "" { if _, err := s.ParseHex(value); err != nil { status.Set("Color must be a hex value such as #E6A23C."); return } }
		updated, err := editing.UpdateMarkerMetadata(state.Document.Peek(), id, name.Peek(), color.Peek())
		if err != nil { status.Set(err.Error()); return }
		if err := state.CommitDocument(updated); err != nil { status.Set(err.Error()); return }
		status.Set("Marker properties applied.")
		if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
	}
	ui.Effect(func() {
		state.Document.Get()
		state.MarkerSelection.Get()
		refresh()
	})
	return ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(12)).Children(func() {
		ui.Text("Marker properties").Style(s.FontWeight(s.Bold), s.FontSize(14))
		ui.Text(func() string { return status.Get() }).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(11))
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text("Label")
			ui.TextInput(name).Placeholder("Marker name").Disabled(func() bool { return !ready.Get() })
		})
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text("Color (hex)")
			ui.TextInput(color).Placeholder("#E6A23C").Disabled(func() bool { return !ready.Get() })
		})
		ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button("Reload").OnClick(refresh)
			ui.PrimaryButton("Apply").Disabled(func() bool { return !ready.Get() }).OnClick(apply)
		})
	})
}
