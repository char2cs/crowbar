package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

func LedgerAnnounceCleared(
	st ledger.State,
	provider,
	sessionID string,
) (
	[]ledger.Row,
	error,
) {
	return ledger.AnnounceCleared(st, provider, sessionID)
}
