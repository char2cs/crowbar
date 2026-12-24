package inject

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/mcpspec"
)

type Applier interface {
	Inject(
		ctx context.Context,
		req mcpspec.Request,
	) (
		mcpspec.Injection,
		error,
	)
	Retire(
		runnerID string,
	)
	Release(
		runnerID string,
		tmpDir string,
		configFile string,
	) error
}
