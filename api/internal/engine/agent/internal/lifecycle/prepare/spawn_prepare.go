package prepare

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"
)

type SpawnPrepare interface {
	Run(
		ctx context.Context,
		threadID string,
		providerID string,
		runnerID string,
		in step.Input,
	) (
		prepared flow.Prepared,
		err error,
	)
}
