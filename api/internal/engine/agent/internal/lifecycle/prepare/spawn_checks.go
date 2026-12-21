package prepare

import (
	"context"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnflow"
)

type SpawnChecks interface {
	Run(
		ctx context.Context,
		threadID string,
		providerID string,
		staged *modelselection.Selection,
	) (
		pre spawnflow.SpawnPreflight,
		err error,
	)
}
