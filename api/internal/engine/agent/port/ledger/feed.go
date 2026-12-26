package ledger

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type Feed interface {
	Subscribe(
		fn func(chatID string, rows []ledger.Row, state ledger.State),
	)
}
