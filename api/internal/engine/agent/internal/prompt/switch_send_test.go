package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestSendWithSwitchToTheLiveProviderCommitsTheStagedSelectionAndRestartsToApplyIt(t *testing.T) {
	w := newWorld(t, "claude")
	w.idleComposer(t)
	w.offers.models = []string{"m1"}
	w.append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RunnerID: "old", Provider: "claude"})
	ended, err := ledger.EndTurn(w.state(t), ledger.TurnStatusDone, "")
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, ended...)
	require.NoError(t, err)

	_, err = w.prompt.SendWithSwitch(t.Context(), threadID, "hello", requestA, "claude", &domain.ChatSelection{Model: "m1"})

	require.NoError(t, err)
	assert.Equal(t, "m1", w.records.rows[threadID].Model)
	assert.Empty(t, w.term.writes)
	assert.Len(t, w.spawner.inputs, 1)
}

func TestSendWithSwitchRefusesASelectionTheProviderDoesNotDeclare(t *testing.T) {
	cases := []struct {
		name      string
		selection domain.ChatSelection
	}{
		{"an unknown model", domain.ChatSelection{Model: "nope"}},
		{"an unknown effort", domain.ChatSelection{Model: "m1", Effort: "nope"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.offers.models = []string{"m1"}
			w.offers.efforts = []string{"low"}

			_, err := w.prompt.SendWithSwitch(t.Context(), threadID, "hello", requestA, "", &tc.selection)

			require.ErrorIs(t, err, problem.ErrInvalidArgument)
			assert.Empty(t, w.spawner.inputs)
		})
	}
}

func TestSendWithSwitchWithAnEmptySelectionValidatesNothing(t *testing.T) {
	w := newWorld(t, "claude")
	w.idleComposer(t)

	_, err := w.prompt.SendWithSwitch(t.Context(), threadID, "hello", requestA, "", &domain.ChatSelection{})

	require.NoError(t, err)
}

func TestSendWithSwitchRefusesADisabledProvider(t *testing.T) {
	w := newWorld(t, "claude")
	w.live.Remove(runnerOne)
	w.providers.err = problem.ErrConflict

	_, err := w.prompt.SendWithSwitch(t.Context(), threadID, "hello", requestA, "", nil)

	require.ErrorIs(t, err, problem.ErrConflict)
	assert.Empty(t, w.spawner.inputs)
}
