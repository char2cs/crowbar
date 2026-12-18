package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/runstate"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/store"
)

func newSnapshot(
	ports Ports,
	root *stages,
) *store.Threads {
	return store.NewThreads(
		ports.Now().UnixMicro(),
		root.records,
		ports.LedgerReader,
		runstate.Runtime{
			Phases:    root.live.phases,
			Waits:     terminalWaits{termwait: root.termwait},
			Runners:   root.live.table,
			Terminals: root.live.attached,
		},
		root.feeds.feed,
	)
}
