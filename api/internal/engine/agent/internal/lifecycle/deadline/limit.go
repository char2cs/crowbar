package deadline

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/quiet"
)

type Limit interface {
	Arm(
		ctx context.Context,
		threadID string,
		limit time.Duration,
	) error
	Hold(
		ctx context.Context,
		threadID string,
		verdict quiet.Verdict,
	)
}
