package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

func LedgerSettle(
	st ledger.State,
	match func(ledger.Prompt) bool,
	reason string,
) (
	[]ledger.Row,
	error,
) {
	return ledger.Settle(st, match, reason)
}
