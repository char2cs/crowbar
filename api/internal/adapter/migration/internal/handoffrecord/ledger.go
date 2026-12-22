package handoffrecord

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type Ledger interface {
	Rows(ctx context.Context, chatID string) ([]row.Row, error)
}
