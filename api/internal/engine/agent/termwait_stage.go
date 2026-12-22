package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/screen"
)

func newTermwait(
	ports Ports,
	root *stages,
) termwait.Watcher {
	return termwait.NewWatcher(termwait.Deps{
		Runners:   root.live.table,
		Ledger:    ports.Ledger,
		Screens:   ports.TerminalScreen,
		Providers: screen.NewProviderScreens(root.lookup.Get),
		Publish:   relay.NewWaitPublisher(&root.changes),
		OnNotice:  noticeFailer{locks: root.live.locks, ingest: root.ingest.watching}.FailTurn,
	})
}
