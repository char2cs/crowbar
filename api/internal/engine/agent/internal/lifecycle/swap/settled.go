package swap

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

type Settled interface {
	Wait(
		ctx context.Context,
		hold lease.Hold,
		threadID string,
	) error
}
