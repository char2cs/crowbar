package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type History interface {
	SessionOwner(ctx context.Context, provider, sessionID string) (string, bool, error)
	Read(ctx context.Context, chatID string, afterSeq int64, limit int) ([]ledger.Row, error)
	State(ctx context.Context, chatID string) (ledger.State, error)
}
