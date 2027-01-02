package due

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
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
	Latest(
		ctx context.Context,
		threadID string,
	) (
		move ledgermove.Move,
		found bool,
		err error,
	)
	LetIn(
		ctx context.Context,
		space string,
		parent string,
		row string,
		following []string,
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
