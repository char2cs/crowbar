package session

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func Assign(
	st ledger.State,
	provider string,
	sessionID string,
) (
	row.Row,
	error,
) {
	return ledger.Assign(st, provider, sessionID)
}
