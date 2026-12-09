package snapshot

type FrameType string

const (
	FrameRow     FrameType = "row"
	FrameReady   FrameType = "ready"
	FrameDelta   FrameType = "delta"
	FrameResync  FrameType = "resync"
	FrameDeleted FrameType = "deleted"
	FrameFailed  FrameType = "failed"
)
