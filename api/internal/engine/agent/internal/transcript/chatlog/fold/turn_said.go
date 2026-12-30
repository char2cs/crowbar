package fold

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
)

const noteSpeaker = "crowbar"

func (f *turnFold) Said() (
	out []chat.LedgerTurn,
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
	out = make([]chat.LedgerTurn, 0, len(items))
	for _, it := range items {
		out = append(out, it.turn)
	}
	return out
}

func (f *turnFold) noticeTurn(
	n turnRowFact[string],
) turnShown {
	return turnShown{order: n.seq, seq: n.seq, turn: f.ledgerTurn(n.turnID, chat.LedgerTurn{
		ID: "notice-" + n.turnID, Role: chat.TurnRoleNotice, Text: n.body, At: n.at,
	})}
}

func (f *turnFold) userTurn(
	u turnRowFact[prompt.UserMessage],
) (
	turnShown,
	bool,
) {
	lt := chat.LedgerTurn{ID: u.turnID, Role: chat.TurnRoleUser, Text: u.body.Text, At: u.at}
	seq := u.seq
	switch u.body.Origin {
	case ledgerprompt.OriginProvider:
		lt.Author = background.AuthorPerson
	case prompt.OriginCrowbar:
		t := f.Turns[u.turnID]
		if t == nil || !t.Started {
			return turnShown{}, false
		}
		lt.ID, lt.At, seq = u.body.RequestID, t.startAt, t.startSeq
		lt.Author = u.body.Sender.OrPerson()
	case ledgerprompt.OriginHarness:
		lt.Role = chat.TurnRoleHarness
	}
	lt = f.ledgerTurn(u.turnID, lt)
	if u.body.Origin == ledgerprompt.OriginNote {
		lt.Provider = noteSpeaker
	}
	return turnShown{order: seq, seq: seq, turn: lt}, true
}

func (f *turnFold) agentTurn(
	m ledgermessage.Content,
) turnShown {
	lt := f.ledgerTurn(m.Key.TurnID, chat.LedgerTurn{
		ID: "msg-" + m.Key.MessageID, Role: chat.TurnRoleAssistant, Text: m.Text, At: m.At,
		Author: background.AuthorAgent,
	})
	if t := f.Turns[m.Key.TurnID]; t != nil {
		lt.Effort = t.effort
	}
	return turnShown{order: m.FirstSeq, seq: m.SettleSeq, turn: lt}
}

func (f *turnFold) ledgerTurn(
	turnID string,
	lt chat.LedgerTurn,
) chat.LedgerTurn {
	if t := f.Turns[turnID]; t != nil {
		lt.Provider, lt.RunnerID, lt.SessionID = t.start.Provider, t.start.RunnerID, t.start.SessionID
	}
	return lt
}

func isSaid(
	m ledgermessage.Content,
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
