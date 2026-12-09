package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type RunnerEnder interface {
	EndOffLock(
		ctx context.Context,
		runner model.Runner,
		cause string,
	)
}
