package ledgerwrite

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type History interface {
	SessionOwner(ctx context.Context, provider, sessionID string) (string, bool, error)
	Read(ctx context.Context, chatID string, afterSeq int64, limit int) ([]row.Row, error)
	State(ctx context.Context, chatID string) (ledger.State, error)
}
