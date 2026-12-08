package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type MoveLedger interface {
	Rows(ctx context.Context, chatID string) ([]ledger.Row, error)
}
