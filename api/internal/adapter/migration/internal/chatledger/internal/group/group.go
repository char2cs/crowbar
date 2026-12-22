package group

import (
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/turn"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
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
	row.Kind,
	any,
) {
	if g.Notice != nil {
		return row.KindTurnFailed, ledgerturn.Failed{Reason: ReasonNotice, Detail: g.Notice.Text}
	}
	interrupted := func(reason string) (
		row.Kind,
		any,
	) {
		return row.KindTurnEnded, ledgerturn.Ended{Status: string(ledgerturn.StatusInterrupted), Reason: reason, RunnerID: g.RunnerID}
	}
	if g.Inferred != nil {
		return interrupted(KindInferred)
	}
	if !g.ended() {
		return interrupted(prompt.ReasonDaemonRestart)
	}
	last := g.Replies[len(g.Replies)-1]
	switch last.Status {
	case StatusFailed:
		return row.KindTurnFailed, ledgerturn.Failed{Reason: StatusFailed}
	case StatusInterrupted, StatusAbandoned:
		return interrupted(last.Status)
	}
	return row.KindTurnEnded, ledgerturn.Ended{
		Status: string(ledgerturn.StatusDone), RunnerID: g.RunnerID, Effort: last.Effort, Diff: last.Diff,
	}
}
