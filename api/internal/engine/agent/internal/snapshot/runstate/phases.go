package runstate

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Phases interface {
	Of(
		threadID string,
	) thread.LivePhase
}
