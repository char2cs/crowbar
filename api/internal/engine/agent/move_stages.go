package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due/notice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move/command"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/reconcile"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/reconcile/repair"
)

type moveStages struct {
	request   command.Request
	cancel    command.Cancel
	watch     due.Watch
	reconcile reconcile.Boot
}

func newMoveStages(
	ports Ports,
	root *stages,
) moveStages {
	live := root.live
	touch := snapshotTouch{root: root}
	dueValue := notice.NewEmit(root.records, notice.NewFacts(ports.Emitter, ports.DB).MoveDue)
	execute := move.NewExecute(
		live.holds,
		ports.Ledger,
		live.table,
		root.runner.closing.Quit,
		movePrepares(movePrepare).PrepareOf,
		dueValue.Emit,
		root.thread,
		touch,
	)
	return moveStages{
		request: command.NewRequest(ports.Ledger, touch),
		cancel:  root.stop.moves,
		watch:   due.NewWatch(execute.Execute, move.NewMoveWaiting(ports.LedgerSweep, ports.Ledger).Threads, live.background),
		reconcile: reconcile.NewBoot(
			mcpLeftovers{registry: root.descriptors, accept: root.lookup.acceptsOverride, home: ports.Home}.Sweep,
			ports.LedgerSweep,
			reconcile.NewRunner(ports.Ledger, root.stop.stale.Settle, root.runner.dirs, ports.Paths, ports.Home),
			repair.NewMoves(ports.Ledger, root.thread).Repair,
			repair.NewCompactions(ports.LedgerSweep, ports.Ledger).End,
		),
	}
}
