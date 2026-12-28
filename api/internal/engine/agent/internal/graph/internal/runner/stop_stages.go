package runner

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/plan"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/settle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/shutdown"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/interrupt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move/command"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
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
		threadID string,
		runnerID string,
		kept string,
	) shutdown.Planner {
		return plan.NewPlan(liveDiff, moves.CancelPending, threadID, runnerID, kept)
	}
	runner := shutdown.NewRunner(history, plans, ending.MarkEnding, background)
	end := halt.NewEnd(parks, locks, phases, live, settle.NewOpen(sweep, stale).Settle, runner.Stop, ending.Retire)
	return StopStages{
		Interrupter: interrupter,
		Moves:       moves,
		Stale:       stale,
		Thread:      halt.NewThread(end, interrupter.For),
		Kill:        interrupt.NewKillThread(end.End),
	}
}
