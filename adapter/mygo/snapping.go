package mygo

import (
	"math/big"

	"github.com/liuhengloveyou/gotimeline/engine"
	"github.com/liuhengloveyou/gotimeline/interaction"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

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

