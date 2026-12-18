package handoffrecord

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type Ledger interface {
	Rows(ctx context.Context, chatID string) ([]ledger.Row, error)
}
