package orphan

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

type SwitchPending interface {
	WaitOut(
		ctx context.Context,
		hold lease.Hold,
		threadID string,
	) (
		waited bool,
		err error,
	)
}
