package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/native"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/native/attachment"
)

func newNativeView(
	ports Ports,
	root *stages,
) native.View {
	live := root.live
	handover := root.runner.handover
	spawned := root.spawnRunner
	attach := attachment.NewAttach(
		live.conns,
		live.attached,
		live.surfaces,
		live.running,
		ports.Terminal,
		ports.BinPath,
		ports.Ledger,
		root.records.Get,
		spawned.Transport.AttachArgv,
		handover.HandOver,
		handover.ExitUnlessAnother,
		snapshotTouch{root: root},
	)
	detach := attachment.NewDetach(
		live.table,
		live.attached,
		live.surfaces,
		live.running,
		live.phases,
		ports.Terminal,
		spawned.Transport.ForSurface,
		spawned.Watch,
		handover.ExitUnlessAnother,
		root.runner.exits,
	)
	return native.NewView(live.holds, live.table, live.attached, live.background, handover.ExitUnlessAnother, attach.Attach, detach.Detach)
}
