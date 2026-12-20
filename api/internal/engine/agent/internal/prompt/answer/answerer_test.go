package answer_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/domain/activity"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modelchoice "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/fixture"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer/desk"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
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
	port.AnswerRenderer
	err      error
	rendered []answer.Decision
}

func (r *renderer) RenderAnswer(
	_ string,
	_ []byte,
	decision answer.Decision,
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

type choiceWorld struct {
	t        *testing.T
	desk     *desk.Desk
	ledger   *fixture.Ledger
	answers  *choice.Answerer
	renderer *renderer
	live     *table.Table[struct{}]
	agents   *hookAgents
}

func newChoiceWorld(
	t *testing.T,
) (
	w *choiceWorld,
) {
	t.Helper()
	store := fixture.NewLedger()
	w = &choiceWorld{
		t:        t,
		desk:     desk.NewDesk(store, desk.Clock{Now: time.Now, After: time.After}),
		ledger:   store,
		renderer: &renderer{},
		live:     table.NewTable[struct{}](),
	}
	w.agents = &hookAgents{renderer: w.renderer}
	require.NoError(t, w.live.Add(model.Runner{ID: runnerOne, ProviderID: "claude", CurrentChatID: threadID}))
	w.answers = choice.NewAnswerer(choice.Deps{
		Desk:    w.desk,
		Records: fixture.NewRecords(map[string]record.Record{threadID: {ID: threadID}}),
		Runners: w.live,
		Ledger:  w.ledger,
		Agents:  w.agents,
	})
	return w
}

func (w *choiceWorld) askPermission() {
	w.t.Helper()
	row, err := modelledger.NewRow(modelledger.KindAsk, "T-1", "", session.Ask{
		AskID: choiceOne, Event: canonical.HookPermission, Kind: activity.ChoiceKindPermission,
		Options: []byte(`[{"id":"opt-allow","kind":"allow","label":"Allow"},{"id":"opt-deny","kind":"deny","label":"Deny"}]`),
	})
	require.NoError(w.t, err)
	_, _, err = w.ledger.Append(w.t.Context(), threadID, row)
	require.NoError(w.t, err)
	w.desk.Hold(port.AnswerPrompt{
		ChoiceID: choiceOne, ChatID: threadID, RunnerID: runnerOne, Event: canonical.HookPermission,
		Keys: answer.Capability{Keys: []string{modelchoice.OptionAllow}},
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
		w.live.Remove(runnerOne)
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
		{name: "a prompt nobody holds", thread: threadID, choice: choiceTwo, options: allow, wantErr: answer.ErrNotWaiting},
		{name: "a prompt the transcript no longer lists", setup: "closed", thread: threadID, choice: choiceOne, options: allow, wantErr: answer.ErrNotPending},
		{name: "a deny the provider cannot express", thread: threadID, choice: choiceOne, options: []string{denyOption}, wantErr: answer.ErrUnexpressible},
		{name: "an option not offered", thread: threadID, choice: choiceOne, options: []string{"opt-nonsense"}, wantCode: problem.InvalidArgument},
		{name: "a runner that is gone", setup: "runner gone", thread: threadID, choice: choiceOne, options: allow, wantErr: record.ErrNoLiveRunner},
		{name: "a provider with no descriptor", setup: "no descriptor", thread: threadID, choice: choiceOne, options: allow, wantErr: errRender},
		{name: "an answer that cannot be rendered", setup: "render fails", thread: threadID, choice: choiceOne, options: allow, wantErr: errRender},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
