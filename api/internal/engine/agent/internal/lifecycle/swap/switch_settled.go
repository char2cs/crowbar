package swap

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

type SwitchSettled interface {
	Wait(
		ctx context.Context,
		hold lease.Hold,
		threadID string,
	) error
}
