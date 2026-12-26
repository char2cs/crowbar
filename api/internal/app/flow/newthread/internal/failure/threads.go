package failure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Threads interface {
	Fail(
		ctx context.Context,
		id string,
		reason string,
	) (
		agent.Thread,
		error,
	)
}
