package swaplaunch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

type SwitchLaunch interface {
	SwitchLocked(
		ctx context.Context,
		hold lease.Hold,
		threadID string,
		providerID string,
	) (
		runnerID string,
		err error,
	)
}
