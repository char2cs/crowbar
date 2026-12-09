package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

const (
	LedgerKindMarker        = ledger.KindMarker
	LedgerKindRunnerStarted = ledger.KindRunnerStarted
	LedgerKindUserMessage   = ledger.KindUserMessage
	LedgerKindTurnEnded     = ledger.KindTurnEnded
	LedgerKindTurnFailed    = ledger.KindTurnFailed
)
