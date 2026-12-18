package lifecycle

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type StopMoves interface {
	CancelPending(
		st ledger.State,
		reason string,
	) (
		[]ledger.Row,
		error,
	)
}
