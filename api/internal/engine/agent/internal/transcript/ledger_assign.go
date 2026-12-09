package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

func LedgerAssign(
	st ledger.State,
	provider,
	sessionID string,
) (
	ledger.Row,
	error,
) {
	return ledger.Assign(st, provider, sessionID)
}
