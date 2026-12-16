package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func newNativeView(
	ports Ports,
	root *stages,
) *lifecycle.NativeView {
	live := root.live
	handover := root.runner.handover
	spawned := root.spawnRunner
	attach := lifecycle.NewNativeAttach(
		live.conns,
		live.attached,
		live.surfaces,
		live.running,
		ports.Terminal,
		ports.BinPath,
		ports.Ledger,
		root.records,
		spawned.transport,
		handover,
		snapshotTouch{root: root},
	)
	detach := lifecycle.NewNativeDetach(
		live.table,
		live.attached,
		live.surfaces,
		live.running,
		live.phases,
		ports.Terminal,
		spawned.transport,
		spawned.watch,
		handover,
		root.runner.exits,
	)
	return lifecycle.NewNativeView(live.holds, live.table, live.attached, live.background, handover, attach, detach)
}
