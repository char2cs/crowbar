package runstate

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Runners interface {
	ByThread(
		threadID string,
	) (
		thread.AliasModelRunner,
		bool,
	)
}
