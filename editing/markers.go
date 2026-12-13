package editing

import (
	"errors"
	"fmt"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

// AddMarker appends a uniquely identified timeline marker.
func AddMarker(doc timeline.Document, marker timeline.Marker) (timeline.Document,error) {
	if marker.ID=="" { return timeline.Document{},errors.New("marker ID is required") }
	if marker.Position<0 { return timeline.Document{},errors.New("marker position cannot be negative") }
	out:=cloneDocument(doc)
	for _,existing:=range out.Markers {
		if existing.ID==marker.ID { return timeline.Document{},fmt.Errorf("marker ID %q already exists",marker.ID) }
	}
	out.Markers=append(out.Markers,marker)
	if err:=out.Validate();err!=nil { return timeline.Document{},err }
	return out,nil
}

// MoveMarker changes a marker's absolute timeline position.
func MoveMarker(doc timeline.Document, markerID string, position timeline.Time) (timeline.Document,error) {
	if position<0 { return timeline.Document{},errors.New("marker position cannot be negative") }
	out:=cloneDocument(doc)
	for i:=range out.Markers {
		if out.Markers[i].ID==markerID {
			out.Markers[i].Position=position
			return out,out.Validate()
		}
	}
	return timeline.Document{},fmt.Errorf("marker %q not found",markerID)
}

// DeleteMarkers removes a set of markers atomically.
func DeleteMarkers(doc timeline.Document, markerIDs []string) (timeline.Document,error) {
	if len(markerIDs)==0 { return cloneDocument(doc),nil }
	wanted:=make(map[string]struct{},len(markerIDs))
	for _,id:=range markerIDs {
		if id=="" { return timeline.Document{},errors.New("marker ID is required") }
		wanted[id]=struct{}{}
	}
	out:=cloneDocument(doc)
	found:=make(map[string]struct{},len(wanted))
	kept:=make([]timeline.Marker,0,len(out.Markers))
	for _,marker:=range out.Markers {
		if _,remove:=wanted[marker.ID];remove { found[marker.ID]=struct{}{}; continue }
		kept=append(kept,marker)
	}
	for id:=range wanted {
		if _,ok:=found[id];!ok { return timeline.Document{},fmt.Errorf("marker %q not found",id) }
	}
	out.Markers=kept
	return out,out.Validate()
}


// UpdateMarkerMetadata changes a marker's visible label and optional hex color.
func UpdateMarkerMetadata(doc timeline.Document, markerID, name, color string) (timeline.Document, error) {
	out := cloneDocument(doc)
	for i := range out.Markers {
		if out.Markers[i].ID != markerID { continue }
		out.Markers[i].Name, out.Markers[i].Color = name, color
		return out, out.Validate()
	}
	return timeline.Document{}, fmt.Errorf("marker %q not found", markerID)
}
