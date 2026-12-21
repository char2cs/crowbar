package port

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type LedgerFeed interface {
	Subscribe(
		fn func(chatID string, rows []ledger.Row, state ledger.State),
	)
}
