package shutdown

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type StopPlanner interface {
	Running() bool
	Decide(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	)
}
