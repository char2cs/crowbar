package fold

import (
	"time"

	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type Fold struct {
	byKey   map[ledgermessage.Key]*message
	order   []*message
	ended   map[string]bool
	open    []*message
	joiners map[ledgermessage.Key][]*message
}

func latest(
	a,
	b time.Time,
) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

func (f *Fold) Apply(r ledgerrow.Row) {
	if f.byKey == nil {
		f.byKey, f.ended, f.joiners = map[ledgermessage.Key]*message{}, map[string]bool{}, map[ledgermessage.Key][]*message{}
	}
	switch r.Kind {
	case ledgerrow.KindAssistantText:
		f.applyText(r)
	case ledgerrow.KindTurnEnded, ledgerrow.KindTurnFailed:
		if r.Scope != "" || f.ended[r.TurnID] {
			return
		}
		f.ended[r.TurnID] = true
		f.settle(r, func(m *message) bool { return m.Key.TurnID == r.TurnID || m.late })
	case ledgerrow.KindRunnerExited:
		f.settle(r, func(*message) bool { return true })
	case ledgerrow.KindUserMessage, ledgerrow.KindTurnStarted, ledgerrow.KindPromptSettled, ledgerrow.KindSessionBound, ledgerrow.KindSessionLost, ledgerrow.KindMarker,
		ledgerrow.KindRunnerStarted, ledgerrow.KindReasoning, ledgerrow.KindToolCall, ledgerrow.KindAsk, ledgerrow.KindAskResolved, ledgerrow.KindSubagent, ledgerrow.KindPlan, ledgerrow.KindMove, ledgerrow.KindShell,
		ledgerrow.KindPromptQueued, ledgerrow.KindQueue:
	}
}

func (f *Fold) applyText(r ledgerrow.Row) {
	body, err := ledgerrow.DecodeBody[ledgermessage.AssistantText](r)
	if err != nil || body.MessageID == "" {
		return
	}
	key := ledgermessage.Key{TurnID: r.TurnID, Scope: r.Scope, MessageID: body.MessageID}
	m, ok := f.byKey[key]
	if !ok {
		m = &message{
			Content: ledgermessage.Content{Key: key, FirstSeq: r.Seq, At: r.At},
			reply:   body.Reply, chunks: map[int]chunk{}, late: f.ended[r.TurnID],
		}
		f.byKey[key] = m
		f.order, f.open = append(f.order, m), append(f.open, m)
		if m.reply != "" {
			target := ledgermessage.Key{TurnID: key.TurnID, Scope: key.Scope, MessageID: m.reply}
			f.joiners[target] = append(f.joiners[target], m)
		}
	}
	m.take(body)
	f.update(m, r)
}

func (f *Fold) settle(
	r ledgerrow.Row,
	which func(*message) bool,
) {
	open := f.open[:0]
	for _, m := range f.open {
		if !m.Settled && which(m) {
			m.forced = true
			f.update(m, r)
		}
		if !m.Settled {
			open = append(open, m)
		}
	}
	clear(f.open[len(open):])
	f.open = open
}

func (f *Fold) update(
	m *message,
	r ledgerrow.Row,
) {
	text, natural := m.text()
	settled := natural || m.forced
	changed := !m.Settled || text != m.Text
	if settled && changed {
		m.SettleSeq, m.SettledAt = r.Seq, r.At
	}
	m.Text, m.Settled = text, settled
}

func (f *Fold) Messages() (out []ledgermessage.Content) {
	out = make([]ledgermessage.Content, 0, len(f.order))
	for _, m := range f.order {
		if _, joined := f.joins(m); !joined {
			out = append(out, f.shown(m))
		}
	}
	return out
}

func (f *Fold) joins(m *message) (
	*message,
	bool,
) {
	if m.reply == "" {
		return nil, false
	}
	target, ok := f.byKey[ledgermessage.Key{TurnID: m.Key.TurnID, Scope: m.Key.Scope, MessageID: m.reply}]
	unrelated := target == m || !ledgermessage.Related(m.Text, target.Text)
	if !ok || unrelated {
		return nil, false
	}
	return target, true
}

func (f *Fold) shown(m *message) ledgermessage.Content {
	out := m.Content
	for _, j := range f.joiners[m.Key] {
		target, ok := f.joins(j)
		joinsHere := ok && target == m
		if !joinsHere || !j.Settled {
			continue
		}
		if text := fuller(out.Text, j.Text); text != out.Text {
			out.Text, out.SettleSeq = text, max(out.SettleSeq, j.SettleSeq)
			out.SettledAt = latest(out.SettledAt, j.SettledAt)
		}
	}
	return out
}
