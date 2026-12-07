package transcript

import (
	"cmp"
	"slices"
	"sort"
	"strings"
	"time"
)

const IndexComplete = -1

func ReplyID(turnID string) string { return "final-" + turnID }

func (s State) MessageTurn(
	scope,
	messageID string,
) (
	string,
	bool,
) {
	m, ok := s.keys.messages[ref(scope, messageID)]
	return m.turnID, ok
}

func (s State) HasChunk(
	scope,
	messageID string,
	index int,
) bool {
	return slices.Contains(s.keys.messages[ref(scope, messageID)].indexes, index)
}

func (s State) LastMessage(turnID string) (
	string,
	bool,
) {
	id, ok := s.keys.lastMain[turnID]
	return id, ok
}

func (s State) Reply(turnID string) (
	messageID,
	text string,
	ok bool,
) {
	id := ReplyID(turnID)
	if !s.HasChunk("", id, IndexComplete) {
		return "", "", false
	}
	return id, s.WholeText("", id), true
}

func (s State) ReplyBefore(turnID string) (
	prev,
	reply string,
	ok bool,
) {
	if _, spoke := s.keys.lastMain[turnID]; spoke {
		return "", "", false
	}
	turns := s.keys.turns
	i := slices.IndexFunc(turns, func(t keptTurn) bool { return t.id == turnID })
	if i < 1 || turns[i-1].runnerID != turns[i].runnerID {
		return "", "", false
	}
	prev = turns[i-1].id
	id := ReplyID(prev)
	if s.keys.lastMain[prev] != id || !s.HasChunk("", id, IndexComplete) {
		return "", "", false
	}
	return prev, s.WholeText("", id), true
}

func (s State) WholeText(
	scope,
	messageID string,
) string {
	return s.keys.messages[ref(scope, messageID)].whole
}

func (s *State) applyAssistantText(r Row) {
	body, err := DecodeBody[AssistantText](r)
	if err != nil || body.MessageID == "" {
		return
	}
	k := s.keys.init()
	key := ref(r.Scope, body.MessageID)
	m, seen := k.messages[key]
	if !seen {
		m.turnID = r.TurnID
		if r.Scope == "" {
			k.lastMain[r.TurnID] = body.MessageID
		}
	}
	if !slices.Contains(m.indexes, body.Index) {
		m.indexes = append(slices.Clip(m.indexes), body.Index)
	}
	if body.Index == IndexComplete {
		m.whole = fuller(m.whole, body.Text)
	}
	k.messages[key] = m
}

func fuller(
	text,
	next string,
) string {
	extends := len(next) > len(text) && strings.HasPrefix(next, text)
	if text == "" || extends {
		return next
	}
	return text
}

func Related(
	a,
	b string,
) bool {
	return strings.HasPrefix(a, b) || strings.HasPrefix(b, a)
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

func (m *message) text() (
	string,
	bool,
) {
	stream, final := m.stream()
	text := ""
	if final {
		text = stream
	}
	for _, c := range m.completes {
		text = fuller(text, c)
	}
	if final {
		return text, true
	}
	if text == "" {
		return m.present(), len(m.completes) > 0
	}
	return fuller(text, stream), true
}

func (m *message) stream() (
	string,
	bool,
) {
	var b strings.Builder
	for i := 0; ; i++ {
		c, ok := m.chunks[i]
		if !ok {
			return b.String(), false
		}
		b.WriteString(c.text)
		if c.final {
			return b.String(), true
		}
	}
}

func (m *message) present() string {
	indexes := make([]int, 0, len(m.chunks))
	for i := range m.chunks {
		indexes = append(indexes, i)
	}
	sort.Ints(indexes)
	var b strings.Builder
	for _, i := range indexes {
		b.WriteString(m.chunks[i].text)
	}
	return b.String()
}

func (f *MessageFold) Apply(r Row) {
	if f.byKey == nil {
		f.byKey, f.ended, f.joiners = map[MessageKey]*message{}, map[string]bool{}, map[MessageKey][]*message{}
	}
	switch r.Kind {
	case KindAssistantText:
		f.applyText(r)
	case KindTurnEnded, KindTurnFailed:
		if r.Scope != "" || f.ended[r.TurnID] {
			return
		}
		f.ended[r.TurnID] = true
		f.settle(r, func(m *message) bool { return m.Key.TurnID == r.TurnID || m.late })
	case KindRunnerExited:
		f.settle(r, func(*message) bool { return true })
	case KindUserMessage, KindTurnStarted, KindPromptSettled, KindSessionBound, KindSessionLost, KindMarker,
		KindRunnerStarted, KindReasoning, KindToolCall, KindAsk, KindAskResolved, KindSubagent, KindPlan, KindMove, KindShell:
	}
}

func (f *MessageFold) applyText(r Row) {
	body, err := DecodeBody[AssistantText](r)
	if err != nil || body.MessageID == "" {
		return
	}
	key := MessageKey{TurnID: r.TurnID, Scope: r.Scope, MessageID: body.MessageID}
	m, ok := f.byKey[key]
	if !ok {
		m = &message{
			MessageText: MessageText{Key: key, FirstSeq: r.Seq, At: r.At},
			reply:       body.Reply, chunks: map[int]chunk{}, late: f.ended[r.TurnID],
		}
		f.byKey[key] = m
		f.order, f.open = append(f.order, m), append(f.open, m)
		if m.reply != "" {
			target := MessageKey{TurnID: key.TurnID, Scope: key.Scope, MessageID: m.reply}
			f.joiners[target] = append(f.joiners[target], m)
		}
	}
	m.take(body)
	f.update(m, r)
}

func (m *message) take(body AssistantText) {
	if body.Index == IndexComplete {
		m.completes = append(m.completes, body.Text)
		m.Phase = cmp.Or(body.Phase, m.Phase)
		return
	}
	if _, dup := m.chunks[body.Index]; !dup {
		m.chunks[body.Index] = chunk{text: body.Text, final: body.Final}
	}
}

func (f *MessageFold) settle(
	r Row,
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

func (f *MessageFold) update(
	m *message,
	r Row,
) {
	text, natural := m.text()
	settled := natural || m.forced
	changed := !m.Settled || text != m.Text
	if settled && changed {
		m.SettleSeq, m.SettledAt = r.Seq, r.At
	}
	m.Text, m.Settled = text, settled
}

func (f *MessageFold) Messages() (out []MessageText) {
	out = make([]MessageText, 0, len(f.order))
	for _, m := range f.order {
		if _, joined := f.joins(m); !joined {
			out = append(out, f.shown(m))
		}
	}
	return out
}

func (f *MessageFold) joins(m *message) (
	*message,
	bool,
) {
	if m.reply == "" {
		return nil, false
	}
	target, ok := f.byKey[MessageKey{TurnID: m.Key.TurnID, Scope: m.Key.Scope, MessageID: m.reply}]
	unrelated := target == m || !Related(m.Text, target.Text)
	if !ok || unrelated {
		return nil, false
	}
	return target, true
}

func (f *MessageFold) shown(m *message) MessageText {
	out := m.MessageText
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
