package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/native"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/native/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
)

func newNativeView(
	ports Ports,
	root *stages,
) native.View {
	live := root.live
	handover := root.runner.handover
	spawned := root.spawnRunner
	attach := attachment.NewAttach(attachment.AttachDeps{
		Conns:             live.conns,
		Attached:          live.attached,
		Surfaces:          live.surfaces,
		Running:           live.running,
		Terminal:          ports.Terminal,
		Bin:               ports.BinPath,
		Ledger:            ports.Ledger,
		GetRecord:         root.records.Get,
		AttachArgv:        spawned.Transport.AttachArgv,
		HandOver:          handover.HandOver,
		ExitUnlessAnother: handover.ExitUnlessAnother,
		Touch:             relay.NewSnapshotTouch(&root.changes),
	})
	detach := attachment.NewDetach(attachment.DetachDeps{
		Live:              live.table,
		Attached:          live.attached,
		Surfaces:          live.surfaces,
		Running:           live.running,
		Phases:            live.phases,
		Terminal:          ports.Terminal,
		ForSurface:        spawned.Transport.ForSurface,
		WatchExit:         spawned.Watch,
		ExitUnlessAnother: handover.ExitUnlessAnother,
		Exits:             root.runner.exits,
	})
	return native.NewView(live.holds, live.table, live.attached, live.background, handover.ExitUnlessAnother, attach.Attach, detach.Detach)
}
