package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/plan"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/settle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/shutdown"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/interrupt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move/command"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

type stopStages struct {
	interrupter interrupt.Interrupter
	moves       command.Cancel
	stale       settle.Stale
	thread      halt.Thread
	kill        interrupt.KillThread
}

func newStopStages(
	ports Ports,
	root *stages,
) stopStages {
	live := root.live
	touch := snapshotTouch{root: root}
	stale := settle.NewStale(ports.Ledger, live.table)
	moves := command.NewCancel(ports.Ledger, touch)
	interrupter := interrupt.NewInterrupter(
		live.conns,
		descriptorLookup{registry: root.descriptors},
		outboundCalls(mapping.NewOutbound).OutboundCall,
		ports.Terminal,
		root.terminal.bracketedPaste.BracketedPaste,
	)
	plans := func(
		threadID string,
		runnerID string,
		kept string,
	) shutdown.Planner {
		return plan.NewPlan(root.ingest.watching.LiveDiff, moves.CancelPending, threadID, runnerID, kept)
	}
	runner := shutdown.NewRunner(ports.Ledger, plans, root.runner.ending.MarkEnding, live.background)
	end := halt.NewStopEnd(live.parks, live.locks, live.phases, live.table, stale.Settle, runner.Stop, root.runner.ending.Retire)
	return stopStages{
		interrupter: interrupter,
		moves:       moves,
		stale:       stale,
		thread:      halt.NewThread(end, interrupter.For),
		kill:        interrupt.NewKillThread(end.End),
	}
}
