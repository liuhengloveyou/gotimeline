package mygo

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/interaction"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func (v *viewRuntime) draw(p *ui.Painter, r ui.Rect) {
		v.surfaceWidth, v.surfaceHeight = r.W, r.H
		if math.Abs(float64(v.state.WaveformWidth.Peek()-r.W)) > 1 {
			v.state.WaveformWidth.Set(r.W)
		}
		doc := v.state.Document.Peek()
		viewport := v.state.Viewport.Peek()
		trackScroll := v.state.TrackScroll.Peek()
		playhead := v.state.Playhead.Peek()
		selection := v.state.Selection.Peek()
		annotationsByTrack := make(map[string][]timeline.Annotation)
		for _, annotation := range doc.Annotations {
			if annotation.TrackID != "" { annotationsByTrack[annotation.TrackID] = append(annotationsByTrack[annotation.TrackID], annotation) }
		}
		waveformByClip := make(map[string]ClipWaveform)
		if v.waveforms != nil {
			for _, result := range v.waveforms.Peek() {
				waveformByClip[result.TrackID+"\\x00"+result.ClipID] = result
			}
		}
	
		if v.gesture != nil {
			if v.gesture.Mode == interaction.ModeScrub {
				playhead = v.gesture.Playhead
			}
		}

		p.Fill(r, s.Palette.Surface, 0)
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: headerWidth, H: r.H}, s.Palette.Surface, 0)
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: rulerHeight}, s.Palette.Surface, 0)
		p.Line(r.X+headerWidth, r.Y+rulerHeight, r.X+r.W, r.Y+rulerHeight, 1, s.Palette.Border)
		p.Line(r.X+headerWidth, r.Y, r.X+headerWidth, r.Y+r.H, 1, s.Palette.Border)
		loopEnabled := v.state.LoopEnabled.Peek()
		loopButton := ui.Rect{X:r.X+headerWidth-56,Y:r.Y+4,W:48,H:20}
		loopColor := s.Palette.TextMuted
		if loopEnabled { loopColor = s.Palette.Success }
		p.Fill(loopButton,loopColor.Alpha(0.16),4)
		p.Border(loopButton,s.Palette.Border,1,4)
		loopLabel := p.ShapeText("LOOP",s.FontSize(9),0)
		p.Text(loopLabel,loopButton.X+9,loopButton.Y+5,loopColor)

		region := v.state.LoopRegion.Peek()
		if v.loopRegionDrag != nil { region = v.loopRegionDrag.Preview }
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

		hitIndex:=v.state.cachedHitIndex(doc)
		visibleStart,visibleEnd,visibleErr:=viewport.VisibleRange(0,float64(r.W-headerWidth))
		firstTrack:=trackIndexAtY(doc,rulerHeight,trackScroll,rulerHeight,v.trackResize)
		if firstTrack<0 { firstTrack=0 }
		if firstTrack>len(doc.Tracks) { firstTrack=len(doc.Tracks) }
		trackY:=r.Y+rulerHeight-trackScroll
		for i:=0;i<firstTrack;i++ { trackY+=trackHeightFor(doc,i,v.trackResize) }
		for i:=firstTrack;i<len(doc.Tracks);i++ {
			track:=doc.Tracks[i]
			y:=trackY
			rowHeight:=trackHeightFor(doc,i,v.trackResize)
			trackY+=rowHeight
			if y>=r.Y+r.H { break }
			if y+rowHeight<r.Y { continue }
			p.Line(r.X, y, r.X+r.W, y, 1, s.Palette.Border)
			trackColor := s.Palette.Accent
			if track.Color != "" { if parsed, colorErr := s.ParseHex(track.Color); colorErr == nil { trackColor = parsed } }
			p.Fill(ui.Rect{X:r.X+1, Y:y+1, W:3, H:max(float32(0), rowHeight-2)}, trackColor, 1)
			labelColor := s.Palette.Text
			if track.Muted || track.Locked {
				labelColor = s.Palette.TextMuted
			}
			label := p.ShapeText(track.Name, s.FontSize(11), 0)
			p.Text(label, r.X+8, y+7, labelColor)
			volume := track.Volume
			if v.volumeDrag != nil && v.volumeDrag.TrackID == track.ID {
				volume = v.volumeDrag.Preview
			}
			drawTrackVolume(p, volume, r.X+8, y+31, r.X+60, r.X+65, s.Palette.Accent, s.Palette.TextMuted)
			pan := track.Pan
			if v.volumeDrag != nil && v.volumeDrag.TrackID == track.ID && v.volumeDrag.IsPan { pan = v.volumeDrag.Preview }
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
			if v.gesture!=nil {
				if v.gesture.TrackID==track.ID && v.gesture.ClipID!="" && !visibleIDs[v.gesture.ClipID] {
					if clip,ok:=hitIndex.Clip(track.ID,v.gesture.ClipID);ok { visibleClips=append(visibleClips,clip);visibleIDs[clip.ID]=true }
				}
				for _,preview:=range v.gesture.MultiClips {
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
				if v.gesture != nil {
					if previewStart, previewEnd, ok := v.gesture.PreviewFor(track.ID, clip.ID); ok {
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
				fill := trackColor.Alpha(0.24)
				border := trackColor
				if track.Muted || track.Locked || clip.Muted {
					fill = s.Palette.TextMuted.Alpha(0.10)
					border = s.Palette.TextMuted
				}
				if selection.Contains(editing.ClipRef{TrackID: track.ID, ClipID: clip.ID}) {
					if track.Muted || clip.Muted {
						fill = s.Palette.TextMuted.Alpha(0.20)
					} else {
						fill = trackColor.Alpha(0.42)
					}
					border = s.Palette.Text
				}
				p.Fill(rect, fill, 4)
				p.Border(rect, border, 1.5, 4)
				fadeIn, fadeOut := clip.FadeIn, clip.FadeOut
				if v.fadeDrag != nil && v.fadeDrag.TrackID == track.ID && v.fadeDrag.ClipID == clip.ID {
					fadeIn, fadeOut = v.fadeDrag.PreviewIn, v.fadeDrag.PreviewOut
				}
				drawClipFades(p, viewport, start, end, fadeIn, fadeOut, rect, r.X+headerWidth, s.Palette.Text, selection.Contains(editing.ClipRef{TrackID: track.ID, ClipID: clip.ID}) || (v.fadeDrag != nil && v.fadeDrag.TrackID == track.ID && v.fadeDrag.ClipID == clip.ID))
				points := clip.GainEnvelope
				if v.automationDrag != nil && v.automationDrag.Ref.TrackID == track.ID && v.automationDrag.Ref.ClipID == clip.ID {
					points = append([]timeline.AutomationPoint(nil), clip.GainEnvelope...)
					if v.automationDrag.Ref.Index >= 0 && v.automationDrag.Ref.Index < len(points) { points[v.automationDrag.Ref.Index] = v.automationDrag.Preview }
				}
				if v.automationHandleDrag != nil && v.automationHandleDrag.Ref.TrackID == track.ID && v.automationHandleDrag.Ref.ClipID == clip.ID {
					points = append([]timeline.AutomationPoint(nil),clip.GainEnvelope...)
					i:=v.automationHandleDrag.Ref.Index
					if i>=0&&i<len(points) {
						if v.automationHandleDrag.Side==automationIncoming {
							points[i].InHandle=v.automationHandleDrag.Preview
							points[i].HasInHandle=true
						} else {
							points[i].OutHandle=v.automationHandleDrag.Preview
							points[i].HasOutHandle=true
						}
					}
				}
				if len(points) > 0 && (selection.Contains(editing.ClipRef{TrackID: track.ID, ClipID: clip.ID}) || v.automationDrag != nil && v.automationDrag.Ref.TrackID == track.ID && v.automationDrag.Ref.ClipID == clip.ID || v.automationHandleDrag != nil && v.automationHandleDrag.Ref.TrackID == track.ID && v.automationHandleDrag.Ref.ClipID == clip.ID) {
					drawClipGainEnvelope(p, viewport, clip, rect, r.X+headerWidth, points, s.Palette.Warning)
				} else {
					gain := clip.Gain
					if v.gainDrag != nil && v.gainDrag.TrackID == track.ID && v.gainDrag.ClipID == clip.ID { gain = v.gainDrag.Preview }
					if selection.Contains(editing.ClipRef{TrackID: track.ID, ClipID: clip.ID}) || v.gainDrag != nil && v.gainDrag.TrackID == track.ID && v.gainDrag.ClipID == clip.ID {
						drawClipGain(p, rect, r.X+headerWidth+float32((x0+x1)/2), gain, s.Palette.Warning)
					}
				}

				if !track.Muted && !clip.Muted && v.waveforms != nil {
					if result, ok := waveformByClip[track.ID+"\\x00"+clip.ID]; ok && result.Err == "" {
						if media, found := mediaByID(doc, clip.MediaID); found {
							drawClipWaveform(p, viewport, clip, start, media.SampleRate, result.Block, rect, r.X+headerWidth, s.Palette.TextMuted.Alpha(0.9))
						}
					}
				}
				name := p.ShapeText(clip.ID, s.FontSize(10), 0)
				p.Text(name, left+6, y+29, s.Palette.Text)
			}

			for _, annotation := range annotationsByTrack[track.ID] {
				start, end := annotation.Start, annotation.End
				if v.annotationDrag != nil && v.annotationDrag.ID == annotation.ID {
					start, end = v.annotationDrag.PreviewStart, v.annotationDrag.PreviewEnd
				}
				x0, e0 := viewport.XAt(start)
				x1, e1 := viewport.XAt(end)
				if e0 != nil || e1 != nil || x1 <= 0 || x0 >= float64(r.W-headerWidth) { continue }
				left := max(r.X+headerWidth, r.X+headerWidth+float32(x0))
				right := min(r.X+r.W, r.X+headerWidth+float32(x1))
				if right <= left { continue }
				annotationColor := s.Palette.Accent
				if annotation.Color != "" { if parsed, colorErr := s.ParseHex(annotation.Color); colorErr == nil { annotationColor = parsed } }
				fill := annotationColor.Alpha(0.18)
				border := annotationColor.Alpha(0.8)
				if v.state.AnnotationSelection.Peek() == annotation.ID {
					fill = annotationColor.Alpha(0.34)
					border = s.Palette.Text
				}
				rect := ui.Rect{X:left, Y:y+5, W:right-left, H:18}
				p.Fill(rect, fill, 3)
				p.Border(rect, border, 1, 3)
				labelText := annotation.Text
				if annotation.Speaker != "" { labelText = annotation.Speaker + ": " + labelText }
				if labelText == "" { labelText = annotation.ID }
				label := p.ShapeText(labelText, s.FontSize(9), 0)
				p.Text(label, left+4, rect.Y+4, s.Palette.Text)
			}

			borderColor:=s.Palette.Border
			borderWidth:=float32(1)
			if v.trackResize!=nil && v.trackResize.TrackID==track.ID { borderColor=s.Palette.Accent; borderWidth=2 }
			p.Line(r.X,y+rowHeight,r.X+r.W,y+rowHeight,borderWidth,borderColor)
		}

		if v.trackReorder!=nil {
			targetY:=r.Y+trackTopFor(doc,v.trackReorder.TargetIndex,trackScroll,rulerHeight,v.trackResize)
			p.Line(r.X,targetY,r.X+r.W,targetY,2,s.Palette.Accent)
		}

		for _, marker := range doc.Markers {
			position:=marker.Position
			if v.markerDrag!=nil && v.markerDrag.ID==marker.ID { position=v.markerDrag.Preview }
			x,err:=viewport.XAt(position)
			if err!=nil || x<0 || x>float64(r.W-headerWidth) { continue }
			px:=r.X+headerWidth+float32(x)
			lineWidth:=float32(1)
			handleSize:=float32(6)
			markerColor := s.Palette.Warning
			if marker.Color != "" { if parsed, colorErr := s.ParseHex(marker.Color); colorErr == nil { markerColor = parsed } }
			if v.state.MarkerSelection.Peek()==marker.ID { lineWidth=2; handleSize=8 }
			p.Line(px,r.Y+rulerHeight,px,r.Y+r.H,lineWidth,markerColor.Alpha(0.75))
			p.Fill(ui.Rect{X:px-handleSize/2,Y:r.Y+2,W:handleSize,H:handleSize},markerColor,2)
			labelText:=marker.Name
			if labelText=="" { labelText=marker.ID }
			label:=p.ShapeText(labelText,s.FontSize(9),0)
			p.Text(label,px+4,r.Y+4,markerColor)
		}

		if v.marqueeActive && v.marqueeMoved {
			left := min(v.marqueeStartX, v.marqueeCurrentX)
			top := min(v.marqueeStartY, v.marqueeCurrentY)
			width := float32(math.Abs(float64(v.marqueeCurrentX - v.marqueeStartX)))
			height := float32(math.Abs(float64(v.marqueeCurrentY - v.marqueeStartY)))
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
}
