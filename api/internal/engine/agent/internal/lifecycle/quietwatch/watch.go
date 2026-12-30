package quietwatch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/quiet"
)

type Watch interface {
	Changed(
		threadID string,
	)
	Look(
		ctx context.Context,
		threadID string,
	)
	Subscribe(
		listener func(ctx context.Context, threadID string, verdict quiet.Verdict),
	)
}
