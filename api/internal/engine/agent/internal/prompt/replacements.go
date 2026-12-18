package prompt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
)

type Replacements interface {
	ReplacementPhase(
		threadID string,
	) phase.Phase
}
