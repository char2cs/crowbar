package ledger

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type Subscriber = func(chatID string, rows []ledger.Row, st ledger.State)
