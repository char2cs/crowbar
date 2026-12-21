package guard

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

type Pending interface {
	RequireNoPending(
		ctx context.Context,
		threadID string,
	) error
	Replay(
		ctx context.Context,
		threadID string,
		requestID string,
		text string,
	) (
		sent submission.Submission,
		done bool,
		err error,
	)
}
