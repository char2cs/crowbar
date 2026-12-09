package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

func LedgerExit(
	st ledger.State,
	exited ledger.RunnerExited,
	reason string,
) (
	[]ledger.Row,
	error,
) {
	return ledger.Exit(st, exited, reason)
}
