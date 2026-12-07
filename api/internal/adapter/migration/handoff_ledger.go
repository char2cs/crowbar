package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type HandoffLedger interface {
	State(ctx context.Context, chatID string) (ledger.State, error)
}
