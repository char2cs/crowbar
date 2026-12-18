package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/unviewed"
)

func newUnviewedEnd(
	ports Ports,
	root *stages,
) *unviewed.End {
	live := root.live
	return unviewed.NewEnd(
		ports.Ledger,
		live.locks,
		live.table,
		root.runner.ender,
		live.background,
		unviewed.NewSet(),
	)
}
