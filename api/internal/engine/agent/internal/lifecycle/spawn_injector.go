package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
)

type SpawnInjector interface {
	Inject(
		ctx context.Context,
		req mcpinject.Request,
	) (
		mcpinject.Injection,
		error,
	)
}
