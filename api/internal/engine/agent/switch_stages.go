package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swap"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swaplaunch"
)

type switchStages struct {
	provider *swaplaunch.SwitchProvider
	resume   *resume.Chat
}

func newSwitchStages(
	ports Ports,
	root *stages,
) switchStages {
	live := root.live
	orphans := swap.NewSwitchOrphans(ports.Ledger, live.table)
	pending := swap.NewSwitchPending(orphans, ports.LedgerReader)
	gate := swap.NewSwitchGate(swap.NewSwitchSettled(live.table), root.stop.stale, ports.Ledger, pending)
	launch := swaplaunch.NewSwitchLaunch(
		root.provider.choices,
		root.lookup,
		ports.Ledger,
		gate,
		swaplaunch.NewSwitchHandoff(root.feeds.conversations),
		swap.NewSwitchDisplace(live.table, orphans, root.runner.ender),
		root.spawnRunner.runner,
	)
	return switchStages{
		provider: swaplaunch.NewSwitchProvider(
			live.holds,
			live.phases,
			live.table,
			threadSettings{thread: root.thread},
			launch,
		),
		resume: resume.NewChat(live.holds, live.phases, live.table, root.capabilities.provider, launch),
	}
}
