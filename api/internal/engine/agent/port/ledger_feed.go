package port

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type LedgerFeed interface {
	Subscribe(
		fn func(chatID string, rows []ledger.Row, state ledger.State),
	)
}
