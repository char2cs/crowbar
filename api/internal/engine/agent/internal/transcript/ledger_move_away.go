package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

func LedgerMoveAway(
	st ledger.State,
	provider,
	sessionID,
	toChat,
	runnerID string,
) (
	[]ledger.Row,
	error,
) {
	return ledger.MoveAway(st, provider, sessionID, toChat, runnerID)
}
