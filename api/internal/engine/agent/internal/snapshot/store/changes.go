package store

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/snapshot"
)

type Changes interface {
	Changed(
		ctx context.Context,
		change snapshot.ThreadChange,
	)
	Touch(
		ctx context.Context,
		threadID string,
	)
	ApplyLedger(
		ctx context.Context,
		threadID string,
		change snapshot.LedgerChange,
	) (
		flipped BusyFlip,
	)
}
