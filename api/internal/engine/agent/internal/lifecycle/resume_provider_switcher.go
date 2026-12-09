package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type ResumeProviderSwitcher interface {
	SwitchLocked(
		ctx context.Context,
		hold *thread.LiveHold,
		threadID string,
		providerID string,
	) (
		runnerID string,
		err error,
	)
}
