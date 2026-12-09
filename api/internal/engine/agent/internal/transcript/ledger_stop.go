package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

func LedgerStop(
	st ledger.State,
	diff,
	interrupted string,
) (
	[]ledger.Row,
	error,
) {
	return ledger.Stop(st, diff, interrupted)
}
