package ledger

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type Subscriber = func(chatID string, rows []ledgerrow.Row, st ledger.State)
