package assemble

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"
)

type SpawnAssemble interface {
	Run(
		ctx context.Context,
		prepared flow.Prepared,
	) (
		assembled flow.Assembled,
		err error,
	)
}
