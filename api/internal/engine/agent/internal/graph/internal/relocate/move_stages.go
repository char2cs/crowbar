package relocate

import (
	"context"
	"database/sql"

	eventport "github.com/char2cs/crowbar/api/internal/engine/agent/port/event"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due/notice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/finish"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move/command"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/reconcile"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/reconcile/repair"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
)

type MoveStages struct {
	Request   command.Request
	Watch     due.Watch
	Reconcile reconcile.Boot
}

func NewMoveStages(
	history ledgerport.Ledger,
	sweep ledgerport.Sweep,
	records supplier.Records,
	emitter eventport.Emitter,
	db *sql.DB,
	holds lease.Holds,
	live table.Table[runnerexit.Exit],
	background presence.Background,
	quit func(
		ctx context.Context,
		runner model.Runner,
		cause string,
	) error,
	applier move.Applier,
	touch progress.Snapshots,
	descriptors descriptor.Registry,
	accept func(
		raw []byte,
	) bool,
	settleStale func(
		ctx context.Context,
		threadID string,
	) error,
	dirs runnerdep.Dirs,
	paths env.Paths,
	home string,
	handed finish.Finish,
) MoveStages {
	dueValue := notice.NewEmit(records, notice.NewFacts(emitter, db).MoveDue)
	execute := move.NewExecute(move.Deps{
		Holds:    holds,
		Store:    history,
		Live:     live,
		Quit:     quit,
		Prepares: movePrepares(movePrepare).PrepareOf,
		EmitDue:  dueValue.Emit,
		Applier:  applier,
		Touch:    touch,
	})
	watch := due.NewWatch(execute.Execute, move.NewWaiter(sweep, history).Threads, handed.Await, background)
	return MoveStages{
		Request: command.NewRequest(history, touch, handed.Owed, watch.Later),
		Watch:   watch,
		Reconcile: reconcile.NewBoot(
			mcpLeftovers{registry: descriptors, accept: accept, home: home}.Sweep,
			sweep,
			reconcile.NewSettle(history, settleStale, dirs, paths, home),
			repair.NewMoves(history, applier).Repair,
			repair.NewCompactions(sweep, history).End,
		),
	}
}
