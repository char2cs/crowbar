package retention

import (
	"context"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type Deadletter interface {
	DeadLetter(
		ctx context.Context,
		d ledgerrow.DeadLetter,
	) error
	DeadLetterCount(
		ctx context.Context,
		reasons ...string,
	) (
		int,
		error,
	)
}
