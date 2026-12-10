package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

type switchStages struct {
	provider *lifecycle.SwitchProvider
	resume   *lifecycle.ResumeChat
}

func newSwitchStages(
	ports Ports,
	root *stages,
) switchStages {
	live := root.live
	orphans := lifecycle.NewSwitchOrphans(ports.Ledger, live.table)
	pending := lifecycle.NewSwitchPending(orphans, ports.LedgerReader)
	gate := lifecycle.NewSwitchGate(lifecycle.NewSwitchSettled(live.table), root.stop.stale, ports.Ledger, pending)
	launch := lifecycle.NewSwitchLaunch(
		root.provider.choices,
		root.lookup,
		ports.Ledger,
		gate,
		lifecycle.NewSwitchHandoff(root.feeds.conversations),
		lifecycle.NewSwitchDisplace(live.table, orphans, root.runner.ender),
		root.spawnRunner.runner,
	)
	return switchStages{
		provider: lifecycle.NewSwitchProvider(
			live.holds,
			live.phases,
			live.table,
			threadSettings{thread: root.thread},
			launch,
		),
		resume: lifecycle.NewResumeChat(live.holds, live.phases, live.table, root.capabilities.provider, launch),
	}
}
