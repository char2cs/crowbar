package access

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/frame"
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
}
