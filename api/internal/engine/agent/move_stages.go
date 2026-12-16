package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

type moveStages struct {
	request   *lifecycle.MoveRequest
	cancel    *lifecycle.MoveCancel
	watch     *lifecycle.DueWatch
	reconcile *lifecycle.ReconcileBoot
}

func newMoveStages(
	ports Ports,
	root *stages,
) moveStages {
	live := root.live
	touch := snapshotTouch{root: root}
	due := lifecycle.NewDueEmit(root.records, lifecycle.NewDueFacts(ports.Emitter, ports.DB))
	execute := lifecycle.NewMoveExecute(
		live.holds,
		ports.Ledger,
		live.table,
		root.runner.ender,
		movePrepares(movePrepare),
		due,
		root.thread,
		touch,
	)
	return moveStages{
		request: lifecycle.NewMoveRequest(ports.Ledger, touch),
		cancel:  root.stop.moves,
		watch:   lifecycle.NewDueWatch(execute, lifecycle.NewMoveWaiting(ports.LedgerSweep, ports.Ledger), live.background),
		reconcile: lifecycle.NewReconcileBoot(
			mcpLeftovers{registry: root.descriptors, accept: root.lookup.acceptsOverride, home: ports.Home},
			ports.LedgerSweep,
			lifecycle.NewReconcileRunner(ports.Ledger, root.stop.stale, root.runner.dirs, ports.Paths, ports.Home),
			lifecycle.NewReconcileMoves(ports.Ledger, root.thread),
			lifecycle.NewReconcileCompactions(ports.LedgerSweep, ports.Ledger),
		),
	}
}
