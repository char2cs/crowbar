package agent

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait"

func newTermwait(
	ports Ports,
	root *stages,
) *termwait.Watcher {
	return termwait.NewWatcher(termwait.Deps{
		Runners:   root.live.table,
		Ledger:    ports.Ledger,
		Screens:   ports.TerminalScreen,
		Providers: providerScreens{descriptors: root.lookup},
		Publish:   snapshotTouch{root: root}.Publish,
		OnNotice:  noticeFailer{locks: root.live.locks, ingest: root.ingest.watching}.FailTurn,
	})
}
