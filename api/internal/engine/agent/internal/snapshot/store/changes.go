package store

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/state"
)

type Changes interface {
	Changed(
		ctx context.Context,
		change state.ThreadChange,
	)
	Touch(
		ctx context.Context,
		threadID string,
	)
	ApplyLedger(
		ctx context.Context,
		threadID string,
		change state.LedgerChange,
	) (
		flipped BusyFlip,
	)
}
