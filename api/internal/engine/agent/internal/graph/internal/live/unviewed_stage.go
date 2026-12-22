package live

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/unviewed"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

func NewUnviewedEnd(
	history ledgerport.Ledger,
	running Live,
	ender unviewed.RunnerEnder,
) unviewed.Unviewing {
	return unviewed.NewUnviewing(
		history,
		running.Locks,
		running.Table,
		ender,
		running.Background,
		unviewed.NewViewedState(),
	)
}
