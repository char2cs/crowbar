package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type RunnerEnder interface {
	EndOffLock(
		ctx context.Context,
		runner session.Runner,
		cause string,
	)
}
