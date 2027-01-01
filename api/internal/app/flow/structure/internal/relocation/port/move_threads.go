package port

import (
	"context"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
)

type MoveThreads interface {
	Move(
		ctx context.Context,
		id string,
		move ledgermove.Move,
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
	CancelMove(
		ctx context.Context,
		id string,
		withdrawal ledgermove.Withdrawal,
	) (
		withdrawn string,
		err error,
	)
}
