package haltdep

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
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
