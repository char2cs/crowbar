package relocation

import (
	"context"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
)

type BootMoveThreads interface {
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
	FailMove(
		ctx context.Context,
		id string,
		requestID string,
		reason string,
	) error
}
