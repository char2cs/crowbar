package relocation

import (
	"context"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
)

type Relocator interface {
	Move(
		ctx context.Context,
		id string,
		move runner.Move,
	) (
		bool,
		error,
	)
	CancelMove(
		ctx context.Context,
		id string,
		withdrawal ledgermove.Withdrawal,
	) (
		withdrawn string,
		err error,
	)
	ApplyMove(
		ctx context.Context,
		id string,
		requestID string,
		note string,
	) error
	FailMove(
		ctx context.Context,
		id string,
		requestID string,
		reason string,
	) error
}
