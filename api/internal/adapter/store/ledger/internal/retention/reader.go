package retention

import (
	"context"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type Reader interface {
	Window(
		ctx context.Context,
		chatID string,
		spec ledgerrow.WindowSpec,
		keep []string,
	) (
		int64,
		error,
	)
}
