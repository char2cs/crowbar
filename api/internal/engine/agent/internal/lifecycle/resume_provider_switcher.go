package lifecycle

import (
	"context"

	threadhold "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
)

type ResumeProviderSwitcher interface {
	SwitchLocked(
		ctx context.Context,
		hold *threadhold.Hold,
		threadID string,
		providerID string,
	) (
		runnerID string,
		err error,
	)
}
