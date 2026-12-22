package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/unviewed"
)

func newUnviewedEnd(
	ports Ports,
	root *stages,
) unviewed.Unviewing {
	live := root.live
	return unviewed.NewUnviewing(
		ports.Ledger,
		live.locks,
		live.table,
		root.runner.Ending,
		live.background,
		unviewed.NewViewedState(),
	)
}
