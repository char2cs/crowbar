package conversation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type LedgerStates interface {
	State(
		ctx context.Context,
		threadID string,
	) (
		transcript.AliasLedgerState,
		error,
	)
}
