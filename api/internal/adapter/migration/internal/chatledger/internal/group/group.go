package group

import (
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/turn"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type Group struct {
	Id, RunnerID, Provider string
	Head                   *turn.Turn
	Replies                []turn.Turn
	Notice                 *turn.Turn
	Start, End             time.Time
	Inferred               *turn.Interruption
}

func (g *Group) NeedsEnd() bool {
	return g != nil && g.Inferred == nil && !g.ended()
}

func (g *Group) ended() bool {
	if g.Notice != nil {
		return true
	}
	if len(g.Replies) == 0 {
		return false
	}
	last := g.Replies[len(g.Replies)-1]
	return last.EndedAt != nil || slices.Contains([]string{StatusFailed, StatusInterrupted, StatusAbandoned}, last.Status)
}

func (g *Group) Ending() (
	ledger.Kind,
	any,
) {
	if g.Notice != nil {
		return ledger.KindTurnFailed, ledger.TurnFailed{Reason: ReasonNotice, Detail: g.Notice.Text}
	}
	interrupted := func(reason string) (
		ledger.Kind,
		any,
	) {
		return ledger.KindTurnEnded, ledger.TurnEnded{Status: string(ledger.TurnStatusInterrupted), Reason: reason, RunnerID: g.RunnerID}
	}
	if g.Inferred != nil {
		return interrupted(KindInferred)
	}
	if !g.ended() {
		return interrupted(ledger.ReasonDaemonRestart)
	}
	last := g.Replies[len(g.Replies)-1]
	switch last.Status {
	case StatusFailed:
		return ledger.KindTurnFailed, ledger.TurnFailed{Reason: StatusFailed}
	case StatusInterrupted, StatusAbandoned:
		return interrupted(last.Status)
	}
	return ledger.KindTurnEnded, ledger.TurnEnded{
		Status: string(ledger.TurnStatusDone), RunnerID: g.RunnerID, Effort: last.Effort, Diff: last.Diff,
	}
}
