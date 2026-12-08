package transcript

import (
	"cmp"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type turnFold struct {
	text    ledger.MessageFold
	turns   map[string]*turnFact
	runners map[string]string
	users   []turnRowFact[ledger.UserMessage]
	notices []turnRowFact[string]
}

func newTurnFold() *turnFold {
	return &turnFold{turns: map[string]*turnFact{}, runners: map[string]string{}}
}

func (f *turnFold) turn(
	id string,
) *turnFact {
	t, ok := f.turns[id]
	if !ok {
		t = &turnFact{}
		f.turns[id] = t
	}
	return t
}

func (f *turnFold) apply(
	r ledger.Row,
) {
	f.text.Apply(r)
	if r.Scope != "" {
		return
	}
	if apply := f.handler(r.Kind); apply != nil {
		apply(r)
	}
}

func (f *turnFold) handler(
	kind ledger.Kind,
) func(ledger.Row) {
	if kind == ledger.KindUserMessage {
		return f.applyUser
	}
	if kind == ledger.KindTurnStarted {
		return f.applyStarted
	}
	if kind == ledger.KindTurnFailed {
		return f.applyFailed
	}
	if kind == ledger.KindTurnEnded {
		return f.applyEnded
	}
	if kind == ledger.KindRunnerStarted {
		return f.applyRunner
	}
	return nil
}

func (f *turnFold) applyUser(
	r ledger.Row,
) {
	body, err := ledger.DecodeBody[ledger.UserMessage](r)
	if err != nil {
		return
	}
	f.users = append(f.users, turnRowFact[ledger.UserMessage]{seq: r.Seq, at: r.At, turnID: r.TurnID, body: body})
}

func (f *turnFold) applyStarted(
	r ledger.Row,
) {
	body, err := ledger.DecodeBody[ledger.TurnStarted](r)
	if err != nil {
		return
	}
	t := f.turn(r.TurnID)
	if t.started {
		return
	}
	t.start, t.started, t.startSeq, t.startAt = body, true, r.Seq, r.At
}

func (f *turnFold) applyEnded(
	r ledger.Row,
) {
	body, err := ledger.DecodeBody[ledger.TurnEnded](r)
	if err != nil {
		return
	}
	f.end(f.turn(r.TurnID), body)
}

func (f *turnFold) applyRunner(
	r ledger.Row,
) {
	body, err := ledger.DecodeBody[ledger.RunnerStarted](r)
	if err != nil {
		return
	}
	f.runners[body.RunnerID] = body.Provider
}

func (f *turnFold) applyFailed(
	r ledger.Row,
) {
	body, err := ledger.DecodeBody[ledger.TurnFailed](r)
	if err != nil {
		return
	}
	t := f.turn(r.TurnID)
	if !t.failed {
		f.notices = append(f.notices, turnRowFact[string]{
			seq: r.Seq, at: r.At, turnID: r.TurnID, body: cmp.Or(body.Detail, body.Reason),
		})
	}
	t.failed = true
	f.end(t, ledger.TurnEnded{})
}

func (f *turnFold) end(
	t *turnFact,
	body ledger.TurnEnded,
) {
	t.effort = cmp.Or(body.Effort, t.effort)
	if lacksRunner(t) && body.RunnerID != "" {
		t.start.RunnerID, t.start.Provider = body.RunnerID, f.runners[body.RunnerID]
	}
}

func lacksRunner(
	t *turnFact,
) bool {
	return !t.started && t.start.RunnerID == ""
}
