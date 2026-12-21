package ingestrole

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type Exiting interface {
	Retire(
		ctx context.Context,
		chatID string,
		runnerID string,
	)
	ForgetTelemetry(
		ctx context.Context,
		chatID string,
	)
	ExitRows(
		st ledger.State,
		chatID string,
		runnerID string,
	) (
		[]ledger.Row,
		error,
	)
}
