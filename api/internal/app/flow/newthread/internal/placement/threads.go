package placement

import (
	"context"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
)

type Threads interface {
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
}
