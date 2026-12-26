package answer

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer/desk"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type Desk = desk.Desk

func NewDesk(
	ledger ledgerport.Ledger,
	now func() time.Time,
	after func(time.Duration) <-chan time.Time,
) *Desk {
	return desk.NewDesk(ledger, desk.Clock{Now: now, After: after})
}
