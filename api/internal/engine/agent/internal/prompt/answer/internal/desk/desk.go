package desk

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer/internal/desk/internal/role"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Desk struct {
	role.Intake
	role.Outcome
	role.Teardown
}

func NewDesk(
	store port.Ledger,
	clock Clock,
) Desk {
	held := &tracking{slots: map[string]*slot{}, ledger: store, clock: clock}
	return Desk{Intake: held, Outcome: held, Teardown: held}
}
