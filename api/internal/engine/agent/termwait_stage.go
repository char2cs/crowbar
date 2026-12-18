package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

func newTermwait(
	ports Ports,
	root *stages,
) *prompt.Termwait {
	return prompt.NewTermwait(prompt.TermwaitDeps{
		Runners:   root.live.table,
		Ledger:    ports.Ledger,
		Screens:   ports.TerminalScreen,
		Providers: providerScreens{descriptors: root.lookup},
		Publish:   snapshotTouch{root: root}.Publish,
		OnNotice:  noticeFailer{locks: root.live.locks, ingest: root.ingest.watching}.FailTurn,
	})
}
