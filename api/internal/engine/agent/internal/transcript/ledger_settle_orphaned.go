package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

func LedgerSettleOrphaned(
	st ledger.State,
	live func(runnerID string) bool,
) (
	[]ledger.Row,
	error,
) {
	return ledger.SettleOrphaned(st, live)
}
