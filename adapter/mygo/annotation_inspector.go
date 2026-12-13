package mygo

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

// AnnotationInspectorOptions configures host notification for cue property edits.
type AnnotationInspectorOptions struct {
	OnDocumentChange func(timeline.Document)
}

// AnnotationInspector builds a standalone native inspector for the currently
// selected cue. Text, speaker, and color are committed together as one undo step.
func AnnotationInspector(state *State, options AnnotationInspectorOptions) ui.Element {
	if state == nil || state.Document == nil || state.AnnotationSelection == nil {
		panic("gotimeline: AnnotationInspector requires document and annotation selection state")
	}
	textValue := ui.NewSignal("")
	speaker := ui.NewSignal("")
	color := ui.NewSignal("")
	status := ui.NewSignal("Select a cue to edit its properties.")
	ready := ui.NewSignal(false)
	refresh := func() {
		id := state.AnnotationSelection.Peek()
		doc := state.Document.Peek()
		for _, annotation := range doc.Annotations {
			if annotation.ID != id { continue }
			textValue.Set(annotation.Text)
			speaker.Set(annotation.Speaker)
			color.Set(annotation.Color)
			status.Set(fmt.Sprintf("Cue · %s", annotation.ID))
			ready.Set(true)
			return
		}
		ready.Set(false)
		status.Set("Select a cue to edit its properties.")
	}
	apply := func() {
		id := state.AnnotationSelection.Peek()
		if id == "" { status.Set("Select a cue before editing."); return }
		if value := color.Peek(); value != "" { if _, err := s.ParseHex(value); err != nil { status.Set("Color must be a hex value such as #4F8EF7."); return } }
		updated, err := editing.UpdateAnnotation(state.Document.Peek(), id, textValue.Peek(), speaker.Peek(), color.Peek())
		if err != nil { status.Set(err.Error()); return }
		if err := state.CommitDocument(updated); err != nil { status.Set(err.Error()); return }
		status.Set("Cue properties applied.")
		if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
	}
	ui.Effect(func() {
		state.Document.Get()
		state.AnnotationSelection.Get()
		refresh()
	})
	return ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(12)).Children(func() {
		ui.Text("Cue properties").Style(s.FontWeight(s.Bold), s.FontSize(14))
		ui.Text(func() string { return status.Get() }).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(11))
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text("Dialogue")
			ui.TextInput(textValue).Placeholder("Enter dialogue text").Disabled(func() bool { return !ready.Get() })
		})
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text("Speaker")
			ui.TextInput(speaker).Placeholder("Speaker name").Disabled(func() bool { return !ready.Get() })
		})
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text("Color (hex)")
			ui.TextInput(color).Placeholder("#4F8EF7").Disabled(func() bool { return !ready.Get() })
		})
		ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button("Reload").OnClick(refresh)
			ui.PrimaryButton("Apply").Disabled(func() bool { return !ready.Get() }).OnClick(apply)
		})
	})
}
