package newthread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type SubmitThreads interface {
	Fail(
		ctx context.Context,
		id string,
		reason string,
	) (
		agent.Thread,
		error,
	)
}
