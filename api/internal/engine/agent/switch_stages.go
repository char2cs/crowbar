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
	provider provider.SwitchProvider
	resume   resume.Chat
}

func newSwitchStages(
	ports Ports,
	root *stages,
) switchStages {
	live := root.live
	orphans := orphan.NewSwitchOrphans(ports.Ledger, live.table)
	pending := orphan.NewSwitchPending(orphans, ports.LedgerReader)
	gate := swap.NewSwitchGate(swap.NewSwitchSettled(live.table), root.stop.stale.Settle, ports.Ledger, pending.WaitOut)
	launch := swaplaunch.NewSwitchLaunch(
		root.provider.choices,
		root.lookup,
		ports.Ledger,
		gate.Clear,
		handoff.NewSwitchHandoff(root.feeds.windowing).Of,
		displace.NewSwitchDisplace(live.table, orphans.Settle, root.runner.displacing).Displace,
		root.spawnRunner.runner.Spawn,
		prepare.PlanLaunch,
	)
	return switchStages{
		provider: provider.NewSwitchProvider(
			live.holds,
			live.phases,
			live.table,
			threadSettings{thread: root.thread}.Move,
			launch.SwitchLocked,
		),
		resume: resume.NewChat(live.holds, live.phases, live.table, root.capabilities.provider, launch),
	}
}
