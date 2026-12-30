package runner

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/plan"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/settle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/shutdown"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/interrupt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move/command"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelrunner "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type StopStages struct {
	Interrupter interrupt.Interrupt
	Moves       command.Cancel
	Stale       settle.Stale
	Thread      halt.Thread
	Kill        interrupt.KillThread
	Halt        func(ctx context.Context, threadID, cause string) error
}

func NewStopStages(
	history ledgerport.Ledger,
	sweep ledgerport.Sweep,
	live table.Table[runnerexit.Exit],
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
	descriptors supplier.Descriptors,
	terminal terminalport.Host,
	bracketedPaste func(
		sessionID string,
	) (
		bool,
		error,
	),
	liveDiff func(
		threadID string,
		runnerID string,
	) string,
	ending process.Ending,
	background presence.Background,
	parks exclusion.Parks,
	locks exclusion.Locks,
	phases progress.Phases,
	touch progress.Snapshots,
) StopStages {
	stale := settle.NewStale(history, live)
	moves := command.NewCancel(history, touch)
	interrupter := interrupt.NewInterrupt(conns, descriptors, relay.OutboundCall, terminal, bracketedPaste)
	plans := func(
		cut func(st ledger.State, diff, kept string) ([]ledger.Row, error),
	) func(string, string, string) shutdown.Planner {
		return func(
			threadID string,
			runnerID string,
			kept string,
		) shutdown.Planner {
			return plan.NewPlan(liveDiff, moves.CancelPending, threadID, runnerID, kept, cut)
		}
	}
	endingWith := func(
		settled settle.Stale,
		cut func(st ledger.State, diff, kept string) ([]ledger.Row, error),
	) halt.End {
		runner := shutdown.NewRunner(history, plans(cut), ending.MarkEnding, background)
		return halt.NewEnd(parks, locks, phases, live, settled.Settle, runner.Stop, ending.Retire)
	}
	end := endingWith(settle.NewOpen(sweep, stale), plan.Stopped)
	return StopStages{
		Interrupter: interrupter,
		Moves:       moves,
		Stale:       stale,
		Thread:      halt.NewThread(end, interrupter.For),
		Kill:        interrupt.NewKillThread(end.End),
		Halt: func(
			ctx context.Context,
			threadID string,
			cause string,
		) error {
			halting := endingWith(settle.NewHalted(history, cause), func(
				st ledger.State,
				diff,
				_ string,
			) (
				[]ledger.Row,
				error,
			) {
				return modelrunner.Halt(st, diff, cause)
			})
			return interrupt.NewKillThread(halting.End).Kill(ctx, threadID)
		},
	}
}
