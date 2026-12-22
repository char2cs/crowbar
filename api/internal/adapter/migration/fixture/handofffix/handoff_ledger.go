package handofffix

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type LedgerFake map[string][]row.Row

func (l LedgerFake) Rows(
	_ context.Context,
	chatID string,
) (
	[]row.Row,
	error,
) {
	return l[chatID], nil
}
