package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/prepare"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swap"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swap/displace"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swap/orphan"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swaplaunch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swaplaunch/handoff"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swaplaunch/provider"
)

type switchStages struct {
	provider provider.Provider
	resume   resume.Chat
}

func newSwitchStages(
	ports Ports,
	root *stages,
) switchStages {
	live := root.live
	orphans := orphan.NewOrphan(ports.Ledger, live.table)
	pending := orphan.NewPending(orphans, ports.LedgerReader)
	gate := swap.NewGate(swap.NewSettled(live.table), root.stop.stale.Settle, ports.Ledger, pending.WaitOut)
	launch := swaplaunch.NewLaunch(swaplaunch.Deps{
		Providers:   root.provider.choices,
		Descriptors: root.lookup,
		Store:       ports.Ledger,
		Clear:       gate.Clear,
		HandoffOf:   handoff.NewHandoff(root.feeds.windowing).Of,
		Displace:    displace.NewDisplace(live.table, orphans.Settle, root.runner.displacing).Displace,
		Start:       root.spawnRunner.Runner.Spawn,
		PlanLaunch:  prepare.PlanLaunch,
	})
	return switchStages{
		provider: provider.NewProvider(
			live.holds,
			live.phases,
			live.table,
			threadSettings{thread: root.thread}.Move,
			launch.SwitchLocked,
			root.records.Get,
		),
		resume: resume.NewChat(live.holds, live.phases, live.table, root.capabilities.provider, launch.SwitchLocked, root.records),
	}
}
