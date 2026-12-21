package reconcile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type BootMoveThreads interface {
	Get(
		ctx context.Context,
		id string,
	) (
		agent.Thread,
		error,
	)
	Move(
		ctx context.Context,
		id string,
		move ledger.Move,
	) (
		bool,
		error,
	)
	ApplyMove(
		ctx context.Context,
		id string,
		requestID string,
		note string,
	) error
}
