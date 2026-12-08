package transcript

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

const noteSpeaker = "crowbar"

func (f *turnFold) said() (
	out []domain.LedgerTurn,
) {
	var items []turnShown
	for _, u := range f.users {
		if it, ok := f.userTurn(u); ok {
			items = append(items, it)
		}
	}
	for _, m := range f.text.Messages() {
		if isSaid(m) {
			items = append(items, f.agentTurn(m))
		}
	}
	for _, n := range f.notices {
		items = append(items, f.noticeTurn(n))
	}
	slices.SortStableFunc(items, compareShown)
	out = make([]domain.LedgerTurn, 0, len(items))
	for _, it := range items {
		out = append(out, it.turn)
	}
	return out
}

func (f *turnFold) noticeTurn(
	n turnRowFact[string],
) turnShown {
	return turnShown{order: n.seq, seq: n.seq, turn: f.ledgerTurn(n.turnID, domain.LedgerTurn{
		ID: "notice-" + n.turnID, Role: domain.TurnRoleNotice, Text: n.body, At: n.at,
	})}
}

func (f *turnFold) userTurn(
	u turnRowFact[ledger.UserMessage],
) (
	turnShown,
	bool,
) {
	lt := domain.LedgerTurn{ID: u.turnID, Role: domain.TurnRoleUser, Text: u.body.Text, At: u.at}
	seq := u.seq
	switch u.body.Origin {
	case ledger.OriginCrowbar:
		t := f.turns[u.turnID]
		if t == nil || !t.started {
			return turnShown{}, false
		}
		lt.ID, lt.At, seq = u.body.RequestID, t.startAt, t.startSeq
	case ledger.OriginHarness:
		lt.Role = domain.TurnRoleHarness
	}
	lt = f.ledgerTurn(u.turnID, lt)
	if u.body.Origin == ledger.OriginNote {
		lt.Provider = noteSpeaker
	}
	return turnShown{order: seq, seq: seq, turn: lt}, true
}

func (f *turnFold) agentTurn(
	m ledger.MessageText,
) turnShown {
	lt := f.ledgerTurn(m.Key.TurnID, domain.LedgerTurn{
		ID: "msg-" + m.Key.MessageID, Role: domain.TurnRoleAssistant, Text: m.Text, At: m.At,
	})
	if t := f.turns[m.Key.TurnID]; t != nil {
		lt.Effort = t.effort
	}
	return turnShown{order: m.FirstSeq, seq: m.SettleSeq, turn: lt}
}

func (f *turnFold) ledgerTurn(
	turnID string,
	lt domain.LedgerTurn,
) domain.LedgerTurn {
	if t := f.turns[turnID]; t != nil {
		lt.Provider, lt.RunnerID, lt.SessionID = t.start.Provider, t.start.RunnerID, t.start.SessionID
	}
	return lt
}

func isSaid(
	m ledger.MessageText,
) bool {
	topLevel := m.Key.Scope == ""
	return topLevel && m.Settled && m.Text != ""
}

func compareShown(
	a turnShown,
	b turnShown,
) int {
	return cmp.Or(cmp.Compare(a.order, b.order), cmp.Compare(a.seq, b.seq))
}
