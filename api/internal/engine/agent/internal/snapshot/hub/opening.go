package hub

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/frame"
)

type Opening interface {
	Open(
		ctx context.Context,
		threadID string,
		since int64,
		attach func(emit func(frame.Frame) bool) error,
	) (
		out <-chan frame.Frame,
	)
	Deleted(
		threadID string,
	)
}
