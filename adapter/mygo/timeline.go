// Package mygo provides a native UI adapter for GoTimeline.
package mygo

import (
	"fmt"
	"math"
	"math/big"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/interaction"
	"github.com/liuhengloveyou/gotimeline/timeline"
	"github.com/liuhengloveyou/gotimeline/waveform"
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
	return nil
}

// CommitTransaction records all intermediate changes as one undoable edit.
func (s *State) CommitTransaction() error {
	if s == nil || s.history == nil || s.Document == nil { return fmt.Errorf("gotimeline: state is not initialized") }
	if err := s.history.CommitTransaction(); err != nil { return err }
	doc := s.history.Current()
	s.hitIndex = nil
	s.Document.Set(doc)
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
	}
	return doc, ok
}


// cachedHitIndex returns the immutable spatial index for the current document.
// All document edits should go through CommitDocument or ReplaceDocument.
func (s *State) cachedHitIndex(doc timeline.Document) *engine.HitIndex {
	if s.hitIndex==nil { s.hitIndex=engine.BuildHitIndex(doc) }
	return s.hitIndex
}

// Options configures host notifications from the editor.
type Options struct {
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

// View builds a native custom-painted, interactive timeline editor.
// It supports playhead scrubbing, clip movement, and left/right edge trimming.
func View(state *State, options Options) ui.Element {
	if state == nil || state.Document == nil || state.Viewport == nil || state.TrackScroll == nil || state.Playhead == nil || state.Selection == nil || state.WaveformWidth == nil {
		panic("gotimeline: View requires a non-nil State and signals")
	}

	const (
		rulerHeight = float32(28)
		headerWidth = float32(168)
		trackHeight = float32(72)
		clipTop     = 29.0
		clipHeight  = 34.0
	)
	layout := engine.HitLayout{
		RulerHeight: float64(rulerHeight),
		TrackHeight: float64(trackHeight),
		ClipTop: clipTop,
		ClipHeight: clipHeight,
		EdgeTolerance: 6,
	}

	var gesture *interaction.Gesture
	var fadeDrag *fadeDragState
	var gainDrag *clipGainDragState
	var automationDrag *automationPointDragState
	var automationPointSelection *automationPointRef
	var volumeDrag *trackVolumeDragState
	dragging := false
	marqueeActive := false
	marqueeMoved := false
	var marqueeStartX, marqueeStartY, marqueeCurrentX, marqueeCurrentY float32
	var surfaceWidth, surfaceHeight float32
	var clipboard *editing.Clipboard
	var markerDrag *markerDragState
	var selectedMarkerID string
	var trackReorder *trackReorderDragState
	var trackResize *trackResizeDragState
	var loopRegionDrag *loopRegionDragState

	var waveforms *ui.Async[[]ClipWaveform]
	if options.WaveformProvider != nil {
		waveforms = newWaveformAsync(state, options.WaveformProvider, float64(headerWidth))
	}

	el := ui.Box().
		Style(s.Width(s.Fill), s.Height(260), s.Background(s.Palette.Surface)).
		Focusable()

	el = el.Draw(func(p *ui.Painter, r ui.Rect) {
		surfaceWidth, surfaceHeight = r.W, r.H
		if math.Abs(float64(state.WaveformWidth.Peek()-r.W)) > 1 {
			state.WaveformWidth.Set(r.W)
		}
		doc := state.Document.Peek()
		viewport := state.Viewport.Peek()
		trackScroll := state.TrackScroll.Peek()
		playhead := state.Playhead.Peek()
		selection := state.Selection.Peek()
		waveformByClip := make(map[string]ClipWaveform)
		if waveforms != nil {
			for _, result := range waveforms.Peek() {
				waveformByClip[result.TrackID+"\\x00"+result.ClipID] = result
			}
		}
	
		if gesture != nil {
			if gesture.Mode == interaction.ModeScrub {
				playhead = gesture.Playhead
			}
		}

		p.Fill(r, s.Palette.Surface, 0)
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: headerWidth, H: r.H}, s.Palette.Surface, 0)
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: rulerHeight}, s.Palette.Surface, 0)
		p.Line(r.X+headerWidth, r.Y+rulerHeight, r.X+r.W, r.Y+rulerHeight, 1, s.Palette.Border)
		p.Line(r.X+headerWidth, r.Y, r.X+headerWidth, r.Y+r.H, 1, s.Palette.Border)
		loopEnabled := state.LoopEnabled.Peek()
		loopButton := ui.Rect{X:r.X+headerWidth-56,Y:r.Y+4,W:48,H:20}
		loopColor := s.Palette.TextMuted
		if loopEnabled { loopColor = s.Palette.Success }
		p.Fill(loopButton,loopColor.Alpha(0.16),4)
		p.Border(loopButton,s.Palette.Border,1,4)
		loopLabel := p.ShapeText("LOOP",s.FontSize(9),0)
		p.Text(loopLabel,loopButton.X+9,loopButton.Y+5,loopColor)

		region := state.LoopRegion.Peek()
		if loopRegionDrag != nil { region = loopRegionDrag.Preview }
		if region.Valid() {
			x0, e0 := viewport.XAt(region.Start)
			x1, e1 := viewport.XAt(region.End)
			if e0 == nil && e1 == nil {
				left := r.X+headerWidth+float32(x0)
				right := r.X+headerWidth+float32(x1)
				if right > r.X+headerWidth && left < r.X+r.W {
					left = max(left,r.X+headerWidth)
					right = min(right,r.X+r.W)
					p.Fill(ui.Rect{X:left,Y:r.Y,W:right-left,H:rulerHeight},s.Palette.Accent.Alpha(0.18),0)
					p.Line(r.X+headerWidth+float32(x0),r.Y,r.X+headerWidth+float32(x0),r.Y+r.H,1.5,s.Palette.Accent)
					p.Line(r.X+headerWidth+float32(x1),r.Y,r.X+headerWidth+float32(x1),r.Y+r.H,1.5,s.Palette.Accent)
					p.Fill(ui.Rect{X:r.X+headerWidth+float32(x0)-3,Y:r.Y,W:6,H:rulerHeight},s.Palette.Accent,2)
					p.Fill(ui.Rect{X:r.X+headerWidth+float32(x1)-3,Y:r.Y,W:6,H:rulerHeight},s.Palette.Accent,2)
				}
			}
		}

		step := tickStep(viewport.PixelsPerSecond)
		if first, err := viewport.TimeAt(0); err == nil {
			first = (first / step) * step
			for t := first; ; t += step {
				x, err := viewport.XAt(t)
				if err != nil || x > float64(r.W-headerWidth) { break }
				if x >= 0 {
					px := r.X + headerWidth + float32(x)
					p.Line(px, r.Y+rulerHeight-7, px, r.Y+rulerHeight, 1, s.Palette.TextMuted)
					label := p.ShapeText(formatTime(t), s.FontSize(10), 0)
					p.Text(label, px+3, r.Y+5, s.Palette.TextMuted)
				}
				if t > timeline.Time(math.MaxInt64)-step { break }
			}
		}

		hitIndex:=state.cachedHitIndex(doc)
		visibleStart,visibleEnd,visibleErr:=viewport.VisibleRange(0,float64(r.W-headerWidth))
		firstTrack:=trackIndexAtY(doc,rulerHeight,trackScroll,rulerHeight,trackResize)
		if firstTrack<0 { firstTrack=0 }
		if firstTrack>len(doc.Tracks) { firstTrack=len(doc.Tracks) }
		trackY:=r.Y+rulerHeight-trackScroll
		for i:=0;i<firstTrack;i++ { trackY+=trackHeightFor(doc,i,trackResize) }
		for i:=firstTrack;i<len(doc.Tracks);i++ {
			track:=doc.Tracks[i]
			y:=trackY
			rowHeight:=trackHeightFor(doc,i,trackResize)
			trackY+=rowHeight
			if y>=r.Y+r.H { break }
			if y+rowHeight<r.Y { continue }
			p.Line(r.X, y, r.X+r.W, y, 1, s.Palette.Border)
			labelColor := s.Palette.Text
			if track.Muted || track.Locked {
				labelColor = s.Palette.TextMuted
			}
			label := p.ShapeText(track.Name, s.FontSize(11), 0)
			p.Text(label, r.X+8, y+7, labelColor)
			volume := track.Volume
			if volumeDrag != nil && volumeDrag.TrackID == track.ID {
				volume = volumeDrag.Preview
			}
			drawTrackVolume(p, volume, r.X+8, y+31, r.X+60, r.X+65, s.Palette.Accent, s.Palette.TextMuted)
			pan := track.Pan
			if volumeDrag != nil && volumeDrag.TrackID == track.ID && volumeDrag.IsPan { pan = volumeDrag.Preview }
			drawTrackPan(p, pan, r.X+8, y+54, r.X+60, r.X+65, s.Palette.Accent, s.Palette.TextMuted)
			controlButton := func(x float32, glyph string, active bool, activeColor s.Color) {
				rect := ui.Rect{X: r.X+x, Y: y+5, W: 16, H: 18}
				fill, fg := s.Palette.Surface, s.Palette.TextMuted
				if active { fill, fg = activeColor.Alpha(0.22), activeColor }
				p.Fill(rect, fill, 4)
				p.Border(rect, s.Palette.Border, 1, 4)
				shaped := p.ShapeText(glyph, s.FontSize(9), 0)
				p.Text(shaped, rect.X+5, rect.Y+3, fg)
			}
			controlButton(headerWidth-22, "M", track.Muted, s.Palette.Accent)
			controlButton(headerWidth-42, "L", track.Locked, s.Palette.Warning)
			controlButton(headerWidth-62, "S", track.Solo, s.Palette.Success)
			controlButton(headerWidth-82, "H", track.Hidden, s.Palette.TextMuted)
			if track.Hidden { continue }
			visibleClips:=[]timeline.Clip(nil)
			if visibleErr==nil { visibleClips=hitIndex.VisibleClips(track.ID,visibleStart,visibleEnd) }
			visibleIDs:=make(map[string]bool,len(visibleClips))
			for _,clip:=range visibleClips { visibleIDs[clip.ID]=true }
			if gesture!=nil {
				if gesture.TrackID==track.ID && gesture.ClipID!="" && !visibleIDs[gesture.ClipID] {
					if clip,ok:=hitIndex.Clip(track.ID,gesture.ClipID);ok { visibleClips=append(visibleClips,clip);visibleIDs[clip.ID]=true }
				}
				for _,preview:=range gesture.MultiClips {
					if preview.Ref.TrackID==track.ID && !visibleIDs[preview.Ref.ClipID] {
						if clip,ok:=hitIndex.Clip(track.ID,preview.Ref.ClipID);ok { visibleClips=append(visibleClips,clip);visibleIDs[clip.ID]=true }
					}
				}
			}
			for _, clip := range visibleClips {
				start, end := clip.Start, timeline.Time(0)
				var err error
				end, err = clip.End()
				if err != nil { continue }
				if gesture != nil {
					if previewStart, previewEnd, ok := gesture.PreviewFor(track.ID, clip.ID); ok {
						start, end = previewStart, previewEnd
					}
				}
				x0, err0 := viewport.XAt(start)
				x1, err1 := viewport.XAt(end)
				if err0 != nil || err1 != nil || x1 < 0 || x0 > float64(r.W-headerWidth) { continue }
				left := max(r.X+headerWidth, r.X+headerWidth+float32(x0))
				right := min(r.X+r.W, r.X+headerWidth+float32(x1))
				if right <= left { continue }
				rect := ui.Rect{X: left, Y: y+float32(clipTop), W: right-left, H: float32(clipHeight)}
				fill := s.Palette.Accent.Alpha(0.24)
				border := s.Palette.Accent
				if track.Muted || track.Locked || clip.Muted {
					fill = s.Palette.TextMuted.Alpha(0.10)
					border = s.Palette.TextMuted
				}
				if selection.Contains(editing.ClipRef{TrackID: track.ID, ClipID: clip.ID}) {
					if track.Muted || clip.Muted {
						fill = s.Palette.TextMuted.Alpha(0.20)
					} else {
						fill = s.Palette.Accent.Alpha(0.42)
					}
					border = s.Palette.Text
				}
				p.Fill(rect, fill, 4)
				p.Border(rect, border, 1.5, 4)
				fadeIn, fadeOut := clip.FadeIn, clip.FadeOut
				if fadeDrag != nil && fadeDrag.TrackID == track.ID && fadeDrag.ClipID == clip.ID {
					fadeIn, fadeOut = fadeDrag.PreviewIn, fadeDrag.PreviewOut
				}
				drawClipFades(p, viewport, start, end, fadeIn, fadeOut, rect, r.X+headerWidth, s.Palette.Text, selection.Contains(editing.ClipRef{TrackID: track.ID, ClipID: clip.ID}) || (fadeDrag != nil && fadeDrag.TrackID == track.ID && fadeDrag.ClipID == clip.ID))
				points := clip.GainEnvelope
				if automationDrag != nil && automationDrag.Ref.TrackID == track.ID && automationDrag.Ref.ClipID == clip.ID {
					points = append([]timeline.AutomationPoint(nil), clip.GainEnvelope...)
					if automationDrag.Ref.Index >= 0 && automationDrag.Ref.Index < len(points) { points[automationDrag.Ref.Index] = automationDrag.Preview }
				}
				if len(points) > 0 && (selection.Contains(editing.ClipRef{TrackID: track.ID, ClipID: clip.ID}) || automationDrag != nil && automationDrag.Ref.TrackID == track.ID && automationDrag.Ref.ClipID == clip.ID) {
					drawClipGainEnvelope(p, viewport, clip, rect, r.X+headerWidth, points, s.Palette.Warning)
				} else {
					gain := clip.Gain
					if gainDrag != nil && gainDrag.TrackID == track.ID && gainDrag.ClipID == clip.ID { gain = gainDrag.Preview }
					if selection.Contains(editing.ClipRef{TrackID: track.ID, ClipID: clip.ID}) || gainDrag != nil && gainDrag.TrackID == track.ID && gainDrag.ClipID == clip.ID {
						drawClipGain(p, rect, r.X+headerWidth+float32((x0+x1)/2), gain, s.Palette.Warning)
					}
				}

				if !track.Muted && !clip.Muted && waveforms != nil {
					if result, ok := waveformByClip[track.ID+"\\x00"+clip.ID]; ok && result.Err == "" {
						if media, found := mediaByID(doc, clip.MediaID); found {
							drawClipWaveform(p, viewport, clip, start, media.SampleRate, result.Block, rect, r.X+headerWidth, s.Palette.TextMuted.Alpha(0.9))
						}
					}
				}
				name := p.ShapeText(clip.ID, s.FontSize(10), 0)
				p.Text(name, left+6, y+29, s.Palette.Text)
			}
			borderColor:=s.Palette.Border
			borderWidth:=float32(1)
			if trackResize!=nil && trackResize.TrackID==track.ID { borderColor=s.Palette.Accent; borderWidth=2 }
			p.Line(r.X,y+rowHeight,r.X+r.W,y+rowHeight,borderWidth,borderColor)
		}

		if trackReorder!=nil {
			targetY:=r.Y+trackTopFor(doc,trackReorder.TargetIndex,trackScroll,rulerHeight,trackResize)
			p.Line(r.X,targetY,r.X+r.W,targetY,2,s.Palette.Accent)
		}

		for _, marker := range doc.Markers {
			position:=marker.Position
			if markerDrag!=nil && markerDrag.ID==marker.ID { position=markerDrag.Preview }
			x,err:=viewport.XAt(position)
			if err!=nil || x<0 || x>float64(r.W-headerWidth) { continue }
			px:=r.X+headerWidth+float32(x)
			lineWidth:=float32(1)
			handleSize:=float32(6)
			if selectedMarkerID==marker.ID { lineWidth=2; handleSize=8 }
			p.Line(px,r.Y+rulerHeight,px,r.Y+r.H,lineWidth,s.Palette.Warning.Alpha(0.75))
			p.Fill(ui.Rect{X:px-handleSize/2,Y:r.Y+2,W:handleSize,H:handleSize},s.Palette.Warning,2)
			labelText:=marker.Name
			if labelText=="" { labelText=marker.ID }
			label:=p.ShapeText(labelText,s.FontSize(9),0)
			p.Text(label,px+4,r.Y+4,s.Palette.Warning)
		}

		if marqueeActive && marqueeMoved {
			left := min(marqueeStartX, marqueeCurrentX)
			top := min(marqueeStartY, marqueeCurrentY)
			width := float32(math.Abs(float64(marqueeCurrentX - marqueeStartX)))
			height := float32(math.Abs(float64(marqueeCurrentY - marqueeStartY)))
			selectionRect := ui.Rect{X: r.X + headerWidth + left, Y: r.Y + top, W: width, H: height}
			p.Fill(selectionRect, s.Palette.Accent.Alpha(0.14), 2)
			p.Border(selectionRect, s.Palette.Accent, 1, 2)
		}

		px, err := viewport.XAt(playhead)
		if err == nil && px >= 0 && px <= float64(r.W-headerWidth) {
			x := r.X + headerWidth + float32(px)
			p.Line(x, r.Y, x, r.Y+r.H, 1.5, s.Palette.Accent)
			p.Fill(ui.Rect{X: x - 4, Y: r.Y, W: 8, H: 8}, s.Palette.Accent, 2)
		}
	})

	el = el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 { return }
			automationPointSelection = nil
			selectedMarkerID = ""
			doc := state.Document.Peek()
			if ev.X >= headerWidth && ev.Y <= rulerHeight {
				viewport := state.Viewport.Peek()
				at, timeErr := viewport.TimeAt(float64(ev.X-headerWidth))
				if timeErr == nil {
					if at < 0 { at = 0 }
					current := state.LoopRegion.Peek()
					mode := loopRegionDragMode(0)
					if current.Valid() {
						x0, e0 := viewport.XAt(current.Start)
						x1, e1 := viewport.XAt(current.End)
						x := float64(ev.X-headerWidth)
						if e0 == nil && math.Abs(x-x0) <= 7 { mode = loopRegionResizeStart
						} else if e1 == nil && math.Abs(x-x1) <= 7 { mode = loopRegionResizeEnd
						} else if ev.Mods&ui.Shift != 0 && e0 == nil && e1 == nil && x > x0 && x < x1 { mode = loopRegionMove }
					}
					if mode == 0 && ev.Mods&ui.Shift != 0 { mode = loopRegionCreate }
					if mode != 0 {
						drag := &loopRegionDragState{Mode:mode,Anchor:at,Original:current,Preview:current,HasOriginal:current.Valid()}
						if mode == loopRegionCreate { drag.Preview = timeline.TimeRange{Start:at,End:at+1} }
						loopRegionDrag = drag
						dragging = true
						gesture = nil
						el.Repaint()
						return
					}
				}
			}
			if ev.X < headerWidth {
				if ev.Y < rulerHeight {
					if ev.X >= headerWidth-60 && state.LoopRegion.Peek().Valid() {
						next := !state.LoopEnabled.Peek()
						state.LoopEnabled.Set(next)
						if options.OnLoopEnabledChange != nil { options.OnLoopEnabledChange(next) }
						el.Repaint()
					}
					return
				}
				scrollY:=state.TrackScroll.Peek()
				if resizeIndex:=trackIndexNearBottom(doc,ev.Y,scrollY,rulerHeight,5);resizeIndex>=0 {
					height:=effectiveTrackHeight(doc.Tracks[resizeIndex])
					trackResize=&trackResizeDragState{TrackID:doc.Tracks[resizeIndex].ID,Index:resizeIndex,Original:height,Preview:height}
					dragging=true
					gesture=nil
					el.Repaint()
					return
				}
				trackIndex := trackIndexAtY(doc,ev.Y,scrollY,rulerHeight,nil)
				if trackIndex < 0 || trackIndex >= len(doc.Tracks) { return }
				rowY := trackTopFor(doc,trackIndex,scrollY,rulerHeight,nil)
				if ev.X>65 && ev.X<headerWidth-84 {
					trackReorder=&trackReorderDragState{TrackID:doc.Tracks[trackIndex].ID,SourceIndex:trackIndex,TargetIndex:trackIndex}
					dragging=true
					gesture=nil
					el.Repaint()
					return
				}
				if ev.X >= 8 && ev.X <= 60 && ev.Y >= rowY+25 && ev.Y <= rowY+39 {
					track := doc.Tracks[trackIndex]
					volumeDrag = &trackVolumeDragState{TrackID: track.ID, Original: track.Volume, Preview: track.Volume}
					dragging, gesture, fadeDrag = true, nil, nil
					el.Repaint()
					return
				}
				if ev.X >= 8 && ev.X <= 60 && ev.Y >= rowY+46 && ev.Y <= rowY+62 {
					track := doc.Tracks[trackIndex]
					volumeDrag = &trackVolumeDragState{TrackID: track.ID, Original: track.Pan, Preview: track.Pan, IsPan: true}
					dragging, gesture, fadeDrag = true, nil, nil
					el.Repaint()
					return
				}
				trackID := doc.Tracks[trackIndex].ID
				if ev.X >= headerWidth-84 && ev.X < headerWidth-64 {
					updated, err := editing.SetTrackHidden(doc, trackID, !doc.Tracks[trackIndex].Hidden)
					if err == nil && state.CommitDocument(updated) == nil {
						if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
						el.Repaint()
					}
					return
				}
				if ev.X >= headerWidth-64 && ev.X < headerWidth-44 {
					updated, err := editing.SetTrackSolo(doc, trackID, !doc.Tracks[trackIndex].Solo)
					if err == nil && state.CommitDocument(updated) == nil {
						if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
						el.Repaint()
					}
					return
				}
				if ev.X >= headerWidth-44 && ev.X < headerWidth-24 {
					updated, lockErr := editing.SetTrackLocked(doc, trackID, !doc.Tracks[trackIndex].Locked)
					if lockErr == nil && state.CommitDocument(updated) == nil {
						if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
						el.Repaint()
					}
					return
				}
				if ev.X < headerWidth-24 || ev.X > headerWidth-4 {
					return
				}
				updated, muteErr := editing.SetTrackMuted(doc, trackID, !doc.Tracks[trackIndex].Muted)
				if muteErr == nil {
					if err := state.CommitDocument(updated); err == nil {
						if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
						el.Repaint()
					}
				}
				return
			}
			layout.TrackHeights=trackHeightList(doc)
			pointerX := ev.X - headerWidth
			if hit,ok:=hitTimelineMarker(doc,float64(pointerX),state.Viewport.Peek());ok {
				selectedMarkerID=hit.ID
				if ev.Mods&ui.Cmd!=0 {
					markerDrag=nil
					dragging=false
					gesture=nil
					el.Repaint()
					return
				}
				markerDrag=hit
				dragging=true
				gesture=nil
				fadeDrag=nil
				gainDrag=nil
				automationDrag=nil
				el.Repaint()
				return
			}
			if hit, ok := hitAutomationPoint(doc, state.Selection.Peek(), state.Viewport.Peek(), pointerX, ev.Y, state.TrackScroll.Peek(), rulerHeight, trackHeight, clipTop, clipHeight); ok {
				automationPointSelection = &hit.Ref
				if ev.Mods&ui.Cmd != 0 && ev.Mods&ui.Shift != 0 {
					for _, track := range doc.Tracks {
						if track.ID != hit.Ref.TrackID { continue }
						for _, clip := range track.Clips {
							if clip.ID != hit.Ref.ClipID { continue }
							points := append([]timeline.AutomationPoint(nil), clip.GainEnvelope...)
							if points[hit.Ref.Index].Curve == timeline.AutomationLinear { points[hit.Ref.Index].Curve = timeline.AutomationHold } else { points[hit.Ref.Index].Curve = timeline.AutomationLinear }
							if updated, err := editing.SetClipGainEnvelope(doc, track.ID, clip.ID, points); err == nil && state.CommitDocument(updated) == nil {
								if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
							}
						}
					}
					el.Repaint()
					return
				}
				automationDrag = hit
				dragging, gesture, fadeDrag, gainDrag = true, nil, nil, nil
				el.Repaint()
				return
			}
			if ev.Mods&ui.Cmd != 0 && ev.Mods&ui.Shift != 0 {
				at, timeErr := state.Viewport.Peek().TimeAt(float64(pointerX))
				trackIndex := trackIndexAtY(doc,ev.Y,state.TrackScroll.Peek(),rulerHeight,nil)
				if timeErr == nil && trackIndex >= 0 && trackIndex < len(doc.Tracks) {
					track := doc.Tracks[trackIndex]
					rowY := trackTopFor(doc,trackIndex,state.TrackScroll.Peek(),rulerHeight,nil)
					if !track.Hidden && !track.Locked && ev.Y >= rowY+float32(clipTop) && ev.Y <= rowY+float32(clipTop+clipHeight) {
						for _, clip := range track.Clips {
							ref := editing.ClipRef{TrackID:track.ID,ClipID:clip.ID}
							end, endErr := clip.End()
							if !state.Selection.Peek().Contains(ref) || endErr != nil || at <= clip.Start || at >= end { continue }
							point := timeline.AutomationPoint{Offset:at-clip.Start,Value:clipGainFromY(float64(ev.Y),float64(rowY+float32(clipTop)),float64(clipHeight)),Curve:timeline.AutomationLinear}
							if updated, err := editing.InsertClipGainPoint(doc,track.ID,clip.ID,point); err == nil && state.CommitDocument(updated) == nil {
								index := 0
								for _, updatedTrack := range updated.Tracks {
									if updatedTrack.ID != track.ID { continue }
									for _, updatedClip := range updatedTrack.Clips {
										if updatedClip.ID != clip.ID { continue }
										for i, existing := range updatedClip.GainEnvelope {
											if existing.Offset == point.Offset { index = i; break }
										}
									}
								}
								automationPointSelection = &automationPointRef{TrackID:track.ID,ClipID:clip.ID,Index:index}
								if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
							}
							el.Repaint()
							return
						}
					}
				}
			}
			automationPointSelection = nil
			if hit, ok := hitClipGainHandle(doc, state.Selection.Peek(), state.Viewport.Peek(), pointerX, ev.Y, state.TrackScroll.Peek(), rulerHeight, trackHeight, clipTop, clipHeight); ok {
				gainDrag = hit
				dragging, gesture, fadeDrag = true, nil, nil
				el.Repaint()
				return
			}
			if hit, ok := hitFadeHandle(doc, state.Selection.Peek(), state.Viewport.Peek(), pointerX, ev.Y, state.TrackScroll.Peek(),
				rulerHeight, trackHeight, clipTop, clipHeight); ok {
					fadeDrag = hit
					dragging = true
					gesture = nil
					el.Repaint()
					return
				}
			hitY := ev.Y
			if hitY >= rulerHeight { hitY += state.TrackScroll.Peek() }
			g, err := interaction.BeginIndexed(doc, state.cachedHitIndex(doc), state.Viewport.Peek(), layout, float64(pointerX), float64(hitY))
			if err != nil { return }
			if g.ClipID == "" {
				if g.Mode == interaction.ModeIdle && ev.Y >= float32(layout.RulerHeight) {
					marqueeActive, marqueeMoved = true, false
					marqueeStartX, marqueeStartY = pointerX, ev.Y
					marqueeCurrentX, marqueeCurrentY = pointerX, ev.Y
					gesture, dragging = nil, true
					return
				}
				if g.Mode == interaction.ModeIdle { return }
			} else {
				ref := editing.ClipRef{TrackID: g.TrackID, ClipID: g.ClipID}
				current := state.Selection.Peek()
				var selected editing.Selection
				var selectErr error
				switch {
				case ev.Mods&ui.Cmd != 0:
					selected, selectErr = current.Toggle(doc, ref)
				case ev.Mods&ui.Shift != 0 && current.HasAnchor:
					selected, selectErr = current.SelectRange(doc, current.Anchor, ref)
				case current.Contains(ref):
					selected = current
				default:
					selected, selectErr = current.Select(doc, ref)
				}
				if selectErr == nil {
					setSelection(state, options, selected)
					if !selected.Contains(ref) {
						g = interaction.Gesture{Mode: interaction.ModeIdle}
					} else if (g.Mode == interaction.ModeMove || g.Mode == interaction.ModeTrimStart || g.Mode == interaction.ModeTrimEnd) && len(selected.Clips) > 1 {
						if grouped, groupErr := interaction.BeginSelectedIndexed(doc, state.cachedHitIndex(doc), state.Viewport.Peek(), layout, float64(pointerX), float64(hitY), selected); groupErr == nil {
							g = grouped
						} else {
							g = interaction.Gesture{Mode: interaction.ModeIdle}
						}
					}
				}
			}
			gesture, dragging = &g, true
		case ui.PointerMove:
			if loopRegionDrag != nil {
				at, err := state.Viewport.Peek().TimeAt(float64(ev.X-headerWidth))
				if err == nil {
					if at < 0 { at = 0 }
					updateLoopRegionDrag(loopRegionDrag,at)
				}
				el.Repaint()
				return
			}
			if marqueeActive {
				marqueeCurrentX, marqueeCurrentY = ev.X-headerWidth, ev.Y
				if math.Abs(float64(marqueeCurrentX-marqueeStartX)) >= 3 || math.Abs(float64(marqueeCurrentY-marqueeStartY)) >= 3 {
					marqueeMoved = true
				}
				el.Repaint()
				return
			}
			if trackResize!=nil {
				doc:=state.Document.Peek()
				rowY:=trackTopFor(doc,trackResize.Index,state.TrackScroll.Peek(),rulerHeight,nil)
				trackResize.Preview=clampTrackHeight(ev.Y-rowY)
				el.Repaint()
				return
			}
			if trackReorder!=nil {
				target:=trackIndexAtY(state.Document.Peek(),ev.Y,state.TrackScroll.Peek(),rulerHeight,nil)
				if target<0 { target=0 }
				if target>=len(state.Document.Peek().Tracks) { target=len(state.Document.Peek().Tracks)-1 }
				trackReorder.TargetIndex=target
				el.Repaint()
				return
			}
			if markerDrag!=nil {
				if at,err:=state.Viewport.Peek().TimeAt(float64(ev.X-headerWidth));err==nil {
					if at<0 { at=0 }
					markerDrag.Preview=at
				}
				el.Repaint()
				return
			}
			if volumeDrag != nil {
				if volumeDrag.IsPan { volumeDrag.Preview = trackPanFromX(float64(ev.X), 8, 52) } else { volumeDrag.Preview = trackVolumeFromX(float64(ev.X), 8, 52) }
				el.Repaint()
				return
			}
			if automationDrag != nil {
				updateAutomationPointPreview(automationDrag,state.Viewport.Peek(),ev.X-headerWidth,ev.Y,state.Document.Peek())
				el.Repaint()
				return
			}
			if gainDrag != nil {
				updateClipGainPreview(gainDrag, ev.Y)
				el.Repaint()
				return
			}
			if fadeDrag != nil {
				updateFadePreview(fadeDrag, state.Document.Peek(), state.Viewport.Peek(), float64(ev.X-headerWidth))
				el.Repaint()
				return
			}
			if !dragging || gesture == nil { return }
			viewport := state.Viewport.Peek()
			candidates := snapCandidates(state.Document.Peek(), state.Playhead.Peek(), gesture)
			if options.GridInterval > 0 {
				if pointerTime, err := viewport.TimeAt(float64(ev.X-headerWidth)); err == nil {
					if gridAt, ok := gridSnapAnchor(gesture, pointerTime); ok {
						candidates = append(candidates, engine.GridSnapCandidates(gridAt, options.GridInterval)...)
					}
				}
			}
			snapPixels := options.SnapPixels
			if snapPixels == 0 { snapPixels = 8 }
			tolerance := engine.PixelsToTolerance(snapPixels, viewport.PixelsPerSecond)
			if snapPixels < 0 { tolerance = 0 }
			if err := gesture.Update(viewport, float64(ev.X-headerWidth), candidates, tolerance); err != nil { return }
			el.Repaint()
		case ui.PointerRelease:
			if loopRegionDrag != nil {
				drag := loopRegionDrag
				loopRegionDrag = nil
				dragging = false
				if drag.Preview.Valid() {
					state.LoopRegion.Set(drag.Preview)
					if options.OnLoopRegionChange != nil { options.OnLoopRegionChange(drag.Preview) }
				} else if drag.HasOriginal {
					state.LoopRegion.Set(drag.Original)
				} else {
					state.LoopRegion.Set(timeline.TimeRange{})
				}
				el.Repaint()
				return
			}
			if marqueeActive {
				if marqueeMoved {
					doc := state.Document.Peek()
					viewport := state.Viewport.Peek()
					left := min(marqueeStartX, marqueeCurrentX)
					right := max(marqueeStartX, marqueeCurrentX)
					top := min(marqueeStartY, marqueeCurrentY)
					bottom := max(marqueeStartY, marqueeCurrentY)
					startTime, startErr := viewport.TimeAt(float64(left))
					endTime, endErr := viewport.TimeAt(float64(right))
					if startErr == nil && endErr == nil {
						if startTime < 0 { startTime = 0 }
						if endTime < 0 { endTime = 0 }
						scrollY := float64(state.TrackScroll.Peek())
						firstTrack := trackIndexAtY(doc,float32(top),float32(scrollY),rulerHeight,nil)
						lastTrack := trackIndexAtY(doc,float32(math.Max(float64(top),float64(bottom)-0.01)),float32(scrollY),rulerHeight,nil)
						if firstTrack < 0 { firstTrack = 0 }
						if lastTrack >= len(doc.Tracks) { lastTrack = len(doc.Tracks)-1 }
						trackIDs := make([]string, 0)
						for i := firstTrack; i <= lastTrack && i < len(doc.Tracks); i++ {
							if i >= 0 { trackIDs = append(trackIDs, doc.Tracks[i].ID) }
						}
						if selected, err := (editing.Selection{}).SelectInRegion(doc, startTime, endTime, trackIDs); err == nil {
							setSelection(state, options, selected)
						}
					}
				} else {
					setSelection(state, options, editing.Selection{})
				}
				marqueeActive, marqueeMoved, dragging = false, false, false
				el.Repaint()
				return
			}
			if trackResize!=nil {
				drag:=trackResize
				trackResize=nil
				dragging=false
				if drag.Preview!=drag.Original {
					if updated,err:=editing.SetTrackHeight(state.Document.Peek(),drag.TrackID,float64(drag.Preview));err==nil && state.CommitDocument(updated)==nil {
						maxScroll:=math.Max(0,float64(totalTrackHeight(updated,nil))-float64(surfaceHeight-rulerHeight))
						if float64(state.TrackScroll.Peek())>maxScroll { state.TrackScroll.Set(float32(maxScroll)) }
						if options.OnDocumentChange!=nil { options.OnDocumentChange(updated) }
					}
				}
				el.Repaint()
				return
			}
			if trackReorder!=nil {
				drag:=trackReorder
				trackReorder=nil
				dragging=false
				if drag.TargetIndex!=drag.SourceIndex {
					if updated,err:=editing.MoveTrack(state.Document.Peek(),drag.TrackID,drag.TargetIndex);err==nil && state.CommitDocument(updated)==nil {
						if options.OnDocumentChange!=nil { options.OnDocumentChange(updated) }
					}
				}
				el.Repaint()
				return
			}
			if markerDrag!=nil {
				drag:=markerDrag
				markerDrag=nil
				dragging=false
				if drag.Preview!=drag.Original {
					if updated,err:=editing.MoveMarker(state.Document.Peek(),drag.ID,drag.Preview);err==nil && state.CommitDocument(updated)==nil {
						if options.OnDocumentChange!=nil { options.OnDocumentChange(updated) }
					}
				}
				el.Repaint()
				return
			}
			if volumeDrag != nil {
				drag := volumeDrag
				volumeDrag, dragging = nil, false
				if math.Abs(drag.Preview-drag.Original) > 1e-9 {
					var updated timeline.Document
					var err error
					if drag.IsPan { updated, err = editing.SetTrackPan(state.Document.Peek(), drag.TrackID, drag.Preview) } else { updated, err = editing.SetTrackVolume(state.Document.Peek(), drag.TrackID, drag.Preview) }
					if err == nil {
						if err := state.CommitDocument(updated); err == nil && options.OnDocumentChange != nil {
							options.OnDocumentChange(updated)
						}
					}
				}
				el.Repaint()
				return
			}
			if automationDrag != nil {
				drag := automationDrag
				automationDrag, dragging = nil, false
				if drag.Preview != drag.Original {
					if updated, err := editing.MoveClipGainPoint(state.Document.Peek(),drag.Ref.TrackID,drag.Ref.ClipID,drag.Ref.Index,drag.Preview.Offset,drag.Preview.Value); err == nil && state.CommitDocument(updated) == nil {
						if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
					}
				}
				el.Repaint()
				return
			}
			if gainDrag != nil {
				drag := gainDrag
				gainDrag, dragging = nil, false
				if math.Abs(drag.Preview-drag.Original) > 1e-9 {
					if updated, err := editing.SetClipGain(state.Document.Peek(), drag.TrackID, drag.ClipID, drag.Preview); err == nil {
						if err := state.CommitDocument(updated); err == nil && options.OnDocumentChange != nil {
							options.OnDocumentChange(updated)
						}
					}
				}
				el.Repaint()
				return
			}
			if fadeDrag != nil {
				drag := fadeDrag
				fadeDrag, dragging = nil, false
				if drag.PreviewIn != drag.OriginalIn || drag.PreviewOut != drag.OriginalOut {
					if updated, err := editing.SetClipFades(state.Document.Peek(), drag.TrackID, drag.ClipID, drag.PreviewIn, drag.PreviewOut); err == nil {
						if err := state.CommitDocument(updated); err == nil && options.OnDocumentChange != nil {
							options.OnDocumentChange(updated)
						}
					}
				}
				el.Repaint()
				return
			}
			if !dragging || gesture == nil { return }
			updated, playhead, hasPlayhead, err := gesture.Commit(state.Document.Peek())
			if err == nil {
				if hasPlayhead {
					state.Playhead.Set(playhead)
					if options.OnPlayheadChange != nil { options.OnPlayheadChange(playhead) }
				} else if gesture.Mode != interaction.ModeIdle &&
					(gesture.PreviewStart != gesture.OriginalStart || gesture.PreviewEnd != gesture.OriginalEnd) {
					if commitErr := state.CommitDocument(updated); commitErr == nil {
						setSelection(state, options, state.Selection.Peek().Prune(updated))
						if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
					}
				}
			}
			gesture, dragging = nil, false
			el.Repaint()
		case ui.PointerCancel:
			if loopRegionDrag != nil {
				if loopRegionDrag.HasOriginal { state.LoopRegion.Set(loopRegionDrag.Original) } else { state.LoopRegion.Set(timeline.TimeRange{}) }
				loopRegionDrag = nil
			}
			trackResize = nil
			trackReorder = nil
			markerDrag = nil
			volumeDrag = nil
			gainDrag = nil
			automationDrag = nil
			fadeDrag = nil
			gesture, dragging = nil, false
			marqueeActive, marqueeMoved = false, false
			el.Repaint()
		}
	})

	el = el.OnScroll(func(ev ui.ScrollEvent) bool {
		dx, dy := ev.Distance()
		if dx == 0 && dy == 0 {
			return false
		}

		// Ctrl/Cmd + wheel zooms around the pointer; ordinary wheel and
		// touchpad gestures pan horizontally and scroll track rows vertically.
		if ev.Mods&(ui.Ctrl|ui.Super) != 0 && dy != 0 {
			bodyWidth := math.Max(1, float64(surfaceWidth-headerWidth))
			anchorX := math.Max(0, math.Min(float64(ev.X-headerWidth), bodyWidth))
			scale := state.Viewport.Peek().PixelsPerSecond * math.Exp(float64(-dy)*0.002)
			scale = math.Max(5, math.Min(scale, 2000))
			if next, err := state.Viewport.Peek().ZoomAt(anchorX, scale); err == nil {
				state.Viewport.Set(next)
			}
			return true
		}

		panX := float64(dx)
		if ev.Mods&ui.Shift != 0 && panX == 0 {
			panX = float64(dy)
			dy = 0
		}
		if panX != 0 {
			if next, err := state.Viewport.Peek().PanPixels(panX); err == nil {
				state.Viewport.Set(next)
			}
		}
		if dy != 0 {
			maxScroll := math.Max(0, float64(totalTrackHeight(state.Document.Peek(),nil))-float64(surfaceHeight-rulerHeight))
			next := math.Max(0, math.Min(float64(state.TrackScroll.Peek())+float64(dy), maxScroll))
			state.TrackScroll.Set(float32(next))
		}
		return true
	})

	fitSelection := func() {
		doc:=state.Document.Peek()
		start,end,ok,err:=state.Selection.Peek().Bounds(doc)
		if err!=nil || !ok { return }
		fitTimelineRange(state, start, end, float64(surfaceWidth-headerWidth))
	}
	fitAll := func() {
		doc:=state.Document.Peek()
		selection:=(editing.Selection{}).SelectAll(doc)
		start,end,ok,err:=selection.Bounds(doc)
		if err!=nil || !ok { return }
		fitTimelineRange(state,start,end,float64(surfaceWidth-headerWidth))
	}
	splitSelectedAtPlayhead := func() {
		selection:=state.Selection.Peek()
		if len(selection.Clips)==0 { return }
		updated,created,err:=splitSelectedAt(state.Document.Peek(),selection.Clips,state.Playhead.Peek())
		if err!=nil { return }
		if err:=state.CommitDocument(updated);err!=nil { return }
		next:=selection.Prune(updated)
		for _,ref:=range created {
			if selected,err:=next.Add(updated,ref);err==nil { next=selected }
		}
		setSelection(state,options,next)
		if options.OnDocumentChange!=nil { options.OnDocumentChange(updated) }
		el.Repaint()
	}
	selectAll := func() {
		selection:=(editing.Selection{}).SelectAll(state.Document.Peek())
		setSelection(state,options,selection)
		el.Repaint()
	}
	clearSelection := func() {
		setSelection(state,options,editing.Selection{})
		el.Repaint()
	}
	nudgeSelected := func(delta timeline.Time) {
		selection:=state.Selection.Peek()
		if len(selection.Clips)==0 { return }
		updated,err:=editing.MoveClips(state.Document.Peek(),selection.Clips,delta)
		if err!=nil { return }
		if err:=state.CommitDocument(updated);err!=nil { return }
		if options.OnDocumentChange!=nil { options.OnDocumentChange(updated) }
		el.Repaint()
	}
	nudgeLeft := func() { nudgeSelected(-10*timeline.Millisecond) }
	nudgeRight := func() { nudgeSelected(10*timeline.Millisecond) }
	nudgeLeftLarge := func() { nudgeSelected(-timeline.Second) }
	nudgeRightLarge := func() { nudgeSelected(timeline.Second) }
	playPause := func() {
		if options.OnPlayPause!=nil { options.OnPlayPause() }
	}
	toggleLoop := func() {
		if !state.LoopRegion.Peek().Valid() { return }
		next := !state.LoopEnabled.Peek()
		state.LoopEnabled.Set(next)
		if options.OnLoopEnabledChange != nil { options.OnLoopEnabledChange(next) }
	}
	clearLoopRegion := func() {
		state.LoopRegion.Set(timeline.TimeRange{})
		state.LoopEnabled.Set(false)
		if options.OnLoopRegionChange != nil { options.OnLoopRegionChange(timeline.TimeRange{}) }
		if options.OnLoopEnabledChange != nil { options.OnLoopEnabledChange(false) }
		el.Repaint()
	}
	addMarkerAtPlayhead := func() {
		doc:=state.Document.Peek()
		id:=nextTimelineMarkerID(doc)
		updated,err:=editing.AddMarker(doc,timeline.Marker{ID:id,Position:state.Playhead.Peek(),Name:id})
		if err!=nil { return }
		if err:=state.CommitDocument(updated);err!=nil { return }
		selectedMarkerID=id
		if options.OnDocumentChange!=nil { options.OnDocumentChange(updated) }
		el.Repaint()
	}
	copySelected := func() {
		selection:=state.Selection.Peek()
		if len(selection.Clips)==0 { return }
		copied,err:=editing.CopyClips(state.Document.Peek(),selection.Clips)
		if err==nil { clipboard=&copied }
	}
	cutSelected := func() {
		selection:=state.Selection.Peek()
		if len(selection.Clips)==0 { return }
		updated,copied,err:=editing.CutClips(state.Document.Peek(),selection.Clips)
		if err!=nil || state.CommitDocument(updated)!=nil { return }
		clipboard=&copied
		setSelection(state,options,editing.Selection{})
		if options.OnDocumentChange!=nil { options.OnDocumentChange(updated) }
		el.Repaint()
	}
	pasteClipboard := func() {
		if clipboard==nil { return }
		updated,refs,err:=pasteTimelineClipboard(state.Document.Peek(),*clipboard,state.Playhead.Peek())
		if err!=nil || state.CommitDocument(updated)!=nil { return }
		next:=editing.Selection{}
		for _,ref:=range refs {
			if selected,err:=next.Add(updated,ref);err==nil { next=selected }
		}
		setSelection(state,options,next)
		if options.OnDocumentChange!=nil { options.OnDocumentChange(updated) }
		el.Repaint()
	}
	duplicateSelected := func() {
		automationPointSelection = nil
		selection := state.Selection.Peek()
		if len(selection.Clips)==0 { return }
		updated,refs,err:=duplicateSelectedClips(state.Document.Peek(),selection.Clips)
		if err!=nil { return }
		if err:=state.CommitDocument(updated);err!=nil { return }
		next:=editing.Selection{}
		for _,ref:=range refs {
			if selected,err:=next.Add(updated,ref);err==nil { next=selected }
		}
		setSelection(state,options,next)
		if options.OnDocumentChange!=nil { options.OnDocumentChange(updated) }
		el.Repaint()
	}
	groupSelected := func() {
		selection := state.Selection.Peek()
		if len(selection.Clips) < 2 { return }
		doc := state.Document.Peek()
		updated, err := editing.GroupClips(doc, selection.Clips, nextClipRelationID(doc, "group", selection.Clips))
		if err != nil || state.CommitDocument(updated) != nil { return }
		if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
		el.Repaint()
	}
	ungroupSelected := func() {
		selection := state.Selection.Peek()
		if len(selection.Clips) == 0 { return }
		updated, err := editing.UngroupClips(state.Document.Peek(), selection.Clips)
		if err != nil || state.CommitDocument(updated) != nil { return }
		if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
		el.Repaint()
	}
	linkSelected := func() {
		selection := state.Selection.Peek()
		if len(selection.Clips) < 2 { return }
		doc := state.Document.Peek()
		updated, err := editing.LinkClips(doc, selection.Clips, nextClipRelationID(doc, "link", selection.Clips))
		if err != nil || state.CommitDocument(updated) != nil { return }
		if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
		el.Repaint()
	}
	unlinkSelected := func() {
		selection := state.Selection.Peek()
		if len(selection.Clips) == 0 { return }
		updated, err := editing.UnlinkClips(state.Document.Peek(), selection.Clips)
		if err != nil || state.CommitDocument(updated) != nil { return }
		if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
		el.Repaint()
	}
	rippleDeleteSelected := func() {
		automationPointSelection = nil
		selection:=state.Selection.Peek()
		if len(selection.Clips)==0 { return }
		updated,err:=editing.RippleDeleteClips(state.Document.Peek(),selection.Clips)
		if err!=nil { return }
		if err:=state.CommitDocument(updated);err!=nil { return }
		setSelection(state,options,editing.Selection{})
		if options.OnDocumentChange!=nil { options.OnDocumentChange(updated) }
		el.Repaint()
	}
	rippleDeleteAcrossTracks := func() {
		automationPointSelection = nil
		selection := state.Selection.Peek()
		if len(selection.Clips) == 0 { return }
		updated, err := editing.RippleDeleteClipsAcrossTracks(state.Document.Peek(), selection.Clips)
		if err != nil { return }
		if err := state.CommitDocument(updated); err != nil { return }
		setSelection(state, options, editing.Selection{})
		if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
		el.Repaint()
	}
	rippleInsertLoopAtPlayhead := func() {
		automationPointSelection = nil
		region := state.LoopRegion.Peek()
		if !region.Valid() { return }
		duration, durationErr := region.Duration()
		if durationErr != nil || duration <= 0 { return }
		updated, err := rippleInsertAcrossTracks(state.Document.Peek(), state.Playhead.Peek(), duration)
		if err != nil { return }
		if err := state.CommitDocument(updated); err != nil { return }
		if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
		el.Repaint()
	}

	toggleSelectedClipMute := func() {
		selection := state.Selection.Peek()
		if len(selection.Clips) == 0 { return }
		doc := state.Document.Peek()
		allMuted := true
		for _, ref := range selection.Clips {
			found := false
			for _, track := range doc.Tracks {
				if track.ID != ref.TrackID { continue }
				for _, clip := range track.Clips {
					if clip.ID == ref.ClipID {
						found = true
						if !clip.Muted { allMuted = false }
						break
					}
				}
				break
			}
			if !found { return }
		}
		for _, ref := range selection.Clips {
			updated, err := editing.SetClipMuted(doc, ref.TrackID, ref.ClipID, !allMuted)
			if err != nil { return }
			doc = updated
		}
		if err := state.CommitDocument(doc); err != nil { return }
		if options.OnDocumentChange != nil { options.OnDocumentChange(doc) }
		el.Repaint()
	}
	toggleSelectedTracks := func(kind string) {
		selection := state.Selection.Peek()
		if len(selection.Clips) == 0 { return }
		doc := state.Document.Peek()
		trackIDs := make([]string, 0)
		seen := make(map[string]bool)
		for _, ref := range selection.Clips {
			if !seen[ref.TrackID] { seen[ref.TrackID] = true; trackIDs = append(trackIDs, ref.TrackID) }
		}
		allOn := true
		for _, id := range trackIDs {
			found := false
			for _, track := range doc.Tracks {
				if track.ID != id { continue }
				found = true
				switch kind {
				case "mute": allOn = allOn && track.Muted
				case "solo": allOn = allOn && track.Solo
				case "lock": allOn = allOn && track.Locked
				}
				break
			}
			if !found { return }
		}
		for _, id := range trackIDs {
			var updated timeline.Document
			var err error
			switch kind {
			case "mute": updated, err = editing.SetTrackMuted(doc, id, !allOn)
			case "solo": updated, err = editing.SetTrackSolo(doc, id, !allOn)
			case "lock": updated, err = editing.SetTrackLocked(doc, id, !allOn)
			}
			if err != nil { return }
			doc = updated
		}
		if err := state.CommitDocument(doc); err != nil { return }
		if options.OnDocumentChange != nil { options.OnDocumentChange(doc) }
		el.Repaint()
	}
	deleteSelected := func() {
		if selectedMarkerID!="" {
			id:=selectedMarkerID
			selectedMarkerID=""
			if updated,err:=editing.DeleteMarkers(state.Document.Peek(),[]string{id});err==nil && state.CommitDocument(updated)==nil {
				if options.OnDocumentChange!=nil { options.OnDocumentChange(updated) }
				el.Repaint()
			}
			return
		}
		if automationPointSelection != nil {
			ref := *automationPointSelection
			automationPointSelection = nil
			if updated, err := editing.DeleteClipGainPoint(state.Document.Peek(),ref.TrackID,ref.ClipID,ref.Index); err == nil && state.CommitDocument(updated) == nil {
				if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
				el.Repaint()
			}
			return
		}
		selection := state.Selection.Peek()
		if len(selection.Clips) == 0 { return }
		updated, err := editing.DeleteClips(state.Document.Peek(), selection.Clips)
		if err != nil { return }
		if err := state.CommitDocument(updated); err != nil { return }
		setSelection(state, options, editing.Selection{})
		if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
		el.Repaint()
	}
	undo := func() {
		automationPointSelection = nil
		if doc, ok := state.Undo(); ok {
			if options.OnDocumentChange != nil { options.OnDocumentChange(doc) }
			el.Repaint()
		}
	}
	redo := func() {
		automationPointSelection = nil
		if doc, ok := state.Redo(); ok {
			if options.OnDocumentChange != nil { options.OnDocumentChange(doc) }
			el.Repaint()
		}
	}
	el = el.
		OnShortcut(ui.Cmd|ui.Shift, ui.KeyM, addMarkerAtPlayhead).
		OnShortcut(ui.Cmd, ui.KeyA, selectAll).
		OnShortcut(0, ui.KeyEscape, clearSelection).
		OnShortcut(0, ui.KeyLeft, nudgeLeft).
		OnShortcut(0, ui.KeyRight, nudgeRight).
		OnShortcut(ui.Shift, ui.KeyLeft, nudgeLeftLarge).
		OnShortcut(ui.Shift, ui.KeyRight, nudgeRightLarge).
		OnShortcut(0, ui.KeySpace, playPause).
		OnShortcut(0, ui.KeyL, toggleLoop).
		OnShortcut(ui.Cmd|ui.Shift, ui.KeyL, clearLoopRegion).
		OnShortcut(ui.Cmd, ui.KeyB, splitSelectedAtPlayhead).
		OnShortcut(ui.Cmd, ui.KeyC, copySelected).
		OnShortcut(ui.Cmd|ui.Shift, ui.KeyF, fitSelection).
		OnShortcut(ui.Cmd, ui.Key0, fitAll).
		OnShortcut(ui.Cmd, ui.KeyX, cutSelected).
		OnShortcut(ui.Cmd, ui.KeyV, pasteClipboard).
		OnShortcut(0, ui.KeyBackspace, deleteSelected).
		OnShortcut(0, ui.KeyDelete, deleteSelected).
		OnShortcut(ui.Cmd|ui.Shift, ui.KeyBackspace, rippleDeleteSelected).
		OnShortcut(ui.Cmd|ui.Shift|ui.Alt, ui.KeyBackspace, rippleDeleteAcrossTracks).
		OnShortcut(ui.Cmd|ui.Shift, ui.KeyI, rippleInsertLoopAtPlayhead).
		OnShortcut(ui.Cmd, ui.KeyD, duplicateSelected).
		OnShortcut(ui.Cmd, ui.KeyZ, undo).
		OnShortcut(ui.Cmd|ui.Shift, ui.KeyZ, redo).
		OnShortcut(ui.Cmd, ui.KeyY, redo).
		ContextMenu(func(m *ui.Menu) {
			selection := state.Selection.Peek()
			if state.LoopRegion.Peek().Valid() {
				m.Item("Ripple Insert Loop at Playhead").OnClick(rippleInsertLoopAtPlayhead)
			}
			if len(selection.Clips) > 0 {
				m.Item("Split at Playhead").OnClick(splitSelectedAtPlayhead)
				m.Item("Duplicate").OnClick(duplicateSelected)
				m.Item("Copy").OnClick(copySelected)
				m.Item("Cut").OnClick(cutSelected)
				m.Item("Mute Clips").OnClick(toggleSelectedClipMute)
				m.Item("Group Clips").OnClick(groupSelected)
				m.Item("Ungroup Clips").OnClick(ungroupSelected)
				m.Item("Link Clips").OnClick(linkSelected)
				m.Item("Unlink Clips").OnClick(unlinkSelected)
				m.Separator()
				m.Item("Mute Selected Tracks").OnClick(func() { toggleSelectedTracks("mute") })
				m.Item("Solo Selected Tracks").OnClick(func() { toggleSelectedTracks("solo") })
				m.Item("Lock Selected Tracks").OnClick(func() { toggleSelectedTracks("lock") })
				m.Separator()
				m.Item("Ripple Delete").OnClick(rippleDeleteSelected)
				m.Item("Ripple Delete Across Tracks").OnClick(rippleDeleteAcrossTracks)
				m.Item("Delete").Danger().OnClick(deleteSelected)
			}
			if clipboard != nil {
				if len(selection.Clips) > 0 { m.Separator() }
				m.Item("Paste at Playhead").OnClick(pasteClipboard)
			}
		})

	// Row and clip hit targets are transparent native elements layered over the
	// custom-painted surface. Their ContextMenu handlers receive the actual
	// right-click target while ordinary pointer gestures continue to bubble to
	// the timeline surface below.
	el = el.Children(func() {
		ui.ForStore(func() []trackContextTarget {
			return buildTrackContextTargets(state.Document.Get(), state.TrackScroll.Get(), rulerHeight, trackResize)
		}, func(target trackContextTarget) string { return target.TrackID }, func(row *ui.Store[trackContextTarget]) {
			top := row.Select(func(target *trackContextTarget) float32 { return target.Top })
			height := row.Select(func(target *trackContextTarget) float32 { return target.Height })
			ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(top), s.Width(s.Fill), s.Height(height)).ContextMenu(func(m *ui.Menu) {
				target := row.Peek()
				doc := state.Document.Peek()
				track, ok := findTrackValue(doc, target.TrackID)
				if !ok { return }
				m.Item("Select Clips on Track").OnClick(func() {
					current := state.Document.Peek()
					selection := editing.Selection{}
					for _, clip := range trackClipsByID(current, target.TrackID) {
						if next, err := selection.Add(current, editing.ClipRef{TrackID: target.TrackID, ClipID: clip.ID}); err == nil { selection = next }
					}
					setSelection(state, options, selection)
					el.Repaint()
				})
				m.Separator()
				m.Item("Mute Track").Checked(track.Muted).OnClick(func() { toggleTrackContextState(state, options, el, target.TrackID, "mute") })
				m.Item("Solo Track").Checked(track.Solo).OnClick(func() { toggleTrackContextState(state, options, el, target.TrackID, "solo") })
				m.Item("Lock Track").Checked(track.Locked).OnClick(func() { toggleTrackContextState(state, options, el, target.TrackID, "lock") })
				m.Item("Hide Track").Checked(track.Hidden).OnClick(func() { toggleTrackContextState(state, options, el, target.TrackID, "hide") })
			})
		})

		ui.ForStore(func() []clipContextTarget {
			return buildClipContextTargets(state.Document.Get(), state.Viewport.Get(), state.TrackScroll.Get(), state.WaveformWidth.Get(), headerWidth, rulerHeight, clipTop, clipHeight, trackResize)
		}, func(target clipContextTarget) string { return target.Ref.TrackID + "/" + target.Ref.ClipID }, func(item *ui.Store[clipContextTarget]) {
			left := item.Select(func(target *clipContextTarget) float32 { return target.Left })
			top := item.Select(func(target *clipContextTarget) float32 { return target.Top })
			width := item.Select(func(target *clipContextTarget) float32 { return target.Width })
			height := item.Select(func(target *clipContextTarget) float32 { return target.Height })
			ui.Box().Style(s.Position(s.Absolute), s.Left(left), s.Top(top), s.Width(width), s.Height(height)).ContextMenu(func(m *ui.Menu) {
				target := item.Peek()
				doc := state.Document.Peek()
				selection := state.Selection.Peek()
				if !selection.Contains(target.Ref) {
					if next, err := (editing.Selection{}).Select(doc, target.Ref); err == nil { setSelection(state, options, next) }
				}
				m.Item("Split at Playhead").OnClick(splitSelectedAtPlayhead)
				m.Item("Duplicate").OnClick(duplicateSelected)
				m.Item("Copy").OnClick(copySelected)
				m.Item("Cut").OnClick(cutSelected)
				m.Item("Mute Clips").OnClick(toggleSelectedClipMute)
				m.Item("Group Clips").OnClick(groupSelected)
				m.Item("Ungroup Clips").OnClick(ungroupSelected)
				m.Item("Link Clips").OnClick(linkSelected)
				m.Item("Unlink Clips").OnClick(unlinkSelected)
				m.Separator()
				m.Item("Ripple Delete").OnClick(rippleDeleteSelected)
				m.Item("Ripple Delete Across Tracks").OnClick(rippleDeleteAcrossTracks)
				m.Item("Delete").Danger().OnClick(deleteSelected)
			})
		})
	})

	ui.Effect(func() {
		state.Document.Get()
		state.Viewport.Get()
		state.TrackScroll.Get()
		state.Playhead.Get()
		state.Selection.Get()
		state.LoopRegion.Get()
		state.LoopEnabled.Get()
		if waveforms != nil { waveforms.Get() }
		el.Repaint()
	})
	return el
}


type trackContextTarget struct {
	TrackID string
	Top float32
	Height float32
}

type clipContextTarget struct {
	Ref editing.ClipRef
	Left float32
	Top float32
	Width float32
	Height float32
}

func buildTrackContextTargets(doc timeline.Document, scroll, rulerHeight float32, resize *trackResizeDragState) []trackContextTarget {
	out := make([]trackContextTarget, 0, len(doc.Tracks))
	top := rulerHeight - scroll
	for i, track := range doc.Tracks {
		height := trackHeightFor(doc, i, resize)
		out = append(out, trackContextTarget{TrackID: track.ID, Top: top, Height: height})
		top += height
	}
	return out
}

func buildClipContextTargets(doc timeline.Document, viewport engine.Viewport, scroll, surfaceWidth, headerWidth, rulerHeight float32, clipTop, clipHeight float64, resize *trackResizeDragState) []clipContextTarget {
	out := make([]clipContextTarget, 0)
	available := float64(surfaceWidth - headerWidth)
	if available <= 0 { return out }
	top := rulerHeight - scroll
	for i, track := range doc.Tracks {
		rowHeight := trackHeightFor(doc, i, resize)
		if !track.Hidden {
			for _, clip := range track.Clips {
				end, err := clip.End()
				if err != nil { continue }
				x0, err0 := viewport.XAt(clip.Start)
				x1, err1 := viewport.XAt(end)
				if err0 != nil || err1 != nil || x1 <= 0 || x0 >= available { continue }
				left := max(0.0, x0)
				right := min(available, x1)
				if right <= left { continue }
				out = append(out, clipContextTarget{
					Ref: editing.ClipRef{TrackID: track.ID, ClipID: clip.ID},
					Left: headerWidth + float32(left),
					Top: top + float32(clipTop),
					Width: float32(right-left),
					Height: float32(clipHeight),
				})
			}
		}
		top += rowHeight
	}
	return out
}

func findTrackValue(doc timeline.Document, trackID string) (timeline.Track, bool) {
	for _, track := range doc.Tracks { if track.ID == trackID { return track, true } }
	return timeline.Track{}, false
}

func trackClipsByID(doc timeline.Document, trackID string) []timeline.Clip {
	for _, track := range doc.Tracks { if track.ID == trackID { return track.Clips } }
	return nil
}

func toggleTrackContextState(state *State, options Options, el ui.Element, trackID, kind string) {
	if state == nil || state.Document == nil { return }
	doc := state.Document.Peek()
	track, ok := findTrackValue(doc, trackID)
	if !ok { return }
	var updated timeline.Document
	var err error
	switch kind {
	case "mute": updated, err = editing.SetTrackMuted(doc, trackID, !track.Muted)
	case "solo": updated, err = editing.SetTrackSolo(doc, trackID, !track.Solo)
	case "lock": updated, err = editing.SetTrackLocked(doc, trackID, !track.Locked)
	case "hide": updated, err = editing.SetTrackHidden(doc, trackID, !track.Hidden)
	default: return
	}
	if err != nil { return }
	if err := state.CommitDocument(updated); err != nil { return }
	if options.OnDocumentChange != nil { options.OnDocumentChange(updated) }
	el.Repaint()
}


func fitTimelineRange(state *State, start, end timeline.Time, width float64) {
	if state==nil || width<=0 || end<=start { return }
	span:=end-start
	padding:=span/20
	if padding<250*timeline.Millisecond { padding=250*timeline.Millisecond }
	if start>padding { start-=padding } else { start=0 }
	if end<=timeline.Time(math.MaxInt64)-padding { end+=padding }
	if next,err:=engine.FitRange(start,end,width,0);err==nil {
		state.Viewport.Set(next)
	}
}

func gridSnapAnchor(gesture *interaction.Gesture, pointerTime timeline.Time) (timeline.Time, bool) {
	if pointerTime < 0 { pointerTime = 0 }
	if gesture == nil || gesture.Mode != interaction.ModeMove { return pointerTime, true }
	delta := new(big.Int).Sub(big.NewInt(int64(pointerTime)), big.NewInt(int64(gesture.AnchorTime)))
	anchor := new(big.Int).Add(big.NewInt(int64(gesture.OriginalStart)), delta)
	if !anchor.IsInt64() { return 0, false }
	if anchor.Sign() < 0 { return 0, true }
	return timeline.Time(anchor.Int64()), true
}

func snapCandidates(doc timeline.Document, playhead timeline.Time, gesture *interaction.Gesture) []engine.SnapPoint {
	points := []engine.SnapPoint{{Time: playhead, Kind: engine.SnapPlayhead, ID: "playhead"}}
	for _,marker:=range doc.Markers {
		points=append(points,engine.SnapPoint{Time:marker.Position,Kind:engine.SnapMarker,ID:marker.ID})
	}
	for _, track := range doc.Tracks {
		for _, clip := range track.Clips {
			if gesture != nil {
				if _, _, moving := gesture.PreviewFor(track.ID, clip.ID); moving { continue }
			}
			end, err := clip.End()
			if err != nil { continue }
			points = append(points,
				engine.SnapPoint{Time: clip.Start, Kind: engine.SnapClipStart, ID: clip.ID},
				engine.SnapPoint{Time: end, Kind: engine.SnapClipEnd, ID: clip.ID},
			)
		}
	}
	return points
}

func tickStep(pixelsPerSecond float64) timeline.Time {
	for _, seconds := range []int64{1, 2, 5, 10, 15, 30, 60, 120, 300, 600} {
		if float64(seconds)*pixelsPerSecond >= 64 {
			return timeline.Time(seconds) * timeline.Second
		}
	}
	return 600 * timeline.Second
}

func formatTime(t timeline.Time) string {
	if t < 0 { t = 0 }
	total := int64(t / timeline.Second)
	return fmt.Sprintf("%02d:%02d", total/60, total%60)
}


// setSelection updates editor-only selection state and notifies the host.
func setSelection(state *State, options Options, selection editing.Selection) {
	state.Selection.Set(selection)
	if options.OnSelectionChange != nil { options.OnSelectionChange(selection) }
}
