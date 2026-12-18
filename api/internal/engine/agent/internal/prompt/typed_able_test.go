package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	modelsession "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

func TestSendDoesNotTypeWhenAnotherCarrierHoldsTheThread(t *testing.T) {
	cases := []struct {
		name  string
		setup func(*world)
	}{
		{"an api connection", func(w *world) { w.api.connected[runnerOne] = true }},
		{"an attached view", func(w *world) { w.attached[runnerOne] = true }},
		{"a changed model", func(w *world) {
			record := w.records.rows[threadID]
			record.Model = "opus"
			w.records.rows[threadID] = record
		}},
		{"a runner with no terminal", func(w *world) {
			w.live.Update(runnerOne, func(runner *modelsession.Runner) { runner.TerminalSession = "" })
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.idleComposer(t)
			tc.setup(w)

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			require.NoError(t, err)
			assert.Empty(t, w.term.writes)
		})
	}
}

func TestSendTypesDuringATurnOnlyWhereTheProviderAcceptsIt(t *testing.T) {
	cases := []struct {
		name   string
		during []string
		check  func(*testing.T, *world, error)
	}{
		{"the provider accepts a turn", []string{"turn"}, assertTyped},
		{"the provider accepts none", nil, assertBusy},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.idleComposer(t)
			w.agents.byProvider["claude"].Presentation.PromptSubmit.Type.AcceptsDuring = tc.during
			w.append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RunnerID: runnerOne, Provider: "claude"})

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			tc.check(t, w, err)
		})
	}
}

func assertTyped(
	t *testing.T,
	w *world,
	err error,
) {
	t.Helper()
	require.NoError(t, err)
	assert.Len(t, w.term.writes, 1)
}

func assertBusy(
	t *testing.T,
	w *world,
	err error,
) {
	t.Helper()
	require.ErrorIs(t, err, prompt.ErrBusy)
	assert.Empty(t, w.term.writes)
}
