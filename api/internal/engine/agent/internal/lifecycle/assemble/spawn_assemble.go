package assemble

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnflow"
)

type SpawnAssemble interface {
	Run(
		ctx context.Context,
		prepared spawnflow.SpawnPrepared,
	) (
		assembled spawnflow.SpawnAssembled,
		err error,
	)
}
