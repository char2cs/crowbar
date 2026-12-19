package live

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
)

type Phases interface {
	Enter(
		ctx context.Context,
		threadID string,
		current phase.Phase,
	) (
		leave func(),
	)
}
