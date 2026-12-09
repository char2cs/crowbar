package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/terminal"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

func TestSendTypesIntoAnIdleComposer(t *testing.T) {
	w := newWorld(t, "claude")
	w.idleComposer(t)

	got, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	assert.Equal(t, []string{"\x1b[200~hello\x1b[201~\r"}, w.term.writes)
	assert.Equal(t, runnerOne, got.RunnerID)
	assert.Equal(t, session, got.TerminalSessionID)
	recorded := w.pending(t)
	assert.Equal(t, ledger.DeliveryType, recorded.Delivery)
	assert.Equal(t, runnerOne, recorded.RunnerID)
	assert.Empty(t, w.spawner.inputs)
}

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
			w.live.Update(runnerOne, func(runner *model.Runner) { runner.TerminalSession = "" })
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
		typed  bool
	}{
		{"the provider accepts a turn", []string{"turn"}, true},
		{"the provider accepts none", nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.idleComposer(t)
			w.agents.byProvider["claude"].Presentation.PromptSubmit.Type.AcceptsDuring = tc.during
			w.append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RunnerID: runnerOne, Provider: "claude"})

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			if tc.typed {
				require.NoError(t, err)
				assert.Len(t, w.term.writes, 1)
				return
			}
			require.ErrorIs(t, err, prompt.ErrBusy)
			assert.Empty(t, w.term.writes)
		})
	}
}

func TestSendTypedFailureSettlesThePrompt(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		want   error
		reason string
	}{
		{"a vanished session", terminal.ErrSessionNotFound, prompt.ErrSessionUnavailable, ledger.ReasonDeliveryFailed},
		{"an unknown failure", assert.AnError, prompt.ErrOutcomeUnknown, ledger.ReasonDeliveryFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.idleComposer(t)
			w.term.err = tc.err

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			require.ErrorIs(t, err, tc.want)
			settled := w.pending(t)
			assert.Equal(t, ledger.PromptStatusSettled, settled.Status)
			assert.Equal(t, tc.reason, settled.Reason)
		})
	}
}
