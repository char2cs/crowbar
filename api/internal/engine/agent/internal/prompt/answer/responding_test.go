package answer_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelanswer "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modelchoice "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	answerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"
)

const (
	threadID    = "t1"
	threadTwo   = "t2"
	runnerOne   = "r1"
	choiceOne   = "choice-1"
	choiceTwo   = "choice-2"
	allowOption = "opt-allow"
	denyOption  = "opt-deny"
	answered    = "allow-stdout"
)

var errRender = errors.New("cannot render")

type renderer struct {
	answerport.Renderer
	err      error
	rendered []modelanswer.Decision
}

func (r *renderer) RenderAnswer(
	_ string,
	_ []byte,
	decision modelanswer.Decision,
) (
	[]byte,
	error,
) {
	r.rendered = append(r.rendered, decision)
	if r.err != nil {
		return nil, r.err
	}
	return []byte(answered), nil
}

type hookAgents struct {
	renderer *renderer
	err      error
}

func (h hookAgents) HookAgent(
	context.Context,
	model.Runner,
) (
	port.HookAgent,
	error,
) {
	return port.HookAgent{Answers: h.renderer}, h.err
}

type memoryLedger struct {
	mu     sync.Mutex
	states map[string]modelledger.State
	seq    int64
}

func newLedger() *memoryLedger {
	return &memoryLedger{states: map[string]modelledger.State{}}
}

func (l *memoryLedger) Do(
	_ context.Context,
	id string,
	decide func(modelledger.State) ([]modelledger.Row, error),
) (
	[]modelledger.Row,
	modelledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	rows, err := decide(l.states[id].Clone())
	if err != nil {
		return nil, modelledger.State{}, err
	}
	return rows, l.appendLocked(id, rows), nil
}

func (l *memoryLedger) Append(
	_ context.Context,
	id string,
	rows ...modelledger.Row,
) (
	[]modelledger.Row,
	modelledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return rows, l.appendLocked(id, rows), nil
}

func (l *memoryLedger) State(
	_ context.Context,
	id string,
) (
	modelledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.states[id].Clone(), nil
}

func (l *memoryLedger) appendLocked(
	id string,
	rows []modelledger.Row,
) modelledger.State {
	state := l.states[id].Clone()
	for _, row := range rows {
		l.seq++
		row.Seq = l.seq
		state.Apply(row)
	}
	l.states[id] = state
	return state
}

type choiceWorld struct {
	t        *testing.T
	desk     *answer.Desk
	ledger   *memoryLedger
	answers  answer.Responder
	renderer *renderer
	live     map[string]model.Runner
	agents   *hookAgents
}

func newChoiceWorld(
	t *testing.T,
) (
	w *choiceWorld,
) {
	t.Helper()
	store := newLedger()
	w = &choiceWorld{
		t:        t,
		desk:     answer.NewDesk(store, time.Now, time.After),
		ledger:   store,
		renderer: &renderer{},
		live:     map[string]model.Runner{threadID: {ID: runnerOne, ProviderID: "claude", CurrentChatID: threadID}},
	}
	w.agents = &hookAgents{renderer: w.renderer}
	w.answers = answer.NewResponder(answer.Deps{
		Desk: w.desk,
		Record: func(
			_ context.Context,
			id string,
		) (
			record.Record,
			error,
		) {
			if id != threadID {
				return record.Record{}, record.ErrNotFound
			}
			return record.Record{ID: id}, nil
		},
		ByThread: func(id string) (
			model.Runner,
			bool,
		) {
			runner, ok := w.live[id]
			return runner, ok
		},
		Ledger: w.ledger,
		Agents: w.agents,
	})
	return w
}

func (w *choiceWorld) askPermission() {
	w.t.Helper()
	row, err := modelledger.NewRow(modelledger.KindAsk, "T-1", "", session.Ask{
		AskID: choiceOne, Event: canonical.HookPermission, Kind: modelchoice.KindToolPermission,
		Options: []byte(`[{"id":"opt-allow","kind":"allow","label":"Allow"},{"id":"opt-deny","kind":"deny","label":"Deny"}]`),
	})
	require.NoError(w.t, err)
	_, _, err = w.ledger.Append(w.t.Context(), threadID, row)
	require.NoError(w.t, err)
	w.desk.Hold(answerport.Prompt{
		ChoiceID: choiceOne, ChatID: threadID, RunnerID: runnerOne, Event: canonical.HookPermission,
		Keys: modelanswer.Capability{Keys: []string{modelchoice.OptionAllow}},
	})
}

type choiceCase struct {
	name     string
	setup    string
	thread   string
	choice   string
	options  []string
	wantCode problem.Code
	wantErr  error
}

func (w *choiceWorld) unresolved() bool {
	w.t.Helper()
	state, err := w.ledger.State(w.t.Context(), threadID)
	require.NoError(w.t, err)
	for _, pending := range state.PendingAsks() {
		if pending.AskID == choiceOne {
			return true
		}
	}
	return false
}

func (w *choiceWorld) closeElsewhere() {
	w.t.Helper()
	rows, err := prompt.ResolveAsk(w.state(), choiceOne, prompt.ResolutionAnswered, nil)
	require.NoError(w.t, err)
	_, _, err = w.ledger.Append(w.t.Context(), threadID, rows...)
	require.NoError(w.t, err)
}

func (w *choiceWorld) state() modelledger.State {
	w.t.Helper()
	state, err := w.ledger.State(w.t.Context(), threadID)
	require.NoError(w.t, err)
	return state
}

func (w *choiceWorld) arrange(
	setup string,
) {
	w.t.Helper()
	switch setup {
	case "closed":
		w.closeElsewhere()
	case "runner gone":
		delete(w.live, threadID)
	case "no descriptor":
		w.agents.err = errRender
	case "render fails":
		w.renderer.err = errRender
	}
}

func (tc choiceCase) check(
	t *testing.T,
) {
	w := newChoiceWorld(t)
	w.askPermission()
	w.arrange(tc.setup)

	err := w.answers.Answer(t.Context(), tc.thread, tc.choice, tc.options, "", nil)

	tc.assertOutcome(t, w, err)
}

func (tc choiceCase) assertOutcome(
	t *testing.T,
	w *choiceWorld,
	err error,
) {
	t.Helper()
	if tc.wantErr != nil {
		require.ErrorIs(t, err, tc.wantErr)
		return
	}
	if tc.wantCode != "" {
		require.Error(t, err)
		assert.Equal(t, tc.wantCode, problem.CodeOf(err))
		return
	}
	require.NoError(t, err)
	assert.False(t, w.unresolved())
	require.Len(t, w.renderer.rendered, 1)
	assert.Equal(t, modelchoice.OptionAllow, w.renderer.rendered[0].Key)
}

func TestAnswerChoice(t *testing.T) {
	allow := []string{allowOption}
	cases := []choiceCase{
		{name: "an allowed permission", thread: threadID, choice: choiceOne, options: allow},
		{name: "a thread that is gone", thread: threadTwo, choice: choiceOne, options: allow, wantCode: problem.NotFound},
		{name: "a prompt nobody holds", thread: threadID, choice: choiceTwo, options: allow, wantErr: modelanswer.ErrNotWaiting},
		{name: "a prompt the transcript no longer lists", setup: "closed", thread: threadID, choice: choiceOne, options: allow, wantErr: modelanswer.ErrNotPending},
		{name: "a deny the provider cannot express", thread: threadID, choice: choiceOne, options: []string{denyOption}, wantErr: modelanswer.ErrUnexpressible},
		{name: "an option not offered", thread: threadID, choice: choiceOne, options: []string{"opt-nonsense"}, wantCode: problem.InvalidArgument},
		{name: "a runner that is gone", setup: "runner gone", thread: threadID, choice: choiceOne, options: allow, wantErr: record.ErrNoLiveRunner},
		{name: "a provider with no descriptor", setup: "no descriptor", thread: threadID, choice: choiceOne, options: allow, wantErr: errRender},
		{name: "an answer that cannot be rendered", setup: "render fails", thread: threadID, choice: choiceOne, options: allow, wantErr: errRender},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
