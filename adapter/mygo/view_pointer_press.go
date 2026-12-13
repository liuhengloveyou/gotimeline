package mygo

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/interaction"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func (v *viewRuntime) onPointerPress(ev ui.PointerEvent) {
if ev.Button != 0 { return }
			v.automationPointSelection = nil
			v.state.MarkerSelection.Set("")
			v.state.AnnotationSelection.Set("")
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
				trackID := doc.Tracks[trackIndex].ID
				if ev.X >= 8 && ev.X <= 65 && ev.Y >= rowY+3 && ev.Y <= rowY+24 {
					v.state.TrackSelection.Set(trackID)
					v.el.Repaint()
					return
				}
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
			if hit, ok := hitTimelineAnnotation(doc, float64(pointerX), ev.Y, v.state.TrackScroll.Peek(), v.state.Viewport.Peek()); ok {
				v.state.AnnotationSelection.Set(hit.ID)
				if ev.Mods&ui.Cmd != 0 {
					v.annotationDrag = nil
					v.dragging = false
					v.gesture = nil
					v.el.Repaint()
					return
				}
				hit.Anchor, _ = v.state.Viewport.Peek().TimeAt(float64(pointerX))
				v.annotationDrag = hit
				v.dragging = true
				v.gesture = nil
				v.markerDrag = nil
				v.fadeDrag = nil
				v.gainDrag = nil
				v.automationDrag = nil
				v.automationHandleDrag = nil
				v.el.Repaint()
				return
			}
			if hit,ok:=hitTimelineMarker(doc,float64(pointerX),v.state.Viewport.Peek());ok {
				v.state.MarkerSelection.Set(hit.ID)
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
			if hit, ok := hitAutomationHandle(doc,v.state.Selection.Peek(),v.state.Viewport.Peek(),pointerX,ev.Y,v.state.TrackScroll.Peek(),rulerHeight,clipTop,clipHeight); ok {
				v.automationHandleDrag=hit
				v.dragging=false
				v.gesture=nil
				v.automationDrag=nil
				v.fadeDrag=nil
				v.gainDrag=nil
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
							switch clip.GainEnvelope[hit.Ref.Index].Curve {
							case timeline.AutomationLinear: curve=timeline.AutomationHold
							case timeline.AutomationHold: curve=timeline.AutomationBezier
							default: curve=timeline.AutomationLinear
							}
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
				v.state.TrackSelection.Set(g.TrackID)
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

}
