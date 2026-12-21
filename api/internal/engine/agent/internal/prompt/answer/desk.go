package answer

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer/internal/desk"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Desk = desk.Desk

func NewDesk(
	ledger port.Ledger,
	now func() time.Time,
	after func(time.Duration) <-chan time.Time,
) Desk {
	return desk.NewDesk(ledger, desk.Clock{Now: now, After: after})
}
