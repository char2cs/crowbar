package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot"
)

func newSnapshot(
	ports Ports,
	root *stages,
) *snapshot.Threads {
	return snapshot.NewThreads(
		ports.Now().UnixMicro(),
		root.records,
		ports.LedgerReader,
		snapshot.Runtime{
			Phases:    root.live.phases,
			Waits:     terminalWaits{termwait: root.termwait},
			Runners:   root.live.table,
			Terminals: root.live.attached,
		},
		root.feeds.fanout,
	)
}
