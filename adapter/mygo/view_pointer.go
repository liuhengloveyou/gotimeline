package mygo

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/interaction"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func (v *viewRuntime) onPointer(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 { return }
			v.automationPointSelection = nil
			v.selectedMarkerID = ""
			doc := v.state.Document.Peek()
			if ev.X >= headerWidth && ev.Y <= rulerHeight {
				viewport := v.state.Viewport.Peek()
				at, timeErr := viewport.TimeAt(float64(ev.X-headerWidth))
				if timeErr == nil {
					if at < 0 { at = 0 }
					current := v.state.LoopRegion.Peek()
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
						v.loopRegionDrag = drag
						v.dragging = true
						v.gesture = nil
						v.el.Repaint()
						return
					}
				}
			}
			if ev.X < headerWidth {
				if ev.Y < rulerHeight {
					if ev.X >= headerWidth-60 && v.state.LoopRegion.Peek().Valid() {
						next := !v.state.LoopEnabled.Peek()
						v.state.LoopEnabled.Set(next)
						if v.options.OnLoopEnabledChange != nil { v.options.OnLoopEnabledChange(next) }
						v.el.Repaint()
					}
					return
				}
				scrollY:=v.state.TrackScroll.Peek()
				if resizeIndex:=trackIndexNearBottom(doc,ev.Y,scrollY,rulerHeight,5);resizeIndex>=0 {
					height:=effectiveTrackHeight(doc.Tracks[resizeIndex])
					v.trackResize=&trackResizeDragState{TrackID:doc.Tracks[resizeIndex].ID,Index:resizeIndex,Original:height,Preview:height}
					v.dragging=true
					v.gesture=nil
					v.el.Repaint()
					return
				}
				trackIndex := trackIndexAtY(doc,ev.Y,scrollY,rulerHeight,nil)
				if trackIndex < 0 || trackIndex >= len(doc.Tracks) { return }
				rowY := trackTopFor(doc,trackIndex,scrollY,rulerHeight,nil)
				if ev.X>65 && ev.X<headerWidth-84 {
					v.trackReorder=&trackReorderDragState{TrackID:doc.Tracks[trackIndex].ID,SourceIndex:trackIndex,TargetIndex:trackIndex}
					v.dragging=true
					v.gesture=nil
					v.el.Repaint()
					return
				}
				if ev.X >= 8 && ev.X <= 60 && ev.Y >= rowY+25 && ev.Y <= rowY+39 {
					track := doc.Tracks[trackIndex]
					v.volumeDrag = &trackVolumeDragState{TrackID: track.ID, Original: track.Volume, Preview: track.Volume}
					v.dragging, v.gesture, v.fadeDrag = true, nil, nil
					v.el.Repaint()
					return
				}
				if ev.X >= 8 && ev.X <= 60 && ev.Y >= rowY+46 && ev.Y <= rowY+62 {
					track := doc.Tracks[trackIndex]
					v.volumeDrag = &trackVolumeDragState{TrackID: track.ID, Original: track.Pan, Preview: track.Pan, IsPan: true}
					v.dragging, v.gesture, v.fadeDrag = true, nil, nil
					v.el.Repaint()
					return
				}
				trackID := doc.Tracks[trackIndex].ID
				if ev.X >= headerWidth-84 && ev.X < headerWidth-64 {
					updated, err := editing.SetTrackHidden(doc, trackID, !doc.Tracks[trackIndex].Hidden)
					if err == nil && v.state.CommitDocument(updated) == nil {
						if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
						v.el.Repaint()
					}
					return
				}
				if ev.X >= headerWidth-64 && ev.X < headerWidth-44 {
					updated, err := editing.SetTrackSolo(doc, trackID, !doc.Tracks[trackIndex].Solo)
					if err == nil && v.state.CommitDocument(updated) == nil {
						if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
						v.el.Repaint()
					}
					return
				}
				if ev.X >= headerWidth-44 && ev.X < headerWidth-24 {
					updated, lockErr := editing.SetTrackLocked(doc, trackID, !doc.Tracks[trackIndex].Locked)
					if lockErr == nil && v.state.CommitDocument(updated) == nil {
						if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
						v.el.Repaint()
					}
					return
				}
				if ev.X < headerWidth-24 || ev.X > headerWidth-4 {
					return
				}
				updated, muteErr := editing.SetTrackMuted(doc, trackID, !doc.Tracks[trackIndex].Muted)
				if muteErr == nil {
					if err := v.state.CommitDocument(updated); err == nil {
						if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
						v.el.Repaint()
					}
				}
				return
			}
			v.layout.TrackHeights=trackHeightList(doc)
			pointerX := ev.X - headerWidth
			if hit,ok:=hitTimelineMarker(doc,float64(pointerX),v.state.Viewport.Peek());ok {
				v.selectedMarkerID=hit.ID
				if ev.Mods&ui.Cmd!=0 {
					v.markerDrag=nil
					v.dragging=false
					v.gesture=nil
					v.el.Repaint()
					return
				}
				v.markerDrag=hit
				v.dragging=true
				v.gesture=nil
				v.fadeDrag=nil
				v.gainDrag=nil
				v.automationDrag=nil
				v.el.Repaint()
				return
			}
			if hit, ok := hitAutomationPoint(doc, v.state.Selection.Peek(), v.state.Viewport.Peek(), pointerX, ev.Y, v.state.TrackScroll.Peek(), rulerHeight, trackHeight, clipTop, clipHeight); ok {
				v.automationPointSelection = &hit.Ref
				if ev.Mods&ui.Cmd != 0 && ev.Mods&ui.Shift != 0 {
					for _, track := range doc.Tracks {
						if track.ID != hit.Ref.TrackID { continue }
						for _, clip := range track.Clips {
							if clip.ID != hit.Ref.ClipID { continue }
							curve := timeline.AutomationLinear
							if clip.GainEnvelope[hit.Ref.Index].Curve == timeline.AutomationLinear { curve = timeline.AutomationHold }
							if updated, err := editing.SetClipGainPointCurve(doc, track.ID, clip.ID, hit.Ref.Index, curve); err == nil && v.state.CommitDocument(updated) == nil {
								if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
							}
						}
					}
					v.el.Repaint()
					return
				}
				v.automationDrag = hit
				v.dragging, v.gesture, v.fadeDrag, v.gainDrag = true, nil, nil, nil
				v.el.Repaint()
				return
			}
			if ev.Mods&ui.Cmd != 0 && ev.Mods&ui.Shift != 0 {
				at, timeErr := v.state.Viewport.Peek().TimeAt(float64(pointerX))
				trackIndex := trackIndexAtY(doc,ev.Y,v.state.TrackScroll.Peek(),rulerHeight,nil)
				if timeErr == nil && trackIndex >= 0 && trackIndex < len(doc.Tracks) {
					track := doc.Tracks[trackIndex]
					rowY := trackTopFor(doc,trackIndex,v.state.TrackScroll.Peek(),rulerHeight,nil)
					if !track.Hidden && !track.Locked && ev.Y >= rowY+float32(clipTop) && ev.Y <= rowY+float32(clipTop+clipHeight) {
						for _, clip := range track.Clips {
							ref := editing.ClipRef{TrackID:track.ID,ClipID:clip.ID}
							end, endErr := clip.End()
							if !v.state.Selection.Peek().Contains(ref) || endErr != nil || at <= clip.Start || at >= end { continue }
							point := timeline.AutomationPoint{Offset:at-clip.Start,Value:clipGainFromY(float64(ev.Y),float64(rowY+float32(clipTop)),float64(clipHeight)),Curve:timeline.AutomationLinear}
							if updated, err := editing.InsertClipGainPoint(doc,track.ID,clip.ID,point); err == nil && v.state.CommitDocument(updated) == nil {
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
								v.automationPointSelection = &automationPointRef{TrackID:track.ID,ClipID:clip.ID,Index:index}
								if v.options.OnDocumentChange != nil { v.options.OnDocumentChange(updated) }
							}
							v.el.Repaint()
							return
						}
					}
				}
			}
			v.automationPointSelection = nil
			if hit, ok := hitClipGainHandle(doc, v.state.Selection.Peek(), v.state.Viewport.Peek(), pointerX, ev.Y, v.state.TrackScroll.Peek(), rulerHeight, trackHeight, clipTop, clipHeight); ok {
				v.gainDrag = hit
				v.dragging, v.gesture, v.fadeDrag = true, nil, nil
				v.el.Repaint()
				return
			}
			if hit, ok := hitFadeHandle(doc, v.state.Selection.Peek(), v.state.Viewport.Peek(), pointerX, ev.Y, v.state.TrackScroll.Peek(),
				rulerHeight, trackHeight, clipTop, clipHeight); ok {
					v.fadeDrag = hit
					v.dragging = true
					v.gesture = nil
					v.el.Repaint()
					return
				}
			hitY := ev.Y
			if hitY >= rulerHeight { hitY += v.state.TrackScroll.Peek() }
			g, err := interaction.BeginIndexed(doc, v.state.cachedHitIndex(doc), v.state.Viewport.Peek(), v.layout, float64(pointerX), float64(hitY))
			if err != nil { return }
			if g.ClipID == "" {
				if g.Mode == interaction.ModeIdle && ev.Y >= float32(v.layout.RulerHeight) {
					v.marqueeActive, v.marqueeMoved = true, false
					v.marqueeStartX, v.marqueeStartY = pointerX, ev.Y
					v.marqueeCurrentX, v.marqueeCurrentY = pointerX, ev.Y
					v.gesture, v.dragging = nil, true
					return
				}
				if g.Mode == interaction.ModeIdle { return }
			} else {
				ref := editing.ClipRef{TrackID: g.TrackID, ClipID: g.ClipID}
				current := v.state.Selection.Peek()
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
					setSelection(v.state, v.options, selected)
					if !selected.Contains(ref) {
						g = interaction.Gesture{Mode: interaction.ModeIdle}
					} else if (g.Mode == interaction.ModeMove || g.Mode == interaction.ModeTrimStart || g.Mode == interaction.ModeTrimEnd) && len(selected.Clips) > 1 {
						if grouped, groupErr := interaction.BeginSelectedIndexed(doc, v.state.cachedHitIndex(doc), v.state.Viewport.Peek(), v.layout, float64(pointerX), float64(hitY), selected); groupErr == nil {
							g = grouped
						} else {
							g = interaction.Gesture{Mode: interaction.ModeIdle}
						}
					}
				}
			}
			v.gesture, v.dragging = &g, true
		case ui.PointerMove:
			if v.loopRegionDrag != nil {
				at, err := v.state.Viewport.Peek().TimeAt(float64(ev.X-headerWidth))
				if err == nil {
					if at < 0 { at = 0 }
					updateLoopRegionDrag(v.loopRegionDrag,at)
				}
				v.el.Repaint()
				return
			}
			if v.marqueeActive {
				v.marqueeCurrentX, v.marqueeCurrentY = ev.X-headerWidth, ev.Y
				if math.Abs(float64(v.marqueeCurrentX-v.marqueeStartX)) >= 3 || math.Abs(float64(v.marqueeCurrentY-v.marqueeStartY)) >= 3 {
					v.marqueeMoved = true
				}
				v.el.Repaint()
				return
			}
			if v.trackResize!=nil {
				doc:=v.state.Document.Peek()
				rowY:=trackTopFor(doc,v.trackResize.Index,v.state.TrackScroll.Peek(),rulerHeight,nil)
				v.trackResize.Preview=clampTrackHeight(ev.Y-rowY)
				v.el.Repaint()
				return
			}
			if v.trackReorder!=nil {
				target:=trackIndexAtY(v.state.Document.Peek(),ev.Y,v.state.TrackScroll.Peek(),rulerHeight,nil)
				if target<0 { target=0 }
				if target>=len(v.state.Document.Peek().Tracks) { target=len(v.state.Document.Peek().Tracks)-1 }
				v.trackReorder.TargetIndex=target
				v.el.Repaint()
				return
			}
			if v.markerDrag!=nil {
				if at,err:=v.state.Viewport.Peek().TimeAt(float64(ev.X-headerWidth));err==nil {
					if at<0 { at=0 }
					v.markerDrag.Preview=at
				}
				v.el.Repaint()
				return
			}
			if v.volumeDrag != nil {
				if v.volumeDrag.IsPan { v.volumeDrag.Preview = trackPanFromX(float64(ev.X), 8, 52) } else { v.volumeDrag.Preview = trackVolumeFromX(float64(ev.X), 8, 52) }
				v.el.Repaint()
				return
			}
			if v.automationDrag != nil {
				updateAutomationPointPreview(v.automationDrag,v.state.Viewport.Peek(),ev.X-headerWidth,ev.Y,v.state.Document.Peek())
				v.el.Repaint()
				return
			}
			if v.gainDrag != nil {
				updateClipGainPreview(v.gainDrag, ev.Y)
				v.el.Repaint()
				return
			}
			if v.fadeDrag != nil {
				updateFadePreview(v.fadeDrag, v.state.Document.Peek(), v.state.Viewport.Peek(), float64(ev.X-headerWidth))
				v.el.Repaint()
				return
			}
			if !v.dragging || v.gesture == nil { return }
			viewport := v.state.Viewport.Peek()
			candidates := snapCandidates(v.state.Document.Peek(), v.state.Playhead.Peek(), v.gesture)
			if v.options.GridInterval > 0 {
				if pointerTime, err := viewport.TimeAt(float64(ev.X-headerWidth)); err == nil {
					if gridAt, ok := gridSnapAnchor(v.gesture, pointerTime); ok {
						candidates = append(candidates, engine.GridSnapCandidates(gridAt, v.options.GridInterval)...)
					}
				}
			}
			snapPixels := v.options.SnapPixels
			if snapPixels == 0 { snapPixels = 8 }
			tolerance := engine.PixelsToTolerance(snapPixels, viewport.PixelsPerSecond)
			if snapPixels < 0 { tolerance = 0 }
			if err := v.gesture.Update(viewport, float64(ev.X-headerWidth), candidates, tolerance); err != nil { return }
			v.el.Repaint()
		case ui.PointerRelease:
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
		case ui.PointerCancel:
			if v.loopRegionDrag != nil {
				if v.loopRegionDrag.HasOriginal { v.state.LoopRegion.Set(v.loopRegionDrag.Original) } else { v.state.LoopRegion.Set(timeline.TimeRange{}) }
				v.loopRegionDrag = nil
			}
			v.trackResize = nil
			v.trackReorder = nil
			v.markerDrag = nil
			v.volumeDrag = nil
			v.gainDrag = nil
			v.automationDrag = nil
			v.fadeDrag = nil
			v.gesture, v.dragging = nil, false
			v.marqueeActive, v.marqueeMoved = false, false
			v.el.Repaint()
		}
}
