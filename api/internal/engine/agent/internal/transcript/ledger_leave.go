package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

func LedgerLeave(
	st ledger.State,
	runnerID string,
	command func(text string) bool,
) (
	[]ledger.Row,
	error,
) {
	return ledger.Leave(st, runnerID, command)
}
