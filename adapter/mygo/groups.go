package mygo

import (
	"fmt"

	"github.com/liuhengloveyou/gotimeline/editing"
	"github.com/liuhengloveyou/gotimeline/timeline"
)

func nextClipRelationID(doc timeline.Document, kind string, refs []editing.ClipRef) string {
	base := kind
	if len(refs) > 0 && refs[0].ClipID != "" { base += "-" + refs[0].ClipID }
	used := make(map[string]struct{})
	for _, track := range doc.Tracks {
		for _, clip := range track.Clips {
			if kind == "group" && clip.GroupID != "" { used[clip.GroupID] = struct{}{} }
			if kind == "link" && clip.LinkID != "" { used[clip.LinkID] = struct{}{} }
		}
	}
	for suffix := 1; ; suffix++ {
		id := fmt.Sprintf("%s-%d", base, suffix)
		if _, exists := used[id]; !exists { return id }
	}
}
