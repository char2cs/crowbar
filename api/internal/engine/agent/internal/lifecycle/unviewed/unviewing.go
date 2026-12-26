package unviewed

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type Unviewing interface {
	Viewed(
		threadID string,
	)
	Unviewed(
		ctx context.Context,
		threadID string,
	)
	Changed(
		threadID string,
		st ledger.State,
	)
}
