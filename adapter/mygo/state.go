package mygo

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

// State contains the document and viewport signals shared with the host app.
// Update these signals to replace the document or change the visible time range.
type State struct {
	Document *ui.Store[timeline.Document]
	Viewport *ui.Signal[engine.Viewport]
	TrackScroll *ui.Signal[float32]
	WaveformWidth *ui.Signal[float32]
	Playhead *ui.Signal[timeline.Time]
	Selection *ui.Store[editing.Selection]
	AnnotationSelection *ui.Signal[string]
	MarkerSelection *ui.Signal[string]
	TrackSelection *ui.Signal[string]
	LoopRegion *ui.Signal[timeline.TimeRange]
	LoopEnabled *ui.Signal[bool]
	PlaybackFollow *ui.Signal[bool]
	history   *editing.History
	hitIndex *engine.HitIndex
}

type loopRegionDragMode uint8
const (
	loopRegionCreate loopRegionDragMode = iota + 1
	loopRegionResizeStart
	loopRegionResizeEnd
	loopRegionMove
)

type loopRegionDragState struct {
	Mode loopRegionDragMode
	Anchor timeline.Time
	Original timeline.TimeRange
	Preview timeline.TimeRange
	HasOriginal bool
}

func NewState(doc timeline.Document, viewport engine.Viewport) *State {
	history, err := editing.NewHistory(doc, 100)
	if err != nil {
		panic(fmt.Sprintf("gotimeline: invalid initial document: %v", err))
	}
	return &State{
		Document: ui.NewStore(doc),
		Viewport: ui.NewSignal(viewport),
		TrackScroll: ui.NewSignal(float32(0)),
		WaveformWidth: ui.NewSignal(float32(0)),
		Playhead: ui.NewSignal(timeline.Time(0)),
		Selection: ui.NewStore(editing.Selection{}),
		AnnotationSelection: ui.NewSignal(""),
		MarkerSelection: ui.NewSignal(""),
		TrackSelection: ui.NewSignal(""),
		LoopRegion: ui.NewSignal(timeline.TimeRange{}),
		LoopEnabled: ui.NewSignal(false),
		PlaybackFollow: ui.NewSignal(false),
		history: history,
	}
}

// CommitDocument records one completed user edit and publishes the new document.
// Call it once per gesture, not for pointer-move previews.
func (s *State) CommitDocument(doc timeline.Document) error {
	if s == nil || s.Document == nil || s.history == nil {
		return fmt.Errorf("gotimeline: state history is not initialized")
	}
	if err := s.history.Commit(doc); err != nil {
		return err
	}
	s.hitIndex = nil
	s.Document.Set(doc)
	s.prunePointSelections(doc)
	return nil
}

// BeginTransaction groups a sequence of edits into one undoable operation.
func (s *State) BeginTransaction() error {
	if s == nil || s.history == nil { return fmt.Errorf("gotimeline: state history is not initialized") }
	return s.history.BeginTransaction()
}

// UpdateTransaction publishes an intermediate validated document without
// creating an undo entry. Call CommitTransaction or AbortTransaction to finish.
func (s *State) UpdateTransaction(doc timeline.Document) error {
	if s == nil || s.history == nil || s.Document == nil { return fmt.Errorf("gotimeline: state is not initialized") }
	if err := s.history.UpdateTransaction(doc); err != nil { return err }
	s.hitIndex = nil
	s.Document.Set(doc)
	s.prunePointSelections(doc)
	return nil
}

// CommitTransaction records all intermediate changes as one undoable edit.
func (s *State) CommitTransaction() error {
	if s == nil || s.history == nil || s.Document == nil { return fmt.Errorf("gotimeline: state is not initialized") }
	if err := s.history.CommitTransaction(); err != nil { return err }
	doc := s.history.Current()
	s.hitIndex = nil
	s.Document.Set(doc)
	s.prunePointSelections(doc)
	return nil
}

// AbortTransaction discards intermediate changes and restores the original document.
func (s *State) AbortTransaction() bool {
	if s == nil || s.history == nil || s.Document == nil { return false }
	doc, ok := s.history.AbortTransaction()
	if !ok { return false }
	s.hitIndex = nil
	s.Document.Set(doc)
	s.Selection.Set(s.Selection.Peek().Prune(doc))
	s.prunePointSelections(doc)
	return true
}

// ReplaceDocument replaces the host document and starts a fresh undo history.
// Use this when loading another session rather than writing Document directly.
func (s *State) ReplaceDocument(doc timeline.Document) error {
	if s == nil || s.Document == nil {
		return fmt.Errorf("gotimeline: state is not initialized")
	}
	history, err := editing.NewHistory(doc, 100)
	if err != nil {
		return err
	}
	s.history = history
	s.hitIndex = nil
	s.Document.Set(doc)
	s.Selection.Set(editing.Selection{})
	s.prunePointSelections(doc)
	if s.AnnotationSelection != nil { s.AnnotationSelection.Set("") }
	if s.MarkerSelection != nil { s.MarkerSelection.Set("") }
	if s.TrackSelection != nil { s.TrackSelection.Set("") }
	if s.TrackScroll != nil {
		s.TrackScroll.Set(0)
	}
	return nil
}

func (s *State) Undo() (timeline.Document, bool) {
	if s == nil || s.history == nil {
		return timeline.Document{}, false
	}
	doc, ok := s.history.Undo()
	if ok {
		s.hitIndex = nil
		s.Document.Set(doc)
		s.Selection.Set(s.Selection.Peek().Prune(doc))
		s.prunePointSelections(doc)
	}
	return doc, ok
}

func (s *State) Redo() (timeline.Document, bool) {
	if s == nil || s.history == nil {
		return timeline.Document{}, false
	}
	doc, ok := s.history.Redo()
	if ok {
		s.hitIndex = nil
		s.Document.Set(doc)
		s.Selection.Set(s.Selection.Peek().Prune(doc))
		s.prunePointSelections(doc)
	}
	return doc, ok
}


// cachedHitIndex returns the immutable spatial index for the current document.
// All document edits should go through CommitDocument or ReplaceDocument.
func (s *State) cachedHitIndex(doc timeline.Document) *engine.HitIndex {
	if s.hitIndex==nil { s.hitIndex=engine.BuildHitIndex(doc) }
	return s.hitIndex
}


// prunePointSelections clears selected point/range metadata that no longer
// exists after an edit, undo, redo, or document replacement.
func (s *State) prunePointSelections(doc timeline.Document) {
	if s.AnnotationSelection != nil {
		id, found := s.AnnotationSelection.Peek(), false
		for _, annotation := range doc.Annotations { if annotation.ID == id { found = true; break } }
		if id != "" && !found { s.AnnotationSelection.Set("") }
	}
	if s.MarkerSelection != nil {
		id, found := s.MarkerSelection.Peek(), false
		for _, marker := range doc.Markers { if marker.ID == id { found = true; break } }
		if id != "" && !found { s.MarkerSelection.Set("") }
	}
	if s.TrackSelection != nil {
		id, found := s.TrackSelection.Peek(), false
		for _, track := range doc.Tracks { if track.ID == id { found = true; break } }
		if id != "" && !found { s.TrackSelection.Set("") }
	}
}
