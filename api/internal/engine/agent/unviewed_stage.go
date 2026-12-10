package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func newUnviewedEnd(
	ports Ports,
	root *stages,
) *lifecycle.UnviewedEnd {
	live := root.live
	return lifecycle.NewUnviewedEnd(
		ports.Ledger,
		live.locks,
		live.table,
		root.runner.ender,
		live.background,
		lifecycle.NewUnviewedSet(),
	)
}
