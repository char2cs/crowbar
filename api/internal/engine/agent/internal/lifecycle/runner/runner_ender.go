package runner

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Ender interface {
	EndOffLock(
		ctx context.Context,
		runner model.Runner,
		cause string,
	)
}
