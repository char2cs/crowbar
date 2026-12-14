package snapshot

type FrameType string

const (
	FrameRow     FrameType = "row"
	FrameReady   FrameType = "ready"
	FrameDelta   FrameType = "delta"
	FrameLive    FrameType = "live"
	FrameResync  FrameType = "resync"
	FrameDeleted FrameType = "deleted"
	FrameFailed  FrameType = "failed"
)
