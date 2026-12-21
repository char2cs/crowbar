package prepare

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnflow"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnstep"
)

type SpawnPrepare interface {
	Run(
		ctx context.Context,
		threadID string,
		providerID string,
		runnerID string,
		in spawnstep.SpawnInput,
	) (
		prepared spawnflow.SpawnPrepared,
		err error,
	)
}
