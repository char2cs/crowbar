package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/sessionmove"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
)

type sessionStages struct {
	sessions session.ResumeSessions
}

func newSessionStages(
	ports Ports,
	root *stages,
) sessionStages {
	live := root.live
	touch := relay.NewSnapshotTouch(&root.changes)
	ender := offLockEnder{ender: root.runner.ending, background: live.background}
	giveUp := sessionmove.NewGiveUp(ports.Ledger, live.table, ender.EndOffLock, touch)
	claim := sessionmove.NewClaim(ports.Ledger, ports.LedgerOwners, giveUp)
	return sessionStages{
		sessions: session.NewResumeSessions(
			sessionmove.NewAnnounce(ports.Ledger, ports.LedgerOwners, claim),
			resumeSettler{ledger: ports.Ledger}.Settle,
			root.runner.retirer,
			ender.EndOffLock,
			root.agents,
			live.table,
			touch,
		),
	}
}
