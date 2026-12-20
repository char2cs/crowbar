package answer

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer/internal/desk"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Desk = desk.Desk

func NewDesk(
	ledger port.Ledger,
	clock Clock,
) *Desk {
	return desk.NewDesk(ledger, clock)
}
