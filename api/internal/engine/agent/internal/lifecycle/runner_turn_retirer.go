package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type RunnerTurnRetirer interface {
	Retire(
		threadID string,
		runnerID string,
	)
	ForgetTelemetry(
		ctx context.Context,
		threadID string,
	)
	ExitRows(
		st transcript.AliasLedgerState,
		threadID string,
		runnerID string,
	) (
		[]transcript.AliasLedgerRow,
		error,
	)
}
