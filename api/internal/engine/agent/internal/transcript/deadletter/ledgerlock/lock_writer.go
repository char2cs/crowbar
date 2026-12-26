package ledgerlock

import (
	"context"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type LockWriter interface {
	Do(
		ctx context.Context,
		chatID string,
		decide func(modelledger.State) ([]modelledger.Row, error),
	) (
		[]modelledger.Row,
		error,
	)
}
