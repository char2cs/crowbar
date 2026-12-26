package session

import (
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
	resumesession "github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/sessionmove"
	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func NewResumeSessions(
	history ledgerport.Ledger,
	owners ledgerport.Owners,
	live table.Table[runnerexit.Exit],
	background presence.Background,
	ending process.Ending,
	retirer runnerdep.TurnRetirer,
	agents port.HookAgents,
	touch progress.Snapshots,
) resumesession.ResumeSessions {
	ender := offLockEnder{ender: ending, background: background}
	giveUp := sessionmove.NewGiveUp(history, live, ender.EndOffLock, touch)
	claim := sessionmove.NewClaim(history, owners, giveUp)
	return resumesession.NewResumeSessions(
		sessionmove.NewAnnounce(history, owners, claim),
		resumeSettler{ledger: history}.Settle,
		retirer,
		ender.EndOffLock,
		agents,
		live,
		touch,
	)
}
