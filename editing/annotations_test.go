package editing

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestAnnotationCommands(t *testing.T) {
	doc := sampleDocument()
	added, err := AddAnnotation(doc, timeline.Annotation{ID:"cue-1", Start:2*timeline.Second, End:4*timeline.Second, Text:"Hello", Speaker:"A", Color:"#88aaff"})
	if err != nil { t.Fatal(err) }
	moved, err := MoveAnnotation(added, "cue-1", 5*timeline.Second)
	if err != nil { t.Fatal(err) }
	if moved.Annotations[0].Start != 5*timeline.Second || moved.Annotations[0].End != 7*timeline.Second { t.Fatalf("move changed duration: %+v", moved.Annotations[0]) }
	resized, err := ResizeAnnotation(moved, "cue-1", AnnotationStart, 6*timeline.Second)
	if err != nil { t.Fatal(err) }
	if resized.Annotations[0].Start != 6*timeline.Second || resized.Annotations[0].End != 7*timeline.Second { t.Fatalf("resize moved opposite edge: %+v", resized.Annotations[0]) }
	updated, err := UpdateAnnotation(resized, "cue-1", "Updated", "B", "#ff0000")
	if err != nil { t.Fatal(err) }
	if updated.Annotations[0].Text != "Updated" || updated.Annotations[0].Speaker != "B" { t.Fatalf("metadata not updated: %+v", updated.Annotations[0]) }
	deleted, err := DeleteAnnotations(updated, []string{"cue-1"})
	if err != nil { t.Fatal(err) }
	if len(deleted.Annotations) != 0 { t.Fatal("annotation was not deleted") }
	if len(doc.Annotations) != 0 { t.Fatal("commands mutated input document") }
}

func TestAnnotationCommandsRejectInvalidAndStaleData(t *testing.T) {
	doc := sampleDocument()
	if _, err := AddAnnotation(doc, timeline.Annotation{ID:"bad", Start:timeline.Second, End:timeline.Second}); err == nil { t.Fatal("empty range should fail") }
	added, err := AddAnnotation(doc, timeline.Annotation{ID:"cue", Start:timeline.Second, End:2*timeline.Second})
	if err != nil { t.Fatal(err) }
	if _, err := AddAnnotation(added, timeline.Annotation{ID:"cue", Start:3*timeline.Second, End:4*timeline.Second}); err == nil { t.Fatal("duplicate ID should fail") }
	if _, err := MoveAnnotation(added, "missing", timeline.Second); err == nil { t.Fatal("stale move should fail") }
	if _, err := ResizeAnnotation(added, "cue", AnnotationEnd, timeline.Second); err == nil { t.Fatal("collapsed range should fail") }
	if _, err := DeleteAnnotations(added, []string{"cue", "missing"}); err == nil { t.Fatal("atomic delete should reject stale ID") }
	if len(added.Annotations) != 1 { t.Fatal("failed command mutated input") }
}

func TestDocumentValidationRejectsDuplicateAndInvalidAnnotations(t *testing.T) {
	doc := sampleDocument()
	doc.Annotations = []timeline.Annotation{
		{ID:"a", Start:0, End:timeline.Second},
		{ID:"a", Start:timeline.Second, End:2*timeline.Second},
	}
	if err := doc.Validate(); err == nil { t.Fatal("duplicate annotation IDs should fail") }
	doc.Annotations = []timeline.Annotation{{ID:"b", Start:2*timeline.Second, End:timeline.Second}}
	if err := doc.Validate(); err == nil { t.Fatal("reversed range should fail") }
}


func TestLinkedAnnotationEndpointsFollowResizeAndMove(t *testing.T) {
	doc := sampleDocument()
	doc.Annotations = []timeline.Annotation{
		{ID:"left", Start:timeline.Second, End:3*timeline.Second},
		{ID:"right", Start:3*timeline.Second, End:5*timeline.Second},
	}
	linked, err := LinkAnnotationEndpoints(doc, "left", "right")
	if err != nil { t.Fatal(err) }
	if linked.Annotations[0].EndLinkID != "right" || linked.Annotations[1].StartLinkID != "left" { t.Fatalf("link metadata = %+v", linked.Annotations) }
	resized, err := ResizeAnnotation(linked, "left", AnnotationEnd, 4*timeline.Second)
	if err != nil { t.Fatal(err) }
	if resized.Annotations[0].End != 4*timeline.Second || resized.Annotations[1].Start != 4*timeline.Second { t.Fatalf("resize did not propagate linked boundary: %+v", resized.Annotations) }
	moved, err := MoveAnnotation(resized, "right", 5*timeline.Second)
	if err != nil { t.Fatal(err) }
	if moved.Annotations[0].End != 5*timeline.Second || moved.Annotations[1].Start != 5*timeline.Second || moved.Annotations[1].End != 6*timeline.Second { t.Fatalf("move did not propagate linked boundary: %+v", moved.Annotations) }
	unlinked, err := UnlinkAnnotationEndpoints(moved, "left", "right")
	if err != nil { t.Fatal(err) }
	if unlinked.Annotations[0].EndLinkID != "" || unlinked.Annotations[1].StartLinkID != "" { t.Fatalf("unlink left metadata: %+v", unlinked.Annotations) }
}

func TestDeleteLinkedAnnotationUnlinksSurvivor(t *testing.T) {
	doc := sampleDocument()
	doc.Annotations = []timeline.Annotation{
		{ID:"left", Start:timeline.Second, End:2*timeline.Second, EndLinkID:"right"},
		{ID:"right", Start:2*timeline.Second, End:3*timeline.Second, StartLinkID:"left"},
	}
	updated, err := DeleteAnnotations(doc, []string{"right"})
	if err != nil { t.Fatal(err) }
	if len(updated.Annotations) != 1 || updated.Annotations[0].EndLinkID != "" { t.Fatalf("surviving cue retained dangling link: %+v", updated.Annotations) }
}

func TestLinkAnnotationEndpointsRejectNonAdjacentAndOccupiedEdges(t *testing.T) {
	doc := sampleDocument()
	doc.Annotations = []timeline.Annotation{
		{ID:"a", Start:timeline.Second, End:2*timeline.Second},
		{ID:"b", Start:3*timeline.Second, End:4*timeline.Second},
		{ID:"c", Start:4*timeline.Second, End:5*timeline.Second},
	}
	if _, err := LinkAnnotationEndpoints(doc, "a", "b"); err == nil { t.Fatal("non-adjacent endpoints should fail") }
	linked, err := LinkAnnotationEndpoints(doc, "b", "c")
	if err != nil { t.Fatal(err) }
	if _, err := LinkAnnotationEndpoints(linked, "b", "c"); err == nil { t.Fatal("occupied endpoints should fail") }
}
