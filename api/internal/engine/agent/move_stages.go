package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due/notice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move/command"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/reconcile"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/reconcile/repair"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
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
	touch := relay.NewSnapshotTouch(&root.changes)
	dueValue := notice.NewEmit(root.records, notice.NewFacts(ports.Emitter, ports.DB).MoveDue)
	execute := move.NewExecute(move.Deps{
		Holds:    live.holds,
		Store:    ports.Ledger,
		Live:     live.table,
		Quit:     root.runner.closing.Quit,
		Prepares: movePrepares(movePrepare).PrepareOf,
		EmitDue:  dueValue.Emit,
		Applier:  root.thread,
		Touch:    touch,
	})
	return moveStages{
		request: command.NewRequest(ports.Ledger, touch),
		cancel:  root.stop.moves,
		watch:   due.NewWatch(execute.Execute, move.NewWaiter(ports.LedgerSweep, ports.Ledger).Threads, live.background),
		reconcile: reconcile.NewBoot(
			mcpLeftovers{registry: root.descriptors, accept: lookup.NewOverrideCheck(root.descriptors), home: ports.Home}.Sweep,
			ports.LedgerSweep,
			reconcile.NewSettle(ports.Ledger, root.stop.stale.Settle, root.runner.dirs, ports.Paths, ports.Home),
			repair.NewMoves(ports.Ledger, root.thread).Repair,
			repair.NewCompactions(ports.LedgerSweep, ports.Ledger).End,
		),
	}
}
