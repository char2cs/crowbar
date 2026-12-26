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
	Unbind(
		relayID string,
	)
	Retire(
		runnerID string,
	) []string
	Release(
		runnerID string,
		tmpDir string,
		configFile string,
	) error
}
