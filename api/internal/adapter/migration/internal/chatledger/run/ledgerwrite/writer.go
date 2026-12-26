package ledgerwrite

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type Writer interface {
	Import(ctx context.Context, chatID string, rows []ledgerrow.Row) error
	Append(ctx context.Context, chatID string, rows ...ledgerrow.Row) ([]ledgerrow.Row, ledger.State, error)
	ImportAfter(ctx context.Context, chatID string, head int64, rows []ledgerrow.Row) error
}
