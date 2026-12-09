package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

func LedgerEndCompaction(
	st ledger.State,
) (
	[]ledger.Row,
	error,
) {
	return ledger.EndCompaction(st)
}
