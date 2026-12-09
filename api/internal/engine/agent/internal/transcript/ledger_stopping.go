package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

func LedgerStopping(
	st ledger.State,
) (
	[]ledger.Row,
	error,
) {
	return ledger.Stopping(st)
}
