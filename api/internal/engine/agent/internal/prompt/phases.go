package prompt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Phases interface {
	Enter(
		ctx context.Context,
		threadID string,
		phase thread.LivePhase,
	) (
		leave func(),
	)
}
