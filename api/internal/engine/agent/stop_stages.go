package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/interrupt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

type stopStages struct {
	interrupter *interrupt.StopInterrupter
	moves       *move.Cancel
	stale       *halt.StopStale
	thread      *halt.StopThread
	kill        *interrupt.KillThread
}

func newStopStages(
	ports Ports,
	root *stages,
) stopStages {
	live := root.live
	touch := snapshotTouch{root: root}
	stale := halt.NewStopStale(ports.Ledger, live.table)
	moves := move.NewCancel(ports.Ledger, touch)
	interrupter := interrupt.NewStopInterrupter(
		live.conns,
		descriptorLookup{registry: root.descriptors},
		outboundCalls(mapping.NewOutbound),
		ports.Terminal,
		root.terminal.bracketedPaste,
	)
	runner := halt.NewStopRunner(ports.Ledger, root.ingest.ingest, moves, root.runner.ender, live.background)
	end := halt.NewStopEnd(live.parks, live.locks, live.phases, live.table, stale, runner, root.runner.ender)
	return stopStages{
		interrupter: interrupter,
		moves:       moves,
		stale:       stale,
		thread:      halt.NewStopThread(end, interrupter),
		kill:        interrupt.NewKillThread(end),
	}
}
