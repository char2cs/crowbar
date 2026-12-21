package desk

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer/desk/internal/pending"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Desk struct {
	pending.Intake
	pending.Outcome
	pending.Teardown
}

func NewDesk(
	store port.Ledger,
	clock Clock,
) Desk {
	held := &tracking{slots: map[string]*slot{}, ledger: store, clock: clock}
	return Desk{Intake: held, Outcome: held, Teardown: held}
}
