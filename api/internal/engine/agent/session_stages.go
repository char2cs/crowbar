package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

type sessionStages struct {
	sessions *lifecycle.ResumeSessions
}

func newSessionStages(
	ports Ports,
	root *stages,
) sessionStages {
	live := root.live
	touch := snapshotTouch{root: root}
	ender := offLockEnder{ender: root.runner.ender, background: live.background}
	giveUp := lifecycle.NewSessionmoveGiveUp(ports.Ledger, live.table, ender, touch)
	claim := lifecycle.NewSessionmoveClaim(ports.Ledger, ports.LedgerOwners, giveUp)
	return sessionStages{
		sessions: lifecycle.NewResumeSessions(
			lifecycle.NewSessionAnnounce(ports.Ledger, ports.LedgerOwners, claim),
			resumeSettler{ledger: ports.Ledger},
			root.runner.retirer,
			ender,
			root.agents,
			live.table,
			touch,
		),
	}
}
