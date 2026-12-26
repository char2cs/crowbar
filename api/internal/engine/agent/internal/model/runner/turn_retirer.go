package runner

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type TurnRetirer interface {
	Retire(
		threadID string,
		runnerID string,
	)
	ForgetTelemetry(
		ctx context.Context,
		threadID string,
	)
	ExitRows(
		st ledger.State,
		threadID string,
		runnerID string,
	) (
		[]ledger.Row,
		error,
	)
}
