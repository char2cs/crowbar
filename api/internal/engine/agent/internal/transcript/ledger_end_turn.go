package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

func LedgerEndTurn(
	st ledger.State,
	status ledger.TurnStatus,
	reason string,
) (
	[]ledger.Row,
	error,
) {
	return ledger.EndTurn(st, status, reason)
}
