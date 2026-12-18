package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/reconcile"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/wait"
)

type moveStages struct {
	request   *move.Request
	cancel    *move.Cancel
	watch     *due.Watch
	reconcile *reconcile.Boot
}

func newMoveStages(
	ports Ports,
	root *stages,
) moveStages {
	live := root.live
	touch := snapshotTouch{root: root}
	dueValue := due.NewEmit(root.records, due.NewFacts(ports.Emitter, ports.DB))
	execute := move.NewExecute(
		live.holds,
		ports.Ledger,
		live.table,
		root.runner.ender,
		movePrepares(movePrepare),
		dueValue,
		root.thread,
		touch,
	)
	return moveStages{
		request: move.NewRequest(ports.Ledger, touch),
		cancel:  root.stop.moves,
		watch:   due.NewWatch(execute, wait.NewMoveWaiting(ports.LedgerSweep, ports.Ledger), live.background),
		reconcile: reconcile.NewBoot(
			mcpLeftovers{registry: root.descriptors, accept: root.lookup.acceptsOverride, home: ports.Home},
			ports.LedgerSweep,
			reconcile.NewRunner(ports.Ledger, root.stop.stale, root.runner.dirs, ports.Paths, ports.Home),
			reconcile.NewMoves(ports.Ledger, root.thread),
			reconcile.NewCompactions(ports.LedgerSweep, ports.Ledger),
		),
	}
}
