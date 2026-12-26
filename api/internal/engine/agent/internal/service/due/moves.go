package due

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Moves interface {
	Find(
		ctx context.Context,
		threadID string,
		requestID string,
	) (
		move extension.DueMove,
		open bool,
		err error,
	)
	Park(
		ctx context.Context,
		threadID string,
		requestID string,
		note string,
	) error
	Waiting(
		ctx context.Context,
		space string,
		folder string,
	) (
		waiting []extension.DueMove,
		err error,
	)
}

func New(
	deps Deps,
) Moves {
	return moving{ledger: deps.Ledger, sweep: deps.Sweep, records: deps.Records}
}
