package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

func LedgerLose(
	st ledger.State,
	provider,
	sessionID,
	reason,
	runnerID string,
) (
	[]ledger.Row,
	error,
) {
	return ledger.Lose(st, provider, sessionID, reason, runnerID)
}
