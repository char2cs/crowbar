package newthread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type PlaceThreads interface {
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
