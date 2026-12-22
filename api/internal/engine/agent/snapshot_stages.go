package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/screen"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/store/runstate"
)

func newSnapshot(
	ports Ports,
	root *stages,
) snapshotStages {
	threads, changes := store.NewThreads(
		ports.Now().UnixMicro(),
		root.records,
		ports.LedgerReader,
		runstate.Runtime{
			Phases:    root.live.phases,
			Waits:     terminalWaits{termwait: root.termwait},
			Runners:   root.live.table,
			Terminals: screen.NewTerminalAttached(root.live.attached),
		},
		root.feeds.Publishing.Announce,
	)
	return snapshotStages{threads: threads, changes: changes}
}

type snapshotStages struct {
	threads store.Threads
	changes store.Changes
}
