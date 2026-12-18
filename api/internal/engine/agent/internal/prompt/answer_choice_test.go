package prompt_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
	modelchoice "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	modelsession "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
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
	modelsession.Runner,
) (
	port.HookAgent,
	error,
) {
	return port.HookAgent{Answers: h.renderer}, h.err
}

type choiceWorld struct {
	*deskWorld
	answers  *prompt.AnswerChoice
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
	w = &choiceWorld{deskWorld: newDeskWorld(t), renderer: &renderer{}, live: table.NewTable[struct{}]()}
	w.agents = &hookAgents{renderer: w.renderer}
	require.NoError(t, w.live.Add(modelsession.Runner{ID: runnerOne, ProviderID: "claude", CurrentChatID: threadID}))
	w.answers = prompt.NewAnswerChoice(prompt.AnswerDeps{
		Desk:    w.desk,
		Records: &records{rows: map[string]record.Record{threadID: {ID: threadID}}},
		Runners: w.live,
		Ledger:  w.ledger,
		Agents:  w.agents,
	})
	return w
}

func (w *choiceWorld) askPermission() {
	w.t.Helper()
	row, err := ledger.NewRow(ledger.KindAsk, "T-1", "", ledger.Ask{
		AskID: choiceOne, Event: hook.Permission, Kind: domain.ChoiceKindPermission,
		Options: []byte(`[{"id":"opt-allow","kind":"allow","label":"Allow"},{"id":"opt-deny","kind":"deny","label":"Deny"}]`),
	})
	require.NoError(w.t, err)
	_, _, err = w.ledger.Append(w.t.Context(), threadID, row)
	require.NoError(w.t, err)
	w.desk.Hold(port.AnswerPrompt{
		ChoiceID: choiceOne, ChatID: threadID, RunnerID: runnerOne, Event: hook.Permission,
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
		{name: "a prompt nobody holds", thread: threadID, choice: choiceTwo, options: allow, wantErr: prompt.ErrNotWaiting},
		{name: "a prompt the transcript no longer lists", setup: "closed", thread: threadID, choice: choiceOne, options: allow, wantErr: prompt.ErrNotPending},
		{name: "a deny the provider cannot express", thread: threadID, choice: choiceOne, options: []string{denyOption}, wantErr: prompt.ErrUnexpressible},
		{name: "an option not offered", thread: threadID, choice: choiceOne, options: []string{"opt-nonsense"}, wantCode: problem.InvalidArgument},
		{name: "a runner that is gone", setup: "runner gone", thread: threadID, choice: choiceOne, options: allow, wantErr: fault.ErrNoLiveRunner},
		{name: "a provider with no descriptor", setup: "no descriptor", thread: threadID, choice: choiceOne, options: allow, wantErr: errRender},
		{name: "an answer that cannot be rendered", setup: "render fails", thread: threadID, choice: choiceOne, options: allow, wantErr: errRender},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
