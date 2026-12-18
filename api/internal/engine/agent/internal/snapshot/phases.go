package snapshot

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
)

type Phases interface {
	Of(
		threadID string,
	) phase.Phase
}
