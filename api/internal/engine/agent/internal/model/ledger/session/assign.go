package session

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func Assign(
	st ledger.State,
	provider string,
	sessionID string,
) (
	ledger.Row,
	error,
) {
	return ledger.Assign(st, provider, sessionID)
}
