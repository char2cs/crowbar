package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

func LedgerAnnounce(
	st ledger.State,
	provider,
	sessionID,
	owner,
	relayID string,
	servers []string,
) (
	[]ledger.Row,
	error,
) {
	return ledger.Announce(st, provider, sessionID, owner, relayID, servers)
}
