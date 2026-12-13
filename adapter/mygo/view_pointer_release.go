package mygo

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/interaction"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func (v *viewRuntime) onPointerRelease(ev ui.PointerEvent) {
if v.loopRegionDrag != nil {
				drag := v.loopRegionDrag
				v.loopRegionDrag = nil
				v.dragging = false
				if drag.Preview.Valid() {
					v.state.LoopRegion.Set(drag.Preview)
					if v.options.OnLoopRegionChange != nil { v.options.OnLoopRegionChange(drag.Preview) }
				} else if drag.HasOriginal {
					v.state.LoopRegion.Set(drag.Original)
				} else {
					v.state.LoopRegion.Set(timeline.TimeRange{})
				}
				v.el.Repaint()
				return
			}
			if v.marqueeActive {
				if v.marqueeMoved {
					doc := v.state.Document.Peek()
					viewport := v.state.Viewport.Peek()
					left := min(v.marqueeStartX, v.marqueeCurrentX)
					right := max(v.marqueeStartX, v.marqueeCurrentX)
					top := min(v.marqueeStartY, v.marqueeCurrentY)
					bottom := max(v.marqueeStartY, v.marqueeCurrentY)
					startTime, startErr := viewport.TimeAt(float64(left))
					endTime, endErr := viewport.TimeAt(float64(right))
					if startErr == nil && endErr == nil {
						if startTime < 0 { startTime = 0 }
						if endTime < 0 { endTime = 0 }
						scrollY := float64(v.state.TrackScroll.Peek())
						firstTrack := trackIndexAtY(doc,float32(top),float32(scrollY),rulerHeight,nil)
						lastTrack := trackIndexAtY(doc,float32(math.Max(float64(top),float64(bottom)-0.01)),float32(scrollY),rulerHeight,nil)
						if firstTrack < 0 { firstTrack = 0 }
						if lastTrack >= len(doc.Tracks) { lastTrack = len(doc.Tracks)-1 }
						trackIDs := make([]string, 0)
						for i := firstTrack; i <= lastTrack && i < len(doc.Tracks); i++ {
							if i >= 0 { trackIDs = append(trackIDs, doc.Tracks[i].ID) }
						}
						if selected, err := (editing.Selection{}).SelectInRegion(doc, startTime, endTime, trackIDs); err == nil {
							setSelection(v.state, v.options, selected)
						}
					}
				} else {
					setSelection(v.state, v.options, editing.Selection{})
				}
				v.marqueeActive, v.marqueeMoved, v.dragging = false, false, false
				v.el.Repaint()
				return
			}
			if v.trackResize!=nil {
				drag:=v.trackResize
				v.trackResize=nil
				v.dragging=false
				if drag.Preview!=drag.Original {
					if updated,err:=editing.SetTrackHeight(v.state.Document.Peek(),drag.TrackID,float64(drag.Preview));err==nil && v.state.CommitDocument(updated)==nil {
						maxScroll:=math.Max(0,float64(totalTrackHeight(updated,nil))-float64(v.surfaceHeight-rulerHeight))
						if float64(v.state.TrackScroll.Peek())>maxScroll { v.state.TrackScroll.Set(float32(maxScroll)) }
						if v.options.OnDocumentChange!=nil { v.options.OnDocumentChange(updated) }
					}
				}
				v.el.Repaint()
				return
			}
			if v.trackReorder!=nil {
				drag:=v.trackReorder
				v.trackReorder=nil
				v.dragging=false
				if drag.TargetIndex!=drag.SourceIndex {
					if updated,err:=editing.MoveTrack(v.state.Document.Peek(),drag.TrackID,drag.TargetIndex);err==nil && v.state.CommitDocument(updated)==nil {
						if v.options.OnDocumentChange!=nil { v.options.OnDocumentChange(updated) }
					}
				}
				v.el.Repaint()
				return
			}
			if v.annotationDrag != nil {
				drag := v.annotationDrag
				v.annotationDrag = nil
				v.dragging = false
				if drag.PreviewStart != drag.OriginalStart || drag.PreviewEnd != drag.OriginalEnd {
					var updated timeline.Document
					var err error
					switch drag.Mode {
					case annotationMove:
						updated, err = editing.MoveAnnotation(v.state.Document.Peek(), drag.ID, drag.PreviewStart)
					case annotationResizeStart:
						updated, err = editing.ResizeAnnotation(v.state.Document.Peek(), drag.ID, editing.AnnotationStart, drag.PreviewStart)
					case annotationResizeEnd:
						updated, err = editing.ResizeAnnotation(v.state.Document.Peek(), drag.ID, editing.AnnotationEnd, drag.PreviewEnd)
					}
					if err == nil && v.state.CommitDocument(updated) == nil && v.options.OnDocumentChange != nil {
						v.options.OnDocumentChange(updated)
					}
				}
				v.el.Repaint()
				return
			}
			if v.markerDrag!=nil {
				drag:=v.markerDrag
				v.markerDrag=nil
				v.dragging=false
				if drag.Preview!=drag.Original {
					if updated,err:=editing.MoveMarker(v.state.Document.Peek(),drag.ID,drag.Preview);err==nil && v.state.CommitDocument(updated)==nil {
						if v.options.OnDocumentChange!=nil { v.options.OnDocumentChange(updated) }
					}
				}
				v.el.Repaint()
				return
			}
			if v.volumeDrag != nil {
				drag := v.volumeDrag
				v.volumeDrag, v.dragging = nil, false
				if math.Abs(drag.Preview-drag.Original) > 1e-9 {
					var updated timeline.Document
					var err error
					if drag.IsPan { updated, err = editing.SetTrackPan(v.state.Document.Peek(), drag.TrackID, drag.Preview) } else { updated, err = editing.SetTrackVolume(v.state.Document.Peek(), drag.TrackID, drag.Preview) }
					if err == nil {
						if err := v.state.CommitDocument(updated); err == nil && v.options.OnDocumentChange != nil {
							v.options.OnDocumentChange(updated)
						}
					}
				}
				v.el.Repaint()
				return
			}
			if v.automationHandleDrag!=nil {
				drag:=v.automationHandleDrag
				v.automationHandleDrag=nil
				v.dragging=false
				if drag.Preview!=drag.Original {
					var updated timeline.Document
					var err error
					if drag.Side==automationIncoming {
						updated,err=editing.SetClipGainPointInHandle(v.state.Document.Peek(),drag.Ref.TrackID,drag.Ref.ClipID,drag.Ref.Index,drag.Preview,true)
					} else {
						updated,err=editing.SetClipGainPointOutHandle(v.state.Document.Peek(),drag.Ref.TrackID,drag.Ref.ClipID,drag.Ref.Index,drag.Preview,true)
					}
					if err==nil&&v.state.CommitDocument(updated)==nil&&v.options.OnDocumentChange!=nil {v.options.OnDocumentChange(updated)}
				}
				v.el.Repaint()
				return
			}
			if v.automationDrag != nil {
				drag := v.automationDrag
				v.automationDrag, v.dragging = nil, false
				if drag.Preview != drag.Original {
					if updated, err := editing.MoveClipGainPoint(v.state.Document.Peek(),drag.Ref.TrackID,drag.Ref.ClipID,drag.Ref.Index,drag.Preview.Offset,drag.Preview.Value); err == nil && v.state.CommitDocument(updated) == nil {
						if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
					}
				}
				v.el.Repaint()
				return
			}
			if v.gainDrag != nil {
				drag := v.gainDrag
				v.gainDrag, v.dragging = nil, false
				if math.Abs(drag.Preview-drag.Original) > 1e-9 {
					if updated, err := editing.SetClipGain(v.state.Document.Peek(), drag.TrackID, drag.ClipID, drag.Preview); err == nil {
						if err := v.state.CommitDocument(updated); err == nil && v.options.OnDocumentChange != nil {
							v.options.OnDocumentChange(updated)
						}
					}
				}
				v.el.Repaint()
				return
			}
			if v.fadeDrag != nil {
				drag := v.fadeDrag
				v.fadeDrag, v.dragging = nil, false
				if drag.PreviewIn != drag.OriginalIn || drag.PreviewOut != drag.OriginalOut {
					if updated, err := editing.SetClipFades(v.state.Document.Peek(), drag.TrackID, drag.ClipID, drag.PreviewIn, drag.PreviewOut); err == nil {
						if err := v.state.CommitDocument(updated); err == nil && v.options.OnDocumentChange != nil {
							v.options.OnDocumentChange(updated)
						}
					}
				}
				v.el.Repaint()
				return
			}
			if !v.dragging || v.gesture == nil { return }
			updated, playhead, hasPlayhead, err := v.gesture.Commit(v.state.Document.Peek())
			if err == nil {
				if hasPlayhead {
					v.state.Playhead.Set(playhead)
					if v.options.OnPlayheadChange != nil { v.options.OnPlayheadChange(playhead) }
				} else if v.gesture.Mode != interaction.ModeIdle &&
					(v.gesture.PreviewStart != v.gesture.OriginalStart || v.gesture.PreviewEnd != v.gesture.OriginalEnd) {
					if commitErr := v.state.CommitDocument(updated); commitErr == nil {
						setSelection(v.state, v.options, v.state.Selection.Peek().Prune(updated))
						if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
					}
				}
			}
			v.gesture, v.dragging = nil, false
			v.el.Repaint()

}
