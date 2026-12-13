package editing

import (
	"errors"
	"fmt"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// AddAnnotation inserts a uniquely identified, non-empty labeled time range.
func AddAnnotation(doc timeline.Document, annotation timeline.Annotation) (timeline.Document, error) {
	if annotation.ID == "" { return timeline.Document{}, errors.New("annotation ID is required") }
	if annotation.Start < 0 || annotation.End <= annotation.Start { return timeline.Document{}, errors.New("annotation range must be non-negative and non-empty") }
	out := cloneDocument(doc)
	for _, existing := range out.Annotations {
		if existing.ID == annotation.ID { return timeline.Document{}, fmt.Errorf("annotation ID %q already exists", annotation.ID) }
	}
	out.Annotations = append(out.Annotations, annotation)
	if err := out.Validate(); err != nil { return timeline.Document{}, err }
	return out, nil
}

// MoveAnnotation moves a range without changing its duration.
func MoveAnnotation(doc timeline.Document, id string, start timeline.Time) (timeline.Document, error) {
	if start < 0 { return timeline.Document{}, errors.New("annotation start cannot be negative") }
	out := cloneDocument(doc)
	for i := range out.Annotations {
		if out.Annotations[i].ID != id { continue }
		duration := out.Annotations[i].End - out.Annotations[i].Start
		if start > timeline.Time(1<<63-1)-duration { return timeline.Document{}, errors.New("annotation end overflows") }
		old := out.Annotations[i]
		newEnd := start + duration
		if old.StartLinkID != "" { if peer := annotationByID(out.Annotations, old.StartLinkID); peer >= 0 { out.Annotations[peer].End = start } }
		if old.EndLinkID != "" { if peer := annotationByID(out.Annotations, old.EndLinkID); peer >= 0 { out.Annotations[peer].Start = newEnd } }
		out.Annotations[i].Start, out.Annotations[i].End = start, newEnd
		return out, out.Validate()
	}
	return timeline.Document{}, fmt.Errorf("annotation %q not found", id)
}

// ResizeAnnotation changes one edge. The opposite edge remains fixed.
func ResizeAnnotation(doc timeline.Document, id string, edge AnnotationEdge, position timeline.Time) (timeline.Document, error) {
	if position < 0 { return timeline.Document{}, errors.New("annotation edge cannot be negative") }
	out := cloneDocument(doc)
	for i := range out.Annotations {
		a := &out.Annotations[i]
		if a.ID != id { continue }
		switch edge {
		case AnnotationStart:
			if position >= a.End { return timeline.Document{}, errors.New("annotation start must precede end") }
			if a.StartLinkID != "" { if peer := annotationByID(out.Annotations, a.StartLinkID); peer >= 0 { out.Annotations[peer].End = position } }
			a.Start = position
		case AnnotationEnd:
			if position <= a.Start { return timeline.Document{}, errors.New("annotation end must follow start") }
			if a.EndLinkID != "" { if peer := annotationByID(out.Annotations, a.EndLinkID); peer >= 0 { out.Annotations[peer].Start = position } }
			a.End = position
		default:
			return timeline.Document{}, errors.New("unknown annotation edge")
		}
		return out, out.Validate()
	}
	return timeline.Document{}, fmt.Errorf("annotation %q not found", id)
}

type AnnotationEdge uint8
const (
	AnnotationStart AnnotationEdge = iota + 1
	AnnotationEnd
)

// UpdateAnnotation changes the editable label metadata without changing timing.
func UpdateAnnotation(doc timeline.Document, id, text, speaker, color string) (timeline.Document, error) {
	out := cloneDocument(doc)
	for i := range out.Annotations {
		if out.Annotations[i].ID != id { continue }
		out.Annotations[i].Text, out.Annotations[i].Speaker, out.Annotations[i].Color = text, speaker, color
		return out, out.Validate()
	}
	return timeline.Document{}, fmt.Errorf("annotation %q not found", id)
}

// DeleteAnnotations removes annotations atomically and rejects stale IDs.
func DeleteAnnotations(doc timeline.Document, ids []string) (timeline.Document, error) {
	if len(ids) == 0 { return cloneDocument(doc), nil }
	wanted := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if id == "" { return timeline.Document{}, errors.New("annotation ID is required") }
		wanted[id] = struct{}{}
	}
	out := cloneDocument(doc)
	found := make(map[string]struct{}, len(wanted))
	kept := make([]timeline.Annotation, 0, len(out.Annotations))
	for _, a := range out.Annotations {
		if _, ok := wanted[a.ID]; ok { found[a.ID] = struct{}{}; continue }
		if _, remove := wanted[a.StartLinkID]; remove { a.StartLinkID = "" }
		if _, remove := wanted[a.EndLinkID]; remove { a.EndLinkID = "" }
		kept = append(kept, a)
	}
	for id := range wanted {
		if _, ok := found[id]; !ok { return timeline.Document{}, fmt.Errorf("annotation %q not found", id) }
	}
	out.Annotations = kept
	return out, out.Validate()
}


// LinkAnnotationEndpoints links the end of the earlier cue to the start of
// the later cue. The shared boundary remains equal during subsequent edits.
func LinkAnnotationEndpoints(doc timeline.Document, leftID, rightID string) (timeline.Document, error) {
	if leftID == "" || rightID == "" || leftID == rightID { return timeline.Document{}, errors.New("two distinct annotation IDs are required") }
	out := cloneDocument(doc)
	left, right := annotationByID(out.Annotations, leftID), annotationByID(out.Annotations, rightID)
	if left < 0 || right < 0 { return timeline.Document{}, errors.New("annotation to link was not found") }
	if out.Annotations[left].End != out.Annotations[right].Start { return timeline.Document{}, errors.New("linked cue endpoints must already share the same time") }
	if out.Annotations[left].EndLinkID != "" || out.Annotations[right].StartLinkID != "" { return timeline.Document{}, errors.New("cue endpoint is already linked") }
	out.Annotations[left].EndLinkID = rightID
	out.Annotations[right].StartLinkID = leftID
	return out, out.Validate()
}

// UnlinkAnnotationEndpoints removes a reciprocal endpoint link without moving either cue.
func UnlinkAnnotationEndpoints(doc timeline.Document, leftID, rightID string) (timeline.Document, error) {
	out := cloneDocument(doc)
	left, right := annotationByID(out.Annotations, leftID), annotationByID(out.Annotations, rightID)
	if left < 0 || right < 0 { return timeline.Document{}, errors.New("annotation to unlink was not found") }
	if out.Annotations[left].EndLinkID != rightID || out.Annotations[right].StartLinkID != leftID { return timeline.Document{}, errors.New("cue endpoints are not linked to each other") }
	out.Annotations[left].EndLinkID = ""
	out.Annotations[right].StartLinkID = ""
	return out, out.Validate()
}

func annotationByID(annotations []timeline.Annotation, id string) int {
	for i := range annotations { if annotations[i].ID == id { return i } }
	return -1
}
