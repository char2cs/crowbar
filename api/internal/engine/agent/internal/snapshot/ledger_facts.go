package snapshot

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type LedgerFacts struct {
	Conversations []transcript.AliasLedgerConversation
	Current       map[string]transcript.AliasLedgerConversation
	LastExit      *transcript.AliasLedgerRunnerExit
	Busy          bool
	PendingMove   *transcript.AliasLedgerMove
}

func FactsOf(
	st transcript.AliasLedgerState,
) (
	facts LedgerFacts,
) {
	facts = LedgerFacts{
		Conversations: st.Conversations(),
		Current:       map[string]transcript.AliasLedgerConversation{},
		Busy:          st.Busy(),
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

func (f LedgerFacts) differsFrom(
	other LedgerFacts,
) bool {
	return f.Busy != other.Busy ||
		!slices.EqualFunc(f.Conversations, other.Conversations, sameConversation) ||
		!sameExit(f.LastExit, other.LastExit) ||
		f.pendingMoveID() != other.pendingMoveID()
}

func (f LedgerFacts) pendingMoveID() string {
	if f.PendingMove == nil {
		return ""
	}
	return f.PendingMove.RequestID
}

func sameExit(
	a *transcript.AliasLedgerRunnerExit,
	b *transcript.AliasLedgerRunnerExit,
) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.RunnerID == b.RunnerID && a.Reason == b.Reason && a.ExitCode == b.ExitCode && a.At.Equal(b.At)
}

func sameConversation(
	x transcript.AliasLedgerConversation,
	y transcript.AliasLedgerConversation,
) bool {
	return x.Provider == y.Provider && x.SessionID == y.SessionID &&
		x.State == y.State && x.BoundAt.Equal(y.BoundAt)
}
