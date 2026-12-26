package ledger

import (
	"github.com/char2cs/crowbar/api/internal/adapter/store/ledger/internal/index"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type DeadLetter = ledgerrow.DeadLetter

type Subscriber = func(chatID string, rows []ledgerrow.Row, st ledger.State)

var ErrSessionClaimed = index.ErrSessionClaimed
