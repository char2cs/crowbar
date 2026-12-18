package conversation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type LedgerStates interface {
	State(
		ctx context.Context,
		threadID string,
	) (
		ledger.State,
		error,
	)
}
