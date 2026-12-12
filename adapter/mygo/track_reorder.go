package mygo

type trackReorderDragState struct {
	TrackID string
	SourceIndex int
	TargetIndex int
}

type trackResizeDragState struct {
	TrackID string
	Index int
	Original float32
	Preview float32
}
