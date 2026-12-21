package orphan

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type Orphan interface {
	Settle(
		ctx context.Context,
		threadID string,
	) (
		st ledger.State,
		err error,
	)
}
