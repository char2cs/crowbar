package fold

import (
	"cmp"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type turnFold struct {
	text    ledger.MessageFold
	Turns   map[string]*turnFact
	runners map[string]string
	users   []turnRowFact[prompt.UserMessage]
	notices []turnRowFact[string]
}

func newTurnFold() *turnFold {
	return &turnFold{Turns: map[string]*turnFact{}, runners: map[string]string{}}
}

func (f *turnFold) turn(
	id string,
) *turnFact {
	t, ok := f.Turns[id]
	if !ok {
		t = &turnFact{}
		f.Turns[id] = t
	}
	return t
}

func (f *turnFold) apply(
	r modelledger.Row,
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
	kind modelledger.Kind,
) func(modelledger.Row) {
	if kind == modelledger.KindUserMessage {
		return f.applyUser
	}
	if kind == modelledger.KindTurnStarted {
		return f.applyStarted
	}
	if kind == modelledger.KindTurnFailed {
		return f.applyFailed
	}
	if kind == modelledger.KindTurnEnded {
		return f.applyEnded
	}
	if kind == modelledger.KindRunnerStarted {
		return f.applyRunner
	}
	return nil
}

func (f *turnFold) applyUser(
	r modelledger.Row,
) {
	body, err := modelledger.DecodeBody[prompt.UserMessage](r)
	if err != nil {
		return
	}
	f.users = append(f.users, turnRowFact[prompt.UserMessage]{seq: r.Seq, at: r.At, turnID: r.TurnID, body: body})
}

func (f *turnFold) applyStarted(
	r modelledger.Row,
) {
	body, err := modelledger.DecodeBody[session.TurnStarted](r)
	if err != nil {
		return
	}
	t := f.turn(r.TurnID)
	if t.Started {
		return
	}
	t.start, t.Started, t.startSeq, t.startAt = body, true, r.Seq, r.At
}

func (f *turnFold) applyEnded(
	r modelledger.Row,
) {
	body, err := modelledger.DecodeBody[ledger.TurnEnded](r)
	if err != nil {
		return
	}
	f.end(f.turn(r.TurnID), body)
}

func (f *turnFold) applyRunner(
	r modelledger.Row,
) {
	body, err := modelledger.DecodeBody[runner.RunnerStarted](r)
	if err != nil {
		return
	}
	f.runners[body.RunnerID] = body.Provider
}

func (f *turnFold) applyFailed(
	r modelledger.Row,
) {
	body, err := modelledger.DecodeBody[session.TurnFailed](r)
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
	return !t.Started && t.start.RunnerID == ""
}
