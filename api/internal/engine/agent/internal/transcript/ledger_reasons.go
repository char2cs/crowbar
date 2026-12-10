package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

const (
	LedgerReasonDeliveryFailed = ledger.ReasonDeliveryFailed
	LedgerReasonDaemonRestart  = ledger.ReasonDaemonRestart
	LedgerReasonRetracted      = ledger.ReasonRetracted
	LedgerReasonSessionLost    = ledger.ReasonSessionLost
	LedgerReasonStopped        = ledger.ReasonStopped
	LedgerReasonRunnerExited   = ledger.ReasonRunnerExited

	LedgerReasonProviderBuiltin = ledger.ReasonProviderBuiltin
)
