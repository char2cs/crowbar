package swap

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

type SwitchGate interface {
	Clear(
		ctx context.Context,
		hold lease.Hold,
		threadID string,
	) (
		retry bool,
		err error,
	)
}
