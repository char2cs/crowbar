package prompt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Replacements interface {
	ReplacementPhase(
		threadID string,
	) thread.LivePhase
}
