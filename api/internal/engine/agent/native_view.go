package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/native"
)

func newNativeView(
	ports Ports,
	root *stages,
) *native.View {
	live := root.live
	handover := root.runner.handover
	spawned := root.spawnRunner
	attach := native.NewAttach(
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
	detach := native.NewDetach(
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
	return native.NewView(live.holds, live.table, live.attached, live.background, handover, attach, detach)
}
