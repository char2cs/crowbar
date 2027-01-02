package snapshot

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

type LedgerFacts struct {
	Conversations []session.Conversation
	Current       map[string]session.Conversation
	LastExit      *runner.ExitRecord
	Busy          bool
	Asking        bool
	PendingMove   *runner.Move
}

func FactsOf(
	st ledger.State,
) (
	facts LedgerFacts,
) {
	facts = LedgerFacts{
		Conversations: st.Conversations(),
		Current:       map[string]session.Conversation{},
		Busy:          st.Busy(),
		Asking:        len(st.OpenAsks()) > 0,
	}
	for _, c := range facts.Conversations {
		facts.Current[c.Provider], _ = st.Conversation(c.Provider)
	}
	if move, ok := st.PendingMove(); ok {
		facts.PendingMove = &move
	}
	if _, live := st.LiveRunner(); !live {
		if exit, ok := st.LastExit(); ok {
			facts.LastExit = &exit
		}
	}
	return facts
}

func (f LedgerFacts) DiffersFrom(
	other LedgerFacts,
) bool {
	return f.FlipsTo(other) ||
		!slices.EqualFunc(f.Conversations, other.Conversations, sameConversation) ||
		!sameExit(f.LastExit, other.LastExit)
}

func (f LedgerFacts) FlipsTo(
	other LedgerFacts,
) bool {
	return f.Busy != other.Busy || f.Asking != other.Asking || !sameMove(f.PendingMove, other.PendingMove)
}

func sameMove(
	a *runner.Move,
	b *runner.Move,
) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.RequestID == b.RequestID && slices.Equal(a.Following, b.Following)
}

func sameExit(
	a *runner.ExitRecord,
	b *runner.ExitRecord,
) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.RunnerID == b.RunnerID && a.Reason == b.Reason && a.ExitCode == b.ExitCode && a.At.Equal(b.At)
}

func sameConversation(
	x session.Conversation,
	y session.Conversation,
) bool {
	return x.Provider == y.Provider && x.SessionID == y.SessionID &&
		x.State == y.State && x.BoundAt.Equal(y.BoundAt)
}
