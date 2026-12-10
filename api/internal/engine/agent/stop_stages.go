package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

type stopStages struct {
	interrupter *lifecycle.StopInterrupter
	moves       *lifecycle.MoveCancel
	stale       *lifecycle.StopStale
	thread      *lifecycle.StopThread
	kill        *lifecycle.KillThread
}

func newStopStages(
	ports Ports,
	root *stages,
) stopStages {
	live := root.live
	touch := snapshotTouch{root: root}
	stale := lifecycle.NewStopStale(ports.Ledger, live.table)
	moves := lifecycle.NewMoveCancel(ports.Ledger, touch)
	interrupter := lifecycle.NewStopInterrupter(
		live.conns,
		descriptorLookup{registry: root.descriptors},
		outboundCalls(mapping.NewOutbound),
		ports.Terminal,
		root.terminal.bracketedPaste,
	)
	runner := lifecycle.NewStopRunner(ports.Ledger, root.ingest.ingest, moves, root.runner.ender, live.background)
	end := lifecycle.NewStopEnd(live.parks, live.locks, live.phases, live.table, stale, runner, root.runner.ender)
	return stopStages{
		interrupter: interrupter,
		moves:       moves,
		stale:       stale,
		thread:      lifecycle.NewStopThread(end, interrupter),
		kill:        lifecycle.NewKillThread(end),
	}
}
