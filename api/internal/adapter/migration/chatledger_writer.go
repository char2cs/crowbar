package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type chatledgerWriter interface {
	Import(ctx context.Context, chatID string, rows []ledger.Row) error
	Append(ctx context.Context, chatID string, rows ...ledger.Row) ([]ledger.Row, ledger.State, error)
	ImportAfter(ctx context.Context, chatID string, head int64, rows []ledger.Row) error
}
