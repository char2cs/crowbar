package fork

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
)

type SpawnFork interface {
	Run(
		ctx context.Context,
		req flow.ForkRequest,
		attachArgv []string,
	) (
		terminalSessionID string,
		carried selection.Selection,
		err error,
	)
}
