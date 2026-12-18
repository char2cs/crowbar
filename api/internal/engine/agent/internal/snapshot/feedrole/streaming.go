package feedrole

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/frame"
)

type Streaming interface {
	Subscribe(
		ctx context.Context,
		threadID string,
		since int64,
		windowBytes int64,
	) (
		<-chan frame.Frame,
		error,
	)
	Gone(
		threadID string,
	)
}
