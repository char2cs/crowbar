package handofffix

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type LedgerFake map[string][]ledger.Row

func (l LedgerFake) Rows(
	_ context.Context,
	chatID string,
) (
	[]ledger.Row,
	error,
) {
	return l[chatID], nil
}
